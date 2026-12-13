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
  "date": "2026-12-13",
  "commit": "f83d887",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.814145,
        "installMs": 0,
        "serverMs": 2171.269944,
        "pageMs": 158.39999999999418,
        "totalMs": 2343.040045,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 4.5004310033281945,
      "totalMaxMs": 2725.5346029999973
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 10.037017,
        "installMs": 0,
        "serverMs": 21.841457,
        "pageMs": 163,
        "totalMs": 194.23339999998254,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 4.677079439009127,
      "totalMaxMs": 213.16839100001746
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.569876,
        "installMs": 1241.155856,
        "serverMs": 285.712595,
        "pageMs": 271.20000000001164,
        "totalMs": 1804.8771970000118,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 2.4581118878423935,
      "totalMaxMs": 1935.1767160000115
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.259563,
        "installMs": 829.718087,
        "serverMs": 284.076867,
        "pageMs": 278.80000000001746,
        "totalMs": 1397.8968819999768,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 2.1138613322396655,
      "totalMaxMs": 1486.914412
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.57593,
        "installMs": 1080.363501,
        "serverMs": 289.217884,
        "pageMs": 270.20000000001164,
        "totalMs": 1651.230151999965,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 1.4851583638086225,
      "totalMaxMs": 1694.2689700000117
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.957732,
        "installMs": 463.543286,
        "serverMs": 289.422676,
        "pageMs": 273.20000000001164,
        "totalMs": 1037.234624000035,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 1.5071098847346618,
      "totalMaxMs": 1068.0115109999651
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.253597,
        "installMs": 189.560964,
        "serverMs": 283.063161,
        "pageMs": 265.70000000001164,
        "totalMs": 752.4573590000233,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 4.512485136515521,
      "totalMaxMs": 797.1435469999883
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.137216,
        "installMs": 13.140519,
        "serverMs": 281.79946,
        "pageMs": 271.1000000000349,
        "totalMs": 569.5019700000349,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 3.3239136912916756,
      "totalMaxMs": 603.3165719999884
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.266622,
        "installMs": 255.328064,
        "serverMs": 287.005838,
        "pageMs": 254.29999999998836,
        "totalMs": 809.965929999965,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 2.006928177794929,
      "totalMaxMs": 829.2925370000467
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.020253,
        "installMs": 18.207832,
        "serverMs": 285.147991,
        "pageMs": 251.90000000002328,
        "totalMs": 564.9473250000233,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 2.7111664892823137,
      "totalMaxMs": 593.5576360000349
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1243.8674589999944,
      "files": 70,
      "bytes": 125330,
      "runs": 5,
      "totalCV": 2.9768255671790538,
      "totalMaxMs": 1260.6543210000175,
      "cacheBytes": 18929157
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 7417.947845000035,
      "files": 3870,
      "bytes": 831220180,
      "runs": 5,
      "totalCV": 4.947203063660922,
      "totalMaxMs": 7955.329615999965,
      "cacheBytes": 30395182
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 5848.036022,
      "files": 3950,
      "bytes": 28375080,
      "runs": 5,
      "totalCV": 2.7284511415800172,
      "totalMaxMs": 6054.199388,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 3097.069724,
      "files": 3860,
      "bytes": 28050410,
      "runs": 5,
      "totalCV": 4.405806967579908,
      "totalMaxMs": 3208.7759700000115,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 3147.4931179999303,
      "files": 4090,
      "bytes": 28085760,
      "runs": 5,
      "totalCV": 8.08902061451156,
      "totalMaxMs": 3636.730111000023,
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
