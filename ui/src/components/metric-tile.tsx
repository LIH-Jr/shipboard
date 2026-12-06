import type { Band } from "../lib/types";

const bandTone: Record<Band, string> = {
  elite: "text-pass border-pass/30",
  high: "text-pass/80 border-pass/20",
  medium: "text-run border-run/30",
  low: "text-fail border-fail/30",
  none: "text-dim border-line",
};

type Props = { label: string; value: string; hint: string; band: Band };

// One DORA number with its band (elite, high, medium, low).
export function MetricTile({ label, value, hint, band }: Props) {
  return (
    <div className="rounded-2xl border border-line bg-s1 p-5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-[13px] text-muted">{label}</span>
        <span className={`rounded-full border px-2 py-0.5 font-mono text-[10px] uppercase tracking-wider ${bandTone[band]}`}>
          {band === "none" ? "no data" : band}
        </span>
      </div>
      <div className="mt-3 text-3xl font-semibold tracking-tight tabular-nums">{value}</div>
      <div className="mt-1 text-xs text-dim">{hint}</div>
    </div>
  );
}
