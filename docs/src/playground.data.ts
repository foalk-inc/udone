// Generated from the -json output of bench/playground; see the Benchmarks page.
import type { Ranges, Replica } from "./build.data.ts";

interface PlaygroundStatValues {
  readonly median: number;
  readonly min: number;
  readonly max: number;
}

export type PlaygroundStat = PlaygroundStatValues & Ranges<PlaygroundStatValues>;

interface PlaygroundEngineValues {
  readonly name: string;
  readonly coop_coep_required: boolean;
  readonly cold_ms: PlaygroundStat;
  readonly warm_ms: PlaygroundStat;
  readonly edit_ms: PlaygroundStat;
  readonly requests: PlaygroundStat;
  readonly transfer_mb: PlaygroundStat;
  readonly js_heap_mb: PlaygroundStat;
}

export type PlaygroundEngine = PlaygroundEngineValues & Ranges<PlaygroundEngineValues>;

interface PlaygroundReportValues {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly runs: number;
  readonly edits: number;
  readonly timestamp: string;
  readonly runUrl: string;
  readonly engines: readonly PlaygroundEngine[];
  readonly replicas?: readonly Replica[];
}

export type PlaygroundReport = PlaygroundReportValues & Ranges<PlaygroundReportValues>;

export const playground: PlaygroundReport = {
  "date": "2026-12-17",
  "commit": "bb6e334",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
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
  "timestamp": "2026-12-17T19:29:52Z",
  "runUrl": "https://github.com/udone-dev/udone/actions/runs/50125610896",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1079.7,
        "medianRange": [
          1002.7,
          1113.7
        ],
        "min": 1048.2,
        "minRange": [
          952.3,
          1093.1
        ],
        "max": 1173.1,
        "maxRange": [
          1018.7,
          1221.1
        ]
      },
      "warm_ms": {
        "median": 813,
        "medianRange": [
          759.1,
          836.6
        ],
        "min": 797.8,
        "minRange": [
          724.9,
          799.6
        ],
        "max": 846.6,
        "maxRange": [
          791.7,
          855.2
        ]
      },
      "edit_ms": {
        "median": 231.4,
        "medianRange": [
          219.9,
          238.2
        ],
        "min": 145.6,
        "minRange": [
          135.8,
          150.5
        ],
        "max": 327.2,
        "maxRange": [
          287.9,
          340.5
        ]
      },
      "requests": {
        "median": 31,
        "medianRange": [
          31,
          32
        ],
        "min": 25,
        "minRange": [
          25,
          31
        ],
        "max": 33,
        "maxRange": [
          32,
          33
        ]
      },
      "transfer_mb": {
        "median": 4.3,
        "min": 4.3,
        "max": 4.3
      },
      "js_heap_mb": {
        "median": 1,
        "min": 1,
        "max": 1
      }
    },
    {
      "name": "udone-solid",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1159.5,
        "medianRange": [
          1124.1,
          1192.2
        ],
        "min": 1142.5,
        "minRange": [
          1060.3,
          1168.7
        ],
        "max": 1253.7,
        "maxRange": [
          1203.1,
          1468
        ]
      },
      "warm_ms": {
        "median": 808.3,
        "medianRange": [
          745.2,
          816.5
        ],
        "min": 772.6,
        "minRange": [
          744,
          786.5
        ],
        "max": 818.3,
        "maxRange": [
          772.7,
          827.9
        ]
      },
      "edit_ms": {
        "median": 176.6,
        "medianRange": [
          172.7,
          177.8
        ],
        "min": 121.4,
        "minRange": [
          120.9,
          133.2
        ],
        "max": 249.2,
        "maxRange": [
          205.4,
          262.9
        ]
      },
      "requests": {
        "median": 55,
        "medianRange": [
          55,
          56
        ],
        "min": 53,
        "minRange": [
          52,
          55
        ],
        "max": 56
      },
      "transfer_mb": {
        "median": 5.8,
        "min": 5.8,
        "max": 5.8
      },
      "js_heap_mb": {
        "median": 1,
        "min": 1,
        "max": 1
      }
    },
    {
      "name": "webcontainer",
      "coop_coep_required": true,
      "cold_ms": {
        "median": 13067.1,
        "medianRange": [
          12462.7,
          13249.5
        ],
        "min": 12866.4,
        "minRange": [
          12202.4,
          12950
        ],
        "max": 15652.7,
        "maxRange": [
          15080,
          16337
        ]
      },
      "warm_ms": {
        "median": 11756.9,
        "medianRange": [
          11485.6,
          11836.9
        ],
        "min": 11592.7,
        "minRange": [
          11331.2,
          11658.8
        ],
        "max": 12033.3,
        "maxRange": [
          11555,
          12556.9
        ]
      },
      "edit_ms": {
        "median": 140.3,
        "medianRange": [
          109.9,
          141.8
        ],
        "min": 106.7,
        "minRange": [
          103.4,
          107.2
        ],
        "max": 186.4,
        "maxRange": [
          177,
          189.7
        ]
      },
      "requests": {
        "median": 259,
        "medianRange": [
          259,
          260
        ],
        "min": 258,
        "minRange": [
          257,
          259
        ],
        "max": 260
      },
      "transfer_mb": {
        "median": 25.5,
        "medianRange": [
          25.5,
          26.2
        ],
        "min": 25.5,
        "minRange": [
          25.5,
          26.2
        ],
        "max": 26.2
      },
      "js_heap_mb": {
        "median": 1.3,
        "min": 1.3,
        "max": 1.4
      }
    },
    {
      "name": "sandpack",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1372,
        "medianRange": [
          1292.7,
          1411.3
        ],
        "min": 1258.4,
        "minRange": [
          1152.4,
          1267.5
        ],
        "max": 1556.6,
        "maxRange": [
          1520.3,
          1602.8
        ]
      },
      "warm_ms": {
        "median": 741.9,
        "medianRange": [
          724.6,
          749.6
        ],
        "min": 719.1,
        "minRange": [
          711.2,
          727.3
        ],
        "max": 754.6,
        "maxRange": [
          735.9,
          758.2
        ]
      },
      "edit_ms": {
        "median": 66.9,
        "medianRange": [
          66.6,
          67.1
        ],
        "min": 65.9,
        "minRange": [
          65.7,
          66.1
        ],
        "max": 70.4,
        "maxRange": [
          68.7,
          71.1
        ]
      },
      "requests": {
        "median": 39,
        "min": 39,
        "max": 39
      },
      "transfer_mb": {
        "median": 2.9,
        "min": 2.9,
        "max": 2.9
      },
      "js_heap_mb": {
        "median": 1.6,
        "medianRange": [
          1.6,
          1.7
        ],
        "min": 1.6,
        "max": 1.7
      }
    }
  ]
};
