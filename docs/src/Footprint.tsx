import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, ChartBadges } from "./components/BarChart.tsx";
import { footprint } from "./footprint.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/footprint -udone ./udone -wasm udone-solid.wasm -json report.json`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/footprint.data.ts";

const names: Record<string, string> = {
  udone: "udone",
  "vite+npm": "Vite, npm",
};

function megabytes(bytes: number): string {
  return `${(bytes / 1e6).toFixed(bytes < 1e7 ? 1 : 0)} MB`;
}

export default function Footprint() {
  return (
    <>
      <p>
        What each tool puts on the machine for the same React counter: the tool itself, and the
        app's packages once installed. For udone the tool is its binary and the Solid compiler
        next to it; the packages go to its cache, shared by every app, and run only in the
        browser. For Vite the tool is the <code>node</code> binary, and the packages are what npm
        installs into the app's <code>node_modules</code>, Vite among them.
      </p>

      <div class="chart-grid">
        <BarChart
          title="Tool size"
          cue="Smaller is better"
          items={footprint.tools.map((t) => ({
            label: names[t.name] ?? t.name,
            value: t.toolBytes,
            highlight: t.name === "udone",
            detail: megabytes(t.toolBytes),
          }))}
        />
        <BarChart
          title="Size installed"
          cue="Smaller is better"
          items={footprint.tools.map((t) => ({
            label: names[t.name] ?? t.name,
            value: t.installBytes,
            highlight: t.name === "udone",
            detail: megabytes(t.installBytes),
          }))}
        />
        <BarChart
          title="Packages"
          cue="Fewer is better"
          items={footprint.tools.map((t) => ({
            label: names[t.name] ?? t.name,
            value: t.packages,
            highlight: t.name === "udone",
            detail: `${t.packages} packages`,
          }))}
        />
        <BarChart
          title="Files installed"
          cue="Fewer is better"
          items={footprint.tools.map((t) => ({
            label: names[t.name] ?? t.name,
            value: t.installFiles,
            highlight: t.name === "udone",
            detail: `${t.installFiles} files`,
          }))}
        />
      </div>

      <ChartBadges
        title="Install traits"
        items={footprint.tools.flatMap((t) => [
          {
            label: `${names[t.name] ?? t.name} · in the app`,
            value: t.inApp ? "yes" : "no",
            highlight: t.name === "udone",
          },
          {
            label: `${names[t.name] ?? t.name} · install scripts`,
            value: t.installScripts.length === 0 ? "none" : t.installScripts.join(", "),
            highlight: t.name === "udone",
          },
        ])}
      />

      <p>
        Packages are counted from the lockfile, <code>js.lock</code> or{" "}
        <code>package-lock.json</code>, and files and bytes from the folder the install wrote:
        udone's package tree in its cache, or <code>node_modules</code>. npm runs with{" "}
        <code>--ignore-scripts</code>, as in the other benchmarks: an install script is listed when
        the lockfile marks one, not run, even for a package this platform skips, such as fsevents,
        which is for macOS. Vite's tool size leaves out what else Node brings, such as npm.
      </p>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/footprint</code>; the <a href={rawData}>raw numbers on GitHub</a>{" "}
        are its <code>-json</code> output at revision <code>{footprint.commit}</code>, with{" "}
        {footprint.versions.join(", ")}.
      </p>
    </>
  );
}
