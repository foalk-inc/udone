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
  "date": "2026-12-17",
  "commit": "28e8e6f",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 7.194221,
        "medianRange": [
          6.5549045,
          11.859265
        ],
        "p25": 6.746162,
        "p25Range": [
          6.24699775,
          11.782498
        ],
        "p75": 11.869993749999999,
        "p75Range": [
          6.701388,
          11.989357
        ],
        "cv": 18.8086193291408,
        "cvRange": [
          7.151604892050386,
          31.766418376742873
        ],
        "max": 16.197463,
        "maxRange": [
          8.489172,
          16.360875
        ]
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.39001,
        "medianRange": [
          6.215417,
          6.421727
        ],
        "p25": 6.27819575,
        "p25Range": [
          6.16670325,
          6.282866
        ],
        "p75": 6.447265,
        "p75Range": [
          6.2784885,
          6.6649822499999996
        ],
        "cv": 14.918133603631002,
        "cvRange": [
          2.495071350451781,
          161.61402530792358
        ],
        "max": 9.906866,
        "maxRange": [
          6.906597,
          88.953992
        ]
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 22.610016,
        "medianRange": [
          22.417869000000003,
          23.135392000000003
        ],
        "p25": 22.57267425,
        "p25Range": [
          22.2763165,
          23.0134625
        ],
        "p75": 22.9776635,
        "p75Range": [
          22.936517249999998,
          23.53225475
        ],
        "cv": 7.332091547790892,
        "cvRange": [
          6.079470712421103,
          8.719657112214465
        ],
        "max": 29.494415,
        "maxRange": [
          28.372183,
          30.669817
        ]
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.2751505000000005,
        "medianRange": [
          6.224014,
          6.397143
        ],
        "p25": 6.2129484999999995,
        "p25Range": [
          6.17168575,
          6.331225
        ],
        "p75": 6.40077975,
        "p75Range": [
          6.28842975,
          6.44957125
        ],
        "cv": 1.845957527225179,
        "cvRange": [
          1.524017623447539,
          7.444482776355925
        ],
        "max": 6.607299,
        "maxRange": [
          6.568738,
          8.71662
        ]
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ],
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
  ]
};
