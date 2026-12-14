// Generated from the -json output of bench/build; see the Benchmarks page.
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
  readonly a: Stats;
  readonly b: Stats;
  readonly change: number;
  readonly low: number;
  readonly high: number;
}

export interface PageLoad {
  readonly date: string;
  readonly browser: string;
  readonly protocol: string;
  readonly rttMs: number;
  readonly mbps: number;
  readonly repeat?: boolean; // a returning visit, with the cache of a first one
  readonly runs: number;
  readonly a: string;
  readonly b: string;
  readonly stalled: Readonly<Record<string, number>>;
  readonly metrics: readonly Metric[];
}

export interface Build {
  readonly tool: string;
  readonly runs: number;
  readonly medianMs: number;
  readonly cv: number;
  readonly files: number;
  readonly bytes: number;
}

export interface BuildReport {
  readonly date: string;
  readonly commit: string;
  readonly machine: string;
  readonly modules?: number;
  readonly builds: readonly Build[];
  readonly pageLoads: readonly PageLoad[];
  readonly versions: readonly string[];
}

export const build: BuildReport = {
  "date": "2026-12-14",
  "commit": "216d8ab",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 290.4618795,
      "cv": 6.459100223812352,
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 101.052772,
      "cv": 1.172157412827303,
      "files": 8,
      "bytes": 229110
    },
    {
      "tool": "udone-cached",
      "runs": 10,
      "medianMs": 21.3444235,
      "cv": 2.9312290492903315,
      "files": 8,
      "bytes": 229110
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 164.5,
            "p25": 161.64999999996508,
            "p75": 178.32500000001164,
            "cv": 5.578819632040721,
            "max": 186.30000000004657
          },
          "b": {
            "median": 174.25,
            "p25": 166.70000000006985,
            "p75": 186.35000000003492,
            "cv": 5.8132233797591075,
            "max": 194
          },
          "change": 5.927051671732523,
          "low": 1.0942249240041966,
          "high": 12.188449847947355
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 176,
            "p25": 172,
            "p75": 192,
            "cv": 5.683490199870436,
            "max": 204
          },
          "b": {
            "median": 186,
            "p25": 179,
            "p75": 200,
            "cv": 6.438301027445654,
            "max": 212
          },
          "change": 5.681818181818182,
          "low": 0,
          "high": 11.363636363636363
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 75.133,
            "p25": 75.133,
            "p75": 75.133,
            "cv": 5.746566226554893e-14,
            "max": 75.133
          },
          "change": 8.482774553120217,
          "low": 8.482774553120217,
          "high": 8.482774553120217
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 100,
      "mbps": 20,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 261.05000000004657,
            "p25": 258.04999999998836,
            "p75": 274.69999999998254,
            "cv": 3.0741133964777925,
            "max": 278.9000000000233
          },
          "b": {
            "median": 266.9000000000233,
            "p25": 264.3500000000349,
            "p75": 273.7749999999942,
            "cv": 2.7324587868359256,
            "max": 285.79999999993015
          },
          "change": 2.2409500095673907,
          "low": 0.6698908254911635,
          "high": 3.0645470216210766
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 276,
            "p25": 272,
            "p75": 284,
            "cv": 3.291648732093374,
            "max": 296
          },
          "b": {
            "median": 280,
            "p25": 276,
            "p75": 285,
            "cv": 2.873501848527358,
            "max": 300
          },
          "change": 1.4492753623188406,
          "low": -0.7246376811594203,
          "high": 2.898550724637681
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 75.133,
            "p25": 75.133,
            "p75": 75.133,
            "cv": 5.746566226554893e-14,
            "max": 75.133
          },
          "change": 8.482774553120217,
          "low": 8.482774553120217,
          "high": 8.482774553120217
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "http/1.1",
      "rttMs": 100,
      "mbps": 20,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 259.3500000000349,
            "p25": 258.1499999999651,
            "p75": 260.32500000001164,
            "cv": 0.7441851539089749,
            "max": 263.4000000001397
          },
          "b": {
            "median": 271.20000000001164,
            "p25": 267.2750000000524,
            "p75": 273.92500000001746,
            "cv": 1.6545102902600997,
            "max": 281
          },
          "change": 4.569115095421292,
          "low": 3.431656063287852,
          "high": 5.4173896279112865
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 268,
            "p75": 272,
            "cv": 1.0314175767878937,
            "max": 276
          },
          "b": {
            "median": 284,
            "p25": 280,
            "p75": 288,
            "cv": 2.0049664629457844,
            "max": 300
          },
          "change": 4.411764705882353,
          "low": 2.9411764705882355,
          "high": 5.147058823529412
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 75.133,
            "p25": 75.133,
            "p75": 75.133,
            "cv": 5.746566226554893e-14,
            "max": 75.133
          },
          "change": 8.482774553120217,
          "low": 8.482774553120217,
          "high": 8.482774553120217
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 0,
      "mbps": 0,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 51.800000000046566,
            "p25": 48.17499999998836,
            "p75": 56.125,
            "cv": 9.650255338343813,
            "max": 62.199999999953434
          },
          "b": {
            "median": 60.300000000046566,
            "p25": 57.45000000006985,
            "p75": 65.74999999988358,
            "cv": 12.398046302433363,
            "max": 91.9000000001397
          },
          "change": 16.409266409251657,
          "low": 8.301158301015995,
          "high": 23.262548262167766
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 68,
            "p25": 64,
            "p75": 68,
            "cv": 7.9945216382650806,
            "max": 80
          },
          "b": {
            "median": 76,
            "p25": 71,
            "p75": 80,
            "cv": 11.687919439584226,
            "max": 108
          },
          "change": 11.764705882352942,
          "low": 5.882352941176471,
          "high": 20.58823529411765
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 75.133,
            "p25": 75.133,
            "p75": 75.133,
            "cv": 5.746566226554893e-14,
            "max": 75.133
          },
          "change": 8.482774553120217,
          "low": 8.482774553120217,
          "high": 8.482774553120217
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 2,
            "p25": 2,
            "p75": 2,
            "cv": 0,
            "max": 2
          },
          "b": {
            "median": 5,
            "p25": 4.75,
            "p75": 5.25,
            "cv": 15.42774213991451,
            "max": 6
          },
          "change": 150,
          "low": 150,
          "high": 150
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 87.69999999995343,
            "p25": 86.27500000008149,
            "p75": 88.89999999990687,
            "cv": 2.551677159885935,
            "max": 93.5
          },
          "b": {
            "median": 92.75,
            "p25": 91.37500000011642,
            "p75": 94.15000000002328,
            "cv": 2.3670176437385684,
            "max": 97.89999999990687
          },
          "change": 5.758266818756269,
          "low": 4.161915621594899,
          "high": 7.297605472972362
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 100,
            "p25": 96,
            "p75": 104,
            "cv": 4.432738533661006,
            "max": 108
          },
          "b": {
            "median": 106,
            "p25": 104,
            "p75": 108,
            "cv": 3.691305436559438,
            "max": 112
          },
          "change": 6,
          "low": 2,
          "high": 8
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 0.3,
            "p25": 0.3,
            "p75": 0.3,
            "cv": 5.6218328164029713e-14,
            "max": 0.3
          },
          "b": {
            "median": 0.3,
            "p25": 0.3,
            "p75": 0.3,
            "cv": 5.6218328164029713e-14,
            "max": 0.3
          },
          "change": 0,
          "low": 0,
          "high": 0
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};

export const buildLarge: BuildReport = {
  "date": "2026-12-14",
  "commit": "216d8ab",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 417.248278,
      "cv": 5.738762980480881,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 167.345948,
      "cv": 3.075059926782161,
      "files": 8,
      "bytes": 484779
    },
    {
      "tool": "udone-cached",
      "runs": 5,
      "medianMs": 128.596351,
      "cv": 1.5655231842021442,
      "files": 8,
      "bytes": 484779
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 225.59999999997672,
            "p25": 220.17500000004657,
            "p75": 233.625,
            "cv": 4.418584392219161,
            "max": 248.19999999995343
          },
          "b": {
            "median": 244.39999999990687,
            "p25": 234.52499999996508,
            "p75": 250.39999999996508,
            "cv": 4.374742755472676,
            "max": 259.70000000018626
          },
          "change": 8.333333333303232,
          "low": 3.9893617021280714,
          "high": 11.391843971663343
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 267,
            "p75": 280,
            "cv": 3.950745213501737,
            "max": 296
          },
          "b": {
            "median": 288,
            "p25": 276,
            "p75": 296,
            "cv": 4.349747323530077,
            "max": 308
          },
          "change": 5.882352941176471,
          "low": 0.7352941176470589,
          "high": 8.088235294117647
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 104.209,
            "p25": 104.209,
            "p75": 104.209,
            "cv": 2.7982284260331615e-14,
            "max": 104.209
          },
          "change": 28.971534653465355,
          "low": 28.971534653465355,
          "high": 28.971534653465355
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 100,
      "mbps": 20,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 322.94999999995343,
            "p25": 319.04999999987194,
            "p75": 331.47500000015134,
            "cv": 3.4337365519430114,
            "max": 358.5
          },
          "b": {
            "median": 330.94999999995343,
            "p25": 326.375,
            "p75": 347.67500000004657,
            "cv": 3.7166252493209795,
            "max": 360
          },
          "change": 2.4771636476238283,
          "low": -0.2167518191166185,
          "high": 7.307632760519131
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 368,
            "p25": 364,
            "p75": 373,
            "cv": 3.1262932623986877,
            "max": 404
          },
          "b": {
            "median": 376,
            "p25": 368,
            "p75": 384,
            "cv": 3.1328569114036817,
            "max": 400
          },
          "change": 2.1739130434782608,
          "low": -1.0869565217391304,
          "high": 4.3478260869565215
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 104.209,
            "p25": 104.209,
            "p75": 104.209,
            "cv": 2.7982284260331615e-14,
            "max": 104.209
          },
          "change": 28.971534653465355,
          "low": 28.971534653465355,
          "high": 28.971534653465355
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "http/1.1",
      "rttMs": 100,
      "mbps": 20,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 320.89999999990687,
            "p25": 317.7750000000233,
            "p75": 322.97500000009313,
            "cv": 2.689978973770872,
            "max": 354.4000000001397
          },
          "b": {
            "median": 333.9000000000233,
            "p25": 330.67499999993015,
            "p75": 336.2500000001164,
            "cv": 1.182641885865074,
            "max": 338.5
          },
          "change": 4.0511062636709845,
          "low": 2.9292614521376117,
          "high": 5.422249922068475
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 362,
            "p25": 359,
            "p75": 368,
            "cv": 3.6257076639458283,
            "max": 412
          },
          "b": {
            "median": 376,
            "p25": 372,
            "p75": 380,
            "cv": 1.3777523715265763,
            "max": 388
          },
          "change": 3.867403314917127,
          "low": 2.2099447513812156,
          "high": 4.972375690607735
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 104.209,
            "p25": 104.209,
            "p75": 104.209,
            "cv": 2.7982284260331615e-14,
            "max": 104.209
          },
          "change": 28.971534653465355,
          "low": 28.971534653465355,
          "high": 28.971534653465355
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 0,
      "mbps": 0,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 117.79999999993015,
            "p25": 114.7249999998603,
            "p75": 124.10000000003492,
            "cv": 5.728778360991044,
            "max": 131.89999999990687
          },
          "b": {
            "median": 123.44999999995343,
            "p25": 120.97499999997672,
            "p75": 126.77499999996508,
            "cv": 4.754284188066949,
            "max": 138
          },
          "change": 4.7962648557102145,
          "low": -0.8488964346354779,
          "high": 9.21052631577517
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 158,
            "p25": 155,
            "p75": 164,
            "cv": 4.980964307902519,
            "max": 180
          },
          "b": {
            "median": 168,
            "p25": 160,
            "p75": 172,
            "cv": 4.654549704988845,
            "max": 180
          },
          "change": 6.329113924050633,
          "low": 0,
          "high": 10.126582278481013
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 80.8,
            "p25": 80.8,
            "p75": 80.8,
            "cv": 1.8044590720822395e-14,
            "max": 80.8
          },
          "b": {
            "median": 104.209,
            "p25": 104.209,
            "p75": 104.209,
            "cv": 2.7982284260331615e-14,
            "max": 104.209
          },
          "change": 28.971534653465355,
          "low": 28.971534653465355,
          "high": 28.971534653465355
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 2,
            "p25": 2,
            "p75": 2,
            "cv": 0,
            "max": 2
          },
          "b": {
            "median": 5,
            "p25": 5,
            "p75": 6,
            "cv": 13.381776421893447,
            "max": 6
          },
          "change": 150,
          "low": 150,
          "high": 200
        }
      ]
    },
    {
      "date": "2026-12-14",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 146.35000000009313,
            "p25": 143.79999999993015,
            "p75": 152.0999999999185,
            "cv": 4.862844179916359,
            "max": 170.30000000004657
          },
          "b": {
            "median": 152.5,
            "p25": 148,
            "p75": 155.57500000001164,
            "cv": 3.2749770992840204,
            "max": 161.39999999990687
          },
          "change": 4.202254868399695,
          "low": -0.8199521694244416,
          "high": 6.6621113767525655
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 192,
            "p25": 188,
            "p75": 196,
            "cv": 4.313748040123322,
            "max": 220
          },
          "b": {
            "median": 192,
            "p25": 191,
            "p75": 197,
            "cv": 4.216760450528633,
            "max": 216
          },
          "change": 0,
          "low": -2.0833333333333335,
          "high": 4.166666666666667
        },
        {
          "name": "requests",
          "unit": "",
          "a": {
            "median": 3,
            "p25": 3,
            "p75": 3,
            "cv": 0,
            "max": 3
          },
          "b": {
            "median": 7,
            "p25": 7,
            "p75": 7,
            "cv": 0,
            "max": 7
          },
          "change": 133.33333333333334,
          "low": 133.33333333333334,
          "high": 133.33333333333334
        },
        {
          "name": "transferred",
          "unit": "kB",
          "a": {
            "median": 0.3,
            "p25": 0.3,
            "p75": 0.3,
            "cv": 1.898441315419856e-14,
            "max": 0.3
          },
          "b": {
            "median": 0.3,
            "p25": 0.3,
            "p75": 0.3,
            "cv": 1.898441315419856e-14,
            "max": 0.3
          },
          "change": 0,
          "low": 0,
          "high": 0
        },
        {
          "name": "roundTrips",
          "unit": "",
          "a": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "b": {
            "median": 1,
            "p25": 1,
            "p75": 1,
            "cv": 0,
            "max": 1
          },
          "change": 0,
          "low": 0,
          "high": 0
        }
      ]
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};
