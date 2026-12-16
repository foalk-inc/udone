import CodeBlock from "./components/CodeBlock.tsx";
import { ChartBadges, GroupedBarChart, range } from "./components/BarChart.tsx";
import { hmr } from "./hmr.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/hmr -udone ./udone -wasm udone-solid.wasm -json report.json`;

const ms = (n: number) => `${n.toFixed(0)} ms`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/hmr.data.ts";

export default function Hmr() {
  const find = (tool: string, edit: string) =>
    hmr.results.find((r) => r.tool === tool && r.edit === edit);

  const compUdone = find("udone", "component");
  const compVite = find("vite", "component");
  const cssUdone = find("udone", "css");
  const cssVite = find("vite", "css");

  return (
    <>
      <p>
        Both dev servers run the same React counter, each with its page open. Every run edits the
        component (a new word in its heading) and then the stylesheet (a new color), and times from
        the file write until the page shows the change. The counter is clicked to 1 first; if it
        still shows 1 after the edit, the page kept its state.
      </p>

      <GroupedBarChart
        title="Time to show an edit"
        cue="Shorter is better"
        series={[
          { label: "udone", tone: "udone" },
          { label: "Vite", tone: "other" },
        ]}
        rows={[
          {
            label: "Component",
            values: [compUdone?.ms.median ?? 0, compVite?.ms.median ?? 0],
            details: [
              `${(compUdone?.ms.median ?? 0).toFixed(0)} ms`,
              `${(compVite?.ms.median ?? 0).toFixed(0)} ms`,
            ],
            ranges: [range(compUdone?.ms.medianRange, ms), range(compVite?.ms.medianRange, ms)],
          },
          {
            label: "Stylesheet",
            values: [cssUdone?.ms.median ?? 0, cssVite?.ms.median ?? 0],
            details: [
              `${(cssUdone?.ms.median ?? 0).toFixed(0)} ms`,
              `${(cssVite?.ms.median ?? 0).toFixed(0)} ms`,
            ],
            ranges: [range(cssUdone?.ms.medianRange, ms), range(cssVite?.ms.medianRange, ms)],
          },
        ]}
      />

      <ChartBadges
        title="State preservation"
        items={hmr.results.map((r) => ({
          label: `${r.tool === "vite" ? "Vite" : r.tool} · ${r.edit === "css" ? "Stylesheet" : "Component"}`,
          value: `${r.kept} of ${r.runs} kept state`,
          highlight: r.tool === "udone",
        }))}
      />

      <p>
        Both keep the counter's state: the React example turns on the{" "}
        <a href="/plugins">react-refresh plugin</a>.
      </p>
      <p>
        udone shows the component edit in under a third of Vite's time; the stylesheet edit takes both
        about the same. Solid edits in udone keep their state too; this benchmark does not measure
        them yet.
      </p>

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/hmr</code>; the <a href={rawData}>raw numbers on GitHub</a> are its{" "}
        <code>-json</code> output at revision <code>{hmr.commit}</code>, with{" "}
        {hmr.versions.join(", ")}.
      </p>
    </>
  );
}
