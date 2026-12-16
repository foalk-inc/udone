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
    "date": "2026-12-16",
    "commit": "5818957",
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
          "median": 229.84999999997672,
          "p25": 224.4749999998603,
          "p75": 234.79999999987194,
          "cv": 4.618432557716863,
          "max": 261.30000000004657
        },
        "preload": {
          "median": 180,
          "p25": 173.3499999998603,
          "p75": 183.82499999983702,
          "cv": 4.262477685806039,
          "max": 194.69999999995343
        },
        "change": -21.688057428749953,
        "low": -23.602893191212026,
        "high": -19.57798564291381
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 216,
          "p25": 212,
          "p75": 224,
          "cv": 4.837029146357338,
          "max": 248
        },
        "preload": {
          "median": 168,
          "p25": 163,
          "p75": 172,
          "cv": 4.620923506586102,
          "max": 188
        },
        "change": -22.22222222222222,
        "low": -25.925925925925927,
        "high": -20.37037037037037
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
          "median": 89.342,
          "p25": 89.342,
          "p75": 89.342,
          "cv": 8.054382043155294e-14,
          "max": 89.342
        },
        "preload": {
          "median": 89.4,
          "p25": 89.4,
          "p75": 89.4,
          "cv": 6.439325284112575e-14,
          "max": 89.4
        },
        "change": 0.06491907501511823,
        "low": 0.06491907501511823,
        "high": 0.06491907501511823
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
    "date": "2026-12-16",
    "commit": "5818957",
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
          "median": 368.19999999995343,
          "p25": 365.2249999998603,
          "p75": 371.20000000006985,
          "cv": 1.9219637594552066,
          "max": 396.69999999995343
        },
        "preload": {
          "median": 266.94999999995343,
          "p25": 263.04999999998836,
          "p75": 277.4749999999767,
          "cv": 5.111194957928813,
          "max": 312.39999999990687
        },
        "change": -27.498642042371756,
        "low": -28.272677892478626,
        "high": -24.918522542162282
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 324,
          "p25": 324,
          "p75": 328,
          "cv": 2.0888302693157694,
          "max": 352
        },
        "preload": {
          "median": 226,
          "p25": 220,
          "p75": 236,
          "cv": 6.2273512510072475,
          "max": 276
        },
        "change": -30.246913580246915,
        "low": -32.098765432098766,
        "high": -28.395061728395063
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
          "median": 89.342,
          "p25": 89.342,
          "p75": 89.342,
          "cv": 8.054382043155294e-14,
          "max": 89.342
        },
        "preload": {
          "median": 89.4,
          "p25": 89.4,
          "p75": 89.4,
          "cv": 6.439325284112575e-14,
          "max": 89.4
        },
        "change": 0.06491907501511823,
        "low": 0.06491907501511823,
        "high": 0.06491907501511823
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
    "date": "2026-12-16",
    "commit": "5818957",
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
          "median": 615.25,
          "p25": 612.2499999998836,
          "p75": 620.0999999999767,
          "cv": 1.0741445445458655,
          "max": 632.6999999999534
        },
        "preload": {
          "median": 415.2500000001164,
          "p25": 407.67500000004657,
          "p75": 422.1249999998836,
          "cv": 2.2321669584024417,
          "max": 438.39999999990687
        },
        "change": -32.50711093049713,
        "low": -33.61235270216117,
        "high": -31.96261682243322
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 520,
          "p25": 516,
          "p75": 528,
          "cv": 1.4297731518311811,
          "max": 540
        },
        "preload": {
          "median": 320,
          "p25": 316,
          "p75": 328,
          "cv": 2.946988683984866,
          "max": 344
        },
        "change": -38.46153846153846,
        "low": -40,
        "high": -37.69230769230769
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
          "median": 89.342,
          "p25": 89.342,
          "p75": 89.342,
          "cv": 8.054382043155294e-14,
          "max": 89.342
        },
        "preload": {
          "median": 89.4,
          "p25": 89.4,
          "p75": 89.4,
          "cv": 6.439325284112575e-14,
          "max": 89.4
        },
        "change": 0.06491907501511823,
        "low": 0.06491907501511823,
        "high": 0.06491907501511823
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
    "date": "2026-12-16",
    "commit": "5818957",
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
          "median": 613.0499999999302,
          "p25": 610.7500000000582,
          "p75": 615.0499999999884,
          "cv": 0.7670461286369223,
          "max": 629.8999999999069
        },
        "preload": {
          "median": 411.3499999999767,
          "p25": 408.67499999998836,
          "p75": 414.449999999837,
          "cv": 1.4841874111255509,
          "max": 428.29999999981374
        },
        "change": -32.90106842834621,
        "low": -33.23546203411461,
        "high": -32.54220699776362
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 520,
          "p25": 516,
          "p75": 524,
          "cv": 1.1076778067253952,
          "max": 544
        },
        "preload": {
          "median": 316,
          "p25": 316,
          "p75": 321,
          "cv": 1.9206469979975769,
          "max": 336
        },
        "change": -39.23076923076923,
        "low": -39.23076923076923,
        "high": -38.46153846153846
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
          "median": 89.342,
          "p25": 89.342,
          "p75": 89.342,
          "cv": 8.054382043155294e-14,
          "max": 89.342
        },
        "preload": {
          "median": 89.4,
          "p25": 89.4,
          "p75": 89.4,
          "cv": 6.439325284112575e-14,
          "max": 89.4
        },
        "change": 0.06491907501511823,
        "low": 0.06491907501511823,
        "high": 0.06491907501511823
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
    "date": "2026-12-16",
    "commit": "5818957",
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
          "median": 108.54999999993015,
          "p25": 103.82499999995343,
          "p75": 113.92499999993015,
          "cv": 8.00790866538013,
          "max": 138.19999999995343
        },
        "preload": {
          "median": 105.15000000002328,
          "p25": 100.39999999984866,
          "p75": 110.45000000006985,
          "cv": 6.94829461631778,
          "max": 126.89999999990687
        },
        "change": -3.1321971440894107,
        "low": -6.174573929127369,
        "high": 1.7054352832603195
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 116,
          "p25": 112,
          "p75": 124,
          "cv": 6.769102514464355,
          "max": 144
        },
        "preload": {
          "median": 116,
          "p25": 112,
          "p75": 120,
          "cv": 6.866374159241443,
          "max": 144
        },
        "change": 0,
        "low": -3.4482758620689653,
        "high": 3.4482758620689653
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
          "median": 89.342,
          "p25": 89.342,
          "p75": 89.342,
          "cv": 8.054382043155294e-14,
          "max": 89.342
        },
        "preload": {
          "median": 89.4,
          "p25": 89.4,
          "p75": 89.4,
          "cv": 6.439325284112575e-14,
          "max": 89.4
        },
        "change": 0.06491907501511823,
        "low": 0.06491907501511823,
        "high": 0.06491907501511823
      },
      {
        "name": "roundTrips",
        "unit": "",
        "plain": {
          "median": 10,
          "p25": 9,
          "p75": 10,
          "cv": 5.0939255880047805,
          "max": 10
        },
        "preload": {
          "median": 9,
          "p25": 8,
          "p75": 9,
          "cv": 10.239936036185613,
          "max": 10
        },
        "change": -10,
        "low": -20,
        "high": 0
      }
    ]
  },
  {
    "date": "2026-12-16",
    "commit": "5818957",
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
          "median": 189.95000000006985,
          "p25": 187.67499999993015,
          "p75": 194.3499999999185,
          "cv": 3.4243350824721435,
          "max": 215.10000000009313
        },
        "preload": {
          "median": 184.69999999995343,
          "p25": 182.04999999993015,
          "p75": 192.50000000011642,
          "cv": 4.399465889650733,
          "max": 218.89999999990687
        },
        "change": -2.763885233016312,
        "low": -4.922347986359407,
        "high": -0.6317451960794908
      },
      {
        "name": "lcp",
        "unit": "ms",
        "plain": {
          "median": 148,
          "p25": 144,
          "p75": 152,
          "cv": 5.34044031800427,
          "max": 180
        },
        "preload": {
          "median": 144,
          "p25": 140,
          "p75": 152,
          "cv": 6.318146430756136,
          "max": 180
        },
        "change": -2.7027027027027026,
        "low": -5.405405405405405,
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
          "cv": 0,
          "max": 2
        },
        "preload": {
          "median": 2,
          "p25": 2,
          "p75": 2,
          "cv": 7.808092988070072,
          "max": 3
        },
        "change": 0,
        "low": 0,
        "high": 0
      }
    ]
  }
];
