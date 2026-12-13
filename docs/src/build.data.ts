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
  "date": "2026-12-13",
  "commit": "f83d887",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 273.052573,
      "cv": 1.0562106450573743,
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 178.8755725,
      "cv": 0.8791451073153704,
      "files": 8,
      "bytes": 229062
    },
    {
      "tool": "udone-cached",
      "runs": 10,
      "medianMs": 22.480652999999997,
      "cv": 2.66158933791265,
      "files": 8,
      "bytes": 229062
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-13",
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
            "median": 171.54999999998836,
            "p25": 160.69999999998254,
            "p75": 175.5,
            "cv": 5.289825767015939,
            "max": 183.59999999997672
          },
          "b": {
            "median": 171.20000000001164,
            "p25": 165.70000000001164,
            "p75": 184.79999999998836,
            "cv": 6.924004093425212,
            "max": 210.69999999995343
          },
          "change": -0.20402215096283338,
          "low": -3.14777032939776,
          "high": 10.871466044900032
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 184,
            "p25": 172,
            "p75": 189,
            "cv": 5.8751551334550145,
            "max": 200
          },
          "b": {
            "median": 182,
            "p25": 176,
            "p75": 200,
            "cv": 7.146799874295164,
            "max": 220
          },
          "change": -1.0869565217391304,
          "low": -3.260869565217391,
          "high": 8.695652173913043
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
            "median": 75.113,
            "p25": 75.113,
            "p75": 75.113,
            "cv": 3.8320642258974136e-14,
            "max": 75.113
          },
          "change": 8.453897022726624,
          "low": 8.453897022726624,
          "high": 8.453897022726624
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
      "date": "2026-12-13",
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
            "median": 259.29999999998836,
            "p25": 257.6250000000291,
            "p75": 273.2249999999767,
            "cv": 3.1110046454912035,
            "max": 281.60000000009313
          },
          "b": {
            "median": 266.25,
            "p25": 262.64999999993597,
            "p75": 280.9000000000233,
            "cv": 3.404777263220028,
            "max": 285
          },
          "change": 2.6802930968036844,
          "low": 1.3497878904744147,
          "high": 4.204107211688034
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 268,
            "p75": 284,
            "cv": 3.3568363386080824,
            "max": 296
          },
          "b": {
            "median": 276,
            "p25": 276,
            "p75": 292,
            "cv": 3.7102745721667065,
            "max": 304
          },
          "change": 1.4705882352941178,
          "low": 0,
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
            "median": 75.113,
            "p25": 75.113,
            "p75": 75.113,
            "cv": 3.8320642258974136e-14,
            "max": 75.113
          },
          "change": 8.453897022726624,
          "low": 8.453897022726624,
          "high": 8.453897022726624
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
      "date": "2026-12-13",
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
            "median": 258.2499999999418,
            "p25": 257.20000000001164,
            "p75": 260.32499999998254,
            "cv": 0.9132196883787795,
            "max": 263.5999999999767
          },
          "b": {
            "median": 269.9000000000233,
            "p25": 267.875,
            "p75": 273.19999999998254,
            "cv": 1.1904344646382834,
            "max": 278.69999999995343
          },
          "change": 4.511132623459484,
          "low": 3.6011616650270075,
          "high": 5.169409486923418
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 272,
            "p25": 268,
            "p75": 272,
            "cv": 1.2837173322847293,
            "max": 276
          },
          "b": {
            "median": 284,
            "p25": 280,
            "p75": 284,
            "cv": 1.3739730681975721,
            "max": 292
          },
          "change": 4.411764705882353,
          "low": 2.9411764705882355,
          "high": 5.882352941176471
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
            "median": 75.113,
            "p25": 75.113,
            "p75": 75.113,
            "cv": 3.8320642258974136e-14,
            "max": 75.113
          },
          "change": 8.453897022726624,
          "low": 8.453897022726624,
          "high": 8.453897022726624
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
      "date": "2026-12-13",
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
            "median": 48.45000000001164,
            "p25": 44,
            "p75": 50.95000000001164,
            "cv": 10.709341594126244,
            "max": 60.699999999953434
          },
          "b": {
            "median": 57.84999999997672,
            "p25": 52.700000000040745,
            "p75": 60.32500000001164,
            "cv": 9.340277217212973,
            "max": 66.30000000004657
          },
          "change": 19.401444788364948,
          "low": 12.074303405638934,
          "high": 26.625386996945682
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 60,
            "p25": 56,
            "p75": 65,
            "cv": 10.486196837679678,
            "max": 76
          },
          "b": {
            "median": 72,
            "p25": 68,
            "p75": 73,
            "cv": 7.697748419443523,
            "max": 84
          },
          "change": 20,
          "low": 13.333333333333334,
          "high": 20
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
            "median": 75.113,
            "p25": 75.113,
            "p75": 75.113,
            "cv": 3.8320642258974136e-14,
            "max": 75.113
          },
          "change": 8.453897022726624,
          "low": 8.453897022726624,
          "high": 8.453897022726624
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
            "cv": 13.900344254089545,
            "max": 6
          },
          "change": 150,
          "low": 150,
          "high": 150
        }
      ]
    },
    {
      "date": "2026-12-13",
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
            "median": 86.04999999998836,
            "p25": 85.17500000004657,
            "p75": 87.67499999998836,
            "cv": 2.599839525447493,
            "max": 95.30000000004657
          },
          "b": {
            "median": 92.15000000002328,
            "p25": 90.07499999998254,
            "p75": 93.64999999999418,
            "cv": 2.691166479396984,
            "max": 96.80000000004657
          },
          "change": 7.088901801319872,
          "low": 5.0552004648855995,
          "high": 8.192911098253946
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 100,
            "p25": 96,
            "p75": 100,
            "cv": 4.568905091117539,
            "max": 108
          },
          "b": {
            "median": 104,
            "p25": 100,
            "p75": 108,
            "cv": 4.3389203057924055,
            "max": 116
          },
          "change": 4,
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
  "date": "2026-12-13",
  "commit": "f83d887",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 376.728793,
      "cv": 0.8220815859425274,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 467.407034,
      "cv": 1.9869989605700882,
      "files": 8,
      "bytes": 484731
    },
    {
      "tool": "udone-cached",
      "runs": 5,
      "medianMs": 133.256163,
      "cv": 1.049456034905338,
      "files": 8,
      "bytes": 484731
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-13",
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
            "median": 221.15000000002328,
            "p25": 218.89999999999418,
            "p75": 235.64999999993597,
            "cv": 4.425785031278231,
            "max": 243.5
          },
          "b": {
            "median": 233.25,
            "p25": 229.3750000000291,
            "p75": 244.60000000000582,
            "cv": 6.766979122567045,
            "max": 295.30000000004657
          },
          "change": 5.471399502588941,
          "low": -0.7704047026946113,
          "high": 10.717273343888248
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 264,
            "p25": 260,
            "p75": 277,
            "cv": 4.128377869791231,
            "max": 292
          },
          "b": {
            "median": 280,
            "p25": 268,
            "p75": 289,
            "cv": 8.866424260057148,
            "max": 376
          },
          "change": 6.0606060606060606,
          "low": 0,
          "high": 9.109848484848554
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
            "median": 104.526,
            "p25": 104.526,
            "p75": 104.526,
            "cv": 2.7897421316083057e-14,
            "max": 104.526
          },
          "change": 29.363861386138613,
          "low": 29.363861386138613,
          "high": 29.363861386138613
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
      "date": "2026-12-13",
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
            "median": 321.1499999999651,
            "p25": 316.5249999999942,
            "p75": 331.2250000000058,
            "cv": 2.629901025010717,
            "max": 343.5
          },
          "b": {
            "median": 336.45000000001164,
            "p25": 325.57500000004075,
            "p75": 344.89999999993597,
            "cv": 3.1812455016134122,
            "max": 354
          },
          "change": 4.764128911738512,
          "low": 0.9652810213587013,
          "high": 7.426436244739004
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 360,
            "p25": 356,
            "p75": 369,
            "cv": 2.6807950551531023,
            "max": 384
          },
          "b": {
            "median": 374,
            "p25": 367,
            "p75": 381,
            "cv": 2.928946604900087,
            "max": 396
          },
          "change": 3.888888888888889,
          "low": 1.1111111111111112,
          "high": 6.111111111111111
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
            "median": 104.526,
            "p25": 104.526,
            "p75": 104.526,
            "cv": 2.7897421316083057e-14,
            "max": 104.526
          },
          "change": 29.363861386138613,
          "low": 29.363861386138613,
          "high": 29.363861386138613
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
      "date": "2026-12-13",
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
            "median": 317.4000000000233,
            "p25": 314.8500000000058,
            "p75": 321.7249999999767,
            "cv": 1.7455070792076788,
            "max": 334.39999999990687
          },
          "b": {
            "median": 333.25,
            "p25": 330.9750000000058,
            "p75": 336.67500000001746,
            "cv": 1.5504597646989835,
            "max": 345.5999999999767
          },
          "change": 4.993698802764825,
          "low": 3.35538752361824,
          "high": 5.891619407709035
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 360,
            "p25": 356,
            "p75": 365,
            "cv": 2.3199483981401188,
            "max": 384
          },
          "b": {
            "median": 372,
            "p25": 368,
            "p75": 380,
            "cv": 2.463953850680341,
            "max": 400
          },
          "change": 3.3333333333333335,
          "low": 1.1111111111111112,
          "high": 5.555555555555555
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
            "median": 104.526,
            "p25": 104.526,
            "p75": 104.526,
            "cv": 2.7897421316083057e-14,
            "max": 104.526
          },
          "change": 29.363861386138613,
          "low": 29.363861386138613,
          "high": 29.363861386138613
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
      "date": "2026-12-13",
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
            "median": 117.00000000011642,
            "p25": 112.32499999995343,
            "p75": 121.74999999988358,
            "cv": 7.9895542526963474,
            "max": 141.89999999990687
          },
          "b": {
            "median": 118.50000000011642,
            "p25": 116.20000000001164,
            "p75": 123.39999999990687,
            "cv": 6.268972330343593,
            "max": 134.19999999995343
          },
          "change": 1.2820512820500065,
          "low": -2.905982905900414,
          "high": 5.811965811999829
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 156,
            "p25": 148,
            "p75": 165,
            "cv": 8.823926385537572,
            "max": 200
          },
          "b": {
            "median": 160,
            "p25": 152,
            "p75": 164,
            "cv": 5.821746295241344,
            "max": 176
          },
          "change": 2.5641025641025643,
          "low": -3.8461538461538463,
          "high": 6.410256410256411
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
            "median": 104.526,
            "p25": 104.526,
            "p75": 104.526,
            "cv": 2.7897421316083057e-14,
            "max": 104.526
          },
          "change": 29.363861386138613,
          "low": 29.363861386138613,
          "high": 29.363861386138613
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
            "median": 6,
            "p25": 5,
            "p75": 6,
            "cv": 12.5932613055644,
            "max": 6
          },
          "change": 200,
          "low": 150,
          "high": 200
        }
      ]
    },
    {
      "date": "2026-12-13",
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
            "median": 145.30000000004657,
            "p25": 143.9000000001397,
            "p75": 147.5,
            "cv": 3.3767784391543927,
            "max": 164.70000000018626
          },
          "b": {
            "median": 148.89999999990687,
            "p25": 147.57499999989523,
            "p75": 153.7499999999418,
            "cv": 3.3664486419862985,
            "max": 162.10000000009313
          },
          "change": 2.477632484417858,
          "low": 0.6882312456983342,
          "high": 5.058499655866732
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 186,
            "p25": 184,
            "p75": 189,
            "cv": 5.042593576010444,
            "max": 224
          },
          "b": {
            "median": 190,
            "p25": 188,
            "p75": 200,
            "cv": 4.0275119208970835,
            "max": 212
          },
          "change": 2.150537634408602,
          "low": 0,
          "high": 6.451612903225806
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
