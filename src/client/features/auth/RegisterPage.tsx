import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router";
import { describeError } from "../../shared/api";
import { describedBy, Field } from "../../shared/field";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "./auth-context";
import { validateRegistration, type AuthFieldErrors } from "./auth-validation";
import { defaultPathForRole } from "./auth-validation";
import { PrototypeAuthLayout } from "../prototype/PrototypeAuthLayout";

export function RegisterPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<AuthFieldErrors>({});
  const [failure, setFailure] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const input = { displayName, email, password };
    const nextErrors = validateRegistration(input);
    setErrors(nextErrors);
    setFailure(null);
    if (Object.keys(nextErrors).length > 0) return;
    setSubmitting(true);
    try {
      const user = await auth.register(input);
      navigate(user.role === "learner" ? "/learn/onboarding" : defaultPathForRole(user.role), { replace: true });
    } catch (error) {
      setFailure(describeError(error));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <PrototypeAuthLayout>
      <section className="auth-card" aria-labelledby="register-title">
        <p className="eyebrow">New Arrival · Account setup</p>
        <h1 id="register-title">Join the operation</h1>
        <p className="muted">Self-registration always creates a learner account. Administrator access is never selectable here.</p>
        {failure && <StatusBanner kind="error">{failure}</StatusBanner>}
        <form className="form" onSubmit={submit} noValidate>
          <Field id="register-name" label="Display name" error={errors.displayName} hint="You can update this later in your profile.">
            <input {...describedBy("register-name", errors.displayName, "hint")} autoComplete="name" maxLength={80} value={displayName}
              onChange={(event) => setDisplayName(event.target.value)} />
          </Field>
          <Field id="register-email" label="Email" error={errors.email}>
            <input {...describedBy("register-email", errors.email)} autoComplete="email" inputMode="email" value={email}
              onChange={(event) => setEmail(event.target.value)} />
          </Field>
          <Field id="register-password" label="Password" error={errors.password} hint="Use 12 to 128 characters.">
            <input {...describedBy("register-password", errors.password, "hint")} autoComplete="new-password" type="password" value={password}
              onChange={(event) => setPassword(event.target.value)} />
          </Field>
          <button className="btn btn-primary auth-submit" type="submit" disabled={submitting}>
            {submitting ? "Creating account…" : "Create learner account"}
          </button>
        </form>
        <p>Already registered? <Link to="/login">Log in</Link>.</p>
      </section>
    </PrototypeAuthLayout>
  );
}
