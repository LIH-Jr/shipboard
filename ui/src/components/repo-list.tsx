import type { RepoHealth } from "../lib/types";
import { RepoCard } from "./repo-card";

export function RepoList({ repos }: { repos: RepoHealth[] }) {
  return (
    <section className="rounded-2xl border border-line bg-s1 p-4">
      <h2 className="pb-3 text-[13px] text-muted">Repos</h2>
      <ul className="grid gap-2.5">
        {repos.map((r) => (
          <RepoCard key={r.name} repo={r} />
        ))}
      </ul>
    </section>
  );
}
