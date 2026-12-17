// Generated from the -json output of bench/hmr; see the Benchmarks page.
import type { Ranges, Replica, Stats } from "./build.data.ts";

interface EditValues {
  readonly tool: string;
  readonly edit: string;
  readonly runs: number;
  readonly ms: Stats;
  readonly kept: number;
}

export type Edit = EditValues & Ranges<EditValues>;

export interface HmrReport {
  readonly date: string;
  readonly commit: string;
  readonly browser: string;
  readonly machine: string;
  readonly results: readonly Edit[];
  readonly versions: readonly string[];
  readonly replicas?: readonly Replica[];
}

export const hmr: HmrReport = {
  "date": "2026-12-16",
  "commit": "5818957",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 8.344883,
        "p25": 7.469557,
        "p75": 12.221476749999999,
        "cv": 284.5609204233536,
        "max": 334.988669
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.747684,
        "p25": 6.6522095,
        "p75": 6.84896,
        "cv": 3.4812112120169436,
        "max": 7.423457
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 28.548226,
        "p25": 23.75456025,
        "p75": 28.908752,
        "cv": 165.66859008335385,
        "max": 404.335117
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.729682,
        "p25": 6.643273499999999,
        "p75": 6.8076170000000005,
        "cv": 4.407204592805379,
        "max": 7.69313
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};
