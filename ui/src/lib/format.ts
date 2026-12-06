// Short, human numbers for the board.

export function duration(sec: number): string {
  if (sec < 0) return "–";
  if (sec < 60) return `${Math.round(sec)}s`;
  if (sec < 3600) {
    const m = Math.floor(sec / 60);
    const s = Math.round(sec % 60);
    return s ? `${m}m ${s}s` : `${m}m`;
  }
  if (sec < 86400) {
    const h = Math.floor(sec / 3600);
    const m = Math.round((sec % 3600) / 60);
    return m ? `${h}h ${m}m` : `${h}h`;
  }
  return `${(sec / 86400).toFixed(1).replace(/\.0$/, "")}d`;
}

export function ago(iso: string, now = Date.now()): string {
  const sec = Math.max(0, (now - Date.parse(iso)) / 1000);
  if (sec < 45) return "just now";
  if (sec < 3600) return `${Math.round(sec / 60)}m ago`;
  if (sec < 86400) return `${Math.round(sec / 3600)}h ago`;
  return `${Math.round(sec / 86400)}d ago`;
}

export const percent = (x: number) => `${Math.round(x * 100)}%`;

export function perWeek(x: number): string {
  if (x >= 7) return `${(x / 7).toFixed(1).replace(/\.0$/, "")}/day`;
  return `${x.toFixed(1).replace(/\.0$/, "")}/week`;
}

export const shortRepo = (repo: string) => repo.split("/")[1] ?? repo;
