import { render } from "@testing-library/react";
import { useState } from "react";
import { Link, MemoryRouter, Route, Routes, useNavigate } from "react-router";
import { vi } from "vitest";
import { request } from "../../../shared/api";
import { RequireRole } from "../../../shared/route-guards";
import type { AuthUser } from "../../auth/auth-api";
import { AuthProvider, useAuth } from "../../auth/auth-context";
import { QuestPage } from "../quest-page";
import type { QuestSnapshot, QuestSubmissionRef } from "../quest-state";
import type { ReadQuest } from "../use-quest";
import { firstLearner, secondLearner } from "./fixtures";

export const fixturePath = "/test-only/quests";
export const readQuest: ReadQuest = async (scope) => (
  await request<QuestSnapshot>("GET", fixturePath, undefined, scope)
).data;

export function json(data: unknown, status = 200) {
  return Response.json(data, { status });
}

export function snapshot(data: QuestSnapshot) {
  return json({ data });
}

export function denied(status: number) {
  return json({ error: { code: "DENIED", message: "Private transport details" } }, status);
}

export function deferredResponse() {
  let resolve!: (response: Response) => void;
  const promise = new Promise<Response>((complete) => { resolve = complete; });
  return { promise, resolve };
}

export function mockTransport(
  replies: Array<Response | Promise<Response> | Error>,
  startingLearner: AuthUser | null = firstLearner,
  additionalFetch?: typeof fetch,
) {
  let signedInLearner = startingLearner;
  const fetchMock = vi.fn<typeof fetch>((input, init) => {
    switch (input) {
      case "/api/v1/auth/me":
        return Promise.resolve(signedInLearner ? json({ data: signedInLearner }) : denied(401));
      case "/api/v1/auth/logout":
        signedInLearner = null;
        return Promise.resolve(new Response(null, { status: 204 }));
      case "/api/v1/auth/login":
        signedInLearner = secondLearner;
        return Promise.resolve(json({ data: { user: signedInLearner } }));
      case `/api/v1${fixturePath}`: {
        const reply = replies.shift();
        return reply instanceof Error || reply === undefined
          ? Promise.reject(reply ?? new Error("No Quest fixture response was queued."))
          : Promise.resolve(reply);
      }
      default:
        return additionalFetch?.(input, init)
          ?? Promise.reject(new Error(`Unexpected fixture request: ${String(input)}`));
    }
  });
  vi.stubGlobal("fetch", fetchMock);
  return {
    requests: () => fetchMock.mock.calls,
    reads: () => fetchMock.mock.calls
      .filter(([input]) => input === `/api/v1${fixturePath}`)
      .map(([, init]) => init),
  };
}

function FixtureRoutes({ submission }: { submission?: QuestSubmissionRef }) {
  const auth = useAuth();
  const navigate = useNavigate();
  const [refreshKey, setRefreshKey] = useState(0);

  async function switchLearner() {
    await auth.logout();
    await auth.login({ email: secondLearner.email, password: "synthetic-test-password" });
    navigate(fixturePath);
  }

  return (
    <>
      {auth.user && (
        <button type="button" onClick={() => void switchLearner()}>Switch test learner</button>
      )}
      <Routes>
        <Route path="/login" element={<h1>Sign in</h1>} />
        <Route path="/admin/lessons" element={<h1>Admin lessons</h1>} />
        <Route element={<RequireRole role="learner" />}>
          <Route
            path={fixturePath}
            element={(
              <>
                <button type="button" onClick={() => setRefreshKey((previous) => previous + 1)}>
                  Activity returned
                </button>
                <QuestPage readQuest={readQuest} submission={submission} refreshKey={refreshKey} />
              </>
            )}
          />
          <Route path="/learn/lessons/:lessonId" element={<h1>Linked lesson</h1>} />
          <Route
            path="/learn/attempts/:attemptId"
            element={(
              <>
                <h1>Linked attempt</h1>
                <Link to={fixturePath}>Return to Quest</Link>
              </>
            )}
          />
          <Route path="/learn/sectors/:part" element={<h1>Next sector</h1>} />
          <Route path="/learn/map" element={<h1>Learner map</h1>} />
        </Route>
      </Routes>
    </>
  );
}

export function renderQuest(submission?: QuestSubmissionRef, initialEntry = fixturePath) {
  return render(
    <MemoryRouter initialEntries={[initialEntry]}>
      <AuthProvider><FixtureRoutes submission={submission} /></AuthProvider>
    </MemoryRouter>,
  );
}
