// Generated from the -json output of bench/build; see the Benchmarks page.

/** The lowest and highest of a number across the replicas it is the median of. */
export type Span = readonly [number, number];

/**
 * The ranges of the numbers of T across the replicas they are the medians
 * of: under the number's key with Range added, when the replicas differ.
 */
export type Ranges<T> = {
  readonly [K in keyof T as NonNullable<T[K]> extends number ? `${K & string}Range` : never]?: Span;
};

/**
 * One of the runners a report was combined from (bench/combine): each number
 * is the median of theirs, and a key ending in Range holds their [min, max].
 */
export interface Replica {
  readonly replica: number;
  readonly run: number;
  readonly attempt: number;
  readonly runner?: string;
  readonly cpu?: string;
}

interface StatsValues {
  readonly median: number;
  readonly p25: number;
  readonly p75: number;
  readonly cv: number;
  readonly max: number;
}

export type Stats = StatsValues & Ranges<StatsValues>;

interface MetricValues {
  readonly name: string;
  readonly unit: string;
  readonly a: Stats;
  readonly b: Stats;
  readonly change: number;
  readonly low: number;
  readonly high: number;
}

export type Metric = MetricValues & Ranges<MetricValues>;

interface PageLoadValues {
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

export type PageLoad = PageLoadValues & Ranges<PageLoadValues>;

interface BuildValues {
  readonly tool: string;
  readonly runs: number;
  readonly medianMs: number;
  readonly cv: number;
  readonly files: number;
  readonly bytes: number;
}

export type Build = BuildValues & Ranges<BuildValues>;

interface BuildReportValues {
  readonly date: string;
  readonly commit: string;
  readonly machine: string;
  readonly modules?: number;
  readonly builds: readonly Build[];
  readonly pageLoads: readonly PageLoad[];
  readonly versions: readonly string[];
  readonly replicas?: readonly Replica[];
}

export type BuildReport = BuildReportValues & Ranges<BuildReportValues>;

export const build: BuildReport = {
  "date": "2026-12-17",
  "commit": "28e8e6f",
  "machine": "linux/amd64, 4 cpus",
  "modules": 0,
  "builds": [
    {
      "tool": "vite",
      "runs": 10,
      "medianMs": 231.1184065,
      "medianMsRange": [
        173.59246000000002,
        271.30240249999997
      ],
      "cv": 1.8008934336102573,
      "cvRange": [
        1.3309784741586705,
        2.435140346281871
      ],
      "files": 3,
      "bytes": 219695
    },
    {
      "tool": "udone",
      "runs": 10,
      "medianMs": 78.262989,
      "medianMsRange": [
        62.994935,
        93.5372115
      ],
      "cv": 1.917992147301217,
      "cvRange": [
        1.1280958203880649,
        2.6510466681897413
      ],
      "files": 7,
      "bytes": 228312
    },
    {
      "tool": "udone-cached",
      "runs": 10,
      "medianMs": 15.7687915,
      "medianMsRange": [
        15.334340000000001,
        20.8193765
      ],
      "cv": 3.374825395215839,
      "cvRange": [
        1.3543412756618767,
        7.514781296990595
      ],
      "files": 7,
      "bytes": 228312
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-17",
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
            "median": 155.55000000001746,
            "medianRange": [
              153,
              162.90000000002328
            ],
            "p25": 152.82499999998254,
            "p25Range": [
              150.5750000000262,
              161.09999999997672
            ],
            "p75": 169.37499999998545,
            "p75Range": [
              165.42500000001746,
              174.4749999999476
            ],
            "cv": 5.131367268654977,
            "cvRange": [
              4.764025042395992,
              5.518543700919165
            ],
            "max": 176.59999999997672,
            "maxRange": [
              169.70000000001164,
              187
            ]
          },
          "b": {
            "median": 171.39999999996508,
            "medianRange": [
              159.44999999998254,
              173.5
            ],
            "p25": 160.25,
            "p25Range": [
              155.9499999999971,
              167.45000000001164
            ],
            "p75": 177.72500000000582,
            "p75Range": [
              173.5000000000291,
              185.92500000001746
            ],
            "cv": 5.558138113740824,
            "cvRange": [
              5.507193144511333,
              5.619036122390634
            ],
            "max": 186.19999999995343,
            "maxRange": [
              180.80000000004657,
              193.29999999993015
            ]
          },
          "change": 5.217925107391392,
          "changeRange": [
            4.215686274498391,
            11.539697846339134
          ],
          "low": 3.1307550644777136,
          "lowRange": [
            2.3529411764363486,
            3.27868852459307
          ],
          "high": 13.20261437913062,
          "highRange": [
            11.847759361598408,
            14.207650273244901
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 170,
            "medianRange": [
              166,
              176
            ],
            "p25": 164,
            "p25Range": [
              163,
              172
            ],
            "p75": 181,
            "p75Range": [
              176,
              188
            ],
            "cv": 5.566215258020372,
            "cvRange": [
              5.076855186651418,
              5.973380938686996
            ],
            "max": 192,
            "maxRange": [
              188,
              204
            ]
          },
          "b": {
            "median": 184,
            "medianRange": [
              172,
              186
            ],
            "p25": 172,
            "p25Range": [
              167,
              180
            ],
            "p75": 192,
            "p75Range": [
              184,
              200
            ],
            "cv": 5.808684667652027,
            "cvRange": [
              5.626007795495498,
              6.001572516709571
            ],
            "max": 200,
            "maxRange": [
              196,
              208
            ]
          },
          "change": 4.545454545454546,
          "changeRange": [
            3.6144578313253013,
            9.411764705882353
          ],
          "low": 2.272727272727273,
          "lowRange": [
            1.2048192771084338,
            2.3529411764705883
          ],
          "high": 11.79411764705893,
          "highRange": [
            9.63855421686747,
            12.5
          ]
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
            "median": 77.221,
            "p25": 77.221,
            "p75": 77.221,
            "cv": 0,
            "max": 77.221
          },
          "change": 8.105724405370227,
          "low": 8.105724405370227,
          "high": 8.105724405370227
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
      "date": "2026-12-17",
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
            "median": 254.39999999999418,
            "medianRange": [
              251.19999999998254,
              259.7499999999418
            ],
            "p25": 251.97500000000582,
            "p25Range": [
              249.20000000001164,
              257.3750000000291
            ],
            "p75": 268.79999999998836,
            "p75Range": [
              254.82499999998254,
              275
            ],
            "cv": 3.3162400100741225,
            "cvRange": [
              3.0020165884555343,
              3.5120575537259318
            ],
            "max": 272.5999999999767,
            "maxRange": [
              270,
              285.9000000000233
            ]
          },
          "b": {
            "median": 258.80000000004657,
            "medianRange": [
              257,
              271.45000000001164
            ],
            "p25": 257.6000000000204,
            "p25Range": [
              254.4250000000029,
              263.4999999999709
            ],
            "p75": 271.2250000000204,
            "p75Range": [
              262.04999999998836,
              283.57499999998254
            ],
            "cv": 3.319578922883443,
            "cvRange": [
              3.1015472689439676,
              3.752240733023823
            ],
            "max": 281,
            "maxRange": [
              277.4000000000233,
              288.30000000004657
            ]
          },
          "change": 2.3089171974593414,
          "changeRange": [
            1.729559748448305,
            4.504331087612116
          ],
          "low": 0.8272377285513017,
          "lowRange": [
            -2.9481132075472374,
            1.5525477707100137
          ],
          "high": 5.056727707023003,
          "highRange": [
            2.397798742152148,
            9.06641000962275
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 268,
            "medianRange": [
              264,
              272
            ],
            "p25": 260,
            "p25Range": [
              260,
              268
            ],
            "p75": 281,
            "p75Range": [
              269,
              288
            ],
            "cv": 3.5807513324731945,
            "cvRange": [
              2.9709698783175686,
              3.8684486783322085
            ],
            "max": 292,
            "maxRange": [
              280,
              300
            ]
          },
          "b": {
            "median": 272,
            "medianRange": [
              268,
              286
            ],
            "p25": 268,
            "p25Range": [
              264,
              276
            ],
            "p75": 280,
            "p75Range": [
              276,
              296
            ],
            "cv": 3.697185935617359,
            "cvRange": [
              3.2237156410832988,
              4.1396331946309335
            ],
            "max": 296,
            "maxRange": [
              296,
              308
            ]
          },
          "change": 1.5151515151515151,
          "changeRange": [
            1.492537313432836,
            5.147058823529412
          ],
          "low": 0,
          "lowRange": [
            -1.492537313432836,
            0.7352941176470589
          ],
          "high": 5.303030303030303,
          "highRange": [
            2.985074626865672,
            8.823529411764707
          ]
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
            "median": 77.221,
            "p25": 77.221,
            "p75": 77.221,
            "cv": 0,
            "max": 77.221
          },
          "change": 8.105724405370227,
          "low": 8.105724405370227,
          "high": 8.105724405370227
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
      "date": "2026-12-17",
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
            "median": 253.29999999998836,
            "medianRange": [
              251.14999999996508,
              258.0999999999767
            ],
            "p25": 252.02499999996508,
            "p25Range": [
              250.17499999995925,
              256.7499999999418
            ],
            "p75": 255.57499999992433,
            "p75Range": [
              252.10000000000582,
              260.2749999999651
            ],
            "cv": 0.9432778845826268,
            "cvRange": [
              0.8761443681341694,
              1.1512141362961732
            ],
            "max": 260.70000000006985,
            "maxRange": [
              259.29999999993015,
              267.29999999993015
            ]
          },
          "b": {
            "median": 262.30000000004657,
            "medianRange": [
              259.04999999998836,
              270.25
            ],
            "p25": 259.9000000000233,
            "p25Range": [
              257.20000000006985,
              267.45000000001164
            ],
            "p75": 263.82499999995343,
            "p75Range": [
              260.39999999993597,
              271.6499999999942
            ],
            "cv": 1.2123798052302506,
            "cvRange": [
              0.9694122857244051,
              1.5317307717734947
            ],
            "max": 270.19999999995343,
            "maxRange": [
              266.5,
              283.80000000004657
            ]
          },
          "change": 3.5530990920089307,
          "changeRange": [
            3.1455305594363456,
            4.707477721822697
          ],
          "low": 2.9016975918023142,
          "lowRange": [
            2.767270555460982,
            3.835722588153497
          ],
          "high": 4.066324516402306,
          "highRange": [
            3.503882142165156,
            5.191786129394707
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 264,
            "medianRange": [
              264,
              272
            ],
            "p25": 260,
            "p25Range": [
              260,
              268
            ],
            "p75": 268,
            "p75Range": [
              265,
              273
            ],
            "cv": 1.3884752145271944,
            "cvRange": [
              1.3077871934326126,
              1.711288059752191
            ],
            "max": 280,
            "maxRange": [
              272,
              280
            ]
          },
          "b": {
            "median": 272,
            "medianRange": [
              268,
              284
            ],
            "p25": 268,
            "p25Range": [
              268,
              280
            ],
            "p75": 273,
            "p75Range": [
              272,
              288
            ],
            "cv": 1.705067968905438,
            "cvRange": [
              1.3517349662927372,
              2.1632328106712806
            ],
            "max": 284,
            "maxRange": [
              284,
              300
            ]
          },
          "change": 3.0303030303030303,
          "changeRange": [
            1.5151515151515151,
            4.411764705882353
          ],
          "low": 1.5151515151515151,
          "lowRange": [
            1.5151515151515151,
            2.9411764705882355
          ],
          "high": 3.787878787878788,
          "highRange": [
            3.0303030303030303,
            5.882352941176471
          ]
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
            "median": 77.221,
            "p25": 77.221,
            "p75": 77.221,
            "cv": 0,
            "max": 77.221
          },
          "change": 8.105724405370227,
          "low": 8.105724405370227,
          "high": 8.105724405370227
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
      "date": "2026-12-17",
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
            "median": 40.00000000005821,
            "medianRange": [
              34.65000000002328,
              49.90000000002328
            ],
            "p25": 37.27500000002328,
            "p25Range": [
              32.200000000040745,
              47.27500000002328
            ],
            "p75": 42.69999999998254,
            "p75Range": [
              37.09999999997672,
              54.97499999991851
            ],
            "cv": 9.335013742441769,
            "cvRange": [
              8.854640449747288,
              9.981831333226122
            ],
            "max": 46.199999999953434,
            "maxRange": [
              41.800000000046566,
              59.89999999990687
            ]
          },
          "b": {
            "median": 45.95000000001164,
            "medianRange": [
              40.45000000001164,
              56.90000000008149
            ],
            "p25": 42.825000000040745,
            "p25Range": [
              38.125000000029104,
              52.574999999953434
            ],
            "p75": 48.12500000008731,
            "p75Range": [
              42.95000000001164,
              60.924999999959255
            ],
            "cv": 9.698005196000295,
            "cvRange": [
              8.577803518737403,
              9.75950974937415
            ],
            "max": 55,
            "maxRange": [
              49.5,
              68.80000000004657
            ]
          },
          "change": 14.874999999861938,
          "changeRange": [
            14.028056112334552,
            16.738816738771895
          ],
          "low": 8.375000000071486,
          "lowRange": [
            7.913326653326835,
            9.812409812470413
          ],
          "high": 22.222222222408874,
          "highRange": [
            18.63727454918282,
            22.75312500004621
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 52,
            "medianRange": [
              46,
              64
            ],
            "p25": 48,
            "p25Range": [
              44,
              60
            ],
            "p75": 56,
            "p75Range": [
              48,
              72
            ],
            "cv": 10.099891099755427,
            "cvRange": [
              8.92744096845819,
              10.293121590844295
            ],
            "max": 60,
            "maxRange": [
              56,
              76
            ]
          },
          "b": {
            "median": 58,
            "medianRange": [
              52,
              72
            ],
            "p25": 56,
            "p25Range": [
              48,
              68
            ],
            "p75": 61,
            "p75Range": [
              56,
              76
            ],
            "cv": 8.885134751868002,
            "cvRange": [
              8.543792198188205,
              10.80181805768875
            ],
            "max": 68,
            "maxRange": [
              64,
              84
            ]
          },
          "change": 12.5,
          "changeRange": [
            11.538461538461538,
            13.043478260869565
          ],
          "low": 3.125,
          "lowRange": [
            0,
            8.695652173913043
          ],
          "high": 19.23076923076923,
          "highRange": [
            18.75,
            26.08695652173913
          ]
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
            "median": 77.221,
            "p25": 77.221,
            "p75": 77.221,
            "cv": 0,
            "max": 77.221
          },
          "change": 8.105724405370227,
          "low": 8.105724405370227,
          "high": 8.105724405370227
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
            "medianRange": [
              4,
              5
            ],
            "p25": 4.75,
            "p25Range": [
              3,
              5
            ],
            "p75": 5,
            "p75Range": [
              4.25,
              6
            ],
            "cv": 15.91703342886718,
            "cvRange": [
              13.316580723626462,
              24.28945806561974
            ],
            "max": 6
          },
          "change": 150,
          "changeRange": [
            100,
            150
          ],
          "low": 150,
          "lowRange": [
            75,
            150
          ],
          "high": 150,
          "highRange": [
            100,
            200
          ]
        }
      ]
    },
    {
      "date": "2026-12-17",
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
            "median": 78.79999999998836,
            "medianRange": [
              77.69999999995343,
              86.64999999996508
            ],
            "p25": 77.375,
            "p25Range": [
              76.57499999998254,
              85.27499999996508
            ],
            "p75": 79.77499999996508,
            "p75Range": [
              79.14999999999418,
              87.69999999998254
            ],
            "cv": 2.7956985604078675,
            "cvRange": [
              2.3811534408918322,
              3.0005084006206317
            ],
            "max": 87.5,
            "maxRange": [
              83.59999999997672,
              94.09999999997672
            ]
          },
          "b": {
            "median": 81.29999999993015,
            "medianRange": [
              80.44999999995343,
              90.75
            ],
            "p25": 80.47499999997672,
            "p25Range": [
              78.97500000000582,
              88.47500000000582
            ],
            "p75": 82.40000000002328,
            "p75Range": [
              82.34999999994761,
              91.67500000001746
            ],
            "cv": 2.9853144413180557,
            "cvRange": [
              2.202325205959323,
              4.417862097802053
            ],
            "max": 93.90000000002328,
            "maxRange": [
              88.90000000002328,
              101
            ]
          },
          "change": 4.633204633177445,
          "changeRange": [
            2.093908629397613,
            4.731679169113188
          ],
          "low": 3.2313906521035136,
          "lowRange": [
            0.6345177664975556,
            3.9897039898262423
          ],
          "high": 5.82804385464351,
          "highRange": [
            3.9340101521832773,
            5.98455598466445
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 88,
            "medianRange": [
              88,
              98
            ],
            "p25": 88,
            "p25Range": [
              84,
              96
            ],
            "p75": 92,
            "p75Range": [
              92,
              100
            ],
            "cv": 4.7231731778442265,
            "cvRange": [
              4.143645846061943,
              5.046960872779888
            ],
            "max": 96,
            "maxRange": [
              96,
              112
            ]
          },
          "b": {
            "median": 92,
            "medianRange": [
              92,
              104
            ],
            "p25": 92,
            "p25Range": [
              88,
              100
            ],
            "p75": 96,
            "p75Range": [
              92,
              104
            ],
            "cv": 3.591652605952389,
            "cvRange": [
              3.469187418220664,
              4.436789123769824
            ],
            "max": 108,
            "maxRange": [
              100,
              108
            ]
          },
          "change": 4.545454545454546,
          "changeRange": [
            4.545454545454546,
            6.122448979591836
          ],
          "low": 0,
          "high": 8.16326530612245,
          "highRange": [
            4.545454545454546,
            9.090909090909092
          ]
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
      "date": "2026-12-17",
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
            "median": 164.59999999997672,
            "medianRange": [
              151.09999999997672,
              171.64999999996508
            ],
            "p25": 151.39999999999418,
            "p25Range": [
              149.45000000001164,
              158.7750000000524
            ],
            "p75": 168.6250000000582,
            "p75Range": [
              165.22499999997672,
              173.54999999998836
            ],
            "cv": 5.416807032690894,
            "cvRange": [
              4.885973957969832,
              5.446358032807553
            ],
            "max": 172.79999999993015,
            "maxRange": [
              172.40000000002328,
              176.69999999995343
            ]
          },
          "b": {
            "median": 125.90000000002328,
            "medianRange": [
              125.84999999997672,
              131.29999999998836
            ],
            "p25": 124.99999999994179,
            "p25Range": [
              123.85000000003492,
              129.19999999995343
            ],
            "p75": 127.625,
            "p75Range": [
              127.1249999999709,
              133.17499999998836
            ],
            "cv": 1.7723127129959373,
            "cvRange": [
              1.7340115978380788,
              2.104042691631516
            ],
            "max": 131.5,
            "maxRange": [
              130.40000000002328,
              138.30000000004657
            ]
          },
          "change": -23.50713661519658,
          "changeRange": [
            -23.511543134847454,
            -16.710787557911246
          ],
          "low": -24.66585662213892,
          "lowRange": [
            -24.817943489650677,
            -17.737425546028426
          ],
          "high": -16.464155528577617,
          "highRange": [
            -19.02126420042524,
            -15.883520847161119
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 174,
            "medianRange": [
              164,
              184
            ],
            "p25": 163,
            "p25Range": [
              160,
              175
            ],
            "p75": 180,
            "p75Range": [
              177,
              188
            ],
            "cv": 5.401454817351201,
            "cvRange": [
              4.982948614614905,
              5.715143041621082
            ],
            "max": 188,
            "maxRange": [
              188,
              196
            ]
          },
          "b": {
            "median": 140,
            "medianRange": [
              140,
              144
            ],
            "p25": 136,
            "p25Range": [
              136,
              144
            ],
            "p75": 144,
            "p75Range": [
              141,
              148
            ],
            "cv": 2.996204009399627,
            "cvRange": [
              2.8436567669537633,
              3.267466488140745
            ],
            "max": 148,
            "maxRange": [
              144,
              156
            ]
          },
          "change": -19.54022988505747,
          "changeRange": [
            -21.73913043478261,
            -14.634146341463415
          ],
          "low": -22.988505747126435,
          "lowRange": [
            -23.91304347826087,
            -19.51219512195122
          ],
          "high": -16.091954022988507,
          "highRange": [
            -17.391304347826086,
            -12.195121951219512
          ]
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
            "median": 1.481,
            "p25": 1.481,
            "p75": 1.481,
            "cv": 7.591941683191047e-14,
            "max": 1.481
          },
          "change": -97.91605105041721,
          "low": -97.91605105041721,
          "high": -97.91605105041721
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "encoding": "br",
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 152.70000000001164,
            "medianRange": [
              150.04999999998836,
              157.94999999995343
            ],
            "p25": 148.42499999998836,
            "p25Range": [
              148,
              154.70000000004075
            ],
            "p75": 165.02500000002328,
            "p75Range": [
              154.3749999999418,
              172.40000000002328
            ],
            "cv": 5.780063729105862,
            "cvRange": [
              5.07170081297472,
              5.8495271696668825
            ],
            "max": 173.90000000002328,
            "maxRange": [
              170.09999999997672,
              179.20000000006985
            ]
          },
          "b": {
            "median": 159.15000000002328,
            "medianRange": [
              155.45000000001164,
              166.20000000006985
            ],
            "p25": 156.47500000000582,
            "p25Range": [
              152.6500000000524,
              162.20000000004075
            ],
            "p75": 173.42500000004657,
            "p75Range": [
              169.35000000003492,
              178.67499999998836
            ],
            "cv": 5.579599578098652,
            "cvRange": [
              5.40677788428235,
              5.645387965505177
            ],
            "max": 180.5,
            "maxRange": [
              177.40000000002328,
              185.69999999995343
            ]
          },
          "change": 5.2231718899138,
          "changeRange": [
            1.8009168303862413,
            6.064645118317648
          ],
          "low": 0.4415954416760938,
          "lowRange": [
            -5.500982318286901,
            4.698433855335353
          ],
          "high": 10.542101931009409,
          "highRange": [
            8.711525867780141,
            13.82872375878695
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 168,
            "medianRange": [
              164,
              172
            ],
            "p25": 160,
            "p25Range": [
              160,
              168
            ],
            "p75": 176,
            "p75Range": [
              168,
              184
            ],
            "cv": 5.3817067816040245,
            "cvRange": [
              4.795791865086451,
              5.922101945009778
            ],
            "max": 188,
            "maxRange": [
              180,
              196
            ]
          },
          "b": {
            "median": 172,
            "medianRange": [
              168,
              180
            ],
            "p25": 168,
            "p25Range": [
              164,
              176
            ],
            "p75": 185,
            "p75Range": [
              180,
              192
            ],
            "cv": 5.856427942315078,
            "cvRange": [
              5.458223548686859,
              6.216448932859423
            ],
            "max": 196,
            "maxRange": [
              196,
              200
            ]
          },
          "change": 4.651162790697675,
          "changeRange": [
            0,
            4.878048780487805
          ],
          "low": -1.1627906976744187,
          "lowRange": [
            -2.380952380952381,
            2.4390243902439024
          ],
          "high": 9.30232558139535,
          "highRange": [
            7.142857142857143,
            9.75609756097561
          ]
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
            "median": 59.445,
            "p25": 59.445,
            "p75": 59.445,
            "cv": 1.2105216595164954e-14,
            "max": 59.445
          },
          "b": {
            "median": 64.575,
            "p25": 64.575,
            "p75": 64.575,
            "cv": 2.2287095640714857e-14,
            "max": 64.575
          },
          "change": 8.629825889477672,
          "low": 8.629825889477672,
          "high": 8.629825889477672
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 100,
      "mbps": 20,
      "encoding": "br",
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 250.79999999993015,
            "medianRange": [
              246.45000000001164,
              256.20000000006985
            ],
            "p25": 248.2499999999709,
            "p25Range": [
              244.40000000002328,
              253.14999999990687
            ],
            "p75": 261.6499999999942,
            "p75Range": [
              259.2749999999942,
              264.42500000001746
            ],
            "cv": 3.396489011960249,
            "cvRange": [
              2.5695973361414017,
              3.4581767825884855
            ],
            "max": 269.80000000004657,
            "maxRange": [
              264.4000000000233,
              272.89999999990687
            ]
          },
          "b": {
            "median": 257.4000000000233,
            "medianRange": [
              252.20000000001164,
              261.5
            ],
            "p25": 253.3499999999476,
            "p25Range": [
              249.375,
              259.6500000000233
            ],
            "p75": 270.8750000000582,
            "p75Range": [
              266.70000000001164,
              275.20000000006985
            ],
            "cv": 3.3944871780985744,
            "cvRange": [
              3.368874623331001,
              3.621563033027116
            ],
            "max": 277.80000000004657,
            "maxRange": [
              277.70000000006985,
              287.80000000004657
            ]
          },
          "change": 2.333130452424317,
          "changeRange": [
            2.0686963309635855,
            2.631578947406288
          ],
          "low": -1.1363636363546694,
          "lowRange": [
            -3.003651856346358,
            1.580796252899706
          ],
          "high": 5.741626794222838,
          "highRange": [
            3.4738485557784706,
            7.689186447536027
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 264,
            "medianRange": [
              264,
              268
            ],
            "p25": 260,
            "p25Range": [
              260,
              264
            ],
            "p75": 272,
            "p75Range": [
              269,
              276
            ],
            "cv": 2.975569374290345,
            "cvRange": [
              2.5748783813543965,
              3.3356279316020485
            ],
            "max": 284,
            "maxRange": [
              280,
              288
            ]
          },
          "b": {
            "median": 270,
            "medianRange": [
              268,
              276
            ],
            "p25": 264,
            "p25Range": [
              260,
              272
            ],
            "p75": 281,
            "p75Range": [
              277,
              288
            ],
            "cv": 3.6788602349716477,
            "cvRange": [
              3.5543188574181976,
              3.9065451107788483
            ],
            "max": 292,
            "maxRange": [
              292,
              304
            ]
          },
          "change": 2.272727272727273,
          "changeRange": [
            1.5151515151515151,
            2.985074626865672
          ],
          "low": 0,
          "lowRange": [
            -1.5151515151515151,
            1.492537313432836
          ],
          "high": 4.477611940298507,
          "highRange": [
            3.0303030303030303,
            4.545454545454546
          ]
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
            "median": 59.445,
            "p25": 59.445,
            "p75": 59.445,
            "cv": 1.2105216595164954e-14,
            "max": 59.445
          },
          "b": {
            "median": 64.575,
            "p25": 64.575,
            "p75": 64.575,
            "cv": 2.2287095640714857e-14,
            "max": 64.575
          },
          "change": 8.629825889477672,
          "low": 8.629825889477672,
          "high": 8.629825889477672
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "http/1.1",
      "rttMs": 100,
      "mbps": 20,
      "encoding": "br",
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 250.20000000001164,
            "medianRange": [
              245.29999999998836,
              255.5
            ],
            "p25": 248.09999999997672,
            "p25Range": [
              244.7499999999709,
              253.67499999998836
            ],
            "p75": 251.54999999998836,
            "p75Range": [
              247.22499999997672,
              256.6250000000582
            ],
            "cv": 1.1503668509036313,
            "cvRange": [
              0.9282454406241626,
              1.5242962110106708
            ],
            "max": 261.5999999999767,
            "maxRange": [
              260.60000000009313,
              265.69999999995343
            ]
          },
          "b": {
            "median": 259.3500000000349,
            "medianRange": [
              253.15000000002328,
              267.44999999995343
            ],
            "p25": 258.0999999999476,
            "p25Range": [
              251.90000000002328,
              264.94999999995343
            ],
            "p75": 260.69999999998254,
            "p75Range": [
              254.60000000000582,
              269.07500000001164
            ],
            "cv": 0.9545528381654772,
            "cvRange": [
              0.8447065413969198,
              1.3622213444471432
            ],
            "max": 264.20000000006985,
            "maxRange": [
              259.5999999999767,
              278.69999999995343
            ]
          },
          "change": 3.6570743405367137,
          "changeRange": [
            3.200163065648307,
            4.6771037181813835
          ],
          "low": 3.2773780975259013,
          "lowRange": [
            2.8944150020289663,
            4.070450097902034
          ],
          "high": 4.256594724229731,
          "highRange": [
            3.5670607419493967,
            5.2837573385062955
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 264,
            "medianRange": [
              260,
              268
            ],
            "p25": 260,
            "p25Range": [
              256,
              264
            ],
            "p75": 264,
            "p75Range": [
              264,
              269
            ],
            "cv": 1.655331089657413,
            "cvRange": [
              1.500830454512439,
              2.584564574170868
            ],
            "max": 280,
            "maxRange": [
              272,
              284
            ]
          },
          "b": {
            "median": 268,
            "medianRange": [
              264,
              280
            ],
            "p25": 268,
            "p25Range": [
              260,
              276
            ],
            "p75": 272,
            "p75Range": [
              265,
              281
            ],
            "cv": 1.6455181495374804,
            "cvRange": [
              1.3873745474923114,
              1.7916501194664765
            ],
            "max": 276,
            "maxRange": [
              276,
              292
            ]
          },
          "change": 1.5384615384615385,
          "changeRange": [
            1.5151515151515151,
            4.477611940298507
          ],
          "low": 1.5151515151515151,
          "lowRange": [
            0,
            2.985074626865672
          ],
          "high": 3.787878787878788,
          "highRange": [
            3.076923076923077,
            5.223880597014926
          ]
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
            "median": 59.445,
            "p25": 59.445,
            "p75": 59.445,
            "cv": 1.2105216595164954e-14,
            "max": 59.445
          },
          "b": {
            "median": 64.575,
            "p25": 64.575,
            "p75": 64.575,
            "cv": 2.2287095640714857e-14,
            "max": 64.575
          },
          "change": 8.629825889477672,
          "low": 8.629825889477672,
          "high": 8.629825889477672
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 0,
      "mbps": 0,
      "encoding": "br",
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 40.300000000046566,
            "medianRange": [
              33.649999999965075,
              50.5
            ],
            "p25": 37.800000000046566,
            "p25Range": [
              31.624999999970896,
              46.975000000034925
            ],
            "p75": 42.55000000001746,
            "p75Range": [
              35.225000000034925,
              54.39999999990687
            ],
            "cv": 11.631375744668311,
            "cvRange": [
              9.419316069115533,
              11.996624079202169
            ],
            "max": 49.800000000046566,
            "maxRange": [
              41.09999999997672,
              64.19999999995343
            ]
          },
          "b": {
            "median": 45.20000000012806,
            "medianRange": [
              39.699999999953434,
              56.999999999883585
            ],
            "p25": 43.125,
            "p25Range": [
              36.624999999970896,
              54.07500000012806
            ],
            "p75": 49.149999999965075,
            "p75Range": [
              43.42500000001746,
              59.92499999998836
            ],
            "cv": 11.274512516931422,
            "cvRange": [
              7.787126433858402,
              19.563785427930988
            ],
            "max": 66.80000000004657,
            "maxRange": [
              58.09999999997672,
              77.80000000004657
            ]
          },
          "change": 12.871287128482345,
          "changeRange": [
            12.158808933190642,
            17.9791976225695
          ],
          "low": 6.732673267142312,
          "lowRange": [
            6.451612902871705,
            11.144130757981113
          ],
          "high": 17.821782177987295,
          "highRange": [
            17.741935484197114,
            26.44873699861076
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 52,
            "medianRange": [
              44,
              64
            ],
            "p25": 48,
            "p25Range": [
              43,
              60
            ],
            "p75": 56,
            "p75Range": [
              48,
              68
            ],
            "cv": 11.144612910714738,
            "cvRange": [
              8.480654110604698,
              11.43572917932685
            ],
            "max": 68,
            "maxRange": [
              52,
              84
            ]
          },
          "b": {
            "median": 56,
            "medianRange": [
              52,
              72
            ],
            "p25": 56,
            "p25Range": [
              48,
              67
            ],
            "p75": 64,
            "p75Range": [
              60,
              73
            ],
            "cv": 9.536208511484737,
            "cvRange": [
              7.255771317988505,
              19.711148296442563
            ],
            "max": 84,
            "maxRange": [
              72,
              96
            ]
          },
          "change": 12.5,
          "changeRange": [
            7.6923076923076925,
            18.181818181818183
          ],
          "low": 6.25,
          "lowRange": [
            0,
            9.090909090909092
          ],
          "high": 18.75,
          "highRange": [
            15.384615384615385,
            31.818181818181817
          ]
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
            "median": 59.445,
            "p25": 59.445,
            "p75": 59.445,
            "cv": 1.2105216595164954e-14,
            "max": 59.445
          },
          "b": {
            "median": 64.575,
            "p25": 64.575,
            "p75": 64.575,
            "cv": 2.2287095640714857e-14,
            "max": 64.575
          },
          "change": 8.629825889477672,
          "low": 8.629825889477672,
          "high": 8.629825889477672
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
            "medianRange": [
              4,
              5
            ],
            "p25": 4,
            "p25Range": [
              4,
              5
            ],
            "p75": 5,
            "p75Range": [
              4.25,
              5
            ],
            "cv": 18.05119853857423,
            "cvRange": [
              13.129147331163166,
              19.33109524039826
            ],
            "max": 6
          },
          "change": 150,
          "changeRange": [
            100,
            150
          ],
          "low": 100,
          "lowRange": [
            100,
            150
          ],
          "high": 150,
          "highRange": [
            100,
            150
          ]
        }
      ]
    },
    {
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "encoding": "br",
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 78.89999999990687,
            "medianRange": [
              78.85000000009313,
              86.70000000006985
            ],
            "p25": 77.44999999995343,
            "p25Range": [
              77.37499999994179,
              84.95000000001164
            ],
            "p75": 80.17499999987194,
            "p75Range": [
              79.99999999994179,
              88.39999999996508
            ],
            "cv": 2.763113116061815,
            "cvRange": [
              2.60070849177251,
              2.962218673212271
            ],
            "max": 86.19999999995343,
            "maxRange": [
              84.30000000004657,
              91.69999999995343
            ]
          },
          "b": {
            "median": 82.09999999997672,
            "medianRange": [
              81.90000000002328,
              90.60000000009313
            ],
            "p25": 81.14999999996508,
            "p25Range": [
              81.05000000010477,
              88.84999999991851
            ],
            "p75": 83.39999999996508,
            "p75Range": [
              83.02500000002328,
              91.55000000004657
            ],
            "cv": 2.983709797470565,
            "cvRange": [
              2.4440244787096064,
              3.1097679983773703
            ],
            "max": 90.30000000004657,
            "maxRange": [
              87.10000000009313,
              99.39999999990687
            ]
          },
          "change": 4.055766793502695,
          "changeRange": [
            3.8681039948339233,
            4.4982698962170025
          ],
          "low": 2.9988465975675176,
          "lowRange": [
            2.980342422287814,
            3.231939163560933
          ],
          "high": 5.326569435571938,
          "highRange": [
            5.324778200342404,
            6.401384082959261
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 92,
            "medianRange": [
              88,
              98
            ],
            "p25": 88,
            "p25Range": [
              88,
              96
            ],
            "p75": 93,
            "p75Range": [
              92,
              100
            ],
            "cv": 3.854828958580789,
            "cvRange": [
              3.4452306457536475,
              4.275268571147687
            ],
            "max": 104,
            "maxRange": [
              100,
              108
            ]
          },
          "b": {
            "median": 92,
            "medianRange": [
              92,
              100
            ],
            "p25": 92,
            "p25Range": [
              92,
              100
            ],
            "p75": 96,
            "p75Range": [
              96,
              105
            ],
            "cv": 4.614497297369036,
            "cvRange": [
              4.062883503428324,
              4.699328617182904
            ],
            "max": 108,
            "maxRange": [
              100,
              112
            ]
          },
          "change": 2.0408163265306123,
          "changeRange": [
            0,
            4.545454545454546
          ],
          "low": 0,
          "high": 8.16326530612245,
          "highRange": [
            4.3478260869565215,
            9.090909090909092
          ]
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "changed": true,
      "encoding": "br",
      "runs": 40,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 152.60000000009313,
            "medianRange": [
              149.69999999995343,
              154.79999999993015
            ],
            "p25": 146.97499999997672,
            "p25Range": [
              145.94999999989523,
              152.82500000006985
            ],
            "p75": 163.45000000012806,
            "p75Range": [
              163.35000000003492,
              170.1249999999418
            ],
            "cv": 5.79584456160265,
            "cvRange": [
              5.562367777194161,
              5.895968840033665
            ],
            "max": 169.70000000018626,
            "maxRange": [
              167.60000000009313,
              174.10000000009313
            ]
          },
          "b": {
            "median": 126.10000000009313,
            "medianRange": [
              125.84999999997672,
              130.85000000009313
            ],
            "p25": 124.67499999993015,
            "p25Range": [
              124.60000000009313,
              130.19999999995343
            ],
            "p75": 127.2750000001397,
            "p75Range": [
              127.19999999995343,
              134.22499999997672
            ],
            "cv": 1.8269570163762745,
            "cvRange": [
              1.4751099451795355,
              1.9449916274335346
            ],
            "max": 132.5999999998603,
            "maxRange": [
              130.5999999998603,
              137.69999999995343
            ]
          },
          "change": -15.764863059363822,
          "changeRange": [
            -17.52948885982968,
            -15.471576227291877
          ],
          "low": -23.83720930220097,
          "lowRange": [
            -24.382097528397697,
            -23.62385321102527
          ],
          "high": -14.147286821651647,
          "highRange": [
            -14.161656646599885,
            -13.630406290978947
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 168,
            "medianRange": [
              164,
              172
            ],
            "p25": 160,
            "p25Range": [
              160,
              164
            ],
            "p75": 176,
            "p75Range": [
              176,
              180
            ],
            "cv": 5.6894017949829365,
            "cvRange": [
              5.524946201098299,
              5.800054244443803
            ],
            "max": 184,
            "maxRange": [
              184,
              192
            ]
          },
          "b": {
            "median": 140,
            "medianRange": [
              140,
              144
            ],
            "p25": 136,
            "p25Range": [
              136,
              144
            ],
            "p75": 144,
            "p75Range": [
              140,
              148
            ],
            "cv": 2.993392987969509,
            "cvRange": [
              2.4321920425691714,
              3.576077497415528
            ],
            "max": 152,
            "maxRange": [
              144,
              152
            ]
          },
          "change": -16.27906976744186,
          "changeRange": [
            -16.666666666666668,
            -14.634146341463415
          ],
          "low": -20.930232558139537,
          "lowRange": [
            -21.951219512195124,
            -20.238095238095237
          ],
          "high": -11.904761904761905,
          "highRange": [
            -12.195121951219512,
            -11.627906976744185
          ]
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
            "median": 59.108,
            "p25": 59.108,
            "p75": 59.108,
            "cv": 1.2174233614732033e-14,
            "max": 59.108
          },
          "b": {
            "median": 1.324,
            "p25": 1.324,
            "p75": 1.324,
            "cv": 3.396877834684578e-14,
            "max": 1.324
          },
          "change": -97.76003248291264,
          "low": -97.76003248291264,
          "high": -97.76003248291264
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

export const buildLarge: BuildReport = {
  "date": "2026-12-17",
  "commit": "28e8e6f",
  "machine": "linux/amd64, 4 cpus",
  "modules": 1000,
  "builds": [
    {
      "tool": "vite",
      "runs": 5,
      "medianMs": 298.698008,
      "medianMsRange": [
        249.657628,
        365.552384
      ],
      "cv": 1.0833617984805823,
      "cvRange": [
        0.5122479259421108,
        2.2690817171877526
      ],
      "files": 3,
      "bytes": 421799
    },
    {
      "tool": "udone",
      "runs": 5,
      "medianMs": 180.620547,
      "medianMsRange": [
        161.433438,
        281.308131
      ],
      "cv": 2.769300286637476,
      "cvRange": [
        2.591989212891616,
        6.989580240500322
      ],
      "files": 7,
      "bytes": 393218
    },
    {
      "tool": "udone-cached",
      "runs": 5,
      "medianMs": 160.461885,
      "medianMsRange": [
        140.279268,
        210.885761
      ],
      "cv": 1.3306720195417054,
      "cvRange": [
        0.9788913608948028,
        2.654146584647972
      ],
      "files": 7,
      "bytes": 393218
    }
  ],
  "pageLoads": [
    {
      "date": "2026-12-17",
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
            "median": 198.30000000004657,
            "medianRange": [
              195.70000000006985,
              226.35000000009313
            ],
            "p25": 191.9000000000815,
            "p25Range": [
              187.89999999990687,
              220.77499999990687
            ],
            "p75": 203.45000000012806,
            "p75Range": [
              200.47499999997672,
              232.35000000003492
            ],
            "cv": 4.367474771739467,
            "cvRange": [
              3.5537327801835263,
              4.8082272897599205
            ],
            "max": 217.30000000004657,
            "maxRange": [
              214.19999999995343,
              244.60000000009313
            ]
          },
          "b": {
            "median": 197.65000000002328,
            "medianRange": [
              190.30000000004657,
              227.3499999998603
            ],
            "p25": 195.4749999999185,
            "p25Range": [
              187.82500000006985,
              223.52500000002328
            ],
            "p75": 204.5,
            "p75Range": [
              202.47500000009313,
              239.47500000009313
            ],
            "cv": 4.898647979776719,
            "cvRange": [
              4.564939739960207,
              5.864364028386761
            ],
            "max": 223.89999999990687,
            "maxRange": [
              210.5999999998603,
              274.0999999998603
            ]
          },
          "change": 0.4417936822472975,
          "changeRange": [
            -4.034291477558306,
            0.9964230965522421
          ],
          "low": -2.5403136734105605,
          "lowRange": [
            -6.555723651032248,
            -0.9453244762878806
          ],
          "high": 4.138988247244461,
          "highRange": [
            3.2028492183426547,
            5.964214711727168
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 228,
            "medianRange": [
              226,
              270
            ],
            "p25": 223,
            "p25Range": [
              219,
              264
            ],
            "p75": 233,
            "p75Range": [
              232,
              276
            ],
            "cv": 3.8261638706324397,
            "cvRange": [
              3.5656176597103038,
              3.9542152181383834
            ],
            "max": 248,
            "maxRange": [
              244,
              292
            ]
          },
          "b": {
            "median": 230,
            "medianRange": [
              224,
              274
            ],
            "p25": 227,
            "p25Range": [
              220,
              264
            ],
            "p75": 237,
            "p75Range": [
              232,
              280
            ],
            "cv": 4.950346533892518,
            "cvRange": [
              3.7435549692426866,
              5.637180655306273
            ],
            "max": 264,
            "maxRange": [
              244,
              324
            ]
          },
          "change": 0.8771929824561403,
          "changeRange": [
            -0.8849557522123894,
            1.4814814814814814
          ],
          "low": -2.962962962962963,
          "lowRange": [
            -3.5398230088495577,
            -1.7543859649122806
          ],
          "high": 4.385964912280702,
          "highRange": [
            3.5398230088495577,
            4.444444444444445
          ]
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
            "median": 88.825,
            "p25": 88.825,
            "p75": 88.825,
            "cv": 3.282866153093045e-14,
            "max": 88.825
          },
          "change": 5.815851232383886,
          "low": 5.815851232383886,
          "high": 5.815851232383886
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
      "date": "2026-12-17",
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
            "median": 296.19999999995343,
            "medianRange": [
              278.30000000004657,
              319.30000000004657
            ],
            "p25": 292.3500000000349,
            "p25Range": [
              275.4750000000349,
              316.2249999999185
            ],
            "p75": 304.42499999993015,
            "p75Range": [
              291.57500000001164,
              324.94999999995343
            ],
            "cv": 2.4915328810655373,
            "cvRange": [
              2.4785807289885096,
              2.941453907278871
            ],
            "max": 310.89999999990687,
            "maxRange": [
              295.19999999995343,
              338.39999999990687
            ]
          },
          "b": {
            "median": 295.20000000006985,
            "medianRange": [
              288.75,
              325.5
            ],
            "p25": 290.7749999999651,
            "p25Range": [
              277.8999999999651,
              320.80000000004657
            ],
            "p75": 306.42500000004657,
            "p75Range": [
              297.6000000000349,
              335.4000000001397
            ],
            "cv": 3.2138484899277455,
            "cvRange": [
              2.9918961582220445,
              3.742580224236318
            ],
            "max": 316.69999999995343,
            "maxRange": [
              303.39999999990687,
              346.30000000004657
            ]
          },
          "change": 1.941747572800667,
          "changeRange": [
            -0.33760972312077714,
            3.75494071144509
          ],
          "low": -2.295746117464963,
          "lowRange": [
            -3.3057851239496565,
            0.29752583779104297
          ],
          "high": 4.729094895003005,
          "highRange": [
            2.8696826469392867,
            7.060725835436577
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 328,
            "medianRange": [
              304,
              356
            ],
            "p25": 323,
            "p25Range": [
              304,
              352
            ],
            "p75": 332,
            "p75Range": [
              316,
              360
            ],
            "cv": 2.0985443181170513,
            "cvRange": [
              2.057428125707361,
              2.5213378508974893
            ],
            "max": 340,
            "maxRange": [
              320,
              372
            ]
          },
          "b": {
            "median": 324,
            "medianRange": [
              316,
              364
            ],
            "p25": 319,
            "p25Range": [
              304,
              360
            ],
            "p75": 333,
            "p75Range": [
              321,
              372
            ],
            "cv": 3.0616796210608954,
            "cvRange": [
              3.0528810368977575,
              3.1313491728195655
            ],
            "max": 348,
            "maxRange": [
              328,
              400
            ]
          },
          "change": 2.247191011235955,
          "changeRange": [
            -1.2195121951219512,
            3.9473684210526314
          ],
          "low": -1.9736842105263157,
          "lowRange": [
            -2.4390243902439024,
            0.5617977528089888
          ],
          "high": 3.932584269662921,
          "highRange": [
            1.829268292682927,
            5.2631578947368425
          ]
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
            "median": 88.825,
            "p25": 88.825,
            "p75": 88.825,
            "cv": 3.282866153093045e-14,
            "max": 88.825
          },
          "change": 5.815851232383886,
          "low": 5.815851232383886,
          "high": 5.815851232383886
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
      "date": "2026-12-17",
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
            "median": 292.19999999995343,
            "medianRange": [
              278.050000000163,
              317.5999999999767
            ],
            "p25": 288.79999999998836,
            "p25Range": [
              276.5999999999767,
              313.4750000000349
            ],
            "p75": 297.7249999999767,
            "p75Range": [
              279.2750000000233,
              322.0250000000815
            ],
            "cv": 1.675255465597143,
            "cvRange": [
              1.5114585478156897,
              1.8957781016500164
            ],
            "max": 305.4000000001397,
            "maxRange": [
              294.39999999990687,
              328.5
            ]
          },
          "b": {
            "median": 297.89999999990687,
            "medianRange": [
              283.55000000004657,
              324.0000000001164
            ],
            "p25": 295.8000000001048,
            "p25Range": [
              281.875,
              321.67499999993015
            ],
            "p75": 303.54999999987194,
            "p75Range": [
              284.60000000009313,
              328.2249999999767
            ],
            "cv": 1.8277623756089372,
            "cvRange": [
              1.4384588274525059,
              2.286271574612819
            ],
            "max": 313.5,
            "maxRange": [
              310.79999999981374,
              337.89999999990687
            ]
          },
          "change": 1.9780614996872363,
          "changeRange": [
            1.9507186858159966,
            2.0151133501700778
          ],
          "low": 0.8658690176323053,
          "lowRange": [
            0.5475701574573842,
            1.27674878620344
          ],
          "high": 3.290302267024753,
          "highRange": [
            2.607444704231281,
            3.542950034294221
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 320,
            "medianRange": [
              306,
              356
            ],
            "p25": 316,
            "p25Range": [
              303,
              351
            ],
            "p75": 325,
            "p75Range": [
              308,
              364
            ],
            "cv": 2.1123089054457362,
            "cvRange": [
              1.614618758629491,
              2.5489244135968043
            ],
            "max": 332,
            "maxRange": [
              320,
              376
            ]
          },
          "b": {
            "median": 326,
            "medianRange": [
              310,
              360
            ],
            "p25": 324,
            "p25Range": [
              308,
              359
            ],
            "p75": 333,
            "p75Range": [
              312,
              368
            ],
            "cv": 2.276750106815206,
            "cvRange": [
              2.1226479905601834,
              2.723139289232435
            ],
            "max": 356,
            "maxRange": [
              336,
              388
            ]
          },
          "change": 1.3071895424836601,
          "changeRange": [
            1.1235955056179776,
            1.875
          ],
          "low": 0,
          "high": 3.3707865168539324,
          "highRange": [
            2.6143790849673203,
            3.765625000000057
          ]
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
            "median": 88.825,
            "p25": 88.825,
            "p75": 88.825,
            "cv": 3.282866153093045e-14,
            "max": 88.825
          },
          "change": 5.815851232383886,
          "low": 5.815851232383886,
          "high": 5.815851232383886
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
      "date": "2026-12-17",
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
            "median": 79.65000000002328,
            "medianRange": [
              73.20000000006985,
              116.84999999997672
            ],
            "p25": 76.40000000008149,
            "p25Range": [
              69.49999999994179,
              110.20000000006985
            ],
            "p75": 86.94999999995343,
            "p75Range": [
              76.0999999998603,
              119.32500000006985
            ],
            "cv": 7.560388865585471,
            "cvRange": [
              5.883027403833169,
              10.359573758864169
            ],
            "max": 92.10000000009313,
            "maxRange": [
              88.5999999998603,
              126.39999999990687
            ]
          },
          "b": {
            "median": 86.05000000004657,
            "medianRange": [
              74.75,
              116.09999999997672
            ],
            "p25": 82.94999999989523,
            "p25Range": [
              72.17500000004657,
              110.125
            ],
            "p75": 90.17499999998836,
            "p75Range": [
              80.77499999990687,
              118.70000000001164
            ],
            "cv": 8.780649440963677,
            "cvRange": [
              5.474620551795896,
              18.017141400844785
            ],
            "max": 128.69999999995343,
            "maxRange": [
              106.9000000001397,
              131.10000000009313
            ]
          },
          "change": 2.1174863387003713,
          "changeRange": [
            -0.6418485237485233,
            8.035153797892546
          ],
          "low": -1.3678278690038292,
          "lowRange": [
            -4.492939666239663,
            0.2510985561247651
          ],
          "high": 9.97267759536444,
          "highRange": [
            4.621309370909665,
            13.308223477974199
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 112,
            "medianRange": [
              108,
              160
            ],
            "p25": 108,
            "p25Range": [
              100,
              151
            ],
            "p75": 120,
            "p75Range": [
              112,
              165
            ],
            "cv": 6.32643331852587,
            "cvRange": [
              5.643061332295999,
              9.154232815157574
            ],
            "max": 124,
            "maxRange": [
              120,
              172
            ]
          },
          "b": {
            "median": 120,
            "medianRange": [
              110,
              156
            ],
            "p25": 116,
            "p25Range": [
              107,
              151
            ],
            "p75": 120,
            "p75Range": [
              112,
              160
            ],
            "cv": 8.281252916858772,
            "cvRange": [
              5.20191673925517,
              12.829172347354698
            ],
            "max": 164,
            "maxRange": [
              148,
              172
            ]
          },
          "change": 1.8518518518518519,
          "changeRange": [
            -2.5,
            7.142857142857143
          ],
          "low": -3.7037037037037037,
          "lowRange": [
            -6.25,
            0
          ],
          "high": 8.928571428571429,
          "highRange": [
            1.25,
            11.11111111111111
          ]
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
            "median": 88.825,
            "p25": 88.825,
            "p75": 88.825,
            "cv": 3.282866153093045e-14,
            "max": 88.825
          },
          "change": 5.815851232383886,
          "low": 5.815851232383886,
          "high": 5.815851232383886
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
            "medianRange": [
              4,
              5
            ],
            "p25": 4,
            "p25Range": [
              3.75,
              5
            ],
            "p75": 5,
            "p75Range": [
              5,
              6
            ],
            "cv": 18.55231342655948,
            "cvRange": [
              11.07857484474294,
              22.742250987253197
            ],
            "max": 6
          },
          "change": 100,
          "changeRange": [
            100,
            150
          ],
          "low": 100,
          "lowRange": [
            100,
            150
          ],
          "high": 150,
          "highRange": [
            150,
            200
          ]
        }
      ]
    },
    {
      "date": "2026-12-17",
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
            "median": 118.29999999993015,
            "medianRange": [
              110.34999999997672,
              146.94999999995343
            ],
            "p25": 114.67500000004657,
            "p25Range": [
              107.625,
              143.27500000002328
            ],
            "p75": 120.15000000008149,
            "p75Range": [
              110.9000000001397,
              148.02500000002328
            ],
            "cv": 2.9399048938283374,
            "cvRange": [
              2.758318788987038,
              4.096702101733408
            ],
            "max": 124.80000000004657,
            "maxRange": [
              113.5,
              168.60000000009313
            ]
          },
          "b": {
            "median": 118.05000000004657,
            "medianRange": [
              108.60000000009313,
              142.99999999988358
            ],
            "p25": 115.22500000003492,
            "p25Range": [
              106.99999999988358,
              140.64999999996508
            ],
            "p75": 119.52500000002328,
            "p75Range": [
              109.62500000011642,
              146.8750000000582
            ],
            "cv": 3.110210725228445,
            "cvRange": [
              2.9793408850212657,
              3.123645816751301
            ],
            "max": 124.20000000018626,
            "maxRange": [
              115.30000000004657,
              151.69999999995343
            ]
          },
          "change": -1.5858631625590882,
          "changeRange": [
            -2.687989111991222,
            -0.2113271343057754
          ],
          "low": -2.990484820963985,
          "lowRange": [
            -4.219122150360938,
            -2.7060439561031213
          ],
          "high": 0.8166042872202991,
          "highRange": [
            0.7249660172602944,
            2.7049873203341703
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 148,
            "medianRange": [
              140,
              188
            ],
            "p25": 144,
            "p25Range": [
              136,
              183
            ],
            "p75": 153,
            "p75Range": [
              141,
              192
            ],
            "cv": 4.014698738784041,
            "cvRange": [
              3.9369288248940473,
              4.42010175946037
            ],
            "max": 160,
            "maxRange": [
              144,
              216
            ]
          },
          "b": {
            "median": 148,
            "medianRange": [
              136,
              184
            ],
            "p25": 144,
            "p25Range": [
              132,
              184
            ],
            "p75": 152,
            "p75Range": [
              140,
              192
            ],
            "cv": 4.077841991330488,
            "cvRange": [
              3.554370507479371,
              4.546216012170023
            ],
            "max": 160,
            "maxRange": [
              152,
              204
            ]
          },
          "change": -2.127659574468085,
          "changeRange": [
            -2.857142857142857,
            0
          ],
          "low": -4.25531914893617,
          "lowRange": [
            -5.714285714285714,
            -4.054054054054054
          ],
          "high": 2.7027027027027026,
          "highRange": [
            2.127659574468085,
            2.857142857142857
          ]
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
      "date": "2026-12-17",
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
            "median": 192.5,
            "medianRange": [
              173.49999999988358,
              217
            ],
            "p25": 189.42500000004657,
            "p25Range": [
              172.07499999995343,
              210.37499999988358
            ],
            "p75": 203.17500000004657,
            "p75Range": [
              188.0250000000815,
              231.7750000001397
            ],
            "cv": 4.944488493931433,
            "cvRange": [
              4.652636556383883,
              5.045325769526367
            ],
            "max": 216.19999999995343,
            "maxRange": [
              192.69999999995343,
              236.79999999981374
            ]
          },
          "b": {
            "median": 166.89999999990687,
            "medianRange": [
              149.59999999997672,
              190.70000000006985
            ],
            "p25": 163.125,
            "p25Range": [
              147.7500000000582,
              189.2249999999185
            ],
            "p75": 171.17499999993015,
            "p75Range": [
              151.5,
              193.625
            ],
            "cv": 2.4232568063735616,
            "cvRange": [
              2.3350145317517628,
              3.585706674388203
            ],
            "max": 184.69999999995343,
            "maxRange": [
              156.4000000001397,
              206.5
            ]
          },
          "change": -13.298701298749679,
          "changeRange": [
            -13.775216138284094,
            -12.119815668170576
          ],
          "low": -19.11688311702826,
          "lowRange": [
            -21.757925072060708,
            -18.525921659017555
          ],
          "high": -11.32467532475999,
          "highRange": [
            -12.507204610798365,
            -8.91705069123351
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 224,
            "medianRange": [
              198,
              258
            ],
            "p25": 219,
            "p25Range": [
              196,
              244
            ],
            "p75": 232,
            "p75Range": [
              216,
              268
            ],
            "cv": 5.152663277225243,
            "cvRange": [
              4.242858451178147,
              5.4561713715752775
            ],
            "max": 244,
            "maxRange": [
              224,
              288
            ]
          },
          "b": {
            "median": 200,
            "medianRange": [
              172,
              232
            ],
            "p25": 195,
            "p25Range": [
              172,
              228
            ],
            "p75": 200,
            "p75Range": [
              176,
              237
            ],
            "cv": 3.475271127425242,
            "cvRange": [
              3.01351690519168,
              3.7557424727836204
            ],
            "max": 220,
            "maxRange": [
              188,
              256
            ]
          },
          "change": -10.714285714285714,
          "changeRange": [
            -13.131313131313131,
            -10.077519379844961
          ],
          "low": -14.285714285714286,
          "lowRange": [
            -19.19191919191919,
            -13.178294573643411
          ],
          "high": -8.928571428571429,
          "highRange": [
            -10.1010101010101,
            -4.651162790697675
          ]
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
            "median": 13.086,
            "p25": 13.086,
            "p75": 13.086,
            "cv": 5.5708502607460196e-14,
            "max": 13.086
          },
          "change": -84.34351893948458,
          "low": -84.34351893948458,
          "high": -84.34351893948458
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "encoding": "br",
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 191.65000000002328,
            "medianRange": [
              179.29999999993015,
              222.80000000004657
            ],
            "p25": 188.89999999990687,
            "p25Range": [
              176.3749999999418,
              216.09999999997672
            ],
            "p75": 200.37500000017462,
            "p75Range": [
              183.05000000004657,
              235.62500000011642
            ],
            "cv": 4.54366649380552,
            "cvRange": [
              4.371060242552358,
              5.719105618610878
            ],
            "max": 213.5,
            "maxRange": [
              197.5,
              261.30000000004657
            ]
          },
          "b": {
            "median": 197.04999999993015,
            "medianRange": [
              179.9000000001397,
              219.15000000002328
            ],
            "p25": 189.89999999990687,
            "p25Range": [
              178.57499999995343,
              215.3749999999418
            ],
            "p75": 205.22500000003492,
            "p75Range": [
              196.64999999996508,
              229.5
            ],
            "cv": 5.0158710666572315,
            "cvRange": [
              4.760289334888089,
              5.272544320693003
            ],
            "max": 220.69999999995343,
            "maxRange": [
              201.69999999995343,
              243.30000000004657
            ]
          },
          "change": 0.3346346905799115,
          "changeRange": [
            -1.6382405745163915,
            2.8176363161524716
          ],
          "low": -2.869814766502605,
          "lowRange": [
            -7.271095152580812,
            -1.143335192311508
          ],
          "high": 6.15705713530514,
          "highRange": [
            2.9404174146889765,
            8.89570552138496
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 228,
            "medianRange": [
              210,
              266
            ],
            "p25": 220,
            "p25Range": [
              207,
              256
            ],
            "p75": 232,
            "p75Range": [
              220,
              276
            ],
            "cv": 4.197113340750226,
            "cvRange": [
              3.814672785209962,
              6.094009748079536
            ],
            "max": 244,
            "maxRange": [
              228,
              320
            ]
          },
          "b": {
            "median": 230,
            "medianRange": [
              212,
              268
            ],
            "p25": 220,
            "p25Range": [
              212,
              263
            ],
            "p75": 240,
            "p75Range": [
              224,
              276
            ],
            "cv": 4.3483745261776034,
            "cvRange": [
              4.290348500623492,
              4.7844600863546285
            ],
            "max": 248,
            "maxRange": [
              236,
              296
            ]
          },
          "change": 0.8771929824561403,
          "changeRange": [
            0.7518796992481203,
            0.9523809523809523
          ],
          "low": -3.508771929824561,
          "lowRange": [
            -3.7593984962406015,
            -1.9047619047619047
          ],
          "high": 5.2631578947368425,
          "highRange": [
            4.511278195488722,
            5.714285714285714
          ]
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
            "median": 66.302,
            "p25": 66.302,
            "p75": 66.302,
            "cv": 2.199033106455988e-14,
            "max": 66.302
          },
          "b": {
            "median": 70.781,
            "p25": 70.781,
            "p75": 70.781,
            "cv": 4.1197579300728997e-14,
            "max": 70.781
          },
          "change": 6.755452324213445,
          "low": 6.755452324213445,
          "high": 6.755452324213445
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 100,
      "mbps": 20,
      "encoding": "br",
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 286.20000000006985,
            "medianRange": [
              269.1500000000233,
              315.5
            ],
            "p25": 284.375,
            "p25Range": [
              267.7499999999418,
              312.6500000000233
            ],
            "p75": 301.8500000000349,
            "p75Range": [
              283.8500000000349,
              324.3750000001164
            ],
            "cv": 3.563224766333776,
            "cvRange": [
              2.9675193905450055,
              4.6090244204619015
            ],
            "max": 317.30000000004657,
            "maxRange": [
              309,
              337.69999999995343
            ]
          },
          "b": {
            "median": 295.19999999995343,
            "medianRange": [
              274.5,
              315.54999999993015
            ],
            "p25": 286.1750000001048,
            "p25Range": [
              270.79999999998836,
              310.7249999999767
            ],
            "p75": 302.64999999990687,
            "p75Range": [
              290.2249999999767,
              327.5250000001397
            ],
            "cv": 3.1715289456707825,
            "cvRange": [
              2.9352494685934376,
              4.951292821350571
            ],
            "max": 323.69999999995343,
            "maxRange": [
              307.4000000001397,
              335.80000000004657
            ]
          },
          "change": 1.9877391788877035,
          "changeRange": [
            0.015847860516688052,
            3.144654088008871
          ],
          "low": -2.3300316957509657,
          "lowRange": [
            -3.3438603009471377,
            -2.0265548567999883
          ],
          "high": 5.241090146749245,
          "highRange": [
            3.835182250499513,
            7.375534088830304
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 318,
            "medianRange": [
              296,
              352
            ],
            "p25": 312,
            "p25Range": [
              292,
              352
            ],
            "p75": 329,
            "p75Range": [
              308,
              361
            ],
            "cv": 2.8055205712631133,
            "cvRange": [
              2.4454255621685785,
              5.70486437261275
            ],
            "max": 368,
            "maxRange": [
              336,
              372
            ]
          },
          "b": {
            "median": 324,
            "medianRange": [
              300,
              356
            ],
            "p25": 316,
            "p25Range": [
              296,
              348
            ],
            "p75": 332,
            "p75Range": [
              313,
              364
            ],
            "cv": 2.981493271750351,
            "cvRange": [
              2.5022610663025744,
              5.165134739177515
            ],
            "max": 360,
            "maxRange": [
              340,
              372
            ]
          },
          "change": 1.3513513513513513,
          "changeRange": [
            1.1363636363636365,
            1.8867924528301887
          ],
          "low": -2.272727272727273,
          "lowRange": [
            -2.5157232704402515,
            -2.027027027027027
          ],
          "high": 4.40251572327044,
          "highRange": [
            3.409090909090909,
            5.405405405405405
          ]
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
            "median": 66.302,
            "p25": 66.302,
            "p75": 66.302,
            "cv": 2.199033106455988e-14,
            "max": 66.302
          },
          "b": {
            "median": 70.781,
            "p25": 70.781,
            "p75": 70.781,
            "cv": 4.1197579300728997e-14,
            "max": 70.781
          },
          "change": 6.755452324213445,
          "low": 6.755452324213445,
          "high": 6.755452324213445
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "http/1.1",
      "rttMs": 100,
      "mbps": 20,
      "encoding": "br",
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 285.949999999837,
            "medianRange": [
              269.75,
              312.45000000006985
            ],
            "p25": 282.6999999998952,
            "p25Range": [
              268.6000000000349,
              310.875
            ],
            "p75": 290.5000000000582,
            "p75Range": [
              270.7750000000233,
              314.6999999998952
            ],
            "cv": 1.23933183626397,
            "cvRange": [
              0.8828311552051117,
              1.780828637834567
            ],
            "max": 299.19999999995343,
            "maxRange": [
              276.20000000018626,
              317.39999999990687
            ]
          },
          "b": {
            "median": 294.30000000004657,
            "medianRange": [
              274.89999999990687,
              318.4999999998836
            ],
            "p25": 289.29999999993015,
            "p25Range": [
              272.8999999999651,
              317.2499999998836
            ],
            "p75": 297.17499999998836,
            "p75Range": [
              277.2249999999185,
              322
            ],
            "cv": 1.6807469513522715,
            "cvRange": [
              1.6628349000665597,
              2.1893921883781804
            ],
            "max": 302.60000000009313,
            "maxRange": [
              292.30000000004657,
              343.5
            ]
          },
          "change": 1.9363098095094842,
          "changeRange": [
            1.909175162152685,
            2.920090925061831
          ],
          "low": 1.1837894063267271,
          "lowRange": [
            0.3846826368574084,
            1.1862835959048874
          ],
          "high": 2.8968634981352137,
          "highRange": [
            2.706209453171511,
            4.179052281853557
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 320,
            "medianRange": [
              296,
              352
            ],
            "p25": 316,
            "p25Range": [
              292,
              348
            ],
            "p75": 324,
            "p75Range": [
              296,
              356
            ],
            "cv": 2.0527514714988655,
            "cvRange": [
              1.0117580724651658,
              2.0854262962516987
            ],
            "max": 336,
            "maxRange": [
              300,
              368
            ]
          },
          "b": {
            "median": 324,
            "medianRange": [
              300,
              356
            ],
            "p25": 316,
            "p25Range": [
              296,
              352
            ],
            "p75": 328,
            "p75Range": [
              301,
              364
            ],
            "cv": 2.2839990773687187,
            "cvRange": [
              1.6675981112205391,
              2.5784335959425455
            ],
            "max": 336,
            "maxRange": [
              316,
              384
            ]
          },
          "change": 1.25,
          "changeRange": [
            1.1363636363636365,
            1.3513513513513513
          ],
          "low": 0,
          "lowRange": [
            -1.25,
            0
          ],
          "high": 3.409090909090909,
          "highRange": [
            2.7027027027027026,
            3.75
          ]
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
            "median": 66.302,
            "p25": 66.302,
            "p75": 66.302,
            "cv": 2.199033106455988e-14,
            "max": 66.302
          },
          "b": {
            "median": 70.781,
            "p25": 70.781,
            "p75": 70.781,
            "cv": 4.1197579300728997e-14,
            "max": 70.781
          },
          "change": 6.755452324213445,
          "low": 6.755452324213445,
          "high": 6.755452324213445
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 0,
      "mbps": 0,
      "encoding": "br",
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 83.55000000004657,
            "medianRange": [
              68.54999999993015,
              113.04999999993015
            ],
            "p25": 78.90000000002328,
            "p25Range": [
              65.60000000009313,
              107.42499999987194
            ],
            "p75": 85.52499999996508,
            "p75Range": [
              71.7750000001397,
              120.77499999990687
            ],
            "cv": 8.766209983867686,
            "cvRange": [
              7.245344125937625,
              9.949146064240349
            ],
            "max": 106,
            "maxRange": [
              78.5,
              135.69999999995343
            ]
          },
          "b": {
            "median": 84.45000000006985,
            "medianRange": [
              69.30000000004657,
              115.30000000004657
            ],
            "p25": 78.14999999984866,
            "p25Range": [
              64.02500000002328,
              110.45000000001164
            ],
            "p75": 87.57500000001164,
            "p75Range": [
              72.27499999996508,
              122.45000000006985
            ],
            "cv": 8.061765434604272,
            "cvRange": [
              7.735244633603794,
              8.523036989646641
            ],
            "max": 94.4000000001397,
            "maxRange": [
              80.30000000004657,
              139.69999999995343
            ]
          },
          "change": 1.0940919038908528,
          "changeRange": [
            1.0771992818944123,
            1.9902697922315837
          ],
          "low": -6.199854120915996,
          "lowRange": [
            -6.634232640325713,
            -5.026929981988142
          ],
          "high": 7.242669060356609,
          "highRange": [
            6.564551422326164,
            9.641751437443626
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 112,
            "medianRange": [
              100,
              158
            ],
            "p25": 108,
            "p25Range": [
              96,
              148
            ],
            "p75": 120,
            "p75Range": [
              104,
              164
            ],
            "cv": 8.007372915009137,
            "cvRange": [
              6.5783103385011685,
              10.006568967034642
            ],
            "max": 152,
            "maxRange": [
              116,
              188
            ]
          },
          "b": {
            "median": 116,
            "medianRange": [
              100,
              156
            ],
            "p25": 111,
            "p25Range": [
              96,
              148
            ],
            "p75": 121,
            "p75Range": [
              101,
              160
            ],
            "cv": 5.918344626574933,
            "cvRange": [
              5.732037165840891,
              6.326267796796142
            ],
            "max": 124,
            "maxRange": [
              112,
              184
            ]
          },
          "change": 0,
          "changeRange": [
            -1.2658227848101267,
            3.5714285714285716
          ],
          "low": -4,
          "lowRange": [
            -6.329113924050633,
            -3.5714285714285716
          ],
          "high": 7.142857142857143,
          "highRange": [
            4,
            7.594936708860759
          ]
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
            "median": 66.302,
            "p25": 66.302,
            "p75": 66.302,
            "cv": 2.199033106455988e-14,
            "max": 66.302
          },
          "b": {
            "median": 70.781,
            "p25": 70.781,
            "p75": 70.781,
            "cv": 4.1197579300728997e-14,
            "max": 70.781
          },
          "change": 6.755452324213445,
          "low": 6.755452324213445,
          "high": 6.755452324213445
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
            "medianRange": [
              4,
              6
            ],
            "p25": 4,
            "p25Range": [
              4,
              5
            ],
            "p75": 5.25,
            "p75Range": [
              5,
              6
            ],
            "cv": 18.04317484361692,
            "cvRange": [
              13.929443202132997,
              20.117102986561395
            ],
            "max": 6
          },
          "change": 150,
          "changeRange": [
            100,
            200
          ],
          "low": 100,
          "lowRange": [
            100,
            150
          ],
          "high": 150,
          "highRange": [
            150,
            200
          ]
        }
      ]
    },
    {
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "encoding": "br",
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 116.15000000002328,
            "medianRange": [
              103.09999999997672,
              147.35000000009313
            ],
            "p25": 113.69999999983702,
            "p25Range": [
              101.10000000003492,
              142.84999999997672
            ],
            "p75": 118.79999999987194,
            "p75Range": [
              104.79999999987194,
              149.02499999996508
            ],
            "cv": 3.2135142057268364,
            "cvRange": [
              3.108074823290809,
              3.418711616599742
            ],
            "max": 126.69999999995343,
            "maxRange": [
              112.70000000018626,
              157.19999999995343
            ]
          },
          "b": {
            "median": 115.34999999997672,
            "medianRange": [
              104,
              140.80000000004657
            ],
            "p25": 113.29999999993015,
            "p25Range": [
              102.59999999997672,
              139.77500000002328
            ],
            "p75": 120.14999999984866,
            "p75Range": [
              105.70000000001164,
              144.92499999993015
            ],
            "cv": 3.7377273244977824,
            "cvRange": [
              3.111606429525048,
              4.500778742790781
            ],
            "max": 131,
            "maxRange": [
              117.5,
              154.9000000001397
            ]
          },
          "change": -0.688764528666729,
          "changeRange": [
            -4.44519850698502,
            0.8729388943001807
          ],
          "low": -3.01334481274154,
          "lowRange": [
            -5.734645401989601,
            -0.6789524735076844
          ],
          "high": 2.110417563646406,
          "highRange": [
            -1.560909399496856,
            3.0067895247113645
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 148,
            "medianRange": [
              128,
              188
            ],
            "p25": 144,
            "p25Range": [
              128,
              184
            ],
            "p75": 148,
            "p75Range": [
              128,
              196
            ],
            "cv": 3.1996890932555844,
            "cvRange": [
              2.9029611337067798,
              4.4334607100050585
            ],
            "max": 160,
            "maxRange": [
              140,
              204
            ]
          },
          "b": {
            "median": 148,
            "medianRange": [
              130,
              184
            ],
            "p25": 144,
            "p25Range": [
              128,
              180
            ],
            "p75": 153,
            "p75Range": [
              132,
              188
            ],
            "cv": 5.303709974666364,
            "cvRange": [
              3.367931084609757,
              5.443114180861426
            ],
            "max": 176,
            "maxRange": [
              156,
              204
            ]
          },
          "change": 0,
          "changeRange": [
            -2.127659574468085,
            1.5625
          ],
          "low": -2.7027027027027026,
          "lowRange": [
            -4.25531914893617,
            0
          ],
          "high": 3.125,
          "highRange": [
            2.127659574468085,
            4.054054054054054
          ]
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
      "date": "2026-12-17",
      "browser": "Chrome/158.0.8127.88",
      "protocol": "h2",
      "rttMs": 50,
      "mbps": 20,
      "repeat": true,
      "changed": true,
      "encoding": "br",
      "runs": 20,
      "a": "vite",
      "b": "udone",
      "stalled": {},
      "metrics": [
        {
          "name": "ready",
          "unit": "ms",
          "a": {
            "median": 190.49999999988358,
            "medianRange": [
              174.55000000004657,
              223.04999999993015
            ],
            "p25": 182.74999999988358,
            "p25Range": [
              165.67500000010477,
              209.75
            ],
            "p75": 201.5,
            "p75Range": [
              181.19999999989523,
              228.5999999998603
            ],
            "cv": 4.633806466634395,
            "cvRange": [
              4.472881377284847,
              5.077906526988171
            ],
            "max": 206.4000000001397,
            "maxRange": [
              191.5,
              235.30000000004657
            ]
          },
          "b": {
            "median": 167.60000000009313,
            "medianRange": [
              146.64999999990687,
              189.45000000006985
            ],
            "p25": 164.02500000002328,
            "p25Range": [
              144.77500000002328,
              186.29999999993015
            ],
            "p75": 169.5000000000582,
            "p75Range": [
              148.09999999997672,
              194.15000000002328
            ],
            "cv": 3.188662381897314,
            "cvRange": [
              3.0015594570858615,
              6.330913458852053
            ],
            "max": 179.80000000004657,
            "maxRange": [
              176.89999999990687,
              200.30000000004657
            ]
          },
          "change": -15.06388702078943,
          "changeRange": [
            -15.98395875114996,
            -12.02099737522543
          ],
          "low": -17.48486886354119,
          "lowRange": [
            -20.051561157189486,
            -16.482939632507115
          ],
          "high": -9.616677874950264,
          "highRange": [
            -10.999713548963323,
            -8.18897637794401
          ]
        },
        {
          "name": "lcp",
          "unit": "ms",
          "a": {
            "median": 222,
            "medianRange": [
              198,
              258
            ],
            "p25": 215,
            "p25Range": [
              188,
              254
            ],
            "p75": 228,
            "p75Range": [
              204,
              265
            ],
            "cv": 3.7543503498811246,
            "cvRange": [
              3.357169385326058,
              4.425263899623612
            ],
            "max": 236,
            "maxRange": [
              216,
              268
            ]
          },
          "b": {
            "median": 196,
            "medianRange": [
              172,
              232
            ],
            "p25": 192,
            "p25Range": [
              168,
              228
            ],
            "p75": 204,
            "p75Range": [
              172,
              237
            ],
            "cv": 3.6604581476791767,
            "cvRange": [
              3.611419940835226,
              6.091875663989328
            ],
            "max": 216,
            "maxRange": [
              208,
              252
            ]
          },
          "change": -11.711711711711711,
          "changeRange": [
            -13.131313131313131,
            -10.077519379844961
          ],
          "low": -14.414414414414415,
          "lowRange": [
            -17.171717171717173,
            -12.4031007751938
          ],
          "high": -8.108108108108109,
          "highRange": [
            -9.090909090909092,
            -7.751937984496124
          ]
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
            "median": 65.915,
            "p25": 65.915,
            "p75": 65.915,
            "cv": 2.2119440646930886e-14,
            "max": 65.915
          },
          "b": {
            "median": 7.517,
            "p25": 7.517,
            "p75": 7.517,
            "cv": 2.4245093292577646e-14,
            "max": 7.517
          },
          "change": -88.59591898657361,
          "low": -88.59591898657361,
          "high": -88.59591898657361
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
