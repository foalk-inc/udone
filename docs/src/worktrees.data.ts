// Generated from the -json output of bench/worktree; see the Benchmarks page.
import type { Ranges, Replica } from "./build.data.ts";

interface MedianValues {
  readonly checkoutMs: number;
  readonly installMs: number;
  readonly serverMs: number;
  readonly pageMs: number;
  readonly totalMs: number;
  readonly files: number;
  readonly bytes: number;
}

export type Median = MedianValues & Ranges<MedianValues>;

interface SingleValues {
  readonly tool: string;
  readonly cache: string;
  readonly runs: number;
  readonly median: Median;
  readonly totalCV: number;
  readonly totalMaxMs: number;
}

export type Single = SingleValues & Ranges<SingleValues>;

interface AtOnceValues {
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

export type AtOnce = AtOnceValues & Ranges<AtOnceValues>;

export interface Worktrees {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly single: readonly Single[];
  readonly atOnce: readonly AtOnce[];
  readonly versions: readonly string[];
  readonly replicas?: readonly Replica[];
}

export const worktrees: Worktrees = {
  "date": "2026-12-17",
  "commit": "bb6e334",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 9.726507,
        "checkoutMsRange": [
          6.874573,
          9.754745
        ],
        "installMs": 0,
        "serverMs": 21.911043,
        "serverMsRange": [
          21.535418,
          22.012877
        ],
        "pageMs": 193.20000000000437,
        "pageMsRange": [
          169.59999999999127,
          202.90000000000873
        ],
        "totalMs": 225.59255299999853,
        "totalMsRange": [
          198.97504600000292,
          238.659444
        ],
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 41.8415066918802,
      "totalCVRange": [
        30.580819091338473,
        63.34391437172581
      ],
      "totalMaxMs": 634.7343369999957,
      "totalMaxMsRange": [
        445.34369200000583,
        907.1662139999971
      ]
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 10.301047,
        "checkoutMsRange": [
          7.045427,
          11.113909
        ],
        "installMs": 0,
        "serverMs": 21.877351,
        "serverMsRange": [
          21.566347,
          22.238385
        ],
        "pageMs": 187.89999999999418,
        "pageMsRange": [
          162.09999999999127,
          193.79999999998836
        ],
        "totalMs": 221.4751379999942,
        "totalMsRange": [
          192.372279,
          227.230729
        ],
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 4.5066855593102595,
      "totalCVRange": [
        4.044242862584321,
        8.303482829741538
      ],
      "totalMaxMs": 242.11707699999127,
      "totalMaxMsRange": [
        208.4545660000029,
        284.42506000000293
      ]
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.555724,
        "checkoutMsRange": [
          4.556596,
          7.159991
        ],
        "installMs": 1251.317824,
        "installMsRange": [
          1096.912777,
          1296.008064
        ],
        "serverMs": 283.833713,
        "serverMsRange": [
          262.204643,
          292.059192
        ],
        "pageMs": 274.8999999999942,
        "pageMsRange": [
          256.19999999998254,
          283.5
        ],
        "totalMs": 1824.046455,
        "totalMsRange": [
          1617.6481500000175,
          1863.7128279999915
        ],
        "files": 387,
        "bytes": 83122019
      },
      "totalCV": 2.464451891349722,
      "totalCVRange": [
        2.1292830433591274,
        2.5389528085358055
      ],
      "totalMaxMs": 1952.1942889999941,
      "totalMaxMsRange": [
        1721.4134770000057,
        1964.7488749999998
      ]
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.298839,
        "checkoutMsRange": [
          5.182152,
          7.891173
        ],
        "installMs": 818.426554,
        "installMsRange": [
          729.457595,
          826.45099
        ],
        "serverMs": 284.185167,
        "serverMsRange": [
          264.943023,
          285.687424
        ],
        "pageMs": 272.70000000001164,
        "pageMsRange": [
          248.80000000001746,
          291.19999999998254
        ],
        "totalMs": 1395.7645060000116,
        "totalMsRange": [
          1246.2403979999883,
          1400.413096
        ],
        "files": 387,
        "bytes": 83122020
      },
      "totalCV": 1.447865876082601,
      "totalCVRange": [
        1.1455988918766133,
        1.5693410766403866
      ],
      "totalMaxMs": 1420.9809979999884,
      "totalMaxMsRange": [
        1279.994118,
        1430.4244319999825
      ]
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.414693,
        "checkoutMsRange": [
          4.482283,
          7.202469
        ],
        "installMs": 1075.149367,
        "installMsRange": [
          1002.788995,
          1086.517557
        ],
        "serverMs": 289.525774,
        "serverMsRange": [
          269.043887,
          294.684097
        ],
        "pageMs": 272.1000000000058,
        "pageMsRange": [
          245.10000000003492,
          279.80000000001746
        ],
        "totalMs": 1656.2658310000002,
        "totalMsRange": [
          1512.100008,
          1657.5475469999765
        ],
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 2.130460124015003,
      "totalCVRange": [
        1.7567560240550304,
        3.7122321793027937
      ],
      "totalMaxMs": 1719.8635659999768,
      "totalMaxMsRange": [
        1583.2157389999884,
        1880.2722969999943
      ]
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 6.888751,
        "checkoutMsRange": [
          4.856465,
          7.763447
        ],
        "installMs": 451.979405,
        "installMsRange": [
          404.822869,
          460.111336
        ],
        "serverMs": 290.17269,
        "serverMsRange": [
          266.183488,
          292.598221
        ],
        "pageMs": 272.69999999995343,
        "pageMsRange": [
          249,
          283.6000000000058
        ],
        "totalMs": 1029.3723999999884,
        "totalMsRange": [
          926.0382160000117,
          1036.1195039999884
        ],
        "files": 395,
        "bytes": 2837558
      },
      "totalCV": 1.9085344480674709,
      "totalCVRange": [
        1.8783462491034588,
        2.530767131369582
      ],
      "totalMaxMs": 1074.410847,
      "totalMaxMsRange": [
        953.8415569999534,
        1076.3061960000175
      ]
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.391642,
        "checkoutMsRange": [
          4.513592,
          6.978849
        ],
        "installMs": 217.489336,
        "installMsRange": [
          191.384719,
          227.972836
        ],
        "serverMs": 279.953735,
        "serverMsRange": [
          258.903399,
          283.410816
        ],
        "pageMs": 267.3999999999651,
        "pageMsRange": [
          245.69999999995343,
          282
        ],
        "totalMs": 784.005084,
        "totalMsRange": [
          708.8736909999534,
          794.5186430000233
        ],
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 4.125049016927381,
      "totalCVRange": [
        3.8821410620880927,
        6.857206414923951
      ],
      "totalMaxMs": 874.880363,
      "totalMaxMsRange": [
        764.3399160000465,
        950.718651999965
      ]
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.141672,
        "checkoutMsRange": [
          5.230903,
          7.90793
        ],
        "installMs": 12.788828,
        "installMsRange": [
          9.367652,
          14.091809
        ],
        "serverMs": 283.402249,
        "serverMsRange": [
          258.457078,
          284.556136
        ],
        "pageMs": 270,
        "pageMsRange": [
          253.29999999998836,
          289.5
        ],
        "totalMs": 569.393124,
        "totalMsRange": [
          526.8646759999999,
          601.5288610000349
        ],
        "files": 386,
        "bytes": 2805043
      },
      "totalCV": 4.2639075211667095,
      "totalCVRange": [
        2.5797550339321567,
        4.367744933840573
      ],
      "totalMaxMs": 627.3266540000233,
      "totalMaxMsRange": [
        559.4001670000232,
        642.458366999965
      ]
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.243498,
        "checkoutMsRange": [
          4.465696,
          7.145329
        ],
        "installMs": 345.037214,
        "installMsRange": [
          228.227766,
          365.725711
        ],
        "serverMs": 285.421717,
        "serverMsRange": [
          264.521034,
          290.236272
        ],
        "pageMs": 259.20000000001164,
        "pageMsRange": [
          257.79999999998836,
          273.3999999999651
        ],
        "totalMs": 918.1016740000116,
        "totalMsRange": [
          770.3497950000117,
          932.4138429999999
        ],
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 4.334492762482743,
      "totalCVRange": [
        4.277661004003084,
        5.190806794460687
      ],
      "totalMaxMs": 1005.470024,
      "totalMaxMsRange": [
        846.7471660000233,
        1042.9518610000116
      ]
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.001355,
        "checkoutMsRange": [
          4.991599,
          7.822717
        ],
        "installMs": 18.445862,
        "installMsRange": [
          14.787301,
          19.270653
        ],
        "serverMs": 288.112573,
        "serverMsRange": [
          264.936755,
          294.678412
        ],
        "pageMs": 256.79999999998836,
        "pageMsRange": [
          247.29999999998836,
          282.5
        ],
        "totalMs": 577.4153579999534,
        "totalMsRange": [
          531.2888599999535,
          604.0041879999651
        ],
        "files": 409,
        "bytes": 2808578
      },
      "totalCV": 3.053726314245667,
      "totalCVRange": [
        2.2140109858692947,
        6.490044303757692
      ],
      "totalMaxMs": 599.8869590000234,
      "totalMaxMsRange": [
        568.349196,
        744.2717510000466
      ]
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 1297.2115950000057,
      "totalMsRange": [
        1185.5614059999882,
        1359.17758
      ],
      "files": 70,
      "bytes": 125330,
      "runs": 5,
      "totalCV": 2.927856548453518,
      "totalCVRange": [
        1.0188434096821937,
        5.831542891950604
      ],
      "totalMaxMs": 1359.812291,
      "totalMaxMsRange": [
        1200.3274380000175,
        1421.1167820000057
      ],
      "cacheBytes": 0
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 7190.219656999994,
      "totalMsRange": [
        6422.049539000005,
        7434.861431000006
      ],
      "files": 3870,
      "bytes": 831220180,
      "runs": 5,
      "totalCV": 3.9756764118744936,
      "totalCVRange": [
        2.1653257012425455,
        4.963527969758546
      ],
      "totalMaxMs": 7447.592872,
      "totalMaxMsRange": [
        6950.940969999977,
        7622.320613000012
      ],
      "cacheBytes": 30395182,
      "cacheBytesRange": [
        30395182,
        30395183
      ]
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 5630.199413000047,
      "totalMsRange": [
        5068.948296999976,
        5745.574287999953
      ],
      "files": 3950,
      "bytes": 28375080,
      "runs": 5,
      "totalCV": 2.5235300278913226,
      "totalCVRange": [
        1.613288461709003,
        5.1847350288442655
      ],
      "totalMaxMs": 5900.808415999988,
      "totalMaxMsRange": [
        5163.671284999953,
        6316.568010000024
      ],
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 3091.077779999965,
      "totalMsRange": [
        2758.9474369999884,
        3133.4104910000233
      ],
      "files": 3860,
      "bytes": 28050410,
      "runs": 5,
      "totalCV": 6.289688956272958,
      "totalCVRange": [
        3.6659605119402268,
        9.212611533371359
      ],
      "totalMaxMs": 3253.939632000012,
      "totalMaxMsRange": [
        3055.1611790000234,
        3624.405756999988
      ],
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 3292.768298000012,
      "totalMsRange": [
        2804.0856150000463,
        3334.1696239999997
      ],
      "files": 4090,
      "bytes": 28085760,
      "runs": 5,
      "totalCV": 5.936458448555175,
      "totalCVRange": [
        2.2055863076536073,
        6.649981656035147
      ],
      "totalMaxMs": 3426.412894999965,
      "totalMaxMsRange": [
        2980.3988800000116,
        3689.262647
      ],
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
  ],
  "replicas": [
    {
      "replica": 1,
      "run": 50125610896,
      "attempt": 1,
      "runner": "GitHub Actions 1000001282",
      "cpu": "AMD EPYC 7763 64-Core Processor"
    },
    {
      "replica": 2,
      "run": 50125610896,
      "attempt": 1,
      "runner": "GitHub Actions 1000001283",
      "cpu": "Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz"
    },
    {
      "replica": 3,
      "run": 50125610896,
      "attempt": 1,
      "runner": "GitHub Actions 1000001284",
      "cpu": "AMD EPYC 9V74 80-Core Processor"
    }
  ]
};
