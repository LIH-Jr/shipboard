const windows = [7, 30, 90];

type Props = { days: number; onDays: (d: number) => void; live: boolean; demo?: boolean };

export function TopBar({ days, onDays, live, demo }: Props) {
  return (
    <header className="flex flex-wrap items-center gap-4 border-b border-line px-6 py-4">
      <a href="/" className="flex items-center gap-2.5">
        <img src="/favicon.svg" alt="" className="size-7" />
        <span className="text-[17px] font-semibold tracking-tight">Shipboard</span>
      </a>
      <LiveBadge live={live} />
      {demo && <span className="rounded-full border border-ember/40 px-2.5 py-0.5 font-mono text-[11px] text-ember">Demo data</span>}

      <nav className="ml-auto flex rounded-lg border border-line p-0.5" aria-label="Time window">
        {windows.map((d) => (
          <button
            key={d}
            onClick={() => onDays(d)}
            aria-pressed={d === days}
            className={`rounded-md px-3 py-1 font-mono text-xs transition ${d === days ? "bg-s2 text-fg" : "text-muted hover:text-fg"}`}
          >
            {d}d
          </button>
        ))}
      </nav>
    </header>
  );
}

function LiveBadge({ live }: { live: boolean }) {
  return (
    <span className="flex items-center gap-1.5 font-mono text-[11px] text-muted">
      <span className={`size-1.5 rounded-full ${live ? "bg-pass animate-pulse-dot" : "bg-dim"}`} />
      {live ? "live" : "reconnecting"}
    </span>
  );
}
