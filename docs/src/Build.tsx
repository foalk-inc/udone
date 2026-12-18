import { Show } from "solid-js";
import CodeBlock from "./components/CodeBlock.tsx";
import { BarChart, GroupedBarChart, range, type GroupedRow, type SeriesMeta } from "./components/BarChart.tsx";
import { build, type BuildReport, type Metric, type PageLoad, type Span } from "./build.data.ts";

const reproduce = `go build -o udone ./cmd/udone
go run ./bench/build -udone ./udone -wasm udone-solid.wasm -json report.json`;

const rawData = "https://github.com/udone-dev/udone/blob/main/docs/src/build.data.ts";

/** The label of a row of builds: "udone-cached" is a rebuild that kept udone's cache. */
export function buildLabel(tool: string): string {
  if (tool === "vite") return "Vite";
  if (tool === "udone-cached") return "udone, rebuild with its cache";
  if (tool === "udone-prerender") return "udone, prerender experiment";
  return tool;
}

/** The variant of udone that writes the page's first render into its HTML. */
const prerender = "udone-prerender";

/** Vite as it builds by default, with no plugin that prerenders. */
const viteDefault = "Vite, default (no SSG plugin)";

function findMetric(report: PageLoad, name: string): Metric | undefined {
  return report.metrics.find((m) => m.name === name);
}

function sameNetwork(a: PageLoad, b: PageLoad): boolean {
  return a.protocol === b.protocol && a.rttMs === b.rttMs && a.mbps === b.mbps &&
    Boolean(a.repeat) === Boolean(b.repeat) && Boolean(a.changed) === Boolean(b.changed) &&
    brotli(a) === brotli(b);
}

/**
 * A chart row of the metric name per network: udone with the prerender
 * experiment, if withPrerender, then udone, then Vite. Vite's is from the
 * comparison with udone; a network that lacks a value is left out.
 */
function threeWay(
  udone: readonly PageLoad[],
  prerendered: readonly PageLoad[],
  name: string,
  withPrerender: boolean,
): GroupedRow[] {
  return udone.flatMap((r): GroupedRow[] => {
    const m = findMetric(r, name);
    if (!m) return [];
    if (!withPrerender) {
      return [{
        label: network(r),
        values: [m.b.median, m.a.median],
        details: [value(m, "b"), value(m, "a")],
        ranges: ranges(m),
      }];
    }
    const p = prerendered.find((x) => sameNetwork(x, r));
    const pm = p ? findMetric(p, name) : undefined;
    if (!pm) return [];
    return [{
      label: network(r),
      values: [pm.b.median, m.b.median, m.a.median],
      details: [value(pm, "b"), value(m, "b"), value(m, "a")],
      ranges: [ranges(pm)[0], ...ranges(m)],
    }];
  });
}

function metric(report: PageLoad, name: string): Metric {
  const found = report.metrics.find((m) => m.name === name);
  if (!found) throw new Error(`build benchmark ${report.protocol} ${report.rttMs} ms has no ${name}`);
  return found;
}

function connection(report: PageLoad): string {
  if (report.rttMs === 0 && report.mbps === 0) return "No emulation";
  const net = `${report.protocol === "h2" ? "HTTP/2" : "HTTP/1.1"}, ${report.rttMs} ms`;
  if (report.changed) return `${net}, returning after a change`;
  return report.repeat ? `${net}, returning` : net;
}

function brotli(report: PageLoad): boolean {
  return report.encoding === "br";
}

function network(report: PageLoad): string {
  return brotli(report) ? `${connection(report)}, brotli` : connection(report);
}

/** The rows with each brotli row right after the gzip one of its network. */
function paired(reports: readonly PageLoad[]): readonly PageLoad[] {
  const order = [...new Set(reports.map(connection))];
  return [...reports].sort((x, y) => order.indexOf(connection(x)) - order.indexOf(connection(y)));
}

function amount(m: Metric, n: number): string {
  return m.unit === "" ? n.toFixed(0) : `${n.toFixed(0)} ${m.unit}`;
}

function value(m: Metric, side: "a" | "b"): string {
  return amount(m, m[side].median);
}

/** The ranges of both sides of a metric, udone's (b) first. */
function ranges(m: Metric) {
  return [
    range(m.b.medianRange, (n) => amount(m, n)),
    range(m.a.medianRange, (n) => amount(m, n)),
  ] as const;
}

function percent(n: number): string {
  return `${n > 0 ? "+" : ""}${n.toFixed(1)}%`;
}

/** How udone's median compares with Vite's, with the range of that across runs. */
export function comparison(
  m: { readonly change: number; readonly changeRange?: Span },
  a: string,
  b: string,
): string {
  const spread = m.changeRange
    ? ` (range ${percent(m.changeRange[0])} to ${percent(m.changeRange[1])} across runs)`
    : "";
  return `${b} against ${a}: ${percent(m.change)}${spread}`;
}

function seconds(ms: number): string {
  return `${(ms / 1000).toFixed(2)} s`;
}

export default function Build() {
  return (
    <>
      <p>
        The same React counter built for production by udone and by Vite, then loaded in headless
        Chrome. Both outputs hold everything the page loads, served by the same local server.
        Every file is served gzipped
        <Show when={build.pageLoads.some(brotli)}>, and again with brotli</Show>, as hosts and
        CDNs do. The server reads and compresses every file before the first
        load, so neither adds to a load's time.
      </p>

      <h3>The build</h3>
      <div class="chart-grid">
        <BarChart
          title="Build time"
          cue="Shorter is better"
          items={build.builds.map((b) => ({
            label: buildLabel(b.tool),
            value: b.medianMs,
            highlight: b.tool !== "vite",
            detail: seconds(b.medianMs),
            range: range(b.medianMsRange, seconds),
          }))}
        />
        <BarChart
          title="Bytes written"
          cue="Smaller is better"
          items={build.builds.map((b) => ({
            label: buildLabel(b.tool),
            value: b.bytes,
            highlight: b.tool !== "vite",
            detail: `${(b.bytes / 1000).toFixed(0)} kB (${b.files} files)`,
          }))}
        />
      </div>
      <p>
        Medians of {build.builds[0]?.runs} builds after one not counted. Both write React and React
        DOM into their output, minified.
      </p>
      <BuildCache />
      <p data-since="0.6.0">
        Like Vite, udone leaves out of a package the code that no import needs, when the package
        declares its side effects in <code>package.json</code>. React and React DOM declare none, and
        are CommonJS, so it changes nothing on this page. An app whose only use of zod is{" "}
        <code>z.string()</code> loads 22 kB of it, gzipped, instead of 92. What each module kept is
        written in <code>shaken.json</code>, beside udone's own files in the output: the names, and the
        members of a namespace such as <code>z</code>.
      </p>

      <h3>Loading what each wrote</h3>
      <p>
        Vite's output is one bundle; udone's is the app's code and the packages, minified but not
        bundled, with <code>modulepreload</code> links, in more requests. For this app the bundle
        loads a few percent sooner on every emulated network, and about a sixth sooner with no
        emulation. On a returning visit both load almost everything from the browser's cache, and
        Vite's is still faster.
      </p>
      <p>
        With the <a href="/experiments">prerender experiment</a>, udone writes the counter's first
        render into its HTML, so it shows its first content about a seventh to a quarter sooner
        than Vite on every emulated network. The page answers a click a few percent later than
        Vite's, as plain udone does, and with no emulation it is slower to show and to answer. The
        build then takes about five times as long, most of it starting the browser.
      </p>
      <LoadChart report={build} />

      <h3>Run it yourself</h3>
      <CodeBlock code={reproduce} label="Reproduce" />
      <p>
        The tool is <code>bench/build</code>; the <a href={rawData}>raw numbers on GitHub</a> are
        its <code>-json</code> output at revision <code>{build.commit}</code>, with{" "}
        {build.versions.join(", ")}.
      </p>
    </>
  );
}

/** What the builds of bench/build keep between them. */
export function BuildCache() {
  return (
    <p>
      Both keep the packages they installed between builds: Vite its <code>node_modules</code>,
      udone its package trees. udone also keeps in its cache what it compiled, minified and
      resolved, so that a rebuild redoes only what changed. Vite has no such cache and builds
      everything each time. So <em>udone</em> is timed with that cache removed before each build,
      and <em>udone, rebuild with its cache</em> with it kept and the app unchanged.
    </p>
  );
}

/**
 * The page loads of one run of bench/build: Vite against udone, per network,
 * and against udone with the prerender experiment where the run has it.
 */
export function LoadChart(props: { readonly report: BuildReport }) {
  const valid = () => paired(props.report.pageLoads.filter((r) => r.metrics.length > 0 && r.b !== prerender));
  const prerendered = () => props.report.pageLoads.filter((r) => r.metrics.length > 0 && r.b === prerender);
  const dropped = () => props.report.pageLoads.filter((r) => r.metrics.length === 0);
  const hasPrerender = () => prerendered().length > 0;
  const series = (): SeriesMeta[] => [
    ...(hasPrerender() ? [{ label: "udone, prerender experiment", tone: "udone-alt" as const }] : []),
    { label: "udone", tone: "udone" },
    { label: viteDefault, tone: "other" },
  ];
  const paint = () => threeWay(valid(), prerendered(), "lcp", true);
  const interactive = () => threeWay(valid(), prerendered(), "interactive", hasPrerender());

  return (
    <>
      <GroupedBarChart
        title="First content by network"
        cue="Shorter is better"
        series={[
          { label: "udone", tone: "udone" },
          { label: "Vite", tone: "other" },
        ]}
        rows={valid().map((r) => {
          const ready = metric(r, "ready");
          return {
            label: network(r),
            values: [ready.b.median, ready.a.median],
            details: [value(ready, "b"), value(ready, "a")],
            ranges: ranges(ready),
            note: comparison(ready, "Vite", "udone"),
          };
        })}
      />

      <div class="chart-grid">
        <GroupedBarChart
          title="Requests per load"
          cue="Fewer is better"
          series={[
            { label: "udone", tone: "udone" },
            { label: "Vite", tone: "other" },
          ]}
          rows={valid().map((r) => {
            const reqs = metric(r, "requests");
            return {
              label: network(r),
              values: [reqs.b.median, reqs.a.median],
              details: [value(reqs, "b"), value(reqs, "a")],
              ranges: ranges(reqs),
            };
          })}
        />
        <GroupedBarChart
          title="Bytes transferred"
          cue="Smaller is better"
          series={[
            { label: "udone", tone: "udone" },
            { label: "Vite", tone: "other" },
          ]}
          rows={valid().map((r) => {
            const bytes = metric(r, "transferred");
            return {
              label: network(r),
              values: [bytes.b.median, bytes.a.median],
              details: [value(bytes, "b"), value(bytes, "a")],
              ranges: ranges(bytes),
            };
          })}
        />
      </div>

      <p>
        First content: the median of {props.report.pageLoads[0]?.runs} loads each, in fresh browser
        contexts with caches off, the two tools alternating.
        <Show when={props.report.pageLoads.some((p) => p.repeat)}>
          {" "}The returning visit loads the page again in a context that has loaded it once, with
          the cache on and the headers of a static host and a CDN. Files whose names carry their
          hash, Vite's and udone's, udone's packages among them, are kept for a year. The rest,
          such as the page, is checked with the server.
        </Show>
        <Show when={props.report.pageLoads.some((p) => p.changed)}>
          {" "}Returning after a change is the same, but between the two visits one component's
          text changes and each tool builds the app again into the same URLs, as a deploy does:
          files whose content changed get new names and are downloaded again, Vite's one bundle
          with React in it, and udone's app code without its packages.
        </Show>
        <Show when={props.report.pageLoads.some(brotli)}>
          {" "}The rows marked brotli are the same loads with text compressed with brotli in
          place of gzip. Brotli is a newer format that makes text smaller than gzip does; every
          current browser accepts it, and most hosts and CDNs send it to them. The server
          compresses each file once, at quality 11, the highest, as a host does for files it
          compresses ahead of time; one that compresses each response as it sends it uses a lower
          quality and sends more.
        </Show>
        <Show when={props.report.pageLoads.some((p) => Object.values(p.stalled).some((n) => n > 0))}>
          {" "}Some loads hung for over 10 s and are left out of the medians.
        </Show>
        <Show when={dropped().length > 0}>
          {" "}Networks omitted where every load hung for over 10 s:{" "}
          {dropped().map((r) => network(r)).join(", ")}.
        </Show>
      </p>
      <p>
        To emulate a network, Chrome has to watch every request, and that adds time to each. An
        output that makes more requests, as udone's does, pays it more often.
      </p>

      <Show when={paint().length > 0 || interactive().length > 0}>
        <h4 data-since="0.5.0">Content first, then clicks</h4>
        <p data-since="0.5.0">
          First content above waits for the page's scripts. With the{" "}
          <a href="/experiments">prerender experiment</a>, udone also writes the page's first
          render into its HTML, which shows before the scripts have run; the browser's largest
          contentful paint times that. A page answers a click only once its scripts have run:{" "}
          <em>interactive</em>{" "}
          is when a click on the counter's button, made every few milliseconds from when there is
          one, first changes its count, timed alike for each build. Vite builds as it does by
          default, with no plugin that prerenders.
        </p>
        <div class="chart-grid">
          <Show when={paint().length > 0}>
            <GroupedBarChart
              title="Largest contentful paint by network"
              cue="Shorter is better"
              series={series()}
              rows={paint()}
            />
          </Show>
          <Show when={interactive().length > 0}>
            <GroupedBarChart
              title="Interactive by network"
              cue="Shorter is better"
              series={series()}
              rows={interactive()}
            />
          </Show>
        </div>
      </Show>
    </>
  );
}
