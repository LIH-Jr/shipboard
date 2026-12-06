import { duration, percent, perWeek } from "../lib/format";
import type { Metrics } from "../lib/types";
import { MetricTile } from "./metric-tile";

// The four DORA metrics: how often, how fast, how safe, how quick to recover.
export function DoraRow({ m }: { m: Metrics }) {
  return (
    <section className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4" aria-label="DORA metrics">
      <MetricTile label="Deploy frequency" value={perWeek(m.deploysPerWeek)} hint={`${m.deploys} deploys in ${m.windowDays}d`} band={m.bands.frequency} />
      <MetricTile label="Lead time" value={duration(m.leadTimeSec)} hint="median, commit → live" band={m.bands.leadTime} />
      <MetricTile label="Change failure rate" value={percent(m.changeFailureRate)} hint="deploys that failed" band={m.bands.failureRate} />
      <MetricTile label="Time to restore" value={duration(m.restoreSec)} hint="median, failed → fixed" band={m.bands.restore} />
    </section>
  );
}
