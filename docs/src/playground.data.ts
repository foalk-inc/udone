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
  "date": "2026-12-13",
  "commit": "f83d887",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
  "timestamp": "2026-12-13T04:12:17Z",
  "runUrl": "https://github.com/udone-dev/udone/actions/runs/49062510167",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1358.8,
        "min": 1310,
        "max": 1524.9
      },
      "warm_ms": {
        "median": 748.2,
        "min": 722.5,
        "max": 813.5
      },
      "edit_ms": {
        "median": 135.6,
        "min": 102.9,
        "max": 174.3
      },
      "requests": {
        "median": 22,
        "min": 15,
        "max": 23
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
        "median": 1575.2,
        "min": 1497.1,
        "max": 1757.4
      },
      "warm_ms": {
        "median": 757.7,
        "min": 742.3,
        "max": 813
      },
      "edit_ms": {
        "median": 180.4,
        "min": 114,
        "max": 378.2
      },
      "requests": {
        "median": 55,
        "min": 55,
        "max": 56
      },
      "transfer_mb": {
        "median": 5.3,
        "min": 5.3,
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
        "median": 12855.4,
        "min": 12667.2,
        "max": 15951
      },
      "warm_ms": {
        "median": 12012.8,
        "min": 11988.9,
        "max": 12269.7
      },
      "edit_ms": {
        "median": 140.5,
        "min": 107.5,
        "max": 167.2
      },
      "requests": {
        "median": 259,
        "min": 257,
        "max": 261
      },
      "transfer_mb": {
        "median": 26.1,
        "min": 26.1,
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
        "median": 1164.3,
        "min": 1106.5,
        "max": 1662.3
      },
      "warm_ms": {
        "median": 721.2,
        "min": 708.9,
        "max": 740.3
      },
      "edit_ms": {
        "median": 66.9,
        "min": 66.2,
        "max": 69.8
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
