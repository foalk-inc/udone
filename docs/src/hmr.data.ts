// Generated from the -json output of bench/hmr; see the Benchmarks page.
import type { Stats } from "./build.data.ts";

export interface Edit {
  readonly tool: string;
  readonly edit: string;
  readonly runs: number;
  readonly ms: Stats;
  readonly kept: number;
}

export interface HmrReport {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly results: readonly Edit[];
  readonly versions: readonly string[];
}

export const hmr: HmrReport = {
  "date": "2026-12-13",
  "commit": "f83d887",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 7.186411,
        "p25": 6.9123765,
        "p75": 11.86453075,
        "cv": 35.10334039958929,
        "max": 17.640135
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.433802,
        "p25": 6.3130387500000005,
        "p75": 6.7841675,
        "cv": 4.138912833191952,
        "max": 7.094748
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 23.2781605,
        "p25": 22.988149,
        "p75": 24.23843175,
        "cv": 8.951941061067055,
        "max": 28.897899
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.403092,
        "p25": 6.310911750000001,
        "p75": 6.44113,
        "cv": 2.826404583178983,
        "max": 7.229428
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};
