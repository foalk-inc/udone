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
  "date": "2026-12-14",
  "commit": "216d8ab",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "runs": 5,
  "edits": 5,
  "timestamp": "2026-12-14T01:17:31Z",
  "runUrl": "https://github.com/udone-dev/udone/actions/runs/49187113311",
  "engines": [
    {
      "name": "udone",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1464.8,
        "min": 1404,
        "max": 1689.6
      },
      "warm_ms": {
        "median": 826.8,
        "min": 803.8,
        "max": 846
      },
      "edit_ms": {
        "median": 232,
        "min": 148.1,
        "max": 256
      },
      "requests": {
        "median": 32,
        "min": 31,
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
        "median": 1642.9,
        "min": 1586.7,
        "max": 1688.1
      },
      "warm_ms": {
        "median": 809.8,
        "min": 805.3,
        "max": 914.7
      },
      "edit_ms": {
        "median": 199.7,
        "min": 125.3,
        "max": 245.2
      },
      "requests": {
        "median": 56,
        "min": 55,
        "max": 56
      },
      "transfer_mb": {
        "median": 5.4,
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
        "median": 14366.6,
        "min": 14075,
        "max": 17368
      },
      "warm_ms": {
        "median": 12862.5,
        "min": 12545,
        "max": 13134.4
      },
      "edit_ms": {
        "median": 148.3,
        "min": 111,
        "max": 165
      },
      "requests": {
        "median": 258,
        "min": 257,
        "max": 260
      },
      "transfer_mb": {
        "median": 26.1,
        "min": 25.4,
        "max": 26.2
      },
      "js_heap_mb": {
        "median": 1.4,
        "min": 1.3,
        "max": 1.5
      }
    },
    {
      "name": "sandpack",
      "coop_coep_required": false,
      "cold_ms": {
        "median": 1211.8,
        "min": 1208.5,
        "max": 1887.5
      },
      "warm_ms": {
        "median": 755.2,
        "min": 735.1,
        "max": 784.5
      },
      "edit_ms": {
        "median": 68.1,
        "min": 67.1,
        "max": 70.5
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
