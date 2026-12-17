import { Link, useSearchParams } from "react-router";
import { localizedNexusCopy } from "../../shared/content-i18n";
import { useContentLanguage } from "../../shared/content-language";
import { MockLobby } from "../mockexam/pages";
import { mockLobbyPath } from "../mockexam/api";
import { DiagnosisPage } from "./DiagnosisPage";

export function NexusScanPage() {
  const { lang } = useContentLanguage();
  const copy = localizedNexusCopy(lang);
  const [params] = useSearchParams();
  const showMockTests = params.get("view") === "mock-tests";

  return <>
    <div className="nexus-scan-bar">
      <div className="nexus-scan-bar-meta">
        <span className="xs cyan">NEXUS SCAN</span>
        <span className="xs mute">{copy.assessmentDeck}</span>
      </div>
      <nav className="nexus-assessment-nav" aria-label="NEXUS Scan assessments">
        <Link className={`nexus-tab${showMockTests ? "" : " is-active"}`} aria-current={showMockTests ? undefined : "page"} to="/learn/diagnosis">{copy.placementTest}</Link>
        <Link className={`nexus-tab${showMockTests ? " is-active" : ""}`} aria-current={showMockTests ? "page" : undefined} to={mockLobbyPath}>{copy.timedMockTests}</Link>
      </nav>
    </div>
    {showMockTests ? <MockLobby /> : <DiagnosisPage />}
  </>;
}
