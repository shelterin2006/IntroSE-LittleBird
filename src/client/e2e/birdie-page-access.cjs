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

async function ask(page, widget, button, action) {
  await widget.getByRole("textbox", { name: "Question for Birdie" }).fill("Explain the grammar briefly.");
  const [response] = await Promise.all([
    page.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
    widget.getByRole("button", { name: button, exact: true }).click(),
  ]);
  const body = await response.json();
  assert.equal(response.status(), 200, body.error?.code);
  assert.equal(response.headers()["cache-control"], "no-store");
  assert.equal(response.request().postDataJSON().action, action);
  await widget.getByText("Fixture answer", { exact: true }).waitFor();
  return response.request().postDataJSON();
}

async function main() {
  assert.equal(new URL(base).hostname, "127.0.0.1", "use the local fixture server");
  const executablePath = process.env.BIRDIE_CHROME_PATH;
  const browser = await chromium.launch({ headless: true, executablePath });
  try {
    const context = await browser.newContext({ viewport: { width: 1280, height: 800 } });
    const map = await context.newPage();
    await map.goto(`${base}/login`);
    await map.getByLabel("Email").fill(process.env.BIRDIE_TEST_EMAIL);
    await map.getByLabel("Password").fill(process.env.BIRDIE_TEST_PASSWORD);
    await Promise.all([
      map.waitForURL("**/learn/**"),
      map.getByRole("button", { name: "Log in", exact: true }).click(),
    ]);
    if (new URL(map.url()).pathname !== "/learn/map") await map.goto(`${base}/learn/map`);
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
    const free = await ask(map, dialog, "Send question", "EXPLAIN_CONTENT");
    assert.deepEqual(free.context, { type: "FREE_CHAT" });
    assert.equal(await dialog.getByRole("button", { name: "Ask with sources" }).count(), 0);

    await map.goto(`${base}/learn/lessons/${lesson}`);
    await map.getByRole("button", { name: "Accept gig", exact: true }).waitFor();
    await map.getByRole("button", { name: "Ask Birdie", exact: true }).click();
    const prepare = map.getByRole("region", { name: "Birdie" });
    const preparedChat = await ask(map, prepare, "Send question", "EXPLAIN_CONTENT");
    assert.deepEqual(preparedChat.context, { type: "FREE_CHAT" });
    assert.equal(await prepare.getByRole("button", { name: "Ask with sources" }).count(), 0);

    await map.goto(`${base}/learn/lessons/${process.env.BIRDIE_TEACHING_LESSON}`);
    await map.getByRole("button", { name: "Ask Birdie", exact: true }).click();
    const teaching = map.getByRole("region", { name: "Birdie" });
    await teaching.getByRole("textbox", { name: "Question for Birdie" }).fill("When do I use since and for?");
    const [teachingReply] = await Promise.all([
      map.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
      teaching.getByRole("button", { name: "Ask with sources", exact: true }).click(),
    ]);
    assert.equal(teachingReply.status(), 200);
    assert.equal(teachingReply.request().postDataJSON().context.type, "LESSON_TEACHING");
    await teaching.getByRole("list", { name: "Sources" }).getByText("Since and for").waitFor();

    await map.goto(`${base}/learn/attempts/${submitted}`);
    await map.getByRole("heading", { name: "Answer review", exact: true }).waitFor();
    const item = map.locator("details.review-item").first();
    if (!(await item.evaluate(details => details.open))) await item.locator("summary").click();
    await item.getByRole("button", { name: "Ask Birdie about question 1", exact: true }).click();
    const review = map.getByRole("region", { name: "Birdie" });
    assert.equal(await review.getByRole("button", { name: "Suggest practice" }).count(), 0);
    const explained = await ask(map, review, "Explain answer", "EXPLAIN_MISTAKE");
    assert.equal(explained.context.attemptId, submitted);

    await review.getByRole("textbox", { name: "Question for Birdie" }).fill("Explain invoice due dates");
    const [grounded] = await Promise.all([
      map.waitForResponse(reply => new URL(reply.url()).pathname === "/api/birdie/chat" && reply.request().method() === "POST"),
      review.getByRole("button", { name: "Ask with sources", exact: true }).click(),
    ]);
    const groundedBody = await grounded.json();
    assert.equal(grounded.status(), 200, groundedBody.error?.code);
    assert.equal(grounded.request().postDataJSON().action, "EXPLAIN_WITH_SOURCES");
    assert.match(groundedBody.data.sources[0].id, /^question:.*:explanation:1$/);
    await review.getByRole("list", { name: "Sources" }).getByText("Question explanation").waitFor();

    const denied = await context.request.post(`${base}/api/birdie/chat`, {
      headers: { Origin: base },
      data: { ...explained, context: { ...explained.context, attemptId: unfinished } },
    });
    assert.equal(denied.status(), 404);
    assert.equal((await denied.json()).error.code, "CONTEXT_NOT_FOUND");
    await checkAttempt(context, unfinished, "in_progress");
    assert.deepEqual(activeRequests, []);
    console.log("Lesson review RAG returned a retrieved source. Map free chat, Lesson Prepare, and submitted review returned HTTP 200. The in-progress page made no Birdie requests.");
  } finally {
    await browser.close();
  }
}

main().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
