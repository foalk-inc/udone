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
  "date": "2026-12-15",
  "commit": "276e5df",
  "browser": "Chrome/158.0.8127.88",
  "machine": "linux/amd64, 4 cpus",
  "results": [
    {
      "tool": "udone",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 11.9707565,
        "p25": 7.566553,
        "p75": 12.07364025,
        "cv": 23.443009956612894,
        "max": 13.868252
      },
      "kept": 30
    },
    {
      "tool": "udone",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.4819379999999995,
        "p25": 6.4352935,
        "p75": 6.5531945,
        "cv": 3.6195794491324684,
        "max": 7.597777
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "component",
      "runs": 30,
      "ms": {
        "median": 23.7161655,
        "p25": 23.305951,
        "p75": 24.052182000000002,
        "cv": 6.628124786558267,
        "max": 28.846779
      },
      "kept": 30
    },
    {
      "tool": "vite",
      "edit": "css",
      "runs": 30,
      "ms": {
        "median": 6.48369,
        "p25": 6.424155,
        "p75": 6.585679000000001,
        "cv": 2.5508093707577504,
        "max": 7.243318
      },
      "kept": 30
    }
  ],
  "versions": [
    "node v22.14.0",
    "vite vite/8.4.2 linux-x64 node-v22.14.0"
  ]
};
