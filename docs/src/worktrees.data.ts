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
  "date": "2026-12-14",
  "commit": "216d8ab",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 9.907914,
        "installMs": 0,
        "serverMs": 22.023065,
        "pageMs": 196.30000000004657,
        "totalMs": 229.27054700004658,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 29.768504326510616,
      "totalMaxMs": 516.685154
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 10.550032,
        "installMs": 0,
        "serverMs": 22.034033,
        "pageMs": 197.39999999996508,
        "totalMs": 230.093718,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 3.447039886204265,
      "totalMaxMs": 243.98999399998837
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.698995,
        "installMs": 1284.366721,
        "serverMs": 296.54725,
        "pageMs": 290.4000000000233,
        "totalMs": 1873.7919669999885,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 2.4085697679331037,
      "totalMaxMs": 1959.0575460000116
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.439125,
        "installMs": 832.701113,
        "serverMs": 288.961324,
        "pageMs": 283.29999999993015,
        "totalMs": 1414.7211909999533,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 1.3818355934391962,
      "totalMaxMs": 1451.4388330000115
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.861233,
        "installMs": 1099.865132,
        "serverMs": 300.302222,
        "pageMs": 264.19999999995343,
        "totalMs": 1674.12707500007,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 37.99388241299801,
      "totalMaxMs": 4401.479347000047
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.358372,
        "installMs": 475.826287,
        "serverMs": 298.085765,
        "pageMs": 277.5,
        "totalMs": 1056.9848560000232,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 1.5756795568515651,
      "totalMaxMs": 1085.345948
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.635504,
        "installMs": 200.43816,
        "serverMs": 295.263682,
        "pageMs": 280.80000000004657,
        "totalMs": 783.8214510000232,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 3.714160318835268,
      "totalMaxMs": 848.9037660000931
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.69799,
        "installMs": 13.868279,
        "serverMs": 296.302124,
        "pageMs": 286.5,
        "totalMs": 605.734496,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 5.4419245255924595,
      "totalMaxMs": 684.3519359999534
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.826239,
        "installMs": 275.958209,
        "serverMs": 303.080262,
        "pageMs": 270.5,
        "totalMs": 860.0976549999534,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 2.967659695099203,
      "totalMaxMs": 917.5882170000232
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.246881,
        "installMs": 20.971251,
        "serverMs": 298.134603,
        "pageMs": 266.9000000000233,
        "totalMs": 605.1029120000001,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 9.187591430351954,
      "totalMaxMs": 804.8753280000233
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1364.4824789999652,
      "files": 70,
      "bytes": 125330,
      "runs": 5,
      "totalCV": 2.994777333348015,
      "totalMaxMs": 1382.876526000035,
      "cacheBytes": 0
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 7776.419390999978,
      "files": 3870,
      "bytes": 831220180,
      "runs": 5,
      "totalCV": 4.122191253051019,
      "totalMaxMs": 8179.862714999953,
      "cacheBytes": 30395183
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 6046.323333,
      "files": 3950,
      "bytes": 28375080,
      "runs": 5,
      "totalCV": 3.4346522492327036,
      "totalMaxMs": 6371.1899559999765,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 3410.59762900007,
      "files": 3860,
      "bytes": 28050410,
      "runs": 5,
      "totalCV": 5.43189911029517,
      "totalMaxMs": 3646.1236900000235,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 3296.94166500007,
      "files": 4090,
      "bytes": 28085760,
      "runs": 5,
      "totalCV": 5.422549482197258,
      "totalMaxMs": 3684.785642999977,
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
