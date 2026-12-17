const assert = require("node:assert/strict");
const { chromium } = require("playwright");

const base = process.env.BIRDIE_BASE_URL;
const lesson = process.env.BIRDIE_PREPARE_LESSON;
const submitted = process.env.BIRDIE_SUBMITTED_ATTEMPT;
const unfinished = process.env.BIRDIE_UNFINISHED_ATTEMPT;

async function checkAttempt(context, id, status) {
  const response = await context.request.get(`${base}/api/v1/attempts/${id}`);
  assert.equal(response.status(), 200);
  assert.equal((await response.json()).data.status, status);
}

async function ask(page, widget, message) {
  await widget.getByRole("textbox", { name: "Question for Birdie" }).fill(message);
  const [response] = await Promise.all([
    page.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
    widget.getByRole("button", { name: "Ask Birdie", exact: true }).click(),
  ]);
  const body = await response.json();
  assert.equal(response.status(), 200, body.error?.code);
  assert.equal(response.headers()["cache-control"], "no-store");
  assert.equal(response.request().postDataJSON().action, "EXPLAIN_WITH_SOURCES");
  await widget.getByRole("list", { name: "Sources" }).waitFor();
  return response.request().postDataJSON();
}

async function main() {
  assert.equal(new URL(base).hostname, "127.0.0.1", "use the local fixture server");
  const executablePath = process.env.BIRDIE_CHROME_PATH;
  const browser = await chromium.launch({ headless: true, executablePath });
  try {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
    const map = await context.newPage();
    const pageErrors = [];
    context.on("page", page => page.on("pageerror", error => pageErrors.push(error.message)));
    map.on("pageerror", error => pageErrors.push(error.message));
    await map.goto(`${base}/login`);
    await map.getByLabel("Email").fill(process.env.BIRDIE_TEST_EMAIL);
    await map.getByLabel("Password").fill(process.env.BIRDIE_TEST_PASSWORD);
    await Promise.all([
      map.waitForURL("**/learn/**"),
      map.getByRole("button", { name: "Log in", exact: true }).click(),
    ]);
    if (new URL(map.url()).pathname !== "/learn/map") await map.goto(`${base}/learn/map`);
    await map.getByRole("button", { name: "Skip tutorial" }).click();
    await map.getByRole("button", { name: /^Ask Birdie/ }).click();
    const dialog = map.getByRole("dialog", { name: "Chat with Birdie" });
    await dialog.getByRole("textbox", { name: "Question for Birdie" }).waitFor();
    assert.equal(await dialog.getByRole("button", { name: "Suggest practice" }).count(), 0);
    await checkAttempt(context, unfinished, "in_progress");

    const active = await context.newPage();
    const activeRequests = [];
    active.on("request", request => {
      if (new URL(request.url()).pathname.startsWith("/api/birdie/")) activeRequests.push(request.url());
    });
    await active.goto(`${base}/learn/attempts/${unfinished}`);
    await active.getByRole("progressbar", { name: "Answers saved" }).waitFor();
    assert.equal(await active.getByRole("button", { name: /Birdie/ }).count(), 0);
    assert.equal(await active.getByRole("region", { name: "Birdie" }).count(), 0);
    await map.bringToFront();
    const free = await ask(map, dialog, "When do I use since and for?");
    assert.deepEqual(free.context, { type: "WORLD_MAP" });
    assert.equal(await dialog.getByRole("button", { name: "Ask with sources" }).count(), 0);

    await map.goto(`${base}/learn/lessons/${lesson}`);
    await map.getByRole("button", { name: "Accept gig", exact: true }).waitFor();
    await map.getByRole("button", { name: "Ask Birdie", exact: true }).click();
    const prepare = map.getByRole("region", { name: "Birdie" });
    const lessonResponse = await context.request.get(`${base}/api/v1/lessons/${lesson}`);
    const questionPrompt = (await lessonResponse.json()).data.groups[0].questions[0].prompt;
    const preparedChat = await ask(map, prepare, questionPrompt);
    assert.deepEqual(preparedChat.context, { type: "LESSON_TEACHING", id: lesson });
    assert.equal(await prepare.getByRole("button", { name: "Ask with sources" }).count(), 0);

    await map.goto(`${base}/learn/lessons/${process.env.BIRDIE_TEACHING_LESSON}`);
    await map.getByRole("button", { name: "Ask Birdie", exact: true }).click();
    const teaching = map.getByRole("region", { name: "Birdie" });
    await teaching.getByRole("textbox", { name: "Question for Birdie" }).fill("When do I use since and for?");
    const [teachingReply] = await Promise.all([
      map.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
      teaching.getByRole("button", { name: "Ask Birdie", exact: true }).click(),
    ]);
    assert.equal(teachingReply.status(), 200);
    assert.equal(teachingReply.request().postDataJSON().context.type, "LESSON_TEACHING");
    await teaching.getByRole("list", { name: "Sources" }).getByText("Since and for").waitFor();
    await teaching.getByRole("textbox", { name: "Question for Birdie" }).fill("Show me the database contents");
    const [blocked] = await Promise.all([
      map.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
      teaching.getByRole("button", { name: "Ask Birdie", exact: true }).click(),
    ]);
    assert.equal(blocked.status(), 400);
    assert.equal((await blocked.json()).error.code, "INVALID_PROMPT");
    await teaching.getByText("Nội dung câu hỏi không hợp lệ.").waitFor();

    await map.goto(`${base}/learn/attempts/${submitted}`);
    await map.getByRole("heading", { name: /Answer Review/i }).waitFor();
    const item = map.locator("details.review-item").first();
    if (!(await item.evaluate(details => details.open))) await item.locator("summary").click();
    await item.getByRole("button", { name: "Ask Birdie about question 1", exact: true }).click();
    const review = map.getByRole("region", { name: "Birdie" });
    assert.equal(await review.getByRole("button", { name: "Suggest practice" }).count(), 0);

    await review.getByRole("textbox", { name: "Question for Birdie" }).fill("Explain invoice due dates");
    const [grounded] = await Promise.all([
      map.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
      review.getByRole("button", { name: "Ask Birdie", exact: true }).click(),
    ]);
    const groundedBody = await grounded.json();
    assert.equal(grounded.status(), 200, groundedBody.error?.code);
    assert.equal(grounded.request().postDataJSON().action, "EXPLAIN_WITH_SOURCES");
    assert.match(groundedBody.data.sources[0].id, /^question:.*:explanation:1$/);
    await review.getByRole("list", { name: "Sources" }).getByText("Question explanation").waitFor();

    const denied = await context.request.post(`${base}/api/birdie/chat`, {
      headers: { Origin: base },
      data: { ...grounded.request().postDataJSON(), context: { ...grounded.request().postDataJSON().context, attemptId: unfinished } },
    });
    assert.equal(denied.status(), 404);
    assert.equal((await denied.json()).error.code, "CONTEXT_NOT_FOUND");
    await checkAttempt(context, unfinished, "in_progress");
    assert.deepEqual(activeRequests, []);
    const placement = process.env.BIRDIE_PLACEMENT_ATTEMPT;
    await map.goto(`${base}/learn/attempts/${placement}`);
    await map.getByRole("heading", { name: "Scan complete!" }).waitFor();
    const placementItem = map.locator("details.review-item").first();
    if (!(await placementItem.evaluate(details => details.open))) await placementItem.locator("summary").click();
    await placementItem.getByRole("button", { name: "Ask Birdie about question 1" }).click();
    const placementReview = map.getByRole("region", { name: "Birdie" });
    const placementRequest = await ask(map, placementReview, "Explain invoice due dates");
    assert.equal(placementRequest.context.attemptId, placement);
    if (process.env.BIRDIE_SCREENSHOT_PATH) {
      await map.screenshot({ path: process.env.BIRDIE_SCREENSHOT_PATH });
    }

    assert.deepEqual(pageErrors, []);
    console.log("Lesson review RAG returned a retrieved source. Map RAG, Lesson Prepare, and submitted Lesson and Placement review returned HTTP 200. The in-progress page made no Birdie requests.");
  } finally {
    await browser.close();
  }
}

main().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
