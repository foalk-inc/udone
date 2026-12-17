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
  "commit": "28e8e6f",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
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
  "timestamp": "2026-12-17T18:10:30Z",
  "runUrl": "https://github.com/udone-dev/udone/actions/runs/50113351163",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 916.7,
        "medianRange": [
          745.1,
          1093.5
        ],
        "min": 897.8,
        "minRange": [
          723.2,
          1070.6
        ],
        "max": 1128.3,
        "maxRange": [
          870.9,
          1311.1
        ]
      },
      "warm_ms": {
        "median": 655.4,
        "medianRange": [
          572.2,
          819.9
        ],
        "min": 636.5,
        "minRange": [
          526.9,
          803.6
        ],
        "max": 664.4,
        "maxRange": [
          621.5,
          836.2
        ]
      },
      "edit_ms": {
        "median": 193.3,
        "medianRange": [
          166.7,
          228.6
        ],
        "min": 106.7,
        "minRange": [
          93.5,
          151.9
        ],
        "max": 233.8,
        "maxRange": [
          227.3,
          310.8
        ]
      },
      "requests": {
        "median": 31,
        "medianRange": [
          31,
          32
        ],
        "min": 27,
        "minRange": [
          24,
          32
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
        "median": 986.8,
        "medianRange": [
          754.3,
          1184.3
        ],
        "min": 941.5,
        "minRange": [
          735,
          1142.5
        ],
        "max": 1376.9,
        "maxRange": [
          1008,
          1459.2
        ]
      },
      "warm_ms": {
        "median": 666.3,
        "medianRange": [
          527,
          811.7
        ],
        "min": 630.8,
        "minRange": [
          508.4,
          802.6
        ],
        "max": 676.1,
        "maxRange": [
          537.3,
          814.8
        ]
      },
      "edit_ms": {
        "median": 134,
        "medianRange": [
          121.9,
          184.7
        ],
        "min": 103.2,
        "minRange": [
          65.1,
          110.2
        ],
        "max": 326.8,
        "maxRange": [
          285.8,
          787.1
        ]
      },
      "requests": {
        "median": 56,
        "min": 55,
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
        "median": 11756,
        "medianRange": [
          11535,
          12997.5
        ],
        "min": 11268.2,
        "minRange": [
          11221.5,
          12599.5
        ],
        "max": 14551.4,
        "maxRange": [
          13702.6,
          15500.1
        ]
      },
      "warm_ms": {
        "median": 10003.9,
        "medianRange": [
          9021.5,
          11611.5
        ],
        "min": 9869.6,
        "minRange": [
          8686,
          11586.3
        ],
        "max": 10082,
        "maxRange": [
          9086.9,
          11845.1
        ]
      },
      "edit_ms": {
        "median": 107.8,
        "medianRange": [
          106,
          142
        ],
        "min": 101.1,
        "minRange": [
          99.7,
          107.1
        ],
        "max": 166.6,
        "maxRange": [
          144.5,
          169
        ]
      },
      "requests": {
        "median": 259,
        "medianRange": [
          256,
          259
        ],
        "min": 257,
        "minRange": [
          254,
          257
        ],
        "max": 261,
        "maxRange": [
          258,
          271
        ]
      },
      "transfer_mb": {
        "median": 26.1,
        "medianRange": [
          25.5,
          26.2
        ],
        "min": 25.5,
        "minRange": [
          25.4,
          25.5
        ],
        "max": 26.2,
        "maxRange": [
          26.2,
          26.3
        ]
      },
      "js_heap_mb": {
        "median": 1.3,
        "min": 1.3,
        "max": 1.4,
        "maxRange": [
          1.4,
          1.5
        ]
      }
    },
    {
      "name": "sandpack",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1151.3,
        "medianRange": [
          1120,
          1208.6
        ],
        "min": 1084.4,
        "minRange": [
          1024.1,
          1189.8
        ],
        "max": 1644.1,
        "maxRange": [
          1546.7,
          1984.1
        ]
      },
      "warm_ms": {
        "median": 625.7,
        "medianRange": [
          561.6,
          727.6
        ],
        "min": 609.5,
        "minRange": [
          539.8,
          716.9
        ],
        "max": 659,
        "maxRange": [
          583.8,
          757.7
        ]
      },
      "edit_ms": {
        "median": 66.5,
        "medianRange": [
          65.6,
          66.8
        ],
        "min": 65.5,
        "minRange": [
          64.7,
          65.7
        ],
        "max": 68.7,
        "maxRange": [
          68.3,
          70.3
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
        "min": 1.6,
        "max": 1.7
      }
    }
  ]
};
