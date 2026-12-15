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
    "date": "2026-12-14",
    "commit": "216d8ab",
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
          "median": 254.94999999983702,
          "p25": 250,
          "p75": 263.3999999999651,
          "cv": 3.847074954782095,
          "max": 283.9000000001397
        },
        "preload": {
          "median": 206.80000000004657,
          "p25": 200.67499999998836,
          "p75": 216.44999999995343,
          "cv": 7.165236879911733,
          "max": 259.69999999995343
        },
        "change": -18.886056089359183,
        "low": -20.96489507750697,
        "high": -16.23847813298676
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 248,
          "p25": 244,
          "p75": 257,
          "cv": 3.8367393878748333,
          "max": 272
        },
        "preload": {
          "median": 200,
          "p25": 195,
          "p75": 209,
          "cv": 7.577215668510805,
          "max": 252
        },
        "change": -19.35483870967742,
        "low": -20.967741935483872,
        "high": -16.93548387096774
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
          "median": 87.747,
          "p25": 87.747,
          "p75": 87.747,
          "cv": 6.56063090931502e-14,
          "max": 87.747
        },
        "preload": {
          "median": 87.806,
          "p25": 87.806,
          "p75": 87.806,
          "cv": 3.2781112930760115e-14,
          "max": 87.806
        },
        "change": 0.06723876599769507,
        "low": 0.06723876599769507,
        "high": 0.06723876599769507
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 6,
          "p25": 6,
          "p75": 6,
          "cv": 0,
          "max": 6
        },
        "preload": {
          "median": 4,
          "p25": 4,
          "p75": 4,
          "cv": 0,
          "max": 4
        },
        "change": -33.333333333333336,
        "low": -33.333333333333336,
        "high": -33.333333333333336
      }
    ]
  },
  {
    "date": "2026-12-14",
    "commit": "216d8ab",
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
          "median": 400.7499999998836,
          "p25": 396.2500000000582,
          "p75": 407.125,
          "cv": 2.5125252766803006,
          "max": 431.9000000001397
        },
        "preload": {
          "median": 300.5999999999767,
          "p25": 296.82500000018626,
          "p75": 312.3500000000349,
          "cv": 5.1164105202705175,
          "max": 368.79999999981374
        },
        "change": -24.990642545211717,
        "low": -26.12601372429202,
        "high": -23.019338739869443
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 364,
          "p25": 360,
          "p75": 372,
          "cv": 2.6286835898152976,
          "max": 396
        },
        "preload": {
          "median": 266,
          "p25": 260,
          "p75": 276,
          "cv": 5.856205979776004,
          "max": 336
        },
        "change": -26.923076923076923,
        "low": -28.571428571428573,
        "high": -25.274725274725274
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
          "median": 87.747,
          "p25": 87.747,
          "p75": 87.747,
          "cv": 6.56063090931502e-14,
          "max": 87.747
        },
        "preload": {
          "median": 87.806,
          "p25": 87.806,
          "p75": 87.806,
          "cv": 3.2781112930760115e-14,
          "max": 87.806
        },
        "change": 0.06723876599769507,
        "low": 0.06723876599769507,
        "high": 0.06723876599769507
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 5,
          "p25": 5,
          "p75": 5,
          "cv": 7.02175311339397,
          "max": 6
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 11.480009058406015,
          "max": 4
        },
        "change": -40,
        "low": -40,
        "high": -40
      }
    ]
  },
  {
    "date": "2026-12-14",
    "commit": "216d8ab",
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
          "median": 629.25,
          "p25": 626.6499999999651,
          "p75": 633.9499999998952,
          "cv": 1.060786080781598,
          "max": 651.1999999999534
        },
        "preload": {
          "median": 441.45000000006985,
          "p25": 437.19999999995343,
          "p75": 449.9000000001397,
          "cv": 2.7167984722011664,
          "max": 495
        },
        "change": -29.845053635268997,
        "low": -30.425109257081647,
        "high": -29.16944775525384
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 540,
          "p25": 536,
          "p75": 544,
          "cv": 1.3573297393499386,
          "max": 564
        },
        "preload": {
          "median": 356,
          "p25": 352,
          "p75": 364,
          "cv": 3.692014770168736,
          "max": 420
        },
        "change": -34.074074074074076,
        "low": -34.81481481481482,
        "high": -33.333333333333336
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
          "median": 87.747,
          "p25": 87.747,
          "p75": 87.747,
          "cv": 6.56063090931502e-14,
          "max": 87.747
        },
        "preload": {
          "median": 87.806,
          "p25": 87.806,
          "p75": 87.806,
          "cv": 3.2781112930760115e-14,
          "max": 87.806
        },
        "change": 0.06723876599769507,
        "low": 0.06723876599769507,
        "high": 0.06723876599769507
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
    "date": "2026-12-14",
    "commit": "216d8ab",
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
          "median": 630.6500000000233,
          "p25": 628.6499999999651,
          "p75": 634.4749999999185,
          "cv": 0.9391318761805684,
          "max": 659.3999999999069
        },
        "preload": {
          "median": 445.2499999998836,
          "p25": 442.5500000001048,
          "p75": 450.1249999998836,
          "cv": 1.749557811205512,
          "max": 483.79999999981374
        },
        "change": -29.398239911223794,
        "low": -29.74708633950467,
        "high": -28.993895187537113
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 540,
          "p25": 540,
          "p75": 544,
          "cv": 1.2681884756098492,
          "max": 572
        },
        "preload": {
          "median": 364,
          "p25": 356,
          "p75": 364,
          "cv": 2.804820575950482,
          "max": 412
        },
        "change": -32.592592592592595,
        "low": -34.074074074074076,
        "high": -32.592592592592595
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
          "median": 87.747,
          "p25": 87.747,
          "p75": 87.747,
          "cv": 6.56063090931502e-14,
          "max": 87.747
        },
        "preload": {
          "median": 87.806,
          "p25": 87.806,
          "p75": 87.806,
          "cv": 3.2781112930760115e-14,
          "max": 87.806
        },
        "change": 0.06723876599769507,
        "low": 0.06723876599769507,
        "high": 0.06723876599769507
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
    "date": "2026-12-14",
    "commit": "216d8ab",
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
          "median": 158.95000000006985,
          "p25": 154.17500000016298,
          "p75": 164.95000000012806,
          "cv": 5.613741569723222,
          "max": 191.89999999990687
        },
        "preload": {
          "median": 151.29999999981374,
          "p25": 146.1249999999418,
          "p75": 154.65000000002328,
          "cv": 6.185459602915043,
          "max": 197.89999999990687
        },
        "change": -4.812834224757944,
        "low": -8.085089650596407,
        "high": -2.673796791296195
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 174,
          "p25": 172,
          "p75": 177,
          "cv": 4.630157539165988,
          "max": 208
        },
        "preload": {
          "median": 168,
          "p25": 164,
          "p75": 172,
          "cv": 6.462477200992258,
          "max": 220
        },
        "change": -3.4482758620689653,
        "low": -6.896551724137931,
        "high": -2.2988505747126435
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
          "median": 87.747,
          "p25": 87.747,
          "p75": 87.747,
          "cv": 6.56063090931502e-14,
          "max": 87.747
        },
        "preload": {
          "median": 87.806,
          "p25": 87.806,
          "p75": 87.806,
          "cv": 3.2781112930760115e-14,
          "max": 87.806
        },
        "change": 0.06723876599769507,
        "low": 0.06723876599769507,
        "high": 0.06723876599769507
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p75": 10,
          "cv": 3.068907172980806,
          "max": 10
        },
        "preload": {
          "median": 9,
          "p25": 9,
          "p75": 10,
          "cv": 8.54835020128995,
          "max": 10
        },
        "change": -10,
        "low": -10,
        "high": -10
      }
    ]
  },
  {
    "date": "2026-12-14",
    "commit": "216d8ab",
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
          "median": 222.5500000002794,
          "p25": 219.49999999988358,
          "p75": 226.20000000018626,
          "cv": 2.22847315867411,
          "max": 232.5
        },
        "preload": {
          "median": 218.14999999990687,
          "p25": 215.17499999993015,
          "p75": 225.07499999995343,
          "cv": 4.147709249609087,
          "max": 254.39999999990687
        },
        "change": -1.9770838015578545,
        "low": -3.2352280386206314,
        "high": 0.04549539443250604
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 188,
          "p25": 184,
          "p75": 192,
          "cv": 3.1926485899343495,
          "max": 200
        },
        "preload": {
          "median": 184,
          "p25": 180,
          "p75": 192,
          "cv": 5.301489774668174,
          "max": 220
        },
        "change": -2.127659574468085,
        "low": -2.127659574468085,
        "high": 2.127659574468085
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
          "cv": 16.819548155339046,
          "max": 3
        },
        "preload": {
          "median": 2,
          "p25": 2,
          "p75": 3,
          "cv": 28.644594961577315,
          "max": 4
        },
        "change": 0,
        "low": 0,
        "high": 50
      }
    ]
  }
];
