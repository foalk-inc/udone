// Generated from the -json output of bench/large; see the Benchmarks page.
import type { Ranges, Replica, Stats } from "./build.data.ts";

interface StartValues {
  readonly tool: string;
  readonly modules: number;
  readonly start: string;
  readonly runs: number;
  readonly serverMs: Stats;
  readonly pageMs: Stats;
  readonly totalMs: Stats;
}

export type Start = StartValues & Ranges<StartValues>;

export interface LargeReport {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly results: readonly Start[];
  readonly versions: readonly string[];
  readonly replicas?: readonly Replica[];
}

export const large: LargeReport = {
  "date": "2026-12-16",
  "commit": "5818957",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "modules": 100,
      "start": "first",
      "runs": 10,
      "serverMs": {
        "median": 28.161383999999998,
        "p25": 27.5684675,
        "p75": 29.583067,
        "cv": 5.826004838591698,
        "max": 32.760423
      },
      "pageMs": {
        "median": 240.30000000004657,
        "p25": 232.375,
        "p75": 250.9000000000815,
        "cv": 5.7237017141320905,
        "max": 261.60000000009313
      },
      "totalMs": {
        "median": 269.12847899997666,
        "p25": 260.9605475000698,
        "p75": 278.38699400011643,
        "cv": 5.324395026887377,
        "max": 294.36042300009314
      }
    },
    {
      "tool": "vite",
      "modules": 100,
      "start": "first",
      "runs": 10,
      "serverMs": {
        "median": 185.468133,
        "p25": 177.708836,
        "p75": 192.602925,
        "cv": 8.961254112237617,
        "max": 230.388611
      },
      "pageMs": {
        "median": 353.2499999998836,
        "p25": 337.1499999999651,
        "p75": 364.0000000000582,
        "cv": 7.5598238588736395,
        "max": 401.19999999995343
      },
      "totalMs": {
        "median": 538.7181329998837,
        "p25": 513.6781364999651,
        "p75": 546.4209052500815,
        "cv": 7.011449066988811,
        "max": 608.9886110000931
      }
    },
    {
      "tool": "udone",
      "modules": 100,
      "start": "again",
      "runs": 10,
      "serverMs": {
        "median": 28.762341499999998,
        "p25": 27.9073955,
        "p75": 30.369596,
        "cv": 4.555829516014337,
        "max": 30.597832
      },
      "pageMs": {
        "median": 238.14999999990687,
        "p25": 228.04999999993015,
        "p75": 242.7750000001397,
        "cv": 5.586661574444843,
        "max": 260.69999999995343
      },
      "totalMs": {
        "median": 267.1339069999301,
        "p25": 257.5110992498836,
        "p75": 270.6422995001397,
        "cv": 5.195395319465505,
        "max": 291.2978319999534
      }
    },
    {
      "tool": "vite",
      "modules": 100,
      "start": "again",
      "runs": 10,
      "serverMs": {
        "median": 171.78035599999998,
        "p25": 168.43383699999998,
        "p75": 178.652625,
        "cv": 4.783083509403608,
        "max": 193.342628
      },
      "pageMs": {
        "median": 285.04999999993015,
        "p25": 277.8749999999418,
        "p75": 303.6000000000349,
        "cv": 7.588688419038717,
        "max": 323.80000000004657
      },
      "totalMs": {
        "median": 460.55603599993015,
        "p25": 449.91549099994177,
        "p75": 472.0325067500349,
        "cv": 5.784935050349707,
        "max": 512.7426279999069
      }
    },
    {
      "tool": "udone",
      "modules": 1000,
      "start": "first",
      "runs": 10,
      "serverMs": {
        "median": 146.82886150000002,
        "p25": 144.67402025,
        "p75": 148.5477595,
        "cv": 2.0846461918225945,
        "max": 149.309494
      },
      "pageMs": {
        "median": 1284.9499999999534,
        "p25": 1279.7500000001164,
        "p75": 1321.0499999999302,
        "cv": 2.378283288157783,
        "max": 1350.5
      },
      "totalMs": {
        "median": 1429.7782540000233,
        "p25": 1426.8478582500816,
        "p75": 1468.1450369999302,
        "cv": 2.2422745615191175,
        "max": 1497.9923769999534
      }
    },
    {
      "tool": "vite",
      "modules": 1000,
      "start": "first",
      "runs": 10,
      "serverMs": {
        "median": 279.711373,
        "p25": 272.45576375,
        "p75": 287.7513815,
        "cv": 4.2208237708505925,
        "max": 301.805718
      },
      "pageMs": {
        "median": 1599.9500000000698,
        "p25": 1569.7750000000815,
        "p75": 1628.9250000000466,
        "cv": 2.840120050217576,
        "max": 1680.3000000000466
      },
      "totalMs": {
        "median": 1885.8744335000233,
        "p25": 1846.1488660001048,
        "p75": 1908.7479390000467,
        "cv": 2.431308045190237,
        "max": 1952.5336320000465
      }
    },
    {
      "tool": "udone",
      "modules": 1000,
      "start": "again",
      "runs": 10,
      "serverMs": {
        "median": 149.998054,
        "p25": 146.138554,
        "p75": 160.2832055,
        "cv": 6.945467338459248,
        "max": 174.323164
      },
      "pageMs": {
        "median": 1314.9499999999534,
        "p25": 1269.9500000001863,
        "p75": 1350.1250000000582,
        "cv": 3.8626342189680005,
        "max": 1396.5999999998603
      },
      "totalMs": {
        "median": 1463.3972159999535,
        "p25": 1430.2192522501862,
        "p75": 1499.2556755000583,
        "cv": 3.9162717650591006,
        "max": 1558.8426649998603
      }
    },
    {
      "tool": "vite",
      "modules": 1000,
      "start": "again",
      "runs": 10,
      "serverMs": {
        "median": 265.13978,
        "p25": 262.65076450000004,
        "p75": 267.72397675,
        "cv": 1.746563318425222,
        "max": 268.753816
      },
      "pageMs": {
        "median": 1455.4499999999534,
        "p25": 1448.1750000000466,
        "p75": 1474.899999999965,
        "cv": 2.0872492543184764,
        "max": 1512.9000000001397
      },
      "totalMs": {
        "median": 1718.9909370001396,
        "p25": 1713.1651677498603,
        "p75": 1741.707894499965,
        "cv": 1.6108667076259022,
        "max": 1766.7938370001398
      }
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};
