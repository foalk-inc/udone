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
  date: "2026-12-16",
  machine: "linux/amd64, 4 cpus",
  worktrees: 10,
  rows: [
    { tool: "udone", warmMs: 188, bytes: 12533, atOnceMs: 931 },
    { tool: "Vite, npm", warmMs: 993, bytes: 83122020, atOnceMs: 5034 },
    { tool: "Vite, pnpm", warmMs: 693, bytes: 2837558, atOnceMs: 3912 },
    { tool: "Vite, Bun", warmMs: 396, bytes: 2805043, atOnceMs: 2273 },
    { tool: "Vite, Deno", warmMs: 414, bytes: 2808578, atOnceMs: 2368 },
  ],
};
