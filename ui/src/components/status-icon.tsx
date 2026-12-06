import type { Run } from "../lib/types";

// Green check, red cross, or a pulsing amber dot while running.
export function StatusIcon({ run }: { run: Pick<Run, "status" | "conclusion"> }) {
  if (run.status !== "completed") {
    return <span className="size-2.5 rounded-full bg-run animate-pulse-dot" aria-label="running" />;
  }
  const tone = {
    success: "bg-pass/15 text-pass",
    failure: "bg-fail/15 text-fail",
    timed_out: "bg-fail/15 text-fail",
  }[run.conclusion as string] ?? "bg-line text-muted";
  const mark = run.conclusion === "success" ? "✓" : run.conclusion === "failure" || run.conclusion === "timed_out" ? "✕" : "–";

  return (
    <span className={`grid size-5 place-items-center rounded-full text-[11px] font-bold ${tone}`} aria-label={run.conclusion}>
      {mark}
    </span>
  );
}
