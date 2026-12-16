// Copied from the Bench workflow's run of bench/worktree;
// docs.udone.dev/benchmarks has every benchmark graph and links to raw JSON.
export interface Row {
  readonly tool: string;
  readonly warmMs: number;
  readonly bytes: number;
  readonly atOnceMs: number;
}

export interface Bench {
  readonly date: string;
  readonly machine: string;
  readonly worktrees: number;
  readonly rows: readonly Row[];
}

export const bench: Bench = {
  date: "2026-12-15",
  machine: "linux/amd64, 4 cpus",
  worktrees: 10,
  rows: [
    { tool: "udone", warmMs: 213, bytes: 12533, atOnceMs: 1293 },
    { tool: "Vite, npm", warmMs: 1378, bytes: 83122020, atOnceMs: 7268 },
    { tool: "Vite, pnpm", warmMs: 1014, bytes: 2837558, atOnceMs: 5630 },
    { tool: "Vite, Bun", warmMs: 565, bytes: 2805043, atOnceMs: 3088 },
    { tool: "Vite, Deno", warmMs: 584, bytes: 2808578, atOnceMs: 3219 },
  ],
};
