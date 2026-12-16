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
  "date": "2026-12-16",
  "commit": "5818957",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
  "timestamp": "2026-12-16T06:22:45Z",
  "runUrl": "https://github.com/udone-dev/udone/actions/runs/49729841162",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 813.2,
        "min": 797.1,
        "max": 1087.9
      },
      "warm_ms": {
        "median": 634.9,
        "min": 589.4,
        "max": 644.2
      },
      "edit_ms": {
        "median": 197,
        "min": 108.7,
        "max": 236.5
      },
      "requests": {
        "median": 32,
        "min": 31,
        "max": 33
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
        "median": 896.3,
        "min": 847.1,
        "max": 1312.7
      },
      "warm_ms": {
        "median": 606.8,
        "min": 571.6,
        "max": 618.2
      },
      "edit_ms": {
        "median": 135.5,
        "min": 99.6,
        "max": 338.7
      },
      "requests": {
        "median": 55,
        "min": 54,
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
        "median": 10753.3,
        "min": 10436.7,
        "max": 13076
      },
      "warm_ms": {
        "median": 9666.5,
        "min": 9339.8,
        "max": 9768
      },
      "edit_ms": {
        "median": 109.9,
        "min": 102.1,
        "max": 146.6
      },
      "requests": {
        "median": 259,
        "min": 258,
        "max": 260
      },
      "transfer_mb": {
        "median": 26.1,
        "min": 26.1,
        "max": 26.2
      },
      "js_heap_mb": {
        "median": 1.3,
        "min": 1.3,
        "max": 1.3
      }
    },
    {
      "name": "sandpack",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1132.5,
        "min": 1004.6,
        "max": 1429.9
      },
      "warm_ms": {
        "median": 565.7,
        "min": 552.6,
        "max": 600.1
      },
      "edit_ms": {
        "median": 67.5,
        "min": 66.4,
        "max": 70.4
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
