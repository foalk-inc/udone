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
    "commit": "28e8e6f",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 20,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 226.90000000002328,
          "medianRange": [
            220.44999999995343,
            254.9000000001397
          ],
          "p25": 220.40000000002328,
          "p25Range": [
            214.8499999999185,
            248.20000000018626
          ],
          "p75": 231.5000000000582,
          "p75Range": [
            227.70000000001164,
            261.5999999998603
          ],
          "cv": 4.392448231745145,
          "cvRange": [
            3.4131829083756737,
            5.940279202723555
          ],
          "max": 247.5,
          "maxRange": [
            240.29999999981374,
            319.3000000002794
          ]
        },
        "preload": {
          "median": 180.04999999993015,
          "medianRange": [
            176.60000000009313,
            201.05000000004657
          ],
          "p25": 172.35000000003492,
          "p25Range": [
            171.8749999999418,
            196.70000000018626
          ],
          "p75": 190.875,
          "p75Range": [
            185,
            209.44999999995343
          ],
          "cv": 6.395674120080928,
          "cvRange": [
            5.491496624354706,
            7.4732927986506645
          ],
          "max": 220.39999999990687,
          "maxRange": [
            220.30000000004657,
            231.5
          ]
        },
        "change": -20.647862494529893,
        "changeRange": [
          -21.125931737961405,
          -19.891131775853736
        ],
        "low": -22.680880018099327,
        "lowRange": [
          -23.71088585281668,
          -22.16555511955356
        ],
        "high": -18.40017628906095,
        "highRange": [
          -18.634758728900803,
          -17.304944431860285
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 216,
          "medianRange": [
            208,
            248
          ],
          "p25": 211,
          "p25Range": [
            203,
            243
          ],
          "p75": 224,
          "p75Range": [
            212,
            253
          ],
          "cv": 4.782234679077823,
          "cvRange": [
            3.9371466475862618,
            6.025777906451216
          ],
          "max": 236,
          "maxRange": [
            232,
            308
          ]
        },
        "preload": {
          "median": 168,
          "medianRange": [
            164,
            196
          ],
          "p25": 160,
          "p25Range": [
            160,
            188
          ],
          "p75": 180,
          "p75Range": [
            173,
            204
          ],
          "cv": 7.0515622142657035,
          "cvRange": [
            5.780044176366188,
            8.543618033218811
          ],
          "max": 212,
          "maxRange": [
            204,
            228
          ]
        },
        "change": -21.153846153846153,
        "changeRange": [
          -22.22222222222222,
          -20.967741935483872
        ],
        "low": -23.387096774193548,
        "lowRange": [
          -24.074074074074073,
          -23.076923076923077
        ],
        "high": -19.35483870967742,
        "highRange": [
          -19.444444444444443,
          -18.26923076923077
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
          "median": 100.784,
          "p25": 100.784,
          "p75": 100.784,
          "cv": 7.139968650773737e-14,
          "max": 100.784
        },
        "preload": {
          "median": 101.004,
          "p25": 101.004,
          "p75": 101.004,
          "cv": 7.124416859724182e-14,
          "max": 101.004
        },
        "change": 0.21828861724083073,
        "low": 0.21828861724083073,
        "high": 0.21828861724083073
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 5,
          "medianRange": [
            5,
            6
          ],
          "p25": 5,
          "p25Range": [
            5,
            6
          ],
          "p75": 6,
          "p75Range": [
            5,
            6
          ],
          "cv": 2.624296813417742,
          "cvRange": [
            0,
            8.756518507401077
          ],
          "max": 6,
          "maxRange": [
            5,
            7
          ]
        },
        "preload": {
          "median": 3,
          "medianRange": [
            3,
            4
          ],
          "p25": 3,
          "p25Range": [
            3,
            4
          ],
          "p75": 3.25,
          "p75Range": [
            3,
            4
          ],
          "cv": 5.226905223418809,
          "cvRange": [
            0,
            13.493200297031219
          ],
          "max": 4
        },
        "change": -40,
        "changeRange": [
          -40,
          -33.333333333333336
        ],
        "low": -40,
        "lowRange": [
          -40,
          -33.333333333333336
        ],
        "high": -40,
        "highRange": [
          -40,
          -33.333333333333336
        ]
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "28e8e6f",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 50,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 369.5000000001164,
          "medianRange": [
            354.5999999999767,
            391.14999999990687
          ],
          "p25": 362.8499999999767,
          "p25Range": [
            350.5749999998952,
            386.2750000001397
          ],
          "p75": 377.0000000001164,
          "p75Range": [
            360.44999999995343,
            397.02499999990687
          ],
          "cv": 2.365473874960459,
          "cvRange": [
            2.1348293403280474,
            2.5616427766332803
          ],
          "max": 389.10000000009313,
          "maxRange": [
            382.5,
            415.70000000018626
          ]
        },
        "preload": {
          "median": 270.2499999998836,
          "medianRange": [
            259.0999999999767,
            292.60000000009313
          ],
          "p25": 261.80000000004657,
          "p25Range": [
            254.19999999983702,
            284.92500000004657
          ],
          "p75": 277.17500000004657,
          "p75Range": [
            268.3999999999651,
            300.29999999993015
          ],
          "cv": 3.6975830619306076,
          "cvRange": [
            3.4891785787537977,
            5.1449134667593786
          ],
          "max": 314.39999999990687,
          "maxRange": [
            288.89999999990687,
            321.10000000009313
          ]
        },
        "change": -26.8606224628421,
        "changeRange": [
          -26.931754089116264,
          -25.194938003281912
        ],
        "low": -28.243090806551002,
        "lowRange": [
          -28.606562922876584,
          -27.163492266400436
        ],
        "high": -24.830852503375127,
        "highRange": [
          -25.69091934570397,
          -23.418126038573977
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 328,
          "medianRange": [
            310,
            356
          ],
          "p25": 320,
          "p25Range": [
            304,
            348
          ],
          "p75": 336,
          "p75Range": [
            316,
            360
          ],
          "cv": 2.669592317646558,
          "cvRange": [
            2.4519605232118704,
            2.8408911211939203
          ],
          "max": 348,
          "maxRange": [
            336,
            388
          ]
        },
        "preload": {
          "median": 228,
          "medianRange": [
            216,
            258
          ],
          "p25": 224,
          "p25Range": [
            212,
            248
          ],
          "p75": 240,
          "p75Range": [
            228,
            264
          ],
          "cv": 4.558934385119754,
          "cvRange": [
            3.9890102865811112,
            5.944245542377501
          ],
          "max": 276,
          "maxRange": [
            252,
            284
          ]
        },
        "change": -30.322580645161292,
        "changeRange": [
          -30.48780487804878,
          -27.528089887640448
        ],
        "low": -31.70731707317073,
        "lowRange": [
          -32.25806451612903,
          -30.337078651685392
        ],
        "high": -27.4390243902439,
        "highRange": [
          -28.387096774193548,
          -25.84269662921348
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
          "median": 100.784,
          "p25": 100.784,
          "p75": 100.784,
          "cv": 7.139968650773737e-14,
          "max": 100.784
        },
        "preload": {
          "median": 101.004,
          "p25": 101.004,
          "p75": 101.004,
          "cv": 7.124416859724182e-14,
          "max": 101.004
        },
        "change": 0.21828861724083073,
        "low": 0.21828861724083073,
        "high": 0.21828861724083073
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
    "commit": "28e8e6f",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 609.4499999999534,
          "medianRange": [
            602.0500000000466,
            626.1999999999534
          ],
          "p25": 604.6500000001397,
          "p25Range": [
            599.8999999999069,
            621.9250000000466
          ],
          "p75": 614.9750000002095,
          "p75Range": [
            608.0499999999302,
            631.125
          ],
          "cv": 1.119120503835486,
          "cvRange": [
            0.9824068852869763,
            1.2768897494038733
          ],
          "max": 640.5999999996275,
          "maxRange": [
            624.2000000001863,
            648.6000000000931
          ]
        },
        "preload": {
          "median": 415.0999999998603,
          "medianRange": [
            399.5999999998603,
            443.3499999998603
          ],
          "p25": 409.72500000020955,
          "p25Range": [
            397.2500000000582,
            433.5250000002561
          ],
          "p75": 420.8499999997439,
          "p75Range": [
            414.9000000000815,
            451.87500000023283
          ],
          "cv": 2.4847630571224997,
          "cvRange": [
            2.428919094401764,
            3.0152614532524766
          ],
          "max": 449,
          "maxRange": [
            438.39999999990687,
            462.70000000018626
          ]
        },
        "change": -31.889408483076213,
        "changeRange": [
          -33.62677518481365,
          -29.199936122661565
        ],
        "low": -32.73443268521048,
        "lowRange": [
          -34.19981729094324,
          -30.44574417117982
        ],
        "high": -31.159036836480738,
        "highRange": [
          -31.757951997369734,
          -28.505269881903374
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 516,
          "medianRange": [
            508,
            536
          ],
          "p25": 512,
          "p25Range": [
            504,
            532
          ],
          "p75": 521,
          "p75Range": [
            512,
            540
          ],
          "cv": 1.3853442300978374,
          "cvRange": [
            1.3312417141169295,
            1.8857842815304073
          ],
          "max": 560,
          "maxRange": [
            536,
            560
          ]
        },
        "preload": {
          "median": 324,
          "medianRange": [
            304,
            352
          ],
          "p25": 316,
          "p25Range": [
            303,
            347
          ],
          "p75": 329,
          "p75Range": [
            320,
            361
          ],
          "cv": 3.3317679996996183,
          "cvRange": [
            2.7330150410996805,
            3.9333195917817174
          ],
          "max": 356,
          "maxRange": [
            348,
            372
          ]
        },
        "change": -37.2093023255814,
        "changeRange": [
          -40.15748031496063,
          -34.32835820895522
        ],
        "low": -38.75968992248062,
        "lowRange": [
          -40.94488188976378,
          -35.07462686567164
        ],
        "high": -36.434108527131784,
        "highRange": [
          -37.79527559055118,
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
          "median": 100.784,
          "p25": 100.784,
          "p75": 100.784,
          "cv": 7.139968650773737e-14,
          "max": 100.784
        },
        "preload": {
          "median": 101.004,
          "p25": 101.004,
          "p75": 101.004,
          "cv": 7.124416859724182e-14,
          "max": 101.004
        },
        "change": 0.21828861724083073,
        "low": 0.21828861724083073,
        "high": 0.21828861724083073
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
    "commit": "28e8e6f",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "http/1.1",
    "rttMs": 100,
    "mbps": 20,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 605.5999999998603,
          "medianRange": [
            599.4499999999534,
            620.7000000001863
          ],
          "p25": 604.3249999999534,
          "p25Range": [
            598.2499999998836,
            617.9250000000466
          ],
          "p75": 607.6499999997905,
          "p75Range": [
            601.125,
            623
          ],
          "cv": 0.5302924105421358,
          "cvRange": [
            0.48647280695755574,
            0.6840480794828964
          ],
          "max": 617.1999999997206,
          "maxRange": [
            609.3999999999069,
            634.3000000002794
          ]
        },
        "preload": {
          "median": 415.0999999998603,
          "medianRange": [
            398.3000000002794,
            432.75000000023283
          ],
          "p25": 412.3499999997439,
          "p25Range": [
            396.97500000009313,
            429.45000000006985
          ],
          "p75": 417.12499999976717,
          "p75Range": [
            399.82500000018626,
            434.82500000018626
          ],
          "cv": 1.0180902617498229,
          "cvRange": [
            0.631446807638672,
            1.1368845074267517
          ],
          "max": 427.8000000002794,
          "maxRange": [
            405.39999999990687,
            451.89999999990687
          ]
        },
        "change": -31.456406869227862,
        "changeRange": [
          -33.55575944610721,
          -30.28032866117239
        ],
        "low": -31.778401585204396,
        "lowRange": [
          -33.697556093050075,
          -30.675044304830443
        ],
        "high": -31.134412153289777,
        "highRange": [
          -33.37225790304934,
          -29.893668438820374
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 512,
          "medianRange": [
            504,
            532
          ],
          "p25": 512,
          "p25Range": [
            504,
            528
          ],
          "p75": 516,
          "p75Range": [
            508,
            532
          ],
          "cv": 0.7599040835002003,
          "cvRange": [
            0.6262666123153694,
            0.8941986408326584
          ],
          "max": 528,
          "maxRange": [
            512,
            548
          ]
        },
        "preload": {
          "median": 324,
          "medianRange": [
            304,
            344
          ],
          "p25": 320,
          "p25Range": [
            300,
            344
          ],
          "p75": 325,
          "p75Range": [
            304,
            348
          ],
          "cv": 1.6128399813117877,
          "cvRange": [
            1.030715646443258,
            1.622366359031795
          ],
          "max": 340,
          "maxRange": [
            312,
            368
          ]
        },
        "change": -36.71875,
        "changeRange": [
          -39.682539682539684,
          -35.338345864661655
        ],
        "low": -37.109375,
        "lowRange": [
          -40.07936507936508,
          -35.338345864661655
        ],
        "high": -36.71875,
        "highRange": [
          -39.682539682539684,
          -34.21052631578947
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
          "median": 100.784,
          "p25": 100.784,
          "p75": 100.784,
          "cv": 7.139968650773737e-14,
          "max": 100.784
        },
        "preload": {
          "median": 101.004,
          "p25": 101.004,
          "p75": 101.004,
          "cv": 7.124416859724182e-14,
          "max": 101.004
        },
        "change": 0.21828861724083073,
        "low": 0.21828861724083073,
        "high": 0.21828861724083073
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
    "commit": "28e8e6f",
    "browser": "Chrome/158.0.8127.88",
    "protocol": "h2",
    "rttMs": 0,
    "mbps": 0,
    "runs": 40,
    "stalled": {},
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 110.44999999995343,
          "medianRange": [
            99.4000000001397,
            135.79999999981374
          ],
          "p25": 108.74999999988358,
          "p25Range": [
            96.27499999990687,
            129.72500000020955
          ],
          "p75": 113.4000000001397,
          "p75Range": [
            103.40000000002328,
            141.87499999988358
          ],
          "cv": 5.601064772080387,
          "cvRange": [
            4.455863473109708,
            7.287191090048912
          ],
          "max": 127.1999999997206,
          "maxRange": [
            125.60000000009313,
            153.1999999997206
          ]
        },
        "preload": {
          "median": 104.05000000004657,
          "medianRange": [
            95.80000000004657,
            132.75000000023283
          ],
          "p25": 100.84999999997672,
          "p25Range": [
            91.2750000001397,
            128.75000000023283
          ],
          "p75": 109.5,
          "p75Range": [
            99.52500000002328,
            137.19999999983702
          ],
          "cv": 7.188254603855578,
          "cvRange": [
            6.094575256784416,
            8.606046637617487
          ],
          "max": 121.20000000018626,
          "maxRange": [
            114.29999999981374,
            192.60000000009313
          ]
        },
        "change": -3.621730382382367,
        "changeRange": [
          -5.794477138895035,
          -2.245949926056766
        ],
        "low": -7.595573440685891,
        "lowRange": [
          -8.103214124210083,
          -5.3019145802423635
        ],
        "high": 0.20120724317939853,
        "highRange": [
          -1.765504753240612,
          0.33136966123273276
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 124,
          "medianRange": [
            108,
            152
          ],
          "p25": 120,
          "p25Range": [
            104,
            144
          ],
          "p75": 128,
          "p75Range": [
            112,
            157
          ],
          "cv": 5.693260264379035,
          "cvRange": [
            5.114723290163509,
            6.185911219361139
          ],
          "max": 140,
          "maxRange": [
            132,
            168
          ]
        },
        "preload": {
          "median": 120,
          "medianRange": [
            104,
            150
          ],
          "p25": 116,
          "p25Range": [
            100,
            144
          ],
          "p75": 124,
          "p75Range": [
            109,
            156
          ],
          "cv": 6.742424676577625,
          "cvRange": [
            5.903307861907275,
            7.116884867094097
          ],
          "max": 136,
          "maxRange": [
            124,
            200
          ]
        },
        "change": -3.225806451612903,
        "changeRange": [
          -3.7037037037037037,
          -1.3157894736842106
        ],
        "low": -5.555555555555555,
        "lowRange": [
          -6.451612903225806,
          -3.9473684210526314
        ],
        "high": 0,
        "highRange": [
          -1.6129032258064515,
          2.6315789473684212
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
          "median": 100.784,
          "p25": 100.784,
          "p75": 100.784,
          "cv": 7.139968650773737e-14,
          "max": 100.784
        },
        "preload": {
          "median": 101.004,
          "p25": 101.004,
          "p75": 101.004,
          "cv": 7.124416859724182e-14,
          "max": 101.004
        },
        "change": 0.21828861724083073,
        "low": 0.21828861724083073,
        "high": 0.21828861724083073
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p75": 10,
          "cv": 3.9166172443235934,
          "cvRange": [
            3.068907172980806,
            4.331722633623758
          ],
          "max": 10
        },
        "preload": {
          "median": 9,
          "medianRange": [
            8,
            9
          ],
          "p25": 8,
          "p25Range": [
            7,
            9
          ],
          "p75": 10,
          "p75Range": [
            9,
            10
          ],
          "cv": 10.266070049607588,
          "cvRange": [
            7.561225911397062,
            12.100949716020335
          ],
          "max": 10
        },
        "change": -10,
        "changeRange": [
          -20,
          -10
        ],
        "low": -10,
        "lowRange": [
          -20,
          -10
        ],
        "high": -10,
        "highRange": [
          -15,
          0
        ]
      }
    ]
  },
  {
    "date": "2026-12-17",
    "commit": "28e8e6f",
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
    ],
    "metrics": [
      {
        "name": "ready",
        "unit": "ms",
        "plain": {
          "median": 183.69999999995343,
          "medianRange": [
            174.44999999995343,
            202.25000000023283
          ],
          "p25": 180.6500000001397,
          "p25Range": [
            173,
            199.57500000006985
          ],
          "p75": 187.07499999995343,
          "p75Range": [
            177.625,
            205.99999999988358
          ],
          "cv": 2.3514232968127593,
          "cvRange": [
            1.726326902843628,
            2.75973775941616
          ],
          "max": 193.3000000002794,
          "maxRange": [
            182.60000000009313,
            224.5
          ]
        },
        "preload": {
          "median": 180.4000000001397,
          "medianRange": [
            171.64999999990687,
            201.85000000009313
          ],
          "p25": 178.0250000001397,
          "p25Range": [
            169.85000000009313,
            199.84999999997672
          ],
          "p75": 184.55000000004657,
          "p75Range": [
            173.39999999990687,
            204.62499999965075
          ],
          "cv": 2.4598768744925206,
          "cvRange": [
            1.9501258869648446,
            2.62732480366985
          ],
          "max": 196.79999999981374,
          "maxRange": [
            184.1999999997206,
            223.89999999990687
          ]
        },
        "change": -1.6050444253638942,
        "changeRange": [
          -1.7964071855278019,
          -0.19777503097119303
        ],
        "low": -2.7228432215541805,
        "lowRange": [
          -3.0756668481987646,
          -1.7305315207389185
        ],
        "high": -0.1088731627368883,
        "highRange": [
          -0.8311837205041457,
          0.9153275649347482
        ]
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 146,
          "medianRange": [
            130,
            168
          ],
          "p25": 140,
          "p25Range": [
            128,
            164
          ],
          "p75": 148,
          "p75Range": [
            132,
            172
          ],
          "cv": 2.9903334847927945,
          "cvRange": [
            2.6723660878504853,
            3.349605090730772
          ],
          "max": 152,
          "maxRange": [
            136,
            184
          ]
        },
        "preload": {
          "median": 140,
          "medianRange": [
            128,
            168
          ],
          "p25": 136,
          "p25Range": [
            124,
            164
          ],
          "p75": 144,
          "p75Range": [
            128,
            172
          ],
          "cv": 4.8189241749265,
          "cvRange": [
            3.4880497992087185,
            4.8510203925967526
          ],
          "max": 168,
          "maxRange": [
            160,
            188
          ]
        },
        "change": -1.5384615384615385,
        "changeRange": [
          -4.109589041095891,
          0
        ],
        "low": -5.47945205479452,
        "lowRange": [
          -6.153846153846154,
          -2.380952380952381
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
          "cv": 0,
          "cvRange": [
            0,
            12.855266642743059
          ],
          "max": 2,
          "maxRange": [
            2,
            3
          ]
        },
        "change": 0,
        "low": 0,
        "high": 0
      }
    ]
  }
];
