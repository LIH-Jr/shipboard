import { useState } from "react";
import { ActivityChart } from "./components/activity-chart";
import { DoraRow } from "./components/dora-row";
import { RepoList } from "./components/repo-list";
import { RunsFeed } from "./components/runs-feed";
import { TopBar } from "./components/top-bar";
import { useBoard } from "./lib/use-board";

export function App() {
  const [days, setDays] = useState(30);
  const { summary, runs, live, error } = useBoard(days);

  return (
    <div className="min-h-dvh">
      <TopBar days={days} onDays={setDays} live={live} demo={summary?.demo} />
      <main className="mx-auto grid max-w-7xl gap-4 p-6">
        {error && <p className="rounded-xl border border-fail/30 bg-fail/10 px-4 py-3 text-sm text-fail">{error}</p>}
        {summary && (
          <>
            <DoraRow m={summary.metrics} />
            <div className="grid gap-4 lg:grid-cols-[1fr_340px]">
              <div className="grid content-start gap-4">
                <ActivityChart days={summary.daily} />
                <RunsFeed runs={runs} />
              </div>
              <RepoList repos={summary.repos} />
            </div>
          </>
        )}
      </main>
    </div>
  );
}
