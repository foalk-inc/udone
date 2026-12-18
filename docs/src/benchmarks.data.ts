// Generated from the -json output of bench/pageload; see the Benchmarks page.
import type { Ranges, Replica } from "./build.data.ts";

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
  readonly plain: Stats;
  readonly preload: Stats;
  readonly change: number;
  readonly low: number;
  readonly high: number;
}

export type Metric = MetricValues & Ranges<MetricValues>;

interface ReportValues {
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
  readonly replicas?: readonly Replica[];
}

export type Report = ReportValues & Ranges<ReportValues>;

export const results: readonly Report[] = [
  {
    "date": "2026-12-17",
    "commit": "bb6e334",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 20,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 250.24999999976717,
          "medianRange": [
            249.24999999976717,
            253.1999999997206
          ],
          "p25": 243.12500000011642,
          "p25Range": [
            243.0749999997206,
            247.37500000034925
          ],
          "p75": 256.44999999995343,
          "p75Range": [
            255.25000000011642,
            260.72500000009313
          ],
          "cv": 4.589717206003677,
          "cvRange": [
            3.8092620759728995,
            5.294686204053382
          ],
          "max": 297.39999999990687,
          "maxRange": [
            276.89999999990687,
            311.39999999990687
          ]
        },
        "preload": {
          "median": 202.44999999995343,
          "medianRange": [
            201,
            204.29999999981374
          ],
          "p25": 196.0999999998603,
          "p25Range": [
            190.375,
            199.07499999983702
          ],
          "p75": 210.39999999979045,
          "p75Range": [
            208.67499999993015,
            215.17500000004657
          ],
          "cv": 5.147313431083398,
          "cvRange": [
            5.10760526481955,
            5.262941495593238
          ],
          "max": 228.70000000018626,
          "maxRange": [
            221.10000000009313,
            235.39999999990687
          ]
        },
        "change": -19.312796208515334,
        "changeRange": [
          -19.680319680244953,
          -18.776328986903692
        ],
        "low": -21.504513540588242,
        "lowRange": [
          -22.637362637253442,
          -21.24802527650313
        ],
        "high": -17.02063586085663,
        "highRange": [
          -17.262237762327786,
          -16.489468405175003
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 244,
          "medianRange": [
            242,
            248
          ],
          "p25": 236,
          "p25Range": [
            236,
            243
          ],
          "p75": 248,
          "p75Range": [
            248,
            256
          ],
          "cv": 4.527070883660704,
          "cvRange": [
            3.6909219282897565,
            6.068743908120776
          ],
          "max": 280,
          "maxRange": [
            268,
            308
          ]
        },
        "preload": {
          "median": 196,
          "medianRange": [
            192,
            198
          ],
          "p25": 188,
          "p25Range": [
            184,
            192
          ],
          "p75": 204,
          "p75Range": [
            201,
            208
          ],
          "cv": 5.626779221287333,
          "cvRange": [
            4.932489389176591,
            5.765161253319966
          ],
          "max": 220,
          "maxRange": [
            212,
            232
          ]
        },
        "change": -20.161290322580644,
        "changeRange": [
          -21.311475409836067,
          -19.00826446280992
        ],
        "low": -22.580645161290324,
        "lowRange": [
          -22.950819672131146,
          -21.487603305785125
        ],
        "high": -17.741935483870968,
        "highRange": [
          -18.0327868852459,
          -16.52892561983471
        ]
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 100.799,
          "p25": 100.799,
          "p75": 100.799,
          "cv": 1.4277812289796147e-14,
          "max": 100.799
        },
        "preload": {
          "median": 101.017,
          "p25": 101.017,
          "p75": 101.017,
          "cv": 7.12350000989518e-14,
          "max": 101.017
        },
        "change": 0.2162719868252555,
        "low": 0.2162719868252555,
        "high": 0.2162719868252555
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 6,
          "p25": 6,
          "p25Range": [
            5,
            6
          ],
          "p75": 6,
          "cv": 7.322979424523992,
          "cvRange": [
            0,
            8.358443154630075
          ],
          "max": 6
        },
        "preload": {
          "median": 4,
          "p25": 3,
          "p25Range": [
            3,
            4
          ],
          "p75": 4,
          "cv": 12.543121105196137,
          "cvRange": [
            6.796096378010669,
            14.347129796902557
          ],
          "max": 4
        },
        "change": -33.333333333333336,
        "low": -33.333333333333336,
        "lowRange": [
          -50,
          -33.333333333333336
        ],
        "high": -33.333333333333336
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "bb6e334",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 391.9499999997206,
          "medianRange": [
            386.85000000032596,
            394.50000000023283
          ],
          "p25": 387.375,
          "p25Range": [
            381.35000000009313,
            390
          ],
          "p75": 397.7750000001397,
          "p75Range": [
            395.4000000000233,
            399.6500000001397
          ],
          "cv": 2.06893413469896,
          "cvRange": [
            1.9681282666896198,
            2.5325545997557466
          ],
          "max": 412.70000000018626,
          "maxRange": [
            401.6999999997206,
            429
          ]
        },
        "preload": {
          "median": 286.44999999995343,
          "medianRange": [
            283.0999999998603,
            291.60000000009313
          ],
          "p25": 281.32500000006985,
          "p25Range": [
            278.375,
            284.2249999998603
          ],
          "p75": 300.9000000000233,
          "p75Range": [
            294.64999999990687,
            302.39999999990687
          ],
          "cv": 5.1142873793459955,
          "cvRange": [
            5.070131336634013,
            5.813763780493652
          ],
          "max": 346.39999999990687,
          "maxRange": [
            341.39999999990687,
            386.10000000009313
          ]
        },
        "change": -26.819180561038706,
        "changeRange": [
          -26.916698558449387,
          -26.083650190134087
        ],
        "low": -28.18922062808005,
        "lowRange": [
          -28.40923587196645,
          -27.186628643837228
        ],
        "high": -24.23288973384636,
        "highRange": [
          -25.177717461561794,
          -24.071310116067153
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 358,
          "medianRange": [
            352,
            360
          ],
          "p25": 352,
          "p25Range": [
            344,
            355
          ],
          "p75": 364,
          "p75Range": [
            356,
            364
          ],
          "cv": 2.3458700592974804,
          "cvRange": [
            2.136918890945098,
            2.8556807263795134
          ],
          "max": 376,
          "maxRange": [
            368,
            396
          ]
        },
        "preload": {
          "median": 252,
          "medianRange": [
            246,
            254
          ],
          "p25": 244,
          "p25Range": [
            240,
            248
          ],
          "p75": 264,
          "p75Range": [
            256,
            265
          ],
          "cv": 5.974898666438295,
          "cvRange": [
            5.807348913322828,
            6.674467030022736
          ],
          "max": 308,
          "maxRange": [
            308,
            348
          ]
        },
        "change": -29.608938547486034,
        "changeRange": [
          -30.113636363636363,
          -29.444444444444443
        ],
        "low": -30.681818181818183,
        "lowRange": [
          -31.843575418994412,
          -30
        ],
        "high": -26.666666666666668,
        "highRange": [
          -28.40909090909091,
          -25.69832402234637
        ]
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 100.799,
          "p25": 100.799,
          "p75": 100.799,
          "cv": 1.4277812289796147e-14,
          "max": 100.799
        },
        "preload": {
          "median": 101.017,
          "p25": 101.017,
          "p75": 101.017,
          "cv": 7.12350000989518e-14,
          "max": 101.017
        },
        "change": 0.2162719868252555,
        "low": 0.2162719868252555,
        "high": 0.2162719868252555
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 5,
          "p25": 5,
          "p75": 5,
          "cv": 0,
          "max": 5
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -40,
        "low": -40,
        "high": -40
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "bb6e334",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 624.4500000001863,
          "medianRange": [
            621.5500000002794,
            626.5500000000466
          ],
          "p25": 620.1749999998137,
          "p25Range": [
            616.6749999998137,
            621.7499999998836
          ],
          "p75": 629.8499999999767,
          "p75Range": [
            628.3749999997672,
            633.3999999999069
          ],
          "cv": 1.1794266368638695,
          "cvRange": [
            1.1069956390345492,
            1.5629227269119075
          ],
          "max": 642.3999999999069,
          "maxRange": [
            641.5,
            668.7000000001863
          ]
        },
        "preload": {
          "median": 431.60000000009313,
          "medianRange": [
            429.75,
            433.8499999998603
          ],
          "p25": 428.5250000001397,
          "p25Range": [
            424.4749999997439,
            429.29999999993015
          ],
          "p75": 447.074999999837,
          "p75Range": [
            433.57499999995343,
            449.07499999995343
          ],
          "cv": 2.7339786595718425,
          "cvRange": [
            2.0682873180845993,
            3.6622199812871545
          ],
          "max": 465.20000000018626,
          "maxRange": [
            453.6999999997206,
            512.5
          ]
        },
        "change": -30.858338025934064,
        "changeRange": [
          -31.114835208672723,
          -30.52286011694597
        ],
        "low": -31.662979647722484,
        "lowRange": [
          -31.976697789531734,
          -31.219473136380515
        ],
        "high": -29.35120900169596,
        "highRange": [
          -29.98149786819669,
          -29.105412763223708
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 536,
          "medianRange": [
            532,
            536
          ],
          "p25": 532,
          "p25Range": [
            527,
            532
          ],
          "p75": 540,
          "p75Range": [
            536,
            544
          ],
          "cv": 1.486988847583643,
          "cvRange": [
            1.3016145970938242,
            1.8888978167162989
          ],
          "max": 552,
          "maxRange": [
            552,
            580
          ]
        },
        "preload": {
          "median": 348,
          "medianRange": [
            344,
            348
          ],
          "p25": 344,
          "p25Range": [
            336,
            344
          ],
          "p75": 360,
          "p75Range": [
            349,
            361
          ],
          "cv": 3.508795071934066,
          "cvRange": [
            2.6766297148253777,
            5.052421762489267
          ],
          "max": 388,
          "maxRange": [
            368,
            444
          ]
        },
        "change": -35.07462686567164,
        "changeRange": [
          -35.338345864661655,
          -35.07462686567164
        ],
        "low": -36.090225563909776,
        "lowRange": [
          -36.56716417910448,
          -35.82089552238806
        ],
        "high": -33.582089552238806,
        "highRange": [
          -33.83458646616541,
          -33.208955223880594
        ]
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 100.799,
          "p25": 100.799,
          "p75": 100.799,
          "cv": 1.4277812289796147e-14,
          "max": 100.799
        },
        "preload": {
          "median": 101.017,
          "p25": 101.017,
          "p75": 101.017,
          "cv": 7.12350000989518e-14,
          "max": 101.017
        },
        "change": 0.2162719868252555,
        "low": 0.2162719868252555,
        "high": 0.2162719868252555
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 5,
          "p25": 5,
          "p75": 5,
          "cv": 0,
          "max": 5
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -40,
        "low": -40,
        "high": -40
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "bb6e334",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "http/1.1",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 620.3000000000466,
          "medianRange": [
            618.4000000001397,
            623.3499999998603
          ],
          "p25": 619,
          "p25Range": [
            616.4250000000466,
            620.0999999998603
          ],
          "p75": 622.1500000000233,
          "p75Range": [
            620.3499999998603,
            625.5250000002561
          ],
          "cv": 0.5382285640892969,
          "cvRange": [
            0.48694121575706656,
            1.21626635301173
          ],
          "max": 634.6000000000931,
          "maxRange": [
            624.7999999998137,
            662.1000000000931
          ]
        },
        "preload": {
          "median": 433.94999999995343,
          "medianRange": [
            431.64999999990687,
            435.35000000009313
          ],
          "p25": 431.4749999999767,
          "p25Range": [
            427.800000000163,
            431.62500000023283
          ],
          "p75": 435.7249999998603,
          "p75Range": [
            435.6500000002561,
            442.92499999993015
          ],
          "cv": 1.5163717413936584,
          "cvRange": [
            0.9112126404131781,
            2.141051312356756
          ],
          "max": 449.60000000009313,
          "maxRange": [
            444.1999999997206,
            474.8000000002794
          ]
        },
        "change": -30.15962140046672,
        "changeRange": [
          -30.198900388129147,
          -30.041915202334216
        ],
        "low": -30.576722547548194,
        "lowRange": [
          -30.578913324717078,
          -30.36433983557617
        ],
        "high": -29.648892302689095,
        "highRange": [
          -29.84039980651952,
          -29.24520734733645
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 532,
          "medianRange": [
            528,
            532
          ],
          "p25": 528,
          "p25Range": [
            528,
            532
          ],
          "p75": 532,
          "p75Range": [
            532,
            536
          ],
          "cv": 0.8087922337851884,
          "cvRange": [
            0.5823800896780816,
            1.643905083527243
          ],
          "max": 548,
          "maxRange": [
            536,
            580
          ]
        },
        "preload": {
          "median": 348,
          "medianRange": [
            346,
            352
          ],
          "p25": 344,
          "p25Range": [
            340,
            344
          ],
          "p75": 352,
          "p75Range": [
            352,
            356
          ],
          "cv": 2.10562995581479,
          "cvRange": [
            1.4515439323384447,
            3.257821150581582
          ],
          "max": 368,
          "maxRange": [
            360,
            396
          ]
        },
        "change": -34.46969696969697,
        "changeRange": [
          -34.58646616541353,
          -33.83458646616541
        ],
        "low": -35.338345864661655,
        "lowRange": [
          -35.60606060606061,
          -34.962406015037594
        ],
        "high": -33.83458646616541,
        "highRange": [
          -34.09090909090909,
          -33.08270676691729
        ]
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 100.799,
          "p25": 100.799,
          "p75": 100.799,
          "cv": 1.4277812289796147e-14,
          "max": 100.799
        },
        "preload": {
          "median": 101.017,
          "p25": 101.017,
          "p75": 101.017,
          "cv": 7.12350000989518e-14,
          "max": 101.017
        },
        "change": 0.2162719868252555,
        "low": 0.2162719868252555,
        "high": 0.2162719868252555
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 5,
          "p25": 5,
          "p75": 5,
          "cv": 0,
          "max": 5
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 0,
          "max": 3
        },
        "change": -40,
        "low": -40,
        "high": -40
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "bb6e334",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 0,
    "mbps": 0,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 137.75,
          "medianRange": [
            133.80000000004657,
            142.5
          ],
          "p25": 131.94999999983702,
          "p25Range": [
            127.82500000006985,
            137.77500000002328
          ],
          "p75": 141.04999999993015,
          "p75Range": [
            137.14999999990687,
            148.52500000002328
          ],
          "cv": 6.171132724423384,
          "cvRange": [
            5.055034907085504,
            8.26866061354367
          ],
          "max": 164,
          "maxRange": [
            146.5,
            183.70000000018626
          ]
        },
        "preload": {
          "median": 133.89999999990687,
          "medianRange": [
            127.5,
            135.30000000004657
          ],
          "p25": 129.4499999997206,
          "p25Range": [
            121.24999999988358,
            131.67499999981374
          ],
          "p75": 138.12500000011642,
          "p75Range": [
            134.04999999993015,
            139.15000000002328
          ],
          "cv": 5.387685836593538,
          "cvRange": [
            4.246180873485083,
            7.02312481707391
          ],
          "max": 151.5,
          "maxRange": [
            144.89999999990687,
            152.40000000037253
          ]
        },
        "change": -4.708520179405362,
        "changeRange": [
          -5.05263157891469,
          -2.7949183303761393
        ],
        "low": -7.614035087621264,
        "lowRange": [
          -7.735426008861509,
          -5.553539020069342
        ],
        "high": -1.2705530640657785,
        "highRange": [
          -3.2271929825247607,
          0.18148820326678766
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 152,
          "medianRange": [
            148,
            160
          ],
          "p25": 148,
          "p25Range": [
            144,
            152
          ],
          "p75": 156,
          "p75Range": [
            152,
            164
          ],
          "cv": 6.251319919046797,
          "cvRange": [
            4.600266085303938,
            7.323753877281803
          ],
          "max": 184,
          "maxRange": [
            164,
            192
          ]
        },
        "preload": {
          "median": 148,
          "medianRange": [
            144,
            152
          ],
          "p25": 144,
          "p25Range": [
            139,
            148
          ],
          "p75": 152,
          "p75Range": [
            148,
            156
          ],
          "cv": 4.415375558079132,
          "cvRange": [
            4.338474333516467,
            6.092213748867303
          ],
          "max": 164,
          "maxRange": [
            160,
            168
          ]
        },
        "change": -2.7027027027027026,
        "changeRange": [
          -5,
          -2.6315789473684212
        ],
        "low": -5.2631578947368425,
        "lowRange": [
          -8.108108108108109,
          -5
        ],
        "high": 0,
        "highRange": [
          -2.5,
          0
        ]
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 100.799,
          "p25": 100.799,
          "p75": 100.799,
          "cv": 1.4277812289796147e-14,
          "max": 100.799
        },
        "preload": {
          "median": 101.017,
          "p25": 101.017,
          "p75": 101.017,
          "cv": 7.12350000989518e-14,
          "max": 101.017
        },
        "change": 0.2162719868252555,
        "low": 0.2162719868252555,
        "high": 0.2162719868252555
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p25Range": [
            9,
            10
          ],
          "p75": 10,
          "cv": 3.9166172443235934,
          "cvRange": [
            3.6712719323836476,
            5.9155778919168815
          ],
          "max": 10
        },
        "preload": {
          "median": 9,
          "p25": 8.75,
          "p25Range": [
            8,
            9
          ],
          "p75": 10,
          "p75Range": [
            9.25,
            10
          ],
          "cv": 8.372722907061489,
          "cvRange": [
            8.300731102278288,
            8.54835020128995
          ],
          "max": 10
        },
        "change": -10,
        "low": -10,
        "high": -5,
        "highRange": [
          -10,
          -5
        ]
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "bb6e334",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "repeat": true,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 204.74999999976717,
          "medianRange": [
            201.70000000018626,
            208.35000000009313
          ],
          "p25": 202.0250000001397,
          "p25Range": [
            198.27500000002328,
            202.64999999990687
          ],
          "p75": 207.44999999995343,
          "p75Range": [
            204.59999999997672,
            210.82499999983702
          ],
          "cv": 2.37463191670448,
          "cvRange": [
            1.8042955837825074,
            3.3019349404942515
          ],
          "max": 212.60000000009313,
          "maxRange": [
            211.39999999990687,
            233.6999999997206
          ]
        },
        "preload": {
          "median": 202.85000000009313,
          "medianRange": [
            197.10000000009313,
            205.44999999995343
          ],
          "p25": 201.1999999997206,
          "p25Range": [
            194.55000000004657,
            202.5
          ],
          "p75": 207.4250000002794,
          "p75Range": [
            202.39999999979045,
            208.85000000020955
          ],
          "cv": 3.051496713443058,
          "cvRange": [
            2.7992331494863767,
            3.2091964034300413
          ],
          "max": 228.79999999981374,
          "maxRange": [
            217.70000000018626,
            229.8000000002794
          ]
        },
        "change": -1.391888648974515,
        "changeRange": [
          -2.2806147744615193,
          -0.9279609278027827
        ],
        "low": -2.3038156948774904,
        "lowRange": [
          -3.5696579078728883,
          -2.0024420024897656
        ],
        "high": 0.19536019542864627,
        "highRange": [
          -0.5949429846041175,
          1.0559155266260813
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 172,
          "medianRange": [
            168,
            172
          ],
          "p25": 168,
          "p25Range": [
            164,
            168
          ],
          "p75": 172,
          "p75Range": [
            172,
            176
          ],
          "cv": 3.214235876591891,
          "cvRange": [
            2.2937559665284684,
            3.93314337221796
          ],
          "max": 180,
          "maxRange": [
            180,
            196
          ]
        },
        "preload": {
          "median": 168,
          "medianRange": [
            164,
            172
          ],
          "p25": 167,
          "p25Range": [
            160,
            168
          ],
          "p75": 173,
          "p75Range": [
            169,
            176
          ],
          "cv": 4.229477021518006,
          "cvRange": [
            3.9615378577160825,
            4.296280834319265
          ],
          "max": 196,
          "maxRange": [
            180,
            196
          ]
        },
        "change": -2.3255813953488373,
        "changeRange": [
          -2.380952380952381,
          0
        ],
        "low": -4.651162790697675,
        "lowRange": [
          -4.761904761904762,
          -2.3255813953488373
        ],
        "high": 0
      },
      {
        "name": "requests",
        "unit": "",
        "plain": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "preload": {
          "median": 11,
          "p25": 11,
          "p75": 11,
          "cv": 0,
          "max": 11
        },
        "change": 0,
        "low": 0,
        "high": 0
      },
      {
        "name": "transferred",
        "unit": "kB",
        "plain": {
          "median": 0.9,
          "p25": 0.9,
          "p75": 0.9,
          "cv": 8.745073269960192e-14,
          "max": 0.9
        },
        "preload": {
          "median": 0.9,
          "p25": 0.9,
          "p75": 0.9,
          "cv": 8.745073269960192e-14,
          "max": 0.9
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
          "median": 2,
          "p25": 2,
          "p75": 2,
          "cv": 14.467705244052379,
          "cvRange": [
            10.76689892015377,
            16.819548155339046
          ],
          "max": 3
        },
        "change": 0,
        "low": 0,
        "high": 0
      }
    ]
  }
];
