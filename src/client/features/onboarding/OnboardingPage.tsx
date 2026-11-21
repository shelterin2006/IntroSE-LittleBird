import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { describeError } from "../../shared/api";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "../auth/auth-context";
import { usePrototypeArt } from "../prototype/use-prototype-art";
import { saveOnboarding, type OnboardingInput } from "./onboarding-api";
import { validateOnboarding } from "./onboarding-validation";

const motivations = [
  ["job_application", "Get a job"], ["career_promotion", "Earn a promotion"],
  ["graduation", "Graduate"], ["self_improvement", "Improve myself"],
] as const;

export function OnboardingPage() {
  usePrototypeArt();
  const auth = useAuth();
  const navigate = useNavigate();
  const [input, setInput] = useState<OnboardingInput>({ targetScore: 650, dailyStudyMinutes: 30, learningMotivation: "job_application", assessmentSkipped: false });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [failure, setFailure] = useState("");
  const [saving, setSaving] = useState(false);
  function update<K extends keyof OnboardingInput>(key: K, value: OnboardingInput[K]) { setInput((current) => ({ ...current, [key]: value })); }
  async function submit(event: FormEvent) {
    event.preventDefault();
    const next = validateOnboarding(input); setErrors(next); setFailure("");
    if (Object.keys(next).length) return;
    setSaving(true);
    try { await saveOnboarding(input); navigate("/learn/diagnosis", { replace: true }); }
    catch (error) { setFailure(describeError(error)); }
    finally { setSaving(false); }
  }
  return (
    <section className="pact-screen">
      <div className="pact-hero card"><div className="panel-ornate"><canvas data-person="dung" data-scale="7" /></div><p className="xs gold">Step 1 · New Arrival</p><h1 className="d d-lg">Welcome, {auth.user?.email}</h1><p>Create your mission profile. You can change these goals later in the Hero sheet.</p></div>
      <form className="pact panel form" onSubmit={(event) => void submit(event)}>
        <div className="ribbon"><span>OPERATION 650 PACT</span></div>
        {failure && <StatusBanner kind="error">{failure}</StatusBanner>}
        <fieldset className="pact-choices"><legend>My target score</legend>{[450,550,650,750,850].map((score) => <button className={`choice-chip${input.targetScore === score ? " on" : ""}`} type="button" key={score} onClick={() => update("targetScore", score)}>{score}{score === 650 ? " ★" : ""}</button>)}</fieldset>{errors.targetScore && <p className="field-error">{errors.targetScore}</p>}
        <fieldset className="pact-choices"><legend>Each day I will study</legend>{[15,30,45,60].map((minutes) => <button className={`choice-chip${input.dailyStudyMinutes === minutes ? " on" : ""}`} type="button" key={minutes} onClick={() => update("dailyStudyMinutes", minutes)}>{minutes} min</button>)}</fieldset>{errors.dailyStudyMinutes && <p className="field-error">{errors.dailyStudyMinutes}</p>}
        <div className="field"><label htmlFor="motivation">My mission</label><select id="motivation" value={input.learningMotivation} onChange={(event) => update("learningMotivation", event.target.value)}>{motivations.map(([value,label]) => <option value={value} key={value}>{label}</option>)}</select></div>
        <div className="field"><label htmlFor="exam-date">Exam date (optional)</label><input id="exam-date" type="date" value={input.examDate ?? ""} onChange={(event) => update("examDate", event.target.value || undefined)} />{errors.examDate && <p className="field-error">{errors.examDate}</p>}</div>
        <div className="pact-sign"><span className="mute">Signed by</span><strong>{auth.user?.email}</strong><button className="cb gold" disabled={saving}>{saving ? "Signing…" : "Sign pact & enter City Gate"}</button></div>
      </form>
    </section>
  );
}
