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
  "date": "2026-12-16",
  "commit": "5818957",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 213.094236,
      "cv": 3.528286532585963,
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 72.3838315,
      "cv": 1.8776637094377662,
      "files": 8,
      "bytes": 228998
    },
    {
      "tool": "udone-cached",
      "runs": 10,
      "medianMs": 17.104778,
      "cv": 5.223149858910032,
      "files": 8,
      "bytes": 228998
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-16",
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
            "median": 156.55000000001746,
            "p25": 154.05000000003201,
            "p75": 169.15000000002328,
            "cv": 5.3882631944516675,
            "max": 177.29999999998836
          },
          "b": {
            "median": 163.95000000001164,
            "p25": 161.27499999999418,
            "p75": 177.72500000002037,
            "cv": 5.777138962935438,
            "max": 192.5
          },
          "change": 4.726924305329514,
          "low": 3.1938677738738055,
          "high": 7.8585116576268215
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 168,
            "p25": 168,
            "p75": 178,
            "cv": 5.397251994040838,
            "max": 192
          },
          "b": {
            "median": 176,
            "p25": 172,
            "p75": 189,
            "cv": 6.1963829635187215,
            "max": 204
          },
          "change": 4.761904761904762,
          "low": 2.380952380952381,
          "high": 8.333333333333334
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
            "median": 71.431,
            "p25": 71.431,
            "p75": 71.431,
            "cv": 4.0295927566439254e-14,
            "max": 71.431
          },
          "b": {
            "median": 77.331,
            "p25": 77.331,
            "p75": 77.331,
            "cv": 1.8610766717088377e-14,
            "max": 77.331
          },
          "change": 8.259719169548244,
          "low": 8.259719169548244,
          "high": 8.259719169548244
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
      "date": "2026-12-16",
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
            "median": 255.69999999998254,
            "p25": 253.47499999999127,
            "p75": 268.7499999999709,
            "cv": 3.170993226525007,
            "max": 274.5
          },
          "b": {
            "median": 260.8499999999767,
            "p25": 258.5500000000029,
            "p75": 273.6000000000058,
            "cv": 3.075542235362746,
            "max": 280.5999999999767
          },
          "change": 2.014078998824611,
          "low": 0.5084082909839371,
          "high": 3.167774736021265
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 268,
            "p25": 264,
            "p75": 277,
            "cv": 3.2707156280813234,
            "max": 288
          },
          "b": {
            "median": 272,
            "p25": 268,
            "p75": 284,
            "cv": 3.574430486354734,
            "max": 300
          },
          "change": 1.492537313432836,
          "low": -0.746268656716418,
          "high": 2.985074626865672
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
            "median": 71.431,
            "p25": 71.431,
            "p75": 71.431,
            "cv": 4.0295927566439254e-14,
            "max": 71.431
          },
          "b": {
            "median": 77.331,
            "p25": 77.331,
            "p75": 77.331,
            "cv": 1.8610766717088377e-14,
            "max": 77.331
          },
          "change": 8.259719169548244,
          "low": 8.259719169548244,
          "high": 8.259719169548244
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
      "date": "2026-12-16",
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
            "median": 255.39999999990687,
            "p25": 254.1500000000524,
            "p75": 257.57500000001164,
            "cv": 1.1036110439999973,
            "max": 262.5
          },
          "b": {
            "median": 262.20000000001164,
            "p25": 261.375,
            "p75": 264.8499999999476,
            "cv": 1.0735593771445964,
            "max": 268.5
          },
          "change": 2.6624902114750406,
          "low": 2.055599060321113,
          "high": 3.3281127643153123
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 268,
            "p25": 264,
            "p75": 272,
            "cv": 1.9031531325871491,
            "max": 288
          },
          "b": {
            "median": 276,
            "p25": 272,
            "p75": 276,
            "cv": 1.6060532867921034,
            "max": 284
          },
          "change": 2.985074626865672,
          "low": 1.492537313432836,
          "high": 3.7313432835820897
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
            "median": 71.431,
            "p25": 71.431,
            "p75": 71.431,
            "cv": 4.0295927566439254e-14,
            "max": 71.431
          },
          "b": {
            "median": 77.331,
            "p25": 77.331,
            "p75": 77.331,
            "cv": 1.8610766717088377e-14,
            "max": 77.331
          },
          "change": 8.259719169548244,
          "low": 8.259719169548244,
          "high": 8.259719169548244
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
      "date": "2026-12-16",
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
            "median": 37.65000000002328,
            "p25": 33.624999999970896,
            "p75": 41.90000000002328,
            "cv": 14.257220198453437,
            "max": 50
          },
          "b": {
            "median": 42.45000000001164,
            "p25": 41.04999999998836,
            "p75": 46.75000000005821,
            "cv": 9.955126886303974,
            "max": 50.699999999953434
          },
          "change": 12.74900398402494,
          "low": 5.046480743592152,
          "high": 19.654714475326692
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 50,
            "p25": 48,
            "p75": 56,
            "cv": 13.897776361374861,
            "max": 68
          },
          "b": {
            "median": 56,
            "p25": 52,
            "p75": 60,
            "cv": 9.867694787143263,
            "max": 68
          },
          "change": 12,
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
            "median": 71.431,
            "p25": 71.431,
            "p75": 71.431,
            "cv": 4.0295927566439254e-14,
            "max": 71.431
          },
          "b": {
            "median": 77.331,
            "p25": 77.331,
            "p75": 77.331,
            "cv": 1.8610766717088377e-14,
            "max": 77.331
          },
          "change": 8.259719169548244,
          "low": 8.259719169548244,
          "high": 8.259719169548244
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
            "p25": 4,
            "p75": 5,
            "cv": 18.784802371332102,
            "max": 6
          },
          "change": 150,
          "low": 100,
          "high": 150
        }
      ]
    },
    {
      "date": "2026-12-16",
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
            "median": 80.65000000002328,
            "p25": 79.02499999999418,
            "p75": 82.52499999999418,
            "cv": 2.80248336146944,
            "max": 85.90000000002328
          },
          "b": {
            "median": 83.60000000003492,
            "p25": 82.1249999999709,
            "p75": 85.94999999992433,
            "cv": 3.3875132143230156,
            "max": 90.90000000002328
          },
          "change": 3.6577805331813886,
          "low": 1.6738995660688591,
          "high": 5.951642901481935
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 92,
            "p25": 92,
            "p75": 96,
            "cv": 4.1327370613785686,
            "max": 100
          },
          "b": {
            "median": 96,
            "p25": 92,
            "p75": 97,
            "cv": 4.204750518606872,
            "max": 104
          },
          "change": 4.3478260869565215,
          "low": 0,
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
    },
    {
      "date": "2026-12-16",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "changed": true,
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 167.04999999998836,
            "p25": 154.59999999997672,
            "p75": 170.4000000000524,
            "cv": 5.4512364014650965,
            "max": 176
          },
          "b": {
            "median": 128.44999999995343,
            "p25": 127.69999999995343,
            "p75": 129.64999999999418,
            "cv": 2.1113116235315226,
            "max": 137.89999999990687
          },
          "change": -23.10685423528142,
          "low": -24.63334331043661,
          "high": -16.01316970966888
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 180,
            "p25": 168,
            "p75": 184,
            "cv": 5.091905097499454,
            "max": 192
          },
          "b": {
            "median": 144,
            "p25": 136,
            "p75": 144,
            "cv": 3.7215160855434357,
            "max": 156
          },
          "change": -20,
          "low": -22.22222222222222,
          "high": -15.555555555555555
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
            "median": 71.067,
            "p25": 71.067,
            "p75": 71.067,
            "cv": 0,
            "max": 71.067
          },
          "b": {
            "median": 1.591,
            "p25": 1.591,
            "p75": 1.591,
            "cv": 4.240225882893505e-14,
            "max": 1.591
          },
          "change": -97.7612675362686,
          "low": -97.7612675362686,
          "high": -97.7612675362686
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
  "date": "2026-12-16",
  "commit": "5818957",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 293.805592,
      "cv": 3.6943692834707074,
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 137.898744,
      "cv": 4.865824289484471,
      "files": 8,
      "bytes": 393904
    },
    {
      "tool": "udone-cached",
      "runs": 5,
      "medianMs": 122.519459,
      "cv": 1.6179560596489948,
      "files": 8,
      "bytes": 393904
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-16",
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
            "median": 203.65000000002328,
            "p25": 190.3750000000291,
            "p75": 212.14999999999418,
            "cv": 7.627670051763806,
            "max": 251.09999999997672
          },
          "b": {
            "median": 206.35000000003492,
            "p25": 201.04999999998836,
            "p75": 211.67500000004657,
            "cv": 5.239843759879798,
            "max": 232.80000000004657
          },
          "change": 1.325804075625501,
          "low": -3.068990915787253,
          "high": 7.76025042967957
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 234,
            "p25": 223,
            "p75": 248,
            "cv": 7.5406422897276135,
            "max": 292
          },
          "b": {
            "median": 238,
            "p25": 232,
            "p75": 244,
            "cv": 5.731510741580062,
            "max": 280
          },
          "change": 1.7094017094017093,
          "low": -5.128205128205129,
          "high": 5.982905982905983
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
            "median": 83.943,
            "p25": 83.943,
            "p75": 83.943,
            "cv": 0,
            "max": 83.943
          },
          "b": {
            "median": 88.933,
            "p25": 88.933,
            "p75": 88.933,
            "cv": 0,
            "max": 88.933
          },
          "change": 5.944509965095373,
          "low": 5.944509965095373,
          "high": 5.944509965095373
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
      "date": "2026-12-16",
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
            "median": 294.25,
            "p25": 290.625,
            "p75": 298.94999999995343,
            "cv": 2.263938967895822,
            "max": 311.4000000000233
          },
          "b": {
            "median": 292.54999999998836,
            "p25": 290.6499999999651,
            "p75": 300.42500000001746,
            "cv": 2.687895634561113,
            "max": 317.19999999995343
          },
          "change": -0.5777400169963098,
          "low": -1.8525913339036026,
          "high": 1.274426508071368
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 326,
            "p25": 320,
            "p75": 328,
            "cv": 1.9698324725378045,
            "max": 336
          },
          "b": {
            "median": 320,
            "p25": 316,
            "p75": 328,
            "cv": 2.5211107398244255,
            "max": 344
          },
          "change": -1.8404907975460123,
          "low": -3.6809815950920246,
          "high": 0.6134969325153374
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
            "median": 83.943,
            "p25": 83.943,
            "p75": 83.943,
            "cv": 0,
            "max": 83.943
          },
          "b": {
            "median": 88.933,
            "p25": 88.933,
            "p75": 88.933,
            "cv": 0,
            "max": 88.933
          },
          "change": 5.944509965095373,
          "low": 5.944509965095373,
          "high": 5.944509965095373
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
      "date": "2026-12-16",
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
            "median": 290.2499999999418,
            "p25": 288.7250000000058,
            "p75": 293.8500000000058,
            "cv": 2.063826240180538,
            "max": 307.4000000000233
          },
          "b": {
            "median": 300.25,
            "p25": 294.0999999999767,
            "p75": 302.2500000000582,
            "cv": 2.3539020138957407,
            "max": 316.89999999990687
          },
          "change": 3.4453057709079116,
          "low": 1.4470284237969653,
          "high": 4.13436692506593
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 316,
            "p25": 316,
            "p75": 324,
            "cv": 2.2941573387056176,
            "max": 340
          },
          "b": {
            "median": 324,
            "p25": 320,
            "p75": 329,
            "cv": 2.714607627637546,
            "max": 348
          },
          "change": 2.5316455696202533,
          "low": 0.6329113924050633,
          "high": 3.7974683544303796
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
            "median": 83.943,
            "p25": 83.943,
            "p75": 83.943,
            "cv": 0,
            "max": 83.943
          },
          "b": {
            "median": 88.933,
            "p25": 88.933,
            "p75": 88.933,
            "cv": 0,
            "max": 88.933
          },
          "change": 5.944509965095373,
          "low": 5.944509965095373,
          "high": 5.944509965095373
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
      "date": "2026-12-16",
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
            "median": 75.84999999997672,
            "p25": 70.47500000000582,
            "p75": 81.47500000003492,
            "cv": 8.449890545962043,
            "max": 85.59999999997672
          },
          "b": {
            "median": 77.14999999996508,
            "p25": 74.02499999999418,
            "p75": 85.04999999995925,
            "cv": 9.069906151652113,
            "max": 93.59999999997672
          },
          "change": 1.7139090309673797,
          "low": -6.064601186370091,
          "high": 12.524719841796857
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 108,
            "p25": 103,
            "p75": 112,
            "cv": 5.881111385465763,
            "max": 120
          },
          "b": {
            "median": 108,
            "p25": 104,
            "p75": 117,
            "cv": 7.952595461203519,
            "max": 128
          },
          "change": 0,
          "low": -3.7037037037037037,
          "high": 7.407407407407407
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
            "median": 83.943,
            "p25": 83.943,
            "p75": 83.943,
            "cv": 0,
            "max": 83.943
          },
          "b": {
            "median": 88.933,
            "p25": 88.933,
            "p75": 88.933,
            "cv": 0,
            "max": 88.933
          },
          "change": 5.944509965095373,
          "low": 5.944509965095373,
          "high": 5.944509965095373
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
            "median": 4,
            "p25": 4,
            "p75": 5,
            "cv": 18.55231342655948,
            "max": 6
          },
          "change": 100,
          "low": 100,
          "high": 150
        }
      ]
    },
    {
      "date": "2026-12-16",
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
            "median": 117.79999999998836,
            "p25": 113.52499999993597,
            "p75": 122.30000000007567,
            "cv": 4.3754377117606955,
            "max": 127.59999999997672
          },
          "b": {
            "median": 115.20000000001164,
            "p25": 113.39999999999418,
            "p75": 122.67499999998836,
            "cv": 5.584193788948883,
            "max": 131.90000000002328
          },
          "change": -2.207130730031387,
          "low": -6.027164685939797,
          "high": 3.480475382033387
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 148,
            "p25": 147,
            "p75": 153,
            "cv": 5.218262310050193,
            "max": 168
          },
          "b": {
            "median": 146,
            "p25": 144,
            "p75": 156,
            "cv": 5.643784382936379,
            "max": 168
          },
          "change": -1.3513513513513513,
          "low": -5.405405405405405,
          "high": 5.405405405405405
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
    },
    {
      "date": "2026-12-16",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "changed": true,
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 195.20000000001164,
            "p25": 187.82500000001164,
            "p75": 200.89999999996508,
            "cv": 4.787749700758612,
            "max": 219.30000000004657
          },
          "b": {
            "median": 165.70000000001164,
            "p25": 162.2750000000524,
            "p75": 169.17499999995925,
            "cv": 3.4734648061179656,
            "max": 177.19999999995343
          },
          "change": -15.112704918031886,
          "low": -18.468878073791608,
          "high": -11.09118852457161
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 220,
            "p25": 216,
            "p75": 228,
            "cv": 4.887350161556988,
            "max": 252
          },
          "b": {
            "median": 196,
            "p25": 192,
            "p75": 201,
            "cv": 4.057479385096075,
            "max": 212
          },
          "change": -10.909090909090908,
          "low": -14.545454545454545,
          "high": -8.181818181818182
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
            "median": 83.582,
            "p25": 83.582,
            "p75": 83.582,
            "cv": 5.2331946959002545e-14,
            "max": 83.582
          },
          "b": {
            "median": 13.195,
            "p25": 13.195,
            "p75": 13.195,
            "cv": 2.7624155555938792e-14,
            "max": 13.195
          },
          "change": -84.21310808547295,
          "low": -84.21310808547295,
          "high": -84.21310808547295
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
