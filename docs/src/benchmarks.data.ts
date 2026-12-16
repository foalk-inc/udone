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
    "date": "2026-12-15",
    "commit": "276e5df",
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
          "median": 257.4000000000233,
          "p25": 250.89999999996508,
          "p75": 266.92499999998836,
          "cv": 5.166070213852359,
          "max": 299.30000000004657
        },
        "preload": {
          "median": 207.10000000009313,
          "p25": 203.35000000003492,
          "p75": 213.50000000011642,
          "cv": 5.643901108976096,
          "max": 263.4000000001397
        },
        "change": -19.54156954154064,
        "low": -22.610722610702474,
        "high": -17.016317016333566
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 250,
          "p25": 243,
          "p75": 260,
          "cv": 5.317093206085708,
          "max": 288
        },
        "preload": {
          "median": 198,
          "p25": 192,
          "p75": 204,
          "cv": 6.42869702429319,
          "max": 260
        },
        "change": -20.8,
        "low": -24,
        "high": -17.6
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
          "median": 87.04,
          "p25": 87.04,
          "p75": 87.04,
          "cv": 3.306960480237045e-14,
          "max": 87.04
        },
        "preload": {
          "median": 87.098,
          "p25": 87.098,
          "p75": 87.098,
          "cv": 3.304758320510602e-14,
          "max": 87.098
        },
        "change": 0.06663602941175634,
        "low": 0.06663602941175634,
        "high": 0.06663602941175634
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
    "date": "2026-12-15",
    "commit": "276e5df",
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
          "median": 401.5000000001164,
          "p25": 397.4999999999418,
          "p75": 408.2249999998603,
          "cv": 2.9178692108950837,
          "max": 450.19999999995343
        },
        "preload": {
          "median": 297.9999999998836,
          "p25": 291.95000000006985,
          "p75": 315.7250000000349,
          "cv": 4.970535779172193,
          "max": 359.39999999990687
        },
        "change": -25.778331257833827,
        "low": -27.185554171824464,
        "high": -23.673412204240016
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 368,
          "p25": 364,
          "p75": 376,
          "cv": 3.039407220328212,
          "max": 416
        },
        "preload": {
          "median": 264,
          "p25": 256,
          "p75": 276,
          "cv": 5.441097465842064,
          "max": 320
        },
        "change": -28.26086956521739,
        "low": -29.891304347826086,
        "high": -26.08695652173913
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
          "median": 87.04,
          "p25": 87.04,
          "p75": 87.04,
          "cv": 3.306960480237045e-14,
          "max": 87.04
        },
        "preload": {
          "median": 87.098,
          "p25": 87.098,
          "p75": 87.098,
          "cv": 3.304758320510602e-14,
          "max": 87.098
        },
        "change": 0.06663602941175634,
        "low": 0.06663602941175634,
        "high": 0.06663602941175634
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 5,
          "p25": 5,
          "p75": 5,
          "cv": 8.093819363947567,
          "max": 6
        },
        "preload": {
          "median": 3,
          "p25": 3,
          "p75": 3,
          "cv": 12.119925803300557,
          "max": 4
        },
        "change": -40,
        "low": -40,
        "high": -40
      }
    ]
  },
  {
    "date": "2026-12-15",
    "commit": "276e5df",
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
          "median": 631.2000000000698,
          "p25": 627.9500000000116,
          "p75": 634.2749999999651,
          "cv": 0.7614468842242197,
          "max": 649.8000000000466
        },
        "preload": {
          "median": 444.3499999998603,
          "p25": 436.97500000009313,
          "p75": 459.95000000012806,
          "cv": 3.3063669117679475,
          "max": 502.19999999995343
        },
        "change": -29.60234474020736,
        "low": -30.442015209107353,
        "high": -27.827748732537337
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 540,
          "p25": 540,
          "p75": 544,
          "cv": 0.9883875698408854,
          "max": 564
        },
        "preload": {
          "median": 360,
          "p25": 352,
          "p75": 372,
          "cv": 4.111201614961662,
          "max": 420
        },
        "change": -33.333333333333336,
        "low": -34.44444444444444,
        "high": -32.22222222222222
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
          "median": 87.04,
          "p25": 87.04,
          "p75": 87.04,
          "cv": 3.306960480237045e-14,
          "max": 87.04
        },
        "preload": {
          "median": 87.098,
          "p25": 87.098,
          "p75": 87.098,
          "cv": 3.304758320510602e-14,
          "max": 87.098
        },
        "change": 0.06663602941175634,
        "low": 0.06663602941175634,
        "high": 0.06663602941175634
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
    "date": "2026-12-15",
    "commit": "276e5df",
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
          "median": 629.0999999999767,
          "p25": 626.9249999999884,
          "p75": 631.1500000000815,
          "cv": 0.6546732810049438,
          "max": 645.1999999999534
        },
        "preload": {
          "median": 442.1500000000233,
          "p25": 439.35000000015134,
          "p75": 445.7249999999767,
          "cv": 3.9745519051480365,
          "max": 551.1999999999534
        },
        "change": -29.717056111899595,
        "low": -30.09060562709483,
        "high": -29.37529804479742
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 540,
          "p25": 536,
          "p75": 540,
          "cv": 0.9163869094551313,
          "max": 560
        },
        "preload": {
          "median": 356,
          "p25": 352,
          "p75": 360,
          "cv": 4.721862275127204,
          "max": 460
        },
        "change": -34.074074074074076,
        "low": -34.074074074074076,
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
          "median": 87.04,
          "p25": 87.04,
          "p75": 87.04,
          "cv": 3.306960480237045e-14,
          "max": 87.04
        },
        "preload": {
          "median": 87.098,
          "p25": 87.098,
          "p75": 87.098,
          "cv": 3.304758320510602e-14,
          "max": 87.098
        },
        "change": 0.06663602941175634,
        "low": 0.06663602941175634,
        "high": 0.06663602941175634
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
    "date": "2026-12-15",
    "commit": "276e5df",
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
          "median": 151.05000000004657,
          "p25": 146.2750000000815,
          "p75": 156.92500000004657,
          "cv": 6.505051097485447,
          "max": 190.5
        },
        "preload": {
          "median": 144.5,
          "p25": 138.77499999990687,
          "p75": 148.5250000000815,
          "cv": 6.250441612859889,
          "max": 174.60000000009313
        },
        "change": -4.336312479340978,
        "low": -6.719629261847173,
        "high": -1.7543859648500832
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 164,
          "p25": 160,
          "p75": 172,
          "cv": 5.910755889734427,
          "max": 204
        },
        "preload": {
          "median": 160,
          "p25": 152,
          "p75": 164,
          "cv": 6.787970549658175,
          "max": 192
        },
        "change": -2.4390243902439024,
        "low": -7.317073170731708,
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
          "median": 87.04,
          "p25": 87.04,
          "p75": 87.04,
          "cv": 3.306960480237045e-14,
          "max": 87.04
        },
        "preload": {
          "median": 87.098,
          "p25": 87.098,
          "p75": 87.098,
          "cv": 3.304758320510602e-14,
          "max": 87.098
        },
        "change": 0.06663602941175634,
        "low": 0.06663602941175634,
        "high": 0.06663602941175634
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 10,
          "p75": 10,
          "cv": 2.6876250159891004,
          "max": 10
        },
        "preload": {
          "median": 9,
          "p25": 9,
          "p75": 10,
          "cv": 7.761039068487205,
          "max": 10
        },
        "change": -10,
        "low": -10,
        "high": -5
      }
    ]
  },
  {
    "date": "2026-12-15",
    "commit": "276e5df",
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
          "median": 217.50000000011642,
          "p25": 214.30000000004657,
          "p75": 220.5999999999185,
          "cv": 3.6406071352990588,
          "max": 255.80000000004657
        },
        "preload": {
          "median": 215.00000000011642,
          "p25": 211.82500000006985,
          "p75": 218.5999999999185,
          "cv": 5.349994166411268,
          "max": 280.30000000004657
        },
        "change": -1.1494252873557067,
        "low": -2.091954022957948,
        "high": -0.04597701148352341
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 182,
          "p25": 180,
          "p75": 185,
          "cv": 4.801357336026229,
          "max": 224
        },
        "preload": {
          "median": 180,
          "p25": 176,
          "p75": 184,
          "cv": 6.106170178340186,
          "max": 236
        },
        "change": -1.098901098901099,
        "low": -2.197802197802198,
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
          "cv": 15.76150887193138,
          "max": 3
        },
        "preload": {
          "median": 2,
          "p25": 2,
          "p75": 2.25,
          "cv": 22.230168146849014,
          "max": 4
        },
        "change": 0,
        "low": 0,
        "high": 0
      }
    ]
  }
];
