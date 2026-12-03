const assert = require("node:assert/strict");
const { randomUUID } = require("node:crypto");
const { setTimeout: delay } = require("node:timers/promises");
const { chromium } = require("playwright");

const base = process.env.BIRDIE_BASE_URL || "http://127.0.0.1:5173";
const part5 = "50000000-0000-4000-8000-000000000006";
const part7 = "50000000-0000-4000-8000-000000000008";
const requestOptions = { headers: { Origin: base } };
const liveCallIntervalMs = 22000;
let lastCallStarted = 0;

async function createLearner(browser) {
  const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
  const credentials = { email: `birdie-e2e-${randomUUID()}@littlebird.invalid`, password: randomUUID() };
  const register = await context.request.post(base + "/api/v1/auth/register", {
    ...requestOptions, data: { ...credentials, displayName: "Birdie E2E Learner" },
  });
  assert.equal(register.status(), 201, "register synthetic learner");
  const login = await context.request.post(base + "/api/v1/auth/login", { ...requestOptions, data: credentials });
  assert.equal(login.status(), 200, "login synthetic learner");
  return context;
}

async function submit(page, lessonId, whileActive = async () => {}) {
  await page.goto(base + "/learn/lessons/" + lessonId);
  await page.getByRole("button", { name: "Accept gig", exact: true }).click();
  await page.waitForURL("**/learn/attempts/*");
  await whileActive();
  const total = Number(await page.getByRole("progressbar", { name: "Answers saved" }).getAttribute("aria-valuemax"));
  assert.ok(total > 0, "prepared fixture has questions");
  for (let pos = 0; pos < total; pos++) {
    await page.getByRole("radio").nth(1).check();
    await page.getByRole("button", { name: "Lock answer", exact: true }).click();
  }
  await page.getByRole("button", { name: "Submit gig", exact: true }).click();
  await page.getByRole("heading", { name: "Answer review", exact: true }).waitFor();
  const firstReview = page.locator("details.review-item").first();
  await firstReview.waitFor();
  if (!(await firstReview.evaluate((item) => item.open))) await firstReview.locator("summary").click();
  await firstReview.getByRole("button", { name: "Ask Birdie about question 1", exact: true }).click();
}

async function send(page, action, question) {
  // Spread real calls across the shared Free Tier minute-token window.
  const wait = lastCallStarted + liveCallIntervalMs - Date.now();
  if (wait > 0) await delay(wait);
  const input = page.getByRole("textbox", { name: "Question for Birdie" });
  await input.fill(question);
  const response = page.waitForResponse(result =>
    new URL(result.url()).pathname === "/api/birdie/chat" && result.request().method() === "POST");
  lastCallStarted = Date.now();
  await page.getByRole("button", { name: action, exact: true }).click();
  const result = await response;
  const body = await result.json();
  assert.equal(result.status(), 200, `${action}: ${body.error?.code || "unexpected status"}`);
  assert.equal(result.headers()["cache-control"], "no-store");
  assert.ok(body.data.answer, "validated answer");
  await page.waitForFunction(answer =>
    Array.from(document.querySelectorAll('[aria-label="Birdie conversation"] p'))
      .some(paragraph => paragraph.textContent === answer), body.data.answer);
  return { request: result.request().postDataJSON(), data: body.data };
}

async function main() {
  assert.ok(["127.0.0.1", "localhost"].includes(new URL(base).hostname), "use a local test stack");
  const executablePath = process.env.BIRDIE_CHROME_PATH;
  const browser = await chromium.launch({ headless: true, ...(executablePath && { executablePath }) });
  try {
    const context = await createLearner(browser);
    const page = await context.newPage();
    if (process.env.BIRDIE_E2E_PART7_ONLY === "1") {
      await submit(page, part7);
      await send(page, "Explain answer", "Explain the stored answer using the reading evidence, in two sentences.");
      console.log("US02 Part 7 document review: HTTP 200");
      return;
    }

    await page.goto(base + "/learn/lessons/" + part5);
    await page.getByRole("button", { name: "Ask Birdie", exact: true }).click();
    const sparse = await send(page, "Suggest practice", "Suggest one short exercise on since and for.");
    assert.equal(sparse.request.action, "SUGGEST_PRACTICE");
    assert.equal(sparse.request.context.type, "FREE_CHAT");
    assert.deepEqual(sparse.data.recommendedLessonIds, []);
    console.log("US03 fresh learner: concept suggestion without lesson links");

    const attemptPage = await context.newPage();
    await submit(attemptPage, part5, async () => {
      await page.bringToFront();
      await page.getByText("Birdie is unavailable during an active attempt.", { exact: true }).waitFor();
      assert.equal(await page.locator('[aria-label="Birdie conversation"]').textContent(), "");
      assert.ok(await page.getByRole("textbox", { name: "Question for Birdie" }).isDisabled());
      console.log("Assessment guard: clears visible chat and blocks input in another tab");
      await attemptPage.bringToFront();
    });
    const review = await send(attemptPage, "Explain answer", "Explain my stored choice and the correct answer briefly.");
    assert.equal(review.request.action, "EXPLAIN_MISTAKE");
    assert.equal(review.request.context.type, "QUESTION_REVIEW");
    assert.deepEqual(review.data.recommendedLessonIds, []);
    console.log("US02 Part 5: owned submitted answer review HTTP 200");

    const stranger = await createLearner(browser);
    const rejected = await stranger.request.post(base + "/api/birdie/chat", { ...requestOptions, data: review.request });
    assert.equal(rejected.status(), 404, "foreign attempt should be hidden");
    assert.equal((await rejected.json()).error.code, "CONTEXT_NOT_FOUND");
    await stranger.close();
    console.log("US02 foreign owner: HTTP 404");

    const practice = await send(attemptPage, "Suggest practice", "Suggest one brief activity for this question and one supplied lesson link if suitable.");
    assert.equal(practice.request.action, "SUGGEST_PRACTICE");
    assert.deepEqual(practice.request.context, review.request.context);
    assert.ok(practice.data.recommendedLessonIds.length > 0, "eligible seeded lesson link");
    for (const id of practice.data.recommendedLessonIds) {
      await attemptPage.getByRole("log", { name: "Birdie conversation" }).locator(`a[href="/learn/lessons/${id}"]`).last().waitFor();
      assert.equal((await context.request.get(base + "/api/v1/lessons/" + id)).status(), 200);
    }
    console.log("US03 submitted review: suggested lesson opens for the current learner");

    await submit(attemptPage, part7);
    await send(attemptPage, "Explain answer", "Explain the stored answer using the reading evidence, in two sentences.");
    console.log("US02 Part 7 document review: HTTP 200");
  } finally {
    await browser.close();
  }
}

main().catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});
