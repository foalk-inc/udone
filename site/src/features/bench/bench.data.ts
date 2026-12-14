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
  date: "2026-12-14",
  machine: "linux/amd64, 4 cpus",
  worktrees: 10,
  rows: [
    { tool: "udone", warmMs: 230, bytes: 12533, atOnceMs: 1364 },
    { tool: "Vite, npm", warmMs: 1415, bytes: 83122020, atOnceMs: 7776 },
    { tool: "Vite, pnpm", warmMs: 1057, bytes: 2837558, atOnceMs: 6046 },
    { tool: "Vite, Bun", warmMs: 606, bytes: 2805043, atOnceMs: 3411 },
    { tool: "Vite, Deno", warmMs: 605, bytes: 2808578, atOnceMs: 3297 },
  ],
};
