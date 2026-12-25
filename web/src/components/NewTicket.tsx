import { useState, type FormEvent } from "react";
import { useApp } from "@/app/AppContext";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";

const ROLES = ["implementer", "code-reviewer", "arc-reviewer", "researcher", "ui-designer", "general"];
const CWD_KEY = "acp.lastFolder";

export function NewTicketDialog() {
  const app = useApp();
  const [role, setRole] = useState("implementer");
  const [name, setName] = useState("");
  const [cwd, setCwd] = useState(() => window.localStorage.getItem(CWD_KEY) ?? "");
  const [text, setText] = useState("");
  const [paths, setPaths] = useState("");
  const [readOnly, setReadOnly] = useState(false);
  const [worktree, setWorktree] = useState(false);
  const [every, setEvery] = useState("");
  const [goal, setGoal] = useState("");
  if (!app.newTicketOpen) return null;
  const ready = (every === "" || name.trim() !== "") && role.trim() !== "" && cwd.startsWith("/") && text.trim() !== "" && !app.busy;
  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!ready) return;
    window.localStorage.setItem(CWD_KEY, cwd);
    const ok = await app.act({ action: "launch", role: role.trim(), name: name.trim(), cwd, text, paths: paths.trim(), read_only: readOnly, worktree: worktree && !readOnly && every === "", every, goal: goal.trim() }, every ? "Ticket scheduled" : "Ticket created");
    if (ok) {
      setText("");
      setName("");
      setEvery("");
      app.setNewTicketOpen(false);
    }
  };
  return (
    <Dialog open onOpenChange={app.setNewTicketOpen}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New ticket</DialogTitle>
          <DialogDescription>ACP picks a provider for the role and starts a worker.</DialogDescription>
        </DialogHeader>
        <form className="flex flex-col gap-3 text-(length:--text)" onSubmit={(e) => void submit(e)}>
          <label>
            <span className="muted">What should be done</span>
            <textarea className="field" rows={4} value={text} onChange={(e) => setText(e.target.value)} autoFocus required />
          </label>
          <label>
            <span className="muted">Folder (full path)</span>
            <input className="field mono" value={cwd} onChange={(e) => setCwd(e.target.value)} placeholder="/home/you/project" required />
          </label>
          <div className="grid grid-cols-2 gap-3">
            <label>
              <span className="muted">Role</span>
              <input className="field" list="acp-roles" value={role} onChange={(e) => setRole(e.target.value)} required />
              <datalist id="acp-roles">{ROLES.map((r) => (<option key={r} value={r} />))}</datalist>
            </label>
            <label>
              <span className="muted">{every ? "Name (needed to repeat, no spaces)" : "Name (optional)"}</span>
              <input className="field" value={name} onChange={(e) => setName(e.target.value)} />
            </label>
          </div>
          <label>
            <span className="muted">Paths it may write (comma separated, empty for all)</span>
            <input className="field mono" value={paths} onChange={(e) => setPaths(e.target.value)} disabled={readOnly} placeholder="internal/cli/**" />
          </label>
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={readOnly} onChange={(e) => setReadOnly(e.target.checked)} />
            <span>Read only</span>
          </label>
          <label className="flex items-center gap-2">
            <input type="checkbox" checked={worktree && !readOnly && every === ""} onChange={(e) => setWorktree(e.target.checked)} disabled={readOnly || every !== ""} />
            <span>Own git worktree and branch</span>
          </label>
          <label>
            <span className="muted">Goal (optional)</span>
            <input className="field" list="acp-goals" value={goal} onChange={(e) => setGoal(e.target.value)} />
            <datalist id="acp-goals">{[...new Set(app.steps.flatMap((s) => (s.goal ? [s.goal] : [])))].map((g) => (<option key={g} value={g} />))}</datalist>
          </label>
          <label>
            <span className="muted">Repeat</span>
            <select className="field" value={every} onChange={(e) => setEvery(e.target.value)}>
              <option value="">Once</option>
              <option value="1h">Every hour</option>
              <option value="24h">Every day</option>
              <option value="168h">Every week</option>
            </select>
          </label>
          <div className="flex justify-end gap-2">
            <button type="button" className="btn" onClick={() => app.setNewTicketOpen(false)}>Cancel</button>
            <button type="submit" className="btn primary" disabled={!ready}>{app.busy ? "Starting…" : "Start ticket"}</button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
