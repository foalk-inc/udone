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
  readonly changed?: boolean; // the returning visit comes after the app changed and was deployed again
  readonly encoding?: string; // "br": text was sent with brotli; absent: gzipped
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
  "date": "2026-12-15",
  "commit": "276e5df",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 273.823048,
      "cv": 1.2593348586652071,
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 99.359261,
      "cv": 4.127391566944948,
      "files": 8,
      "bytes": 228998
    },
    {
      "tool": "udone-cached",
      "runs": 10,
      "medianMs": 21.903181,
      "cv": 2.494375129833421,
      "files": 8,
      "bytes": 228998
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-15",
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
            "median": 166.85000000000582,
            "p25": 158.8250000000262,
            "p75": 175.40000000000873,
            "cv": 5.2505037662594845,
            "max": 185.60000000003492
          },
          "b": {
            "median": 168.45000000001164,
            "p25": 165.89999999997963,
            "p75": 175.85000000002037,
            "cv": 6.140794542109213,
            "max": 208.20000000001164
          },
          "change": 0.9589451603270992,
          "low": -3.536110278672382,
          "high": 5.30491459394979
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 180,
            "p25": 172,
            "p75": 189,
            "cv": 5.151654757068778,
            "max": 196
          },
          "b": {
            "median": 180,
            "p25": 176,
            "p75": 189,
            "cv": 6.2851936757324145,
            "max": 224
          },
          "change": 0,
          "low": -4.444444444444445,
          "high": 2.2222222222222223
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
            "median": 75.107,
            "p25": 75.107,
            "p75": 75.107,
            "cv": 1.916185177146154e-14,
            "max": 75.107
          },
          "change": 8.445233763608542,
          "low": 8.445233763608542,
          "high": 8.445233763608542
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
      "date": "2026-12-15",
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
            "median": 257.6499999999651,
            "p25": 256.42500000001746,
            "p75": 260.1500000000233,
            "cv": 3.0935014022428673,
            "max": 280.9000000000233
          },
          "b": {
            "median": 269.5000000000582,
            "p25": 264.1500000000524,
            "p75": 284.1000000000058,
            "cv": 3.6017664365965962,
            "max": 290
          },
          "change": 4.599262565532598,
          "low": 3.6478750242453315,
          "high": 9.140791771824091
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 268,
            "p75": 277,
            "cv": 3.3496403957702907,
            "max": 296
          },
          "b": {
            "median": 282,
            "p25": 276,
            "p75": 296,
            "cv": 3.9195601393484374,
            "max": 308
          },
          "change": 3.676470588235294,
          "low": 2.9411764705882355,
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
            "median": 69.258,
            "p25": 69.258,
            "p75": 69.258,
            "cv": 4.1560229893995274e-14,
            "max": 69.258
          },
          "b": {
            "median": 75.107,
            "p25": 75.107,
            "p75": 75.107,
            "cv": 1.916185177146154e-14,
            "max": 75.107
          },
          "change": 8.445233763608542,
          "low": 8.445233763608542,
          "high": 8.445233763608542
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
      "date": "2026-12-15",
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
            "median": 259.8999999999651,
            "p25": 257.6249999999709,
            "p75": 261.1500000000815,
            "cv": 1.0323292807175837,
            "max": 266.69999999995343
          },
          "b": {
            "median": 271.04999999998836,
            "p25": 268.7249999999476,
            "p75": 273.69999999998254,
            "cv": 1.7746945078436869,
            "max": 293.89999999990687
          },
          "change": 4.290111581386988,
          "low": 3.789438245471813,
          "high": 4.982685648331429
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 271,
            "p75": 276,
            "cv": 1.1975384018967685,
            "max": 276
          },
          "b": {
            "median": 284,
            "p25": 280,
            "p75": 288,
            "cv": 2.2557867470352515,
            "max": 308
          },
          "change": 4.411764705882353,
          "low": 2.9411764705882355,
          "high": 4.411764705882353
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
            "median": 75.107,
            "p25": 75.107,
            "p75": 75.107,
            "cv": 1.916185177146154e-14,
            "max": 75.107
          },
          "change": 8.445233763608542,
          "low": 8.445233763608542,
          "high": 8.445233763608542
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
      "date": "2026-12-15",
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
            "median": 51.15000000002328,
            "p25": 47.250000000029104,
            "p75": 53.325000000040745,
            "cv": 10.631247533436504,
            "max": 66.69999999995343
          },
          "b": {
            "median": 57.75,
            "p25": 53.84999999994761,
            "p75": 62.05000000001746,
            "cv": 10.103042896387844,
            "max": 69.5
          },
          "change": 12.90322580640022,
          "low": 7.233626588484765,
          "high": 17.98631476041477
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 64,
            "p25": 60,
            "p75": 69,
            "cv": 11.66678077727168,
            "max": 88
          },
          "b": {
            "median": 72,
            "p25": 68,
            "p75": 76,
            "cv": 8.782696885855017,
            "max": 84
          },
          "change": 12.5,
          "low": 9.375,
          "high": 21.875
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
            "median": 75.107,
            "p25": 75.107,
            "p75": 75.107,
            "cv": 1.916185177146154e-14,
            "max": 75.107
          },
          "change": 8.445233763608542,
          "low": 8.445233763608542,
          "high": 8.445233763608542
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
            "median": 5.5,
            "p25": 5,
            "p75": 6,
            "cv": 10.120951274206732,
            "max": 6
          },
          "change": 175,
          "low": 150,
          "high": 200
        }
      ]
    },
    {
      "date": "2026-12-15",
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
            "median": 87.09999999997672,
            "p25": 85.375,
            "p75": 88.29999999995925,
            "cv": 3.271331366377798,
            "max": 99.80000000004657
          },
          "b": {
            "median": 92.20000000001164,
            "p25": 90.97500000000582,
            "p75": 93.95000000001164,
            "cv": 2.8671238379457114,
            "max": 98.30000000004657
          },
          "change": 5.855338691201249,
          "low": 4.535017221532136,
          "high": 7.34787600455429
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 100,
            "p25": 96,
            "p75": 104,
            "cv": 4.7118507890320025,
            "max": 116
          },
          "b": {
            "median": 106,
            "p25": 104,
            "p75": 108,
            "cv": 3.8001393070378158,
            "max": 116
          },
          "change": 6,
          "low": 4,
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
  "date": "2026-12-15",
  "commit": "276e5df",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 369.869803,
      "cv": 1.1254126337895234,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 197.43821,
      "cv": 2.571933749654926,
      "files": 8,
      "bytes": 393904
    },
    {
      "tool": "udone-cached",
      "runs": 5,
      "medianMs": 169.824074,
      "cv": 0.7867032638345803,
      "files": 8,
      "bytes": 393904
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-15",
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
            "median": 225.25,
            "p25": 221.3749999999418,
            "p75": 229.79999999998836,
            "cv": 7.635811950935397,
            "max": 296.79999999993015
          },
          "b": {
            "median": 224.70000000001164,
            "p25": 221.8749999999418,
            "p75": 240.55000000004657,
            "cv": 5.289787675434472,
            "max": 256.79999999993015
          },
          "change": -0.24417314094932674,
          "low": -1.7541620422043027,
          "high": 6.170921198679129
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 268,
            "p25": 264,
            "p75": 276,
            "cv": 10.060369970955987,
            "max": 384
          },
          "b": {
            "median": 272,
            "p25": 264,
            "p75": 285,
            "cv": 5.134638853428738,
            "max": 308
          },
          "change": 1.492537313432836,
          "low": -2.985074626865672,
          "high": 5.970149253731344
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
            "median": 85.881,
            "p25": 85.881,
            "p75": 85.881,
            "cv": 3.3954027788275606e-14,
            "max": 85.881
          },
          "change": 6.2883663366336675,
          "low": 6.2883663366336675,
          "high": 6.2883663366336675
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
      "date": "2026-12-15",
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
            "median": 319.9000000000233,
            "p25": 316.92499999995925,
            "p75": 331.70000000004075,
            "cv": 2.8872820104120733,
            "max": 343
          },
          "b": {
            "median": 326.4000000000233,
            "p25": 316.94999999995343,
            "p75": 332.70000000001164,
            "cv": 3.222660593328489,
            "max": 343.69999999995343
          },
          "change": 2.0318849640511183,
          "low": -2.000625195380687,
          "high": 4.048140043748825
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 362,
            "p25": 359,
            "p75": 369,
            "cv": 2.7807033569794237,
            "max": 388
          },
          "b": {
            "median": 366,
            "p25": 360,
            "p75": 376,
            "cv": 2.876839524350225,
            "max": 388
          },
          "change": 1.1049723756906078,
          "low": -1.6574585635359116,
          "high": 3.314917127071823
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
            "median": 85.881,
            "p25": 85.881,
            "p75": 85.881,
            "cv": 3.3954027788275606e-14,
            "max": 85.881
          },
          "change": 6.2883663366336675,
          "low": 6.2883663366336675,
          "high": 6.2883663366336675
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
      "date": "2026-12-15",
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
            "median": 321.5999999999185,
            "p25": 318.0999999999767,
            "p75": 324.69999999998254,
            "cv": 1.7243303751308614,
            "max": 334.4000000000233
          },
          "b": {
            "median": 324.79999999998836,
            "p25": 323.07499999998254,
            "p75": 331.80000000004657,
            "cv": 1.9673454847323486,
            "max": 338
          },
          "change": 0.995024875643862,
          "low": 0.04625310946053091,
          "high": 3.2649253731532553
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 364,
            "p25": 359,
            "p75": 372,
            "cv": 1.9585001099815302,
            "max": 376
          },
          "b": {
            "median": 368,
            "p25": 363,
            "p75": 373,
            "cv": 2.6364569759779446,
            "max": 396
          },
          "change": 1.098901098901099,
          "low": -1.098901098901099,
          "high": 3.2967032967032965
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
            "median": 85.881,
            "p25": 85.881,
            "p75": 85.881,
            "cv": 3.3954027788275606e-14,
            "max": 85.881
          },
          "change": 6.2883663366336675,
          "low": 6.2883663366336675,
          "high": 6.2883663366336675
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
      "date": "2026-12-15",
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
            "median": 117.15000000002328,
            "p25": 110.97500000006403,
            "p75": 120.65000000002328,
            "cv": 5.169214871873265,
            "max": 127.69999999995343
          },
          "b": {
            "median": 120.5,
            "p25": 114.57499999998254,
            "p75": 124.95000000004075,
            "cv": 5.987566129075147,
            "max": 132.79999999993015
          },
          "change": 2.8595817328007267,
          "low": -2.987622706031344,
          "high": 7.853179684125532
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 156,
            "p25": 154,
            "p75": 164,
            "cv": 4.891017370360209,
            "max": 172
          },
          "b": {
            "median": 164,
            "p25": 152,
            "p75": 168,
            "cv": 5.868895646498474,
            "max": 176
          },
          "change": 5.128205128205129,
          "low": -1.2820512820512822,
          "high": 7.6923076923076925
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
            "median": 85.881,
            "p25": 85.881,
            "p75": 85.881,
            "cv": 3.3954027788275606e-14,
            "max": 85.881
          },
          "change": 6.2883663366336675,
          "low": 6.2883663366336675,
          "high": 6.2883663366336675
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
      "date": "2026-12-15",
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
            "median": 150.95000000001164,
            "p25": 145.67499999995925,
            "p75": 155.10000000000582,
            "cv": 4.415465208103196,
            "max": 169.20000000006985
          },
          "b": {
            "median": 147.54999999998836,
            "p25": 144.15000000002328,
            "p75": 150.8750000000582,
            "cv": 3.332402927418782,
            "max": 159.09999999997672
          },
          "change": -2.2524014574514877,
          "low": -5.731202384910451,
          "high": 0.9605829745410648
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 194,
            "p25": 192,
            "p75": 197,
            "cv": 3.272301026539261,
            "max": 208
          },
          "b": {
            "median": 194,
            "p25": 188,
            "p75": 200,
            "cv": 3.4204327723534567,
            "max": 204
          },
          "change": 0,
          "low": -4.123711340206185,
          "high": 2.0618556701030926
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
