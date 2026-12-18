import { useEffect, useRef, useState, type FormEvent } from "react";
import { ApiError, describeError } from "../../shared/api";
import { isDialogBackdropClick } from "../../shared/dialog-backdrop";
import { StatusBanner } from "../../shared/status-banner";
import { WorldLoadingScreen } from "../world/WorldLoadingScreen";
import {
  createAccount, deleteAccount, listAccounts, revokeAccountSessions, updateAccount,
  type Account, type AccountRole, type AccountStatus,
} from "./admin-users-api";

function describeAccountError(error: unknown): string {
  if (error instanceof ApiError && error.status === 403) return "Administrator access is required.";
  return describeError(error);
}

type Action = { kind: "create" } | { kind: "edit" | "revoke" | "delete"; account: Account };

export function AdminUsersPage() {
  const [page, setPage] = useState(1);
  const [result, setResult] = useState<{ accounts: Account[]; total: number }>();
  const [loadError, setLoadError] = useState("");
  const [reload, setReload] = useState(0);
  const [action, setAction] = useState<Action>();
  const [message, setMessage] = useState("");
  const opener = useRef<HTMLElement | null>(null);

  useEffect(() => {
    let current = true;
    setResult(undefined);
    setLoadError("");
    void listAccounts(page).then(({ data, meta }) => {
      if (!current) return;
      if (page > 1 && data.length === 0) setPage(page - 1);
      else setResult({ accounts: data, total: meta?.total ?? data.length });
    }).catch((error: unknown) => {
      if (current) setLoadError(describeAccountError(error));
    });
    return () => { current = false; };
  }, [page, reload]);

  function open(next: Action) {
    opener.current = document.activeElement as HTMLElement;
    setMessage("");
    setAction(next);
  }

  function close() {
    setAction(undefined);
    opener.current?.focus();
  }

  return <section className="admin-page" aria-labelledby="admin-accounts-title">
    <header className="admin-hero">
      <div>
        <p className="admin-eyebrow">ACCESS CONTROL · USER ACCOUNTS</p>
        <h1 className="d d-lg" id="admin-accounts-title">Accounts</h1>
        <p className="admin-lead">Provision learner and operator accounts, update roles, or revoke active sessions.</p>
      </div>
      {result && <button type="button" className="cb gold" onClick={() => open({ kind: "create" })}>Create account</button>}
    </header>
    {message && <p role="status">{message}</p>}
    {loadError && <StatusBanner kind="error">
      <span>{loadError}</span>
      <button type="button" className="btn btn-small" onClick={() => setReload(reload + 1)}>Retry</button>
    </StatusBanner>}
    {!result && !loadError && <WorldLoadingScreen label="Loading accounts..." />}
    {result && <>
      {result.accounts.length === 0 ? <div className="panel"><p>No accounts found.</p></div> : <div className="admin-table-wrap">
        <table className="table" aria-label="Accounts">
          <thead><tr><th scope="col">Email</th><th scope="col">Role</th><th scope="col">Status</th><th scope="col">Actions</th></tr></thead>
          <tbody>{result.accounts.map((account) => <tr key={account.id}>
            <th scope="row">{account.email}</th>
            <td><span className={`pill ${account.role === "admin" ? "gold" : "listen"}`}>{account.role}</span></td>
            <td><span className={`pill ${account.status === "active" ? "read" : ""}`}>{account.status}</span></td>
            <td><div className="actions">
              <button type="button" className="btn btn-small" aria-label={"Edit " + account.email} onClick={() => open({ kind: "edit", account })}>Edit access</button>
              <button type="button" className="btn btn-small" aria-label={"Revoke sessions for " + account.email} onClick={() => open({ kind: "revoke", account })}>Revoke sessions</button>
              <button type="button" className="btn btn-small btn-danger" aria-label={"Delete " + account.email} onClick={() => open({ kind: "delete", account })}>Delete</button>
            </div></td>
          </tr>)}</tbody>
        </table>
      </div>}
      <nav className="pagination" aria-label="Account pages">
        <button type="button" className="btn btn-small" disabled={page === 1} onClick={() => setPage(page - 1)}>Previous</button>
        <span>Page {page}</span>
        <button type="button" className="btn btn-small" disabled={page * 20 >= result.total} onClick={() => setPage(page + 1)}>Next</button>
      </nav>
    </>}
    {action && <AccountDialog action={action} onClose={close} onSaved={() => {
      close();
      setMessage("Account change saved.");
      setReload((value) => value + 1);
    }} />}
  </section>;
}

function AccountDialog({ action, onClose, onSaved }: { action: Action; onClose: () => void; onSaved: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<AccountRole>(action.kind === "create" ? "learner" : action.account.role);
  const [status, setStatus] = useState<AccountStatus>(action.kind === "edit" ? action.account.status : "active");
  const [error, setError] = useState("");
  const [restricted, setRestricted] = useState(false);
  const [pending, setPending] = useState(false);
  const titles = { create: "Create account", edit: "Edit access", revoke: "Revoke sessions", delete: "Delete account" };
  useEffect(() => {
    const dialog = ref.current;
    if (dialog && !dialog.open) dialog.showModal();
  }, []);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    setPending(true);
    setError("");
    try {
      if (action.kind === "create") {
        const request = createAccount(email, password, role);
        setPassword("");
        await request;
      } else if (action.kind === "edit") await updateAccount(action.account.id, role, status);
      else if (action.kind === "revoke") await revokeAccountSessions(action.account.id);
      else await deleteAccount(action.account.id);
      onSaved();
    } catch (failure) {
      setError(describeAccountError(failure));
      setRestricted(failure instanceof ApiError && failure.code === "DELETION_RESTRICTED");
    } finally {
      setPending(false);
    }
  }

  return <dialog ref={ref} className="admin-dialog" aria-labelledby="account-action-title"
    onCancel={(event) => {
      event.preventDefault();
      if (!pending) onClose();
    }}
    onClick={(event) => { if (!pending && isDialogBackdropClick(event)) onClose(); }}
  >
    <h2 id="account-action-title">{titles[action.kind]}</h2>
    {action.kind !== "create" && <p className="muted mono">{action.account.email}</p>}
    <form onSubmit={(event) => void submit(event)}>
      <fieldset disabled={pending}>
        {action.kind === "create" && <>
          <label>Email <input type="email" value={email} onChange={(event) => setEmail(event.target.value)} required /></label>
          <label>Password <input type="password" autoComplete="new-password" value={password} onChange={(event) => setPassword(event.target.value)} minLength={12} required /></label>
        </>}
        {(action.kind === "create" || action.kind === "edit") && <label>Role <select value={role} onChange={(event) => setRole(event.target.value as AccountRole)}>
          <option value="learner">Learner</option><option value="admin">Administrator</option>
        </select></label>}
        {action.kind === "edit" && <label>Status <select value={status} onChange={(event) => setStatus(event.target.value as AccountStatus)}>
          <option value="active">Active</option><option value="disabled">Disabled</option>
        </select></label>}
        {action.kind === "revoke" && <p>This account will need to sign in again.</p>}
        {action.kind === "delete" && <p>Account deletion is permanent and subject to retention checks.</p>}
        {error && <StatusBanner kind="error">{error}</StatusBanner>}
        {restricted && <p className="muted">Close this dialog to disable the account or revoke its sessions.</p>}
        <div className="actions">
          <button type="button" className="btn btn-small" onClick={onClose}>Cancel</button>
          <button type="submit" className={`btn btn-small${action.kind === "delete" ? " btn-danger" : " btn-primary"}`} disabled={restricted}>{pending ? "Saving..." : titles[action.kind]}</button>
        </div>
      </fieldset>
    </form>
  </dialog>;
}
