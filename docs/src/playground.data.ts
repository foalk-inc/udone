// Generated from the -json output of bench/playground; see the Benchmarks page.
export interface PlaygroundStat {
  readonly median: number;
  readonly min: number;
  readonly max: number;
}

export interface PlaygroundEngine {
  readonly name: string;
  readonly coop_coep_required: boolean;
  readonly cold_ms: PlaygroundStat;
  readonly warm_ms: PlaygroundStat;
  readonly edit_ms: PlaygroundStat;
  readonly requests: PlaygroundStat;
  readonly transfer_mb: PlaygroundStat;
  readonly js_heap_mb: PlaygroundStat;
}

export interface PlaygroundReport {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly runs: number;
  readonly edits: number;
  readonly timestamp: string;
  readonly runUrl: string;
  readonly engines: readonly PlaygroundEngine[];
}

export const playground: PlaygroundReport = {
  "date": "2026-12-15",
  "commit": "276e5df",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
  "timestamp": "2026-12-15T10:15:18Z",
  "runUrl": "https://github.com/udone-dev/udone/actions/runs/49510751083",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1432.3,
        "min": 1417.1,
        "max": 1799.5
      },
      "warm_ms": {
        "median": 788.3,
        "min": 760.2,
        "max": 841.7
      },
      "edit_ms": {
        "median": 221.1,
        "min": 146.5,
        "max": 244.6
      },
      "requests": {
        "median": 32,
        "min": 26,
        "max": 32
      },
      "transfer_mb": {
        "median": 3.9,
        "min": 3.9,
        "max": 3.9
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
        "median": 1581,
        "min": 1543.9,
        "max": 1676.2
      },
      "warm_ms": {
        "median": 796.9,
        "min": 767.1,
        "max": 868.1
      },
      "edit_ms": {
        "median": 189.3,
        "min": 124.2,
        "max": 285.2
      },
      "requests": {
        "median": 56,
        "min": 52,
        "max": 56
      },
      "transfer_mb": {
        "median": 5.4,
        "min": 5.4,
        "max": 5.4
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
        "median": 13058.2,
        "min": 12829.3,
        "max": 15813.8
      },
      "warm_ms": {
        "median": 12259.1,
        "min": 12238.2,
        "max": 12351.6
      },
      "edit_ms": {
        "median": 146.7,
        "min": 109.4,
        "max": 154.5
      },
      "requests": {
        "median": 258,
        "min": 256,
        "max": 259
      },
      "transfer_mb": {
        "median": 26.1,
        "min": 25.4,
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
        "median": 1152.5,
        "min": 1139.5,
        "max": 1413.9
      },
      "warm_ms": {
        "median": 742.9,
        "min": 724.7,
        "max": 769.6
      },
      "edit_ms": {
        "median": 67.3,
        "min": 66.3,
        "max": 73.2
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
