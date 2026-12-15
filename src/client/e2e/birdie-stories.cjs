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
  assert.ok(body.data.answer && body.data.sources?.length, "grounded answer");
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
      await send(page, "Ask Birdie", "Explain the stored answer using the reading evidence, in two sentences.");
      console.log("US02 Part 7 document review: HTTP 200");
      return;
    }

    await page.goto(base + "/learn/lessons/" + part5);
    await page.getByRole("button", { name: "Ask Birdie", exact: true }).click();
    const freeChat = await send(page, "Ask Birdie", "Explain when to use since and for.");
    assert.equal(freeChat.request.action, "EXPLAIN_WITH_SOURCES");
    assert.equal(freeChat.request.context.type, "LESSON_TEACHING");
    assert.deepEqual(freeChat.data.recommendedLessonIds, []);
    console.log("US01 fresh learner: lesson RAG HTTP 200");

    const attemptPage = await context.newPage();
    await submit(attemptPage, part5, async () => {
      await attemptPage.getByRole("progressbar", { name: "Answers saved" }).waitFor();
      assert.equal(await attemptPage.getByRole("button", { name: /Birdie/ }).count(), 0);
      await page.bringToFront();
      assert.ok(await page.getByRole("textbox", { name: "Question for Birdie" }).isEnabled());
      console.log("Page restriction: no Birdie on the attempt; preparation in another tab stays enabled");
      await attemptPage.bringToFront();
    });
    const review = await send(attemptPage, "Ask Birdie", "Explain my stored choice and the correct answer briefly.");
    assert.equal(review.request.action, "EXPLAIN_WITH_SOURCES");
    assert.equal(review.request.context.type, "QUESTION_REVIEW");
    assert.deepEqual(review.data.recommendedLessonIds, []);
    console.log("US02 Part 5: owned submitted answer review HTTP 200");

    const stranger = await createLearner(browser);
    const rejected = await stranger.request.post(base + "/api/birdie/chat", { ...requestOptions, data: review.request });
    assert.equal(rejected.status(), 404, "foreign attempt should be hidden");
    assert.equal((await rejected.json()).error.code, "CONTEXT_NOT_FOUND");
    await stranger.close();
    console.log("US02 foreign owner: HTTP 404");

    await submit(attemptPage, part7);
    await send(attemptPage, "Ask Birdie", "Explain the stored answer using the reading evidence, in two sentences.");
    console.log("US02 Part 7 document review: HTTP 200");
  } finally {
    await browser.close();
  }
}

main().catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});
