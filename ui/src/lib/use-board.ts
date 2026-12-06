import { useCallback, useEffect, useRef, useState } from "react";
import { fetchRuns, fetchSummary } from "./api";
import type { Run, Summary } from "./types";

// Loads the board, then keeps it live over Server-Sent Events.
export function useBoard(days: number) {
  const [summary, setSummary] = useState<Summary>();
  const [runs, setRuns] = useState<Run[]>([]);
  const [live, setLive] = useState(false);
  const [error, setError] = useState<string>();
  const refresh = useRef<number>(undefined);

  const loadSummary = useCallback(
    () => fetchSummary(days).then(setSummary).catch((e) => setError(String(e))),
    [days],
  );

  const latestLoad = useRef(loadSummary);
  useEffect(() => {
    latestLoad.current = loadSummary;
    loadSummary();
  }, [loadSummary]);

  useEffect(() => {
    fetchRuns().then(setRuns).catch((e) => setError(String(e)));

    const stream = new EventSource("/api/stream");
    stream.onopen = () => setLive(true);
    stream.onerror = () => setLive(false); // EventSource reconnects on its own
    stream.addEventListener("run", (e) => {
      const run: Run = JSON.parse((e as MessageEvent).data);
      setRuns((prev) => upsert(prev, run));
      // A finished run changes the numbers: refresh them, at most once a second.
      if (run.status === "completed") {
        window.clearTimeout(refresh.current);
        refresh.current = window.setTimeout(() => latestLoad.current(), 1000);
      }
    });
    return () => stream.close();
  }, []);

  return { summary, runs, live, error };
}

// Newest first, one row per run.
function upsert(runs: Run[], run: Run): Run[] {
  const rest = runs.filter((r) => r.id !== run.id);
  return [run, ...rest].sort((a, b) => b.startedAt.localeCompare(a.startedAt)).slice(0, 40);
}
