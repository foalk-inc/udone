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
  "commit": "bb6e334",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 11.9895855,
        "medianRange": [
          11.9599495,
          12.026970500000001
        ],
        "p25": 11.875435249999999,
        "p25Range": [
          11.86520975,
          11.90136425
        ],
        "p75": 12.06004875,
        "p75Range": [
          11.998240000000001,
          12.20553325
        ],
        "cv": 13.175767979832626,
        "cvRange": [
          1.670639726185516,
          13.987123528843155
        ],
        "max": 13.24295,
        "maxRange": [
          12.658708,
          19.741957
        ]
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.4552935,
        "medianRange": [
          6.431526,
          6.5561905
        ],
        "p25": 6.402413,
        "p25Range": [
          6.314983499999999,
          6.442851
        ],
        "p75": 6.492517,
        "p75Range": [
          6.44708175,
          6.61314475
        ],
        "cv": 2.7378205190041163,
        "cvRange": [
          1.841094992826088,
          2.898224186722026
        ],
        "max": 6.9586,
        "maxRange": [
          6.95045,
          7.061501
        ]
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 23.516236499999998,
        "medianRange": [
          23.225666,
          24.043141
        ],
        "p25": 23.129481,
        "p25Range": [
          23.0943365,
          23.276017250000002
        ],
        "p75": 28.33604,
        "p75Range": [
          24.10233775,
          28.39758325
        ],
        "cv": 10.016334789907118,
        "cvRange": [
          8.748868475107548,
          10.496076375245407
        ],
        "max": 28.890682,
        "maxRange": [
          28.567738,
          28.942505
        ]
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.434552,
        "medianRange": [
          6.4315985,
          6.4811565
        ],
        "p25": 6.380502,
        "p25Range": [
          6.34051625,
          6.433771
        ],
        "p75": 6.47300675,
        "p75Range": [
          6.47252575,
          6.5408485
        ],
        "cv": 5.735056797574124,
        "cvRange": [
          3.97941558548972,
          6.983907304582654
        ],
        "max": 8.377199,
        "maxRange": [
          7.718851,
          8.92735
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
  ]
};
