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
  "date": "2026-12-11",
  "commit": "35bc950",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 270.68755050000004,
      "cv": 1.876305262455423,
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone-cached",
      "runs": 10,
      "medianMs": 101.173484,
      "cv": 1.4903756517270255,
      "files": 14,
      "bytes": 231128
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-11",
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
            "median": 161.9999999999418,
            "p25": 159.20000000001164,
            "p75": 174.125,
            "cv": 4.766815266363636,
            "max": 181.89999999990687
          },
          "b": {
            "median": 182.44999999995343,
            "p25": 176.27500000002328,
            "p75": 191.89999999993597,
            "cv": 5.134695034308922,
            "max": 209.30000000004657
          },
          "change": 12.623456790135178,
          "low": 9.197530864179278,
          "high": 18.20987654321642
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 176,
            "p25": 172,
            "p75": 185,
            "cv": 5.269735306334621,
            "max": 196
          },
          "b": {
            "median": 196,
            "p25": 188,
            "p75": 204,
            "cv": 5.0590971458491065,
            "max": 228
          },
          "change": 11.363636363636363,
          "low": 5.681818181818182,
          "high": 17.045454545454547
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 78.606,
            "p25": 78.606,
            "p75": 78.606,
            "cv": 9.154448776169522e-14,
            "max": 78.606
          },
          "change": 13.497357705968986,
          "low": 13.497357705968986,
          "high": 13.497357705968986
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
      "date": "2026-12-11",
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
            "median": 263.5999999999767,
            "p25": 259.2750000000233,
            "p75": 274.0000000000291,
            "cv": 3.1187882192844754,
            "max": 279.69999999995343
          },
          "b": {
            "median": 273.1500000000233,
            "p25": 269.8750000000291,
            "p75": 285.04999999995925,
            "cv": 3.4908993116194185,
            "max": 299
          },
          "change": 3.6229135053290626,
          "low": -0.47420333839154416,
          "high": 6.942336874069872
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 280,
            "p25": 272,
            "p75": 288,
            "cv": 3.235077240413131,
            "max": 296
          },
          "b": {
            "median": 288,
            "p25": 280,
            "p75": 300,
            "cv": 3.6448859601305035,
            "max": 316
          },
          "change": 2.857142857142857,
          "low": 0,
          "high": 5.714285714285714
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 78.606,
            "p25": 78.606,
            "p75": 78.606,
            "cv": 9.154448776169522e-14,
            "max": 78.606
          },
          "change": 13.497357705968986,
          "low": 13.497357705968986,
          "high": 13.497357705968986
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
      "date": "2026-12-11",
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
            "median": 259.29999999993015,
            "p25": 257.9000000000233,
            "p75": 261.67500000001746,
            "cv": 1.1887456447538756,
            "max": 266.9000000000233
          },
          "b": {
            "median": 371.6499999999651,
            "p25": 369.70000000004075,
            "p75": 373.125,
            "cv": 1.2581082070443261,
            "max": 391.20000000006985
          },
          "change": 43.32819128425191,
          "low": 42.88468954882368,
          "high": 43.752410335535544
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 268,
            "p75": 276,
            "cv": 1.8247433564524986,
            "max": 292
          },
          "b": {
            "median": 386,
            "p25": 380,
            "p75": 388,
            "cv": 1.6494492530253602,
            "max": 404
          },
          "change": 41.911764705882355,
          "low": 41.1764705882353,
          "high": 42.64705882352941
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 78.606,
            "p25": 78.606,
            "p75": 78.606,
            "cv": 9.154448776169522e-14,
            "max": 78.606
          },
          "change": 13.497357705968986,
          "low": 13.497357705968986,
          "high": 13.497357705968986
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
      "date": "2026-12-11",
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
            "median": 50.49999999994179,
            "p25": 45.999999999970896,
            "p75": 53.27500000005239,
            "cv": 10.062469795465333,
            "max": 61.90000000002328
          },
          "b": {
            "median": 68.15000000002328,
            "p25": 64.54999999998836,
            "p75": 72.9999999999709,
            "cv": 9.734405496036995,
            "max": 86.59999999997672
          },
          "change": 34.9504950497066,
          "low": 29.900990099228785,
          "high": 40.59405940598739
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 64,
            "p25": 60,
            "p75": 68,
            "cv": 9.688342589033294,
            "max": 80
          },
          "b": {
            "median": 84,
            "p25": 80,
            "p75": 88,
            "cv": 8.310747444260985,
            "max": 108
          },
          "change": 31.25,
          "low": 21.875,
          "high": 34.375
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 78.606,
            "p25": 78.606,
            "p75": 78.606,
            "cv": 9.154448776169522e-14,
            "max": 78.606
          },
          "change": 13.497357705968986,
          "low": 13.497357705968986,
          "high": 13.497357705968986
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
            "median": 10,
            "p25": 9,
            "p75": 10,
            "cv": 14.119126518043842,
            "max": 12
          },
          "change": 400,
          "low": 400,
          "high": 400
        }
      ]
    },
    {
      "date": "2026-12-11",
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
            "median": 86.5,
            "p25": 85.40000000002328,
            "p75": 88.25000000005821,
            "cv": 1.9893886258913624,
            "max": 90.09999999997672
          },
          "b": {
            "median": 96.24999999994179,
            "p25": 94.54999999995925,
            "p75": 97.59999999997672,
            "cv": 2.8967150339493672,
            "max": 107.5
          },
          "change": 11.271676300510743,
          "low": 9.537572254333577,
          "high": 12.196531791828447
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 100,
            "p25": 96,
            "p75": 100,
            "cv": 3.7072792492023625,
            "max": 108
          },
          "b": {
            "median": 110,
            "p25": 108,
            "p75": 112,
            "cv": 4.036802360219993,
            "max": 116
          },
          "change": 10,
          "low": 8,
          "high": 16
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
  "date": "2026-12-11",
  "commit": "35bc950",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 369.037533,
      "cv": 0.7800455983972849,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone-cached",
      "runs": 5,
      "medianMs": 538.091778,
      "cv": 1.7770060509354317,
      "files": 14,
      "bytes": 486797
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-11",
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
            "median": 232.14999999996508,
            "p25": 219.90000000002328,
            "p75": 237.64999999999418,
            "cv": 4.401537252143419,
            "max": 249.30000000004657
          },
          "b": {
            "median": 251.75,
            "p25": 244.125,
            "p75": 259.7750000000233,
            "cv": 4.458605151942279,
            "max": 271.10000000009313
          },
          "change": 8.442817144104188,
          "low": 4.910618134837389,
          "high": 15.033383588209578
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 276,
            "p25": 260,
            "p75": 284,
            "cv": 4.675654217137399,
            "max": 292
          },
          "b": {
            "median": 292,
            "p25": 283,
            "p75": 309,
            "cv": 6.476106893171218,
            "max": 344
          },
          "change": 5.797101449275362,
          "low": 2.898550724637681,
          "high": 12.318840579710145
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 108.02,
            "p25": 108.02,
            "p75": 108.02,
            "cv": 1.3497527589728281e-14,
            "max": 108.02
          },
          "change": 33.68811881188119,
          "low": 33.68811881188119,
          "high": 33.68811881188119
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
      "date": "2026-12-11",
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
            "median": 330.4000000000233,
            "p25": 318.0999999999767,
            "p75": 337.0000000000582,
            "cv": 3.272223322159242,
            "max": 346.60000000009313
          },
          "b": {
            "median": 344.7500000000582,
            "p25": 341.32499999995343,
            "p75": 349.1249999999418,
            "cv": 2.3076201119900053,
            "max": 359.30000000004657
          },
          "change": 4.343220338993315,
          "low": 2.118644067796461,
          "high": 8.459443099206066
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 364,
            "p25": 356,
            "p75": 372,
            "cv": 3.3917716693955717,
            "max": 392
          },
          "b": {
            "median": 380,
            "p25": 376,
            "p75": 384,
            "cv": 2.250321106570578,
            "max": 400
          },
          "change": 4.395604395604396,
          "low": 1.6483516483516483,
          "high": 7.142857142857143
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 108.02,
            "p25": 108.02,
            "p75": 108.02,
            "cv": 1.3497527589728281e-14,
            "max": 108.02
          },
          "change": 33.68811881188119,
          "low": 33.68811881188119,
          "high": 33.68811881188119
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
      "date": "2026-12-11",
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
            "median": 321.39999999990687,
            "p25": 314.875,
            "p75": 325.64999999990687,
            "cv": 1.6972679105298436,
            "max": 329.30000000004657
          },
          "b": {
            "median": 425.45000000006985,
            "p25": 422.79999999993015,
            "p75": 428.324999999837,
            "cv": 0.7542265620668118,
            "max": 432.0999999998603
          },
          "change": 32.37398879906445,
          "low": 30.98942128189346,
          "high": 34.303049159971486
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 360,
            "p25": 356,
            "p75": 368,
            "cv": 2.104984916344046,
            "max": 380
          },
          "b": {
            "median": 460,
            "p25": 456,
            "p75": 460,
            "cv": 0.861828987499419,
            "max": 464
          },
          "change": 27.77777777777778,
          "low": 25.555555555555557,
          "high": 28.88888888888889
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 108.02,
            "p25": 108.02,
            "p75": 108.02,
            "cv": 1.3497527589728281e-14,
            "max": 108.02
          },
          "change": 33.68811881188119,
          "low": 33.68811881188119,
          "high": 33.68811881188119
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
      "date": "2026-12-11",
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
            "median": 119.40000000002328,
            "p25": 116.19999999995343,
            "p75": 123.75,
            "cv": 5.754777505385742,
            "max": 135.5999999998603
          },
          "b": {
            "median": 137.30000000004657,
            "p25": 128.07499999995343,
            "p75": 147.1500000000815,
            "cv": 9.177229181529245,
            "max": 169.69999999995343
          },
          "change": 14.991624790636342,
          "low": 7.998324958158957,
          "high": 21.649916247979977
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 164,
            "p25": 159,
            "p75": 165,
            "cv": 4.920466461719208,
            "max": 180
          },
          "b": {
            "median": 178,
            "p25": 168,
            "p75": 188,
            "cv": 9.417353214730806,
            "max": 228
          },
          "change": 8.536585365853659,
          "low": 2.4390243902439024,
          "high": 17.073170731707318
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
            "median": 108.02,
            "p25": 108.02,
            "p75": 108.02,
            "cv": 1.3497527589728281e-14,
            "max": 108.02
          },
          "change": 33.68811881188119,
          "low": 33.68811881188119,
          "high": 33.68811881188119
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
            "median": 10,
            "p25": 9,
            "p75": 11,
            "cv": 13.288087079700832,
            "max": 12
          },
          "change": 400,
          "low": 350,
          "high": 425
        }
      ]
    },
    {
      "date": "2026-12-11",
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
            "median": 151.20000000006985,
            "p25": 146.8499999999185,
            "p75": 153.82500000006985,
            "cv": 3.2694098272789818,
            "max": 159.4000000001397
          },
          "b": {
            "median": 160.55000000004657,
            "p25": 156.32500000006985,
            "p75": 163.1500000000815,
            "cv": 3.7983204981700767,
            "max": 169.89999999990687
          },
          "change": 6.183862433844178,
          "low": 2.8769841268904046,
          "high": 9.887566137607767
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 194,
            "p25": 192,
            "p75": 200,
            "cv": 3.6589574437171395,
            "max": 208
          },
          "b": {
            "median": 206,
            "p25": 196,
            "p75": 212,
            "cv": 3.908907100870551,
            "max": 220
          },
          "change": 6.185567010309279,
          "low": 1.0309278350515463,
          "high": 9.278350515463918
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
            "median": 13,
            "p25": 13,
            "p75": 13,
            "cv": 0,
            "max": 13
          },
          "change": 333.3333333333333,
          "low": 333.3333333333333,
          "high": 333.3333333333333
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
