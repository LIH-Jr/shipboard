import type { Run, Summary } from "./types";

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path);
  if (!res.ok) throw new Error(`${path}: ${res.status}`);
  return res.json();
}

export const fetchSummary = (days: number) => get<Summary>(`/api/summary?days=${days}`);
export const fetchRuns = (limit = 40) => get<Run[]>(`/api/runs?limit=${limit}`);
