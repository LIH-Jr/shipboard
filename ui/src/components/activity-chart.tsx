import type { Day } from "../lib/types";

// Runs per day: green for passed, red stacked on top for failed.
export function ActivityChart({ days }: { days: Day[] }) {
  const max = Math.max(1, ...days.map((d) => d.success + d.failure));
  const total = days.reduce((n, d) => n + d.success + d.failure, 0);

  return (
    <section className="rounded-2xl border border-line bg-s1 p-5">
      <div className="flex items-baseline justify-between">
        <h2 className="text-[13px] text-muted">Runs per day</h2>
        <span className="font-mono text-xs text-dim">{total} runs</span>
      </div>
      <div className="mt-4 flex h-28 items-end gap-[3px]">
        {days.map((d) => (
          <div key={d.date} className="group relative flex h-full flex-1 flex-col justify-end" title={`${d.date}: ${d.success} passed, ${d.failure} failed`}>
            <div className="rounded-t-[2px] bg-fail/80" style={{ height: `${(d.failure / max) * 100}%` }} />
            <div className="bg-pass/60 group-hover:bg-pass" style={{ height: `${(d.success / max) * 100}%`, minHeight: d.success ? 2 : 0 }} />
          </div>
        ))}
      </div>
      <div className="mt-2 flex justify-between font-mono text-[10px] text-dim">
        <span>{days[0]?.date.slice(5)}</span>
        <span>today</span>
      </div>
    </section>
  );
}
