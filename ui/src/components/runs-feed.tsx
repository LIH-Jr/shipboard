import { useRef } from "react";
import type { Run } from "../lib/types";
import { RunRow } from "./run-row";

// Every run, newest first. Runs that arrive live slide in.
export function RunsFeed({ runs }: { runs: Run[] }) {
  const firstLoad = useRef<Set<number>>(null);
  if (!firstLoad.current && runs.length) firstLoad.current = new Set(runs.map((r) => r.id));

  return (
    <section className="rounded-2xl border border-line bg-s1 p-2">
      <h2 className="px-3 pb-1 pt-3 text-[13px] text-muted">Latest runs</h2>
      {runs.length === 0 ? (
        <p className="px-3 py-10 text-center text-sm text-dim">No runs yet. Add a repo or send a webhook.</p>
      ) : (
        <ul>
          {runs.map((r) => (
            <RunRow key={`${r.id}-${r.status}`} run={r} fresh={!firstLoad.current?.has(r.id)} />
          ))}
        </ul>
      )}
    </section>
  );
}
