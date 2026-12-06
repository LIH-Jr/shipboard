import { ago, percent, shortRepo } from "../lib/format";
import type { RepoHealth } from "../lib/types";
import { StatusIcon } from "./status-icon";

// One repo: last run, pass rate and its last 20 results as bars.
export function RepoCard({ repo }: { repo: RepoHealth }) {
  const recent = repo.recent ?? [];
  return (
    <li className="rounded-xl border border-line bg-bg/40 p-4">
      <div className="flex items-center gap-2.5">
        <StatusIcon run={repo.last} />
        <span className="truncate font-medium">{shortRepo(repo.name)}</span>
        <span className="ml-auto font-mono text-xs text-muted">{percent(repo.passRate)}</span>
      </div>
      <div className="mt-3 flex h-6 items-end gap-[2px]" aria-label={`Last ${recent.length} runs`}>
        {recent.map((c, i) => (
          <span key={i} className={`flex-1 rounded-[1px] ${c === "success" ? "h-full bg-pass/50" : "h-full bg-fail"}`} />
        ))}
      </div>
      <div className="mt-2 truncate font-mono text-[11px] text-dim">
        {repo.last.workflow} · {ago(repo.last.startedAt)}
      </div>
    </li>
  );
}
