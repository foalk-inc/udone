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
  "commit": "28e8e6f",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "single": [
    {
      "tool": "udone",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 6.635784,
        "checkoutMsRange": [
          6.507945,
          8.83624
        ],
        "installMs": 0,
        "serverMs": 15.188174,
        "serverMsRange": [
          11.977146,
          21.719894
        ],
        "pageMs": 169.1999999999971,
        "pageMsRange": [
          159.90000000000146,
          195.5
        ],
        "totalMs": 197.0200220000029,
        "totalMsRange": [
          181.37642199999854,
          224.909986
        ],
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 27.240415675003018,
      "totalCVRange": [
        15.75735229042133,
        61.47506297743924
      ],
      "totalMaxMs": 464.3378019999971,
      "totalMaxMsRange": [
        299.76806500000293,
        688.7223940000043
      ]
    },
    {
      "tool": "udone",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 7.486741,
        "checkoutMsRange": [
          6.723846,
          9.690929
        ],
        "installMs": 0,
        "serverMs": 21.419428,
        "serverMsRange": [
          11.327512,
          21.582753
        ],
        "pageMs": 171.39999999999418,
        "pageMsRange": [
          158,
          185.89999999999418
        ],
        "totalMs": 199.11803400000872,
        "totalMsRange": [
          179.58516899999708,
          216.4293979999942
        ],
        "files": 7,
        "bytes": 12533
      },
      "totalCV": 7.673180950057472,
      "totalCVRange": [
        3.3238778842364187,
        30.401989046239457
      ],
      "totalMaxMs": 232.88230700001165,
      "totalMaxMsRange": [
        200.6233530000058,
        446.3507250000029
      ]
    },
    {
      "tool": "vite+npm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.255018,
        "checkoutMsRange": [
          4.574965,
          6.270402
        ],
        "installMs": 1044.33179,
        "installMsRange": [
          775.44826,
          1244.323742
        ],
        "serverMs": 242.231441,
        "serverMsRange": [
          184.7735,
          280.964018
        ],
        "pageMs": 213.3000000000029,
        "pageMsRange": [
          176.89999999999418,
          267.5
        ],
        "totalMs": 1507.688891999997,
        "totalMsRange": [
          1145.951491000009,
          1805.4583590000002
        ],
        "files": 387,
        "bytes": 83122020,
        "bytesRange": [
          83122018,
          83122020
        ]
      },
      "totalCV": 2.9335255130725066,
      "totalCVRange": [
        2.0344969833520787,
        20.52760995664893
      ],
      "totalMaxMs": 1877.6465619999942,
      "totalMaxMsRange": [
        1614.7069639999913,
        2067.2202259999913
      ]
    },
    {
      "tool": "vite+npm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.668841,
        "checkoutMsRange": [
          5.280318,
          7.046517
        ],
        "installMs": 683.522726,
        "installMsRange": [
          505.1823,
          809.337699
        ],
        "serverMs": 236.013788,
        "serverMsRange": [
          179.676125,
          278.799336
        ],
        "pageMs": 217.20000000001164,
        "pageMsRange": [
          151.89999999999418,
          263.6000000000058
        ],
        "totalMs": 1141.6999230000001,
        "totalMsRange": [
          842.245857,
          1364.2345380000058
        ],
        "files": 387,
        "bytes": 83122020,
        "bytesRange": [
          83122018,
          83122020
        ]
      },
      "totalCV": 1.732924880087585,
      "totalCVRange": [
        1.5630223510299257,
        3.6723830305108205
      ],
      "totalMaxMs": 1168.0886719999999,
      "totalMaxMsRange": [
        923.3197399999942,
        1385.0106290000058
      ]
    },
    {
      "tool": "vite+pnpm",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.511178,
        "checkoutMsRange": [
          4.226019,
          6.365641
        ],
        "installMs": 955.932148,
        "installMsRange": [
          872.658218,
          1075.268576
        ],
        "serverMs": 246.561755,
        "serverMsRange": [
          192.03146,
          283.657723
        ],
        "pageMs": 202.80000000001746,
        "pageMsRange": [
          173.90000000002328,
          261.79999999998836
        ],
        "totalMs": 1414.4050490000059,
        "totalMsRange": [
          1245.940712,
          1629.7275949999998
        ],
        "files": 395,
        "bytes": 2837558,
        "bytesRange": [
          2837507,
          2837558
        ]
      },
      "totalCV": 2.6012833320420445,
      "totalCVRange": [
        2.1433617103345783,
        5.495415522344866
      ],
      "totalMaxMs": 1663.9863080000002,
      "totalMaxMsRange": [
        1302.2500660000117,
        1707.449181
      ]
    },
    {
      "tool": "vite+pnpm",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.692595,
        "checkoutMsRange": [
          4.650071,
          6.768866
        ],
        "installMs": 362.432437,
        "installMsRange": [
          279.737265,
          455.23858
        ],
        "serverMs": 234.516846,
        "serverMsRange": [
          187.841279,
          283.77113
        ],
        "pageMs": 213,
        "pageMsRange": [
          174.79999999998836,
          256.5999999999767
        ],
        "totalMs": 814.9632950000233,
        "totalMsRange": [
          652.4257609999767,
          1002.2314859999767
        ],
        "files": 395,
        "bytes": 2837558,
        "bytesRange": [
          2837507,
          2837558
        ]
      },
      "totalCV": 10.876666414351625,
      "totalCVRange": [
        4.140745883526739,
        11.644045992081255
      ],
      "totalMaxMs": 1097.1985389999827,
      "totalMaxMsRange": [
        924.4746350000232,
        1134.4331480000233
      ]
    },
    {
      "tool": "vite+bun",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.256113,
        "checkoutMsRange": [
          4.59202,
          6.22631
        ],
        "installMs": 200.518081,
        "installMsRange": [
          198.97913,
          325.244388
        ],
        "serverMs": 235.196846,
        "serverMsRange": [
          184.628771,
          279.289157
        ],
        "pageMs": 204.79999999998836,
        "pageMsRange": [
          149.39999999999418,
          254.70000000001164
        ],
        "totalMs": 666.0034429999534,
        "totalMsRange": [
          649.6243760000116,
          755.8095540000465
        ],
        "files": 386,
        "bytes": 2805043,
        "bytesRange": [
          2805041,
          2805043
        ]
      },
      "totalCV": 10.537454166547224,
      "totalCVRange": [
        8.61016240394544,
        29.918897009872296
      ],
      "totalMaxMs": 1028.1496939999884,
      "totalMaxMsRange": [
        839.8546669999884,
        1389.9189990000116
      ]
    },
    {
      "tool": "vite+bun",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.784775,
        "checkoutMsRange": [
          5.104444,
          6.901939
        ],
        "installMs": 9.683915,
        "installMsRange": [
          7.588683,
          12.623426
        ],
        "serverMs": 243.064882,
        "serverMsRange": [
          177.453756,
          273.61406
        ],
        "pageMs": 202.89999999996508,
        "pageMsRange": [
          156.09999999997672,
          269.5
        ],
        "totalMs": 453.73389299999997,
        "totalMsRange": [
          348.85047899997676,
          567.7427819999883
        ],
        "files": 386,
        "bytes": 2805043,
        "bytesRange": [
          2805041,
          2805043
        ]
      },
      "totalCV": 3.9607967339977166,
      "totalCVRange": [
        3.6462204516295547,
        6.693516190193175
      ],
      "totalMaxMs": 496.0716810000116,
      "totalMaxMsRange": [
        404.65978800004655,
        605.0896450000116
      ]
    },
    {
      "tool": "vite+deno",
      "cache": "cold",
      "runs": 15,
      "median": {
        "checkoutMs": 5.323444,
        "checkoutMsRange": [
          4.36573,
          6.266584
        ],
        "installMs": 311.066685,
        "installMsRange": [
          280.412761,
          315.411518
        ],
        "serverMs": 240.692914,
        "serverMsRange": [
          186.960228,
          282.686629
        ],
        "pageMs": 205.79999999998836,
        "pageMsRange": [
          152.40000000002328,
          251.29999999998836
        ],
        "totalMs": 763.9031119999884,
        "totalMsRange": [
          633.8648070000116,
          855.7772680000234
        ],
        "files": 409,
        "bytes": 2808578,
        "bytesRange": [
          2808576,
          2808578
        ]
      },
      "totalCV": 6.08766071022965,
      "totalCVRange": [
        3.594432802125843,
        11.64401367294047
      ],
      "totalMaxMs": 882.1781869999884,
      "totalMaxMsRange": [
        862.583913,
        922.7765349999768
      ]
    },
    {
      "tool": "vite+deno",
      "cache": "warm",
      "runs": 15,
      "median": {
        "checkoutMs": 5.864822,
        "checkoutMsRange": [
          4.962616,
          6.878915
        ],
        "installMs": 15.413891,
        "installMsRange": [
          13.616541,
          21.824975
        ],
        "serverMs": 239.576077,
        "serverMsRange": [
          186.909363,
          283.275905
        ],
        "pageMs": 199.70000000001164,
        "pageMsRange": [
          148.90000000002328,
          259.20000000001164
        ],
        "totalMs": 463.98345199997675,
        "totalMsRange": [
          362.302137,
          568.9638530000116
        ],
        "files": 409,
        "bytes": 2808578,
        "bytesRange": [
          2808576,
          2808578
        ]
      },
      "totalCV": 5.771653489834737,
      "totalCVRange": [
        3.0808330690750743,
        6.610421318852881
      ],
      "totalMaxMs": 565.6829130000117,
      "totalMaxMsRange": [
        401.1370139999883,
        602.5389589999768
      ]
    }
  ],
  "atOnce": [
    {
      "tool": "udone",
      "worktrees": 10,
      "totalMs": 956.030362,
      "totalMsRange": [
        940.893257,
        1233.6351540000232
      ],
      "files": 70,
      "bytes": 125330,
      "runs": 5,
      "totalCV": 4.82066054229521,
      "totalCVRange": [
        3.099145855866295,
        4.843289376295323
      ],
      "totalMaxMs": 1013.0524899999942,
      "totalMaxMsRange": [
        961.1877199999883,
        1349.3148070000116
      ],
      "cacheBytes": 0
    },
    {
      "tool": "vite+npm",
      "worktrees": 10,
      "totalMs": 5658.647060999988,
      "totalMsRange": [
        4663.101554000012,
        6997.775614000006
      ],
      "files": 3870,
      "bytes": 831220180,
      "bytesRange": [
        831220160,
        831220180
      ],
      "runs": 5,
      "totalCV": 3.2934084603728238,
      "totalCVRange": [
        1.0674431354931502,
        4.848901622060033
      ],
      "totalMaxMs": 5742.674783000006,
      "totalMaxMsRange": [
        5080.093564000005,
        7422.763442999988
      ],
      "cacheBytes": 30395181,
      "cacheBytesRange": [
        30394589,
        30407284
      ]
    },
    {
      "tool": "vite+pnpm",
      "worktrees": 10,
      "totalMs": 4360.391671999977,
      "totalMsRange": [
        3684.6206630000233,
        5749.360536000035
      ],
      "files": 3950,
      "bytes": 28375080,
      "bytesRange": [
        28374570,
        28375080
      ],
      "runs": 5,
      "totalCV": 3.7361332120433532,
      "totalCVRange": [
        1.813402543146674,
        6.779036540545427
      ],
      "totalMaxMs": 4507.621949,
      "totalMaxMsRange": [
        4192.471992999994,
        6034.433493000012
      ],
      "cacheBytes": 80298514
    },
    {
      "tool": "vite+bun",
      "worktrees": 10,
      "totalMs": 2278.838519000023,
      "totalMsRange": [
        2112.890861999988,
        3125.583714000035
      ],
      "files": 3860,
      "bytes": 28050410,
      "bytesRange": [
        28050390,
        28050410
      ],
      "runs": 5,
      "totalCV": 7.8856561210478056,
      "totalCVRange": [
        3.0309390635475872,
        10.290914976822753
      ],
      "totalMaxMs": 2354.5115570000116,
      "totalMaxMsRange": [
        2179.4961840000233,
        3687.5027679999885
      ],
      "cacheBytes": 80287021
    },
    {
      "tool": "vite+deno",
      "worktrees": 10,
      "totalMs": 2453.8734069999887,
      "totalMsRange": [
        2304.9271720000233,
        3161.970240000023
      ],
      "files": 4090,
      "bytes": 28085760,
      "bytesRange": [
        28085740,
        28085760
      ],
      "runs": 5,
      "totalCV": 2.2362159047100305,
      "totalCVRange": [
        2.090514408881916,
        7.288455482993574
      ],
      "totalMaxMs": 2549.167985999988,
      "totalMaxMsRange": [
        2363.6550129999882,
        3559.1265509999766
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
      "run": 50113351163,
      "attempt": 1,
      "runner": "GitHub Actions 1000001213",
      "cpu": "INTEL(R) XEON(R) PLATINUM 8573C"
    },
    {
      "replica": 2,
      "run": 50113351163,
      "attempt": 1,
      "runner": "GitHub Actions 1000001212",
      "cpu": "AMD EPYC 7763 64-Core Processor"
    },
    {
      "replica": 3,
      "run": 50113351163,
      "attempt": 1,
      "runner": "GitHub Actions 1000001211",
      "cpu": "AMD EPYC 9V45 96-Core Processor"
    }
  ]
};
