export type Conclusion = "success" | "failure" | "cancelled" | "skipped" | "timed_out" | "";

export type Run = {
  id: number;
  repo: string;
  workflow: string;
  branch: string;
  event: string;
  status: "queued" | "in_progress" | "completed";
  conclusion: Conclusion;
  sha: string;
  message: string;
  actor: string;
  runNumber: number;
  url: string;
  commitAt: string;
  startedAt: string;
  updatedAt: string;
};

export type Band = "elite" | "high" | "medium" | "low" | "none";

export type Metrics = {
  windowDays: number;
  deploys: number;
  deploysPerWeek: number;
  leadTimeSec: number;
  changeFailureRate: number;
  restoreSec: number;
  bands: { frequency: Band; leadTime: Band; failureRate: Band; restore: Band };
  runs: number;
  passRate: number;
  medianRunSec: number;
};

export type RepoHealth = { name: string; last: Run; passRate: number; recent: Conclusion[] | null };
export type Day = { date: string; success: number; failure: number };
export type Summary = { metrics: Metrics; repos: RepoHealth[]; daily: Day[]; demo: boolean };
