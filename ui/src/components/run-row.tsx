import { ago, duration, shortRepo } from "../lib/format";
import type { Run } from "../lib/types";
import { StatusIcon } from "./status-icon";

export function RunRow({ run, fresh }: { run: Run; fresh: boolean }) {
  const running = run.status !== "completed";
  const secs = (Date.parse(run.updatedAt) - Date.parse(run.startedAt)) / 1000;

  return (
    <li className={fresh ? "animate-slide-in" : undefined}>
      <a
        href={run.url === "#" ? undefined : run.url}
        target="_blank"
        rel="noreferrer"
        className="grid grid-cols-[20px_1fr_auto] items-center gap-3 rounded-xl px-3 py-2.5 transition hover:bg-s2"
      >
        <span className="grid place-items-center">
          <StatusIcon run={run} />
        </span>
        <span className="min-w-0">
          <span className="block truncate text-sm">{run.message || run.workflow}</span>
          <span className="block truncate font-mono text-[11px] text-dim">
            {shortRepo(run.repo)} · {run.workflow} · {run.branch} · {run.sha.slice(0, 7)} · {run.actor}
          </span>
        </span>
        <span className="text-right font-mono text-[11px] text-muted">
          <span className="block">{running ? (run.status === "queued" ? "queued" : "running") : duration(secs)}</span>
          <span className="block text-dim">{ago(run.startedAt)}</span>
        </span>
      </a>
    </li>
  );
}
