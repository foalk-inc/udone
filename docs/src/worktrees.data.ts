// Generated from the -json output of bench/worktree; see the Benchmarks page.
export interface Median {
  readonly checkoutMs: number;
  readonly installMs: number;
  readonly serverMs: number;
  readonly pageMs: number;
  readonly totalMs: number;
  readonly files: number;
  readonly bytes: number;
}

export interface Single {
  readonly tool: string;
  readonly cache: string;
  readonly runs: number;
  readonly median: Median;
  readonly totalCV: number;
  readonly totalMaxMs: number;
}

export interface AtOnce {
  readonly tool: string;
  readonly worktrees: number;
  readonly runs: number;
  readonly totalMs: number;
  readonly totalCV: number;
  readonly totalMaxMs: number;
  readonly files: number;
  readonly bytes: number;
  readonly cacheBytes: number;
}

export interface Worktrees {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly single: readonly Single[];
  readonly atOnce: readonly AtOnce[];
  readonly versions: readonly string[];
}

export const worktrees: Worktrees = {
  "date": "2026-12-16",
  "commit": "5818957",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.329853,
        "installMs": 0,
        "serverMs": 21.445962,
        "pageMs": 171.29999999999563,
        "totalMs": 198.33183699998835,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 56.24266938725083,
      "totalMaxMs": 684.585119
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.324741,
        "installMs": 0,
        "serverMs": 21.39595,
        "pageMs": 159.59999999999127,
        "totalMs": 187.64861499999128,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 8.05145199250474,
      "totalMaxMs": 217.08590799998836
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.435476,
        "installMs": 915.184049,
        "serverMs": 209.290777,
        "pageMs": 179.59999999999127,
        "totalMs": 1301.6591409999971,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 4.005662862317522,
      "totalMaxMs": 1439.101527000003
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.098931,
        "installMs": 586.898815,
        "serverMs": 208.76102,
        "pageMs": 178.79999999998836,
        "totalMs": 993.1512220000117,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 3.147109206894767,
      "totalMaxMs": 1051.3270460000176
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.298363,
        "installMs": 883.878305,
        "serverMs": 216.727227,
        "pageMs": 183.20000000001164,
        "totalMs": 1288.930661,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 3.4175995087406776,
      "totalMaxMs": 1371.5925529999827
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 4.606969,
        "installMs": 306.458474,
        "serverMs": 203.122929,
        "pageMs": 193.39999999999418,
        "totalMs": 693.0718120000058,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 12.648051375464773,
      "totalMaxMs": 1025.993210999994
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.357744,
        "installMs": 170.359432,
        "serverMs": 205.331203,
        "pageMs": 177.70000000001164,
        "totalMs": 553.0150309999883,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 4.113475832907348,
      "totalMaxMs": 617.4907029999883
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 4.752178,
        "installMs": 7.351422,
        "serverMs": 203.544661,
        "pageMs": 178.59999999997672,
        "totalMs": 396.16181,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 4.020307379753205,
      "totalMaxMs": 441.04428700001165
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 4.306948,
        "installMs": 298.257161,
        "serverMs": 207.877759,
        "pageMs": 177.19999999995343,
        "totalMs": 677.5588660000233,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 9.25978508609232,
      "totalMaxMs": 860.295389
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 4.92461,
        "installMs": 11.322728,
        "serverMs": 205.290835,
        "pageMs": 183.5,
        "totalMs": 414.0236899999884,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 5.497745531896926,
      "totalMaxMs": 455.9047229999884
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 930.619463,
      "files": 70,
      "bytes": 125330,
      "runs": 5,
      "totalCV": 6.893440031263852,
      "totalMaxMs": 1058.4639709999972,
      "cacheBytes": 0
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 5034.252204000011,
      "files": 3870,
      "bytes": 831220180,
      "runs": 5,
      "totalCV": 5.192301410089467,
      "totalMaxMs": 5273.481586000012,
      "cacheBytes": 30395183
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 3911.760405000023,
      "files": 3950,
      "bytes": 28375080,
      "runs": 5,
      "totalCV": 3.467380220477484,
      "totalMaxMs": 4061.5008669999997,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 2273.1449010000347,
      "files": 3860,
      "bytes": 28050410,
      "runs": 5,
      "totalCV": 8.307757981134278,
      "totalMaxMs": 2392.710302000035,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 2368.1502539999765,
      "files": 4090,
      "bytes": 28085760,
      "runs": 5,
      "totalCV": 4.1887944927940834,
      "totalMaxMs": 2550.238953000023,
      "cacheBytes": 80315693
    }
  ],
  "versions": [
    "node v22.14.0",
    "npm 10.9.2",
    "pnpm 10.18.2",
    "bun 1.3.14",
    "deno deno 2.9.4 (stable, release, x86_64-unknown-linux-gnu)\nv8 15.0.245.2-rusty\ntypescript 6.0.3",
    "git git version 2.56.1"
  ]
};
