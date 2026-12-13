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
  date: "2026-12-13",
  machine: "linux/amd64, 4 cpus",
  worktrees: 10,
  rows: [
    { tool: "udone", warmMs: 194, bytes: 12533, atOnceMs: 1244 },
    { tool: "Vite, npm", warmMs: 1398, bytes: 83122020, atOnceMs: 7418 },
    { tool: "Vite, pnpm", warmMs: 1037, bytes: 2837558, atOnceMs: 5848 },
    { tool: "Vite, Bun", warmMs: 570, bytes: 2805043, atOnceMs: 3097 },
    { tool: "Vite, Deno", warmMs: 565, bytes: 2808578, atOnceMs: 3147 },
  ],
};
