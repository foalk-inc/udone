// Generated from the -json output of bench/pageload; see the Benchmarks page.
export interface Stats {
  readonly median: number;
  readonly p25: number;
  readonly p75: number;
  readonly cv: number;
  readonly max: number;
}

export interface Metric {
  readonly name: string;
  readonly unit: string;
  readonly plain: Stats;
  readonly preload: Stats;
  readonly change: number;
  readonly low: number;
  readonly high: number;
}

export interface Report {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly protocol: string;
  readonly rttMs: number;
  readonly mbps: number;
  readonly repeat?: boolean; // a returning visit, with the cache of a first one
  readonly runs: number;
  readonly stalled: Readonly<Record<string, number>>;
  readonly metrics: readonly Metric[];
}

export const results: readonly Report[] = [
  {
    "date": "2026-12-13",
    "commit": "f83d887",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 20,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 329.70000000006985,
          "p25": 322.4749999999185,
          "p75": 336.5249999999651,
          "cv": 3.2421657263317583,
          "max": 366.69999999995343
        },
        "preload": {
          "median": 241.64999999990687,
          "p25": 235.7499999999418,
          "p75": 246.64999999990687,
          "cv": 5.08611353429672,
          "max": 294.19999999995343
        },
        "change": -26.706096451363155,
        "low": -28.16196542309889,
        "high": -25.295723384897062
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 320,
          "p25": 316,
          "p75": 328,
          "cv": 3.018061006693759,
          "max": 352
        },
        "preload": {
          "median": 232,
          "p25": 227,
          "p75": 240,
          "cv": 5.880661249414012,
          "max": 288
        },
        "change": -27.5,
        "low": -29.375,
        "high": -25
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 128.822,
          "p25": 128.822,
          "p75": 128.822,
          "cv": 6.703152571761782e-14,
          "max": 128.822
        },
        "preload": {
          "median": 129.349,
          "p25": 129.349,
          "p75": 129.349,
          "cv": 6.67584226085626e-14,
          "max": 129.349
        },
        "change": 0.40909161478628403,
        "low": 0.40909161478628403,
        "high": 0.40909161478628403
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 9,
          "p25": 8,
          "p75": 9,
          "cv": 10.429111930163089,
          "max": 11
        },
        "preload": {
          "median": 4,
          "p25": 4,
          "p75": 4,
          "cv": 10.660414390354386,
          "max": 4
        },
        "change": -55.55555555555556,
        "low": -55.55555555555556,
        "high": -55.55555555555556
      }
    ]
  },
  {
    "date": "2026-12-13",
    "commit": "f83d887",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 545.6500000000233,
          "p25": 541.3500000000931,
          "p75": 550.0249999999651,
          "cv": 1.260394803286052,
          "max": 566
        },
        "preload": {
          "median": 327,
          "p25": 320.2750000000233,
          "p75": 333.17499999993015,
          "cv": 5.013085069062235,
          "max": 414.69999999995343
        },
        "change": -40.071474388346736,
        "low": -40.905342252329554,
        "high": -39.23760652434417
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 504,
          "p25": 500,
          "p75": 512,
          "cv": 1.42721807315087,
          "max": 524
        },
        "preload": {
          "median": 288,
          "p25": 284,
          "p75": 296,
          "cv": 6.1209522186375445,
          "max": 388
        },
        "change": -42.857142857142854,
        "low": -43.65079365079365,
        "high": -42.06349206349206
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 128.822,
          "p25": 128.822,
          "p75": 128.822,
          "cv": 6.703152571761782e-14,
          "max": 128.822
        },
        "preload": {
          "median": 129.349,
          "p25": 129.349,
          "p75": 129.349,
          "cv": 6.67584226085626e-14,
          "max": 129.349
        },
        "change": 0.40909161478628403,
        "low": 0.40909161478628403,
        "high": 0.40909161478628403
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 8,
          "p75": 8,
          "cv": 1.9826192226760986,
          "max": 8
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 5.226905223418809,
          "max": 4
        },
        "change": -62.5,
        "low": -62.5,
        "high": -62.5
      }
    ]
  },
  {
    "date": "2026-12-13",
    "commit": "f83d887",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 939.4499999999534,
          "p25": 935.6750000001048,
          "p75": 942.5249999999651,
          "cv": 0.8519342511519227,
          "max": 978.1999999999534
        },
        "preload": {
          "median": 470.75,
          "p25": 462.2750000000233,
          "p75": 476.9749999998603,
          "cv": 2.0062537333521364,
          "max": 495.89999999990687
        },
        "change": -49.89089360795962,
        "low": -50.57214327532069,
        "high": -49.34802277926094
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 848,
          "p25": 844,
          "p75": 852,
          "cv": 0.9105109854558543,
          "max": 884
        },
        "preload": {
          "median": 384,
          "p25": 376,
          "p75": 392,
          "cv": 2.5027063284151847,
          "max": 412
        },
        "change": -54.716981132075475,
        "low": -55.660377358490564,
        "high": -54.24528301886792
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 128.822,
          "p25": 128.822,
          "p75": 128.822,
          "cv": 6.703152571761782e-14,
          "max": 128.822
        },
        "preload": {
          "median": 129.349,
          "p25": 129.349,
          "p75": 129.349,
          "cv": 6.67584226085626e-14,
          "max": 129.349
        },
        "change": 0.40909161478628403,
        "low": 0.40909161478628403,
        "high": 0.40909161478628403
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 8,
          "p25": 8,
          "p75": 8,
          "cv": 0,
          "max": 8
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -62.5,
        "low": -62.5,
        "high": -62.5
      }
    ]
  },
  {
    "date": "2026-12-13",
    "commit": "f83d887",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "http/1.1",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 1429.1999999999534,
          "p25": 1427.9000000000815,
          "p75": 1431.274999999965,
          "cv": 0.42386944878794086,
          "max": 1460.5
        },
        "preload": {
          "median": 1196.9000000001397,
          "p25": 1194.774999999965,
          "p75": 1199.4249999999302,
          "cv": 0.3505918730167519,
          "max": 1210.1000000000931
        },
        "change": -16.25384830673253,
        "low": -16.344808284345643,
        "high": -16.169885250488477
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 1340,
          "p25": 1336,
          "p75": 1344,
          "cv": 0.44590007999323483,
          "max": 1368
        },
        "preload": {
          "median": 1108,
          "p25": 1104,
          "p75": 1109,
          "cv": 0.46283313967367823,
          "max": 1120
        },
        "change": -17.313432835820894,
        "low": -17.611940298507463,
        "high": -17.313432835820894
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 128.822,
          "p25": 128.822,
          "p75": 128.822,
          "cv": 6.703152571761782e-14,
          "max": 128.822
        },
        "preload": {
          "median": 129.349,
          "p25": 129.349,
          "p75": 129.349,
          "cv": 6.67584226085626e-14,
          "max": 129.349
        },
        "change": 0.40909161478628403,
        "low": 0.40909161478628403,
        "high": 0.40909161478628403
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 1.4341395284210336,
          "max": 12
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -72.72727272727273,
        "low": -72.72727272727273,
        "high": -72.72727272727273
      }
    ]
  },
  {
    "date": "2026-12-13",
    "commit": "f83d887",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 0,
    "mbps": 0,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 184.59999999997672,
          "p25": 177.1249999999418,
          "p75": 189.69999999995343,
          "cv": 6.512158517830126,
          "max": 232.80000000004657
        },
        "preload": {
          "median": 173.30000000004657,
          "p25": 168.67500000004657,
          "p75": 177.47499999997672,
          "cv": 5.695666566589386,
          "max": 218.80000000004657
        },
        "change": -6.121343445250041,
        "low": -9.317443120237549,
        "high": -3.331527627315308
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 200,
          "p25": 196,
          "p75": 204,
          "cv": 6.010092003848793,
          "max": 248
        },
        "preload": {
          "median": 188,
          "p25": 183,
          "p75": 192,
          "cv": 5.750212367134443,
          "max": 236
        },
        "change": -6,
        "low": -10,
        "high": -4
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 128.822,
          "p25": 128.822,
          "p75": 128.822,
          "cv": 6.703152571761782e-14,
          "max": 128.822
        },
        "preload": {
          "median": 129.349,
          "p25": 129.349,
          "p75": 129.349,
          "cv": 6.67584226085626e-14,
          "max": 129.349
        },
        "change": 0.40909161478628403,
        "low": 0.40909161478628403,
        "high": 0.40909161478628403
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 44,
          "p25": 43,
          "p75": 47,
          "cv": 6.8037622696990265,
          "max": 51
        },
        "preload": {
          "median": 39.5,
          "p25": 37,
          "p75": 42,
          "cv": 8.655815635413278,
          "max": 45
        },
        "change": -10.227272727272727,
        "low": -13.636363636363637,
        "high": -5.681818181818182
      }
    ]
  },
  {
    "date": "2026-12-13",
    "commit": "f83d887",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "repeat": true,
    "runs": 40,
    "stalled": {},
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 236.25000000011642,
          "p25": 232.47499999997672,
          "p75": 239.40000000002328,
          "cv": 4.550709343112386,
          "max": 282.89999999990687
        },
        "preload": {
          "median": 235.95000000006985,
          "p25": 232.60000000009313,
          "p75": 239.17500000004657,
          "cv": 2.545267757013385,
          "max": 253.79999999981374
        },
        "change": -0.12698412700377495,
        "low": -1.1216931216543797,
        "high": 1.0587301588249884
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 204,
          "p25": 196,
          "p75": 205,
          "cv": 5.59271858874272,
          "max": 252
        },
        "preload": {
          "median": 200,
          "p25": 196,
          "p75": 204,
          "cv": 3.229614651823449,
          "max": 216
        },
        "change": -1.9607843137254901,
        "low": -3.9215686274509802,
        "high": 0
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "preload": {
          "median": 54,
          "p25": 54,
          "p75": 54,
          "cv": 0,
          "max": 54
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 0.919,
          "p25": 0.919,
          "p75": 0.919,
          "cv": 1.2234674246796466e-14,
          "max": 0.919
        },
        "preload": {
          "median": 0.919,
          "p25": 0.919,
          "p75": 0.919,
          "cv": 1.2234674246796466e-14,
          "max": 0.919
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 2,
          "p25": 2,
          "p75": 2,
          "cv": 0,
          "max": 2
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": 50,
        "low": 50,
        "high": 50
      }
    ]
  }
];
