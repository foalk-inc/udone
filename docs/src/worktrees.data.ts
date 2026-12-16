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
  "date": "2026-12-15",
  "commit": "276e5df",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 9.654985,
        "installMs": 0,
        "serverMs": 21.959948,
        "pageMs": 178.6999999999971,
        "totalMs": 212.337727,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 11.458571576080388,
      "totalMaxMs": 293.6750299999971
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 10.193292,
        "installMs": 0,
        "serverMs": 21.763903,
        "pageMs": 179.8000000000029,
        "totalMs": 213.155735,
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 4.1316415076341375,
      "totalMaxMs": 219.75476400000872
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.384618,
        "installMs": 1248.209512,
        "serverMs": 284.183479,
        "pageMs": 274,
        "totalMs": 1808.7861759999942,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 1.5676826886536255,
      "totalMaxMs": 1865.3052849999972
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.144913,
        "installMs": 821.566924,
        "serverMs": 282.975642,
        "pageMs": 268.3999999999942,
        "totalMs": 1377.8685660000174,
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 2.3117877314763544,
      "totalMaxMs": 1468.8302670000173
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.369356,
        "installMs": 1085.505904,
        "serverMs": 287.509651,
        "pageMs": 253.60000000000582,
        "totalMs": 1638.8050740000058,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 3.4456023068599535,
      "totalMaxMs": 1804.4296069999941
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.800312,
        "installMs": 458.566625,
        "serverMs": 289.705,
        "pageMs": 256.9000000000233,
        "totalMs": 1013.6537410000233,
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 2.0460822827124785,
      "totalMaxMs": 1039.858591999965
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.230794,
        "installMs": 195.520838,
        "serverMs": 284.476363,
        "pageMs": 276.6000000000349,
        "totalMs": 758.601426000035,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 5.188173546077474,
      "totalMaxMs": 864.4097699999884
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.925107,
        "installMs": 13.169282,
        "serverMs": 284.858741,
        "pageMs": 255.40000000002328,
        "totalMs": 564.6473800000117,
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 3.151592450671788,
      "totalMaxMs": 587.8477170000349
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.376387,
        "installMs": 261.09157,
        "serverMs": 291.93696,
        "pageMs": 266.20000000001164,
        "totalMs": 826.6215729999883,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 3.806879168881755,
      "totalMaxMs": 895.9258300000233
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.845704,
        "installMs": 17.36322,
        "serverMs": 287.630145,
        "pageMs": 266.30000000004657,
        "totalMs": 584.1870790000465,
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 2.664273662457,
      "totalMaxMs": 607.7481100000466
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1292.705456999994,
      "files": 70,
      "bytes": 125330,
      "runs": 5,
      "totalCV": 8.79412690585164,
      "totalMaxMs": 1539.445302,
      "cacheBytes": 0
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 7268.335046000023,
      "files": 3870,
      "bytes": 831220180,
      "runs": 5,
      "totalCV": 2.8375369585472403,
      "totalMaxMs": 7587.952279000006,
      "cacheBytes": 30395182
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 5630.208723,
      "files": 3950,
      "bytes": 28375080,
      "runs": 5,
      "totalCV": 2.1774827415633737,
      "totalMaxMs": 5819.4156189999885,
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 3088.4246409999887,
      "files": 3860,
      "bytes": 28050410,
      "runs": 5,
      "totalCV": 6.058180466465512,
      "totalMaxMs": 3191.9014220000113,
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 3219.3066229999886,
      "files": 4090,
      "bytes": 28085760,
      "runs": 5,
      "totalCV": 6.386748425886103,
      "totalMaxMs": 3511.5855429999883,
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
