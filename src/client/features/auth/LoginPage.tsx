import { useState, type FormEvent } from "react";
import { Link, useLocation, useNavigate } from "react-router";
import { describeError } from "../../shared/api";
import { describedBy, Field } from "../../shared/field";
import { StatusBanner } from "../../shared/status-banner";
import { useAuth } from "./auth-context";
import { defaultPathForRole, safeReturnPath, validateLogin, type AuthFieldErrors } from "./auth-validation";
import { PrototypeAuthLayout } from "../prototype/PrototypeAuthLayout";

interface LocationState { from?: unknown; accountCreated?: boolean }

export function LoginPage() {
  const auth = useAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const state = (location.state ?? {}) as LocationState;
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<AuthFieldErrors>({});
  const [failure, setFailure] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const input = { email, password };
    const nextErrors = validateLogin(input);
    setErrors(nextErrors);
    setFailure(null);
    if (Object.keys(nextErrors).length > 0) return;
    setSubmitting(true);
    try {
      const user = await auth.login(input);
      navigate(safeReturnPath(state.from) ?? defaultPathForRole(user.role), { replace: true });
    } catch (error) {
      setFailure(describeError(error));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <PrototypeAuthLayout>
      <section className="auth-card" aria-labelledby="login-title">
        <p className="eyebrow">Operation 650 · Secure access</p>
        <h1 id="login-title">Log in</h1>
        <p className="muted">Your role and progress are restored from the server after authentication.</p>
        {state.accountCreated && <StatusBanner kind="success">Account created. Log in to begin.</StatusBanner>}
        {failure && <StatusBanner kind="error">{failure}</StatusBanner>}
        <form className="form" onSubmit={submit} noValidate>
          <Field id="login-email" label="Email" error={errors.email}>
            <input {...describedBy("login-email", errors.email)} autoComplete="email" inputMode="email" value={email}
              onChange={(event) => setEmail(event.target.value)} />
          </Field>
          <Field id="login-password" label="Password" error={errors.password}>
            <input {...describedBy("login-password", errors.password)} autoComplete="current-password" type="password" value={password}
              onChange={(event) => setPassword(event.target.value)} />
          </Field>
          <button className="btn btn-primary auth-submit" type="submit" disabled={submitting}>
            {submitting ? "Logging in…" : "Log in"}
          </button>
        </form>
        <p>New to Little Bird? <Link to="/register">Create an account</Link>.</p>
      </section>
    </PrototypeAuthLayout>
  );
}
