import { Link, useSearchParams } from "react-router";
import { MockLobby } from "../mockexam/pages";
import { mockLobbyPath } from "../mockexam/api";
import { DiagnosisPage } from "./DiagnosisPage";

export function NexusScanPage() {
  const [params] = useSearchParams();
  const showMockTests = params.get("view") === "mock-tests";

  return <>
    <nav className="nexus-assessment-nav" aria-label="NEXUS Scan assessments">
      <Link className={`cb${showMockTests ? "" : " gold"}`} aria-current={showMockTests ? undefined : "page"} to="/learn/diagnosis">Placement Test</Link>
      <Link className={`cb${showMockTests ? " gold" : ""}`} aria-current={showMockTests ? "page" : undefined} to={mockLobbyPath}>Timed Mock Tests</Link>
    </nav>
    {showMockTests ? <MockLobby /> : <DiagnosisPage />}
  </>;
}
