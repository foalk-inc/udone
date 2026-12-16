import { createMemo, For, Show } from "solid-js";
import type { JSX } from "@solidjs/web";

/**
 * The lowest and highest of a value across the runs it is the median of,
 * drawn as a thin mark over its bar.
 */
export interface Range {
  readonly low: number;
  readonly high: number;
  /** The two as the value is printed: "0.21 s to 0.29 s". */
  readonly text: string;
}

/** The range of a value from a report's [min, max], when the report has one. */
export function range(
  span: readonly [number, number] | undefined,
  format: (n: number) => string,
): Range | undefined {
  if (span === undefined) return undefined;
  return { low: span[0], high: span[1], text: `${format(span[0])} to ${format(span[1])}` };
}

/** A value's text for a tooltip, with its range when it has one. */
function withRange(text: string, r: Range | undefined): string {
  return r ? `${text} (range ${r.text} across runs)` : text;
}

export interface BarItem {
  readonly label: string;
  readonly value: number;
  readonly highlight?: boolean;
  readonly detail?: string;
  readonly range?: Range;
}

export interface SeriesMeta {
  readonly label: string;
  readonly tone?: "udone" | "other";
}

export interface GroupedRow {
  readonly label: string;
  readonly highlight?: boolean;
  readonly values: readonly [number, number];
  readonly details?: readonly [string, string];
  readonly ranges?: readonly [Range | undefined, Range | undefined];
  /** More for the tooltip, such as how the two compare. */
  readonly note?: string;
}

export interface SegmentMeta {
  readonly label: string;
  readonly colorVar: string;
}

export interface StackedRow {
  readonly label: string;
  readonly highlight?: boolean;
  readonly values: readonly number[];
  readonly detail?: string;
}

export interface BadgeItem {
  readonly label: string;
  readonly value: string;
  readonly highlight?: boolean;
}

function pct(value: number, max: number): string {
  if (value <= 0 || max <= 0) return "0%";
  return `${Math.min((value / max) * 100, 100).toFixed(2)}%`;
}

interface Tick {
  /** Where the tick sits along the track, 0 to 100. */
  readonly at: number;
  readonly label: string;
  /** Major ticks keep their label on narrow screens. */
  readonly major: boolean;
}

interface LogScale {
  /** The bar's width for a value: "0%" for zero or less. */
  readonly width: (value: number) => string;
  /** Where a range's mark starts along the track, and how wide it is. */
  readonly span: (low: number, high: number) => { readonly left: string; readonly width: string };
  readonly ticks: readonly Tick[];
  /** The gridlines at the ticks, as a background image for the tracks. */
  readonly lines: string;
}

/** Labels a tick value short: 500, 2k, 10M. */
function compact(n: number): string {
  const units = [[1e9, "G"], [1e6, "M"], [1e3, "k"]] as const;
  const unit = units.find(([size]) => n >= size);
  const scaled = unit ? n / unit[0] : n;
  return `${Number(scaled.toPrecision(3))}${unit ? unit[1] : ""}`;
}

/**
 * A log scale for one chart. It runs from the largest of 1, 2 or 5 times a
 * power of ten at most two thirds of the smallest positive value, so that
 * value's bar still shows, to the smallest such step at or above the largest
 * value. The ticks
 * are those 1-2-5 steps, or only the powers of ten when there are too many.
 */
function logScale(values: readonly number[]): LogScale {
  const positive = values.filter((v) => v > 0 && Number.isFinite(v));
  const min = positive.length > 0 ? Math.min(...positive) : 1;
  const max = positive.length > 0 ? Math.max(...positive) : 10;

  const steps: { readonly value: number; readonly decade: boolean }[] = [];
  for (let e = Math.floor(Math.log10(min)) - 1; e <= Math.ceil(Math.log10(max)); e++) {
    for (const s of [1, 2, 5]) {
      steps.push({ value: Number((s * 10 ** e).toPrecision(1)), decade: s === 1 });
    }
  }
  const below = steps.filter((s) => s.value <= min / 1.5);
  const lo = below[below.length - 1]?.value ?? min / 10;
  const hi = steps.find((s) => s.value >= max)?.value ?? max * 10;
  const span = Math.log10(hi) - Math.log10(lo);
  const at = (v: number) =>
    Math.min(Math.max(((Math.log10(v) - Math.log10(lo)) / span) * 100, 0), 100);

  const inRange = steps.filter((s) => s.value >= lo && s.value <= hi);
  // Narrow charts label the powers of ten (every other one past three), and
  // the ends when no labelled power of ten is within a quarter of the track.
  const powers = inRange.filter((s) => s.decade).map((s) => s.value);
  const labelled = powers.filter((_, i) => powers.length <= 3 || i % 2 === 0);
  const ticks = (inRange.length > 7 ? inRange.filter((s) => s.decade) : inRange).map((s) => ({
    at: at(s.value),
    label: compact(s.value),
    major: labelled.includes(s.value) ||
      ((s.value === lo || s.value === hi) &&
        labelled.every((p) => Math.abs(at(p) - at(s.value)) >= 25)),
  }));

  const stops = ticks
    .filter((t) => t.at > 0 && t.at < 100)
    .map((t) => {
      const x = t.at.toFixed(2);
      return `transparent calc(${x}% - 0.5px), var(--chart-grid) calc(${x}% - 0.5px), var(--chart-grid) calc(${x}% + 0.5px), transparent calc(${x}% + 0.5px)`;
    });

  return {
    width: (v) => (v > 0 ? `${at(v).toFixed(2)}%` : "0%"),
    span: (low, high) => {
      const from = low > 0 ? at(low) : 0;
      const to = high > 0 ? at(high) : 0;
      return { left: `${from.toFixed(2)}%`, width: `${(to - from).toFixed(2)}%` };
    },
    ticks,
    lines: stops.length > 0 ? `linear-gradient(to right, ${stops.join(", ")})` : "none",
  };
}

/** The thin mark of a range over a bar's track. */
function RangeMark(props: { readonly scale: LogScale; readonly range: Range | undefined }) {
  return (
    <Show when={props.range}>
      {(r) => <div class="chart-range" style={props.scale.span(r().low, r().high)} />}
    </Show>
  );
}

/** Prints a value that has no detail text. */
function plain(n: number): string {
  return Number(n.toPrecision(3)).toLocaleString("en");
}

function ChartCard(props: {
  readonly title: string;
  readonly cue: string;
  readonly scale?: LogScale;
  readonly children: JSX.Element;
}) {
  return (
    <section
      class="chart-card"
      aria-label={props.title}
      style={props.scale ? { "--chart-lines": props.scale.lines } : undefined}
    >
      <header class="chart-head">
        <h4 class="chart-title">{props.title}</h4>
        <span class="chart-cue">{props.cue}</span>
      </header>
      {props.children}
    </section>
  );
}

/** The tick labels under a log-scale chart, with its "log scale" note. */
function Axis(props: { readonly scale: LogScale }) {
  return (
    <div class="chart-axis" aria-hidden="true">
      <span class="chart-axis-note">log scale</span>
      <div class="chart-axis-ticks">
        <For each={props.scale.ticks}>
          {(t) => (
            <span
              class={[
                "chart-tick",
                { "is-minor": !t.major, "is-start": t.at === 0, "is-end": t.at === 100 },
              ]}
              style={{ left: `${t.at.toFixed(2)}%` }}
            >
              {t.label}
            </span>
          )}
        </For>
      </div>
    </div>
  );
}

export function BarChart(props: {
  readonly title: string;
  readonly cue: string;
  readonly items: readonly BarItem[];
}) {
  const scale = createMemo(() =>
    logScale(props.items.flatMap((i) => [i.value, i.range?.low ?? 0, i.range?.high ?? 0]))
  );

  return (
    <ChartCard title={props.title} cue={props.cue} scale={scale()}>
      <div class="chart-rows chart-rows-valued">
        <For each={props.items}>
          {(item) => {
            const label = withRange(
              item.detail ? `${item.label}: ${item.detail}` : item.label,
              item.range,
            );
            return (
              <div
                class={["chart-row", { "is-udone": Boolean(item.highlight) }]}
                title={label}
                aria-label={label}
              >
                <span class="chart-label">{item.label}</span>
                <div class="chart-track">
                  <div
                    class={["chart-bar", { "is-zero": item.value <= 0 }]}
                    style={{ width: scale().width(item.value) }}
                  />
                  <RangeMark scale={scale()} range={item.range} />
                </div>
                <span class="chart-value">{item.detail ?? plain(item.value)}</span>
              </div>
            );
          }}
        </For>
        <Axis scale={scale()} />
      </div>
    </ChartCard>
  );
}

export function GroupedBarChart(props: {
  readonly title: string;
  readonly cue: string;
  readonly series: readonly [SeriesMeta, SeriesMeta];
  readonly rows: readonly GroupedRow[];
}) {
  const scale = createMemo(() =>
    logScale(props.rows.flatMap((r) => [
      r.values[0],
      r.values[1],
      ...(r.ranges ?? []).flatMap((x) => (x ? [x.low, x.high] : [])),
    ]))
  );

  const toneClass = (tone?: "udone" | "other") =>
    tone === "udone" ? "tone-udone" : "tone-other";

  return (
    <ChartCard title={props.title} cue={props.cue} scale={scale()}>
      <div class="chart-legend" aria-hidden="true">
        <For each={props.series}>
          {(s) => (
            <span class="chart-legend-item">
              <span class={`chart-swatch ${toneClass(s.tone)}`} />
              {s.label}
            </span>
          )}
        </For>
      </div>
      <div class="chart-rows chart-rows-valued chart-rows-paired">
        <For each={props.rows}>
          {(row) => {
            const side = (i: 0 | 1) =>
              withRange(row.details?.[i] ?? plain(row.values[i]), row.ranges?.[i]);
            const values = row.details || row.ranges
              ? `${row.label} — ${props.series[0].label}: ${side(0)}, ${props.series[1].label}: ${side(1)}`
              : row.label;
            const summary = row.note ? `${values}; ${row.note}` : values;
            return (
              <div
                class={["chart-row", "chart-row-grouped", { "is-udone": Boolean(row.highlight) }]}
                title={summary}
                aria-label={summary}
              >
                <span class="chart-label">{row.label}</span>
                <div class="chart-bars-pair">
                  <div class="chart-track chart-track-thin">
                    <div
                      class={["chart-bar", toneClass(props.series[0].tone), { "is-zero": row.values[0] <= 0 }]}
                      style={{ width: scale().width(row.values[0]) }}
                    />
                    <RangeMark scale={scale()} range={row.ranges?.[0]} />
                  </div>
                  <div class="chart-track chart-track-thin">
                    <div
                      class={["chart-bar", toneClass(props.series[1].tone), { "is-zero": row.values[1] <= 0 }]}
                      style={{ width: scale().width(row.values[1]) }}
                    />
                    <RangeMark scale={scale()} range={row.ranges?.[1]} />
                  </div>
                </div>
                <div class="chart-values-pair">
                  <span class="chart-value">{row.details?.[0] ?? plain(row.values[0])}</span>
                  <span class="chart-value">{row.details?.[1] ?? plain(row.values[1])}</span>
                </div>
              </div>
            );
          }}
        </For>
        <Axis scale={scale()} />
      </div>
    </ChartCard>
  );
}

export function StackedBarChart(props: {
  readonly title: string;
  readonly cue: string;
  readonly segments: readonly SegmentMeta[];
  readonly rows: readonly StackedRow[];
}) {
  const max = () =>
    Math.max(
      ...props.rows.map((r) => r.values.reduce((sum, v) => sum + v, 0)),
      0,
    );

  return (
    <ChartCard title={props.title} cue={props.cue}>
      <div class="chart-legend" aria-hidden="true">
        <For each={props.segments}>
          {(seg) => (
            <span class="chart-legend-item">
              <span class="chart-swatch" style={{ background: `var(${seg.colorVar})` }} />
              {seg.label}
            </span>
          )}
        </For>
      </div>
      <div class="chart-rows">
        <For each={props.rows}>
          {(row) => {
            const label = row.detail ? `${row.label}: ${row.detail}` : row.label;
            return (
              <div
                class={["chart-row", { "is-udone": Boolean(row.highlight) }]}
                title={label}
                aria-label={label}
              >
                <span class="chart-label">{row.label}</span>
                <div class="chart-track chart-track-stacked">
                  <For each={row.values}>
                    {(val, idx) => (
                      <Show when={val > 0}>
                        <div
                          class="chart-seg"
                          style={{
                            width: pct(val, max()),
                            background: `var(${props.segments[idx()]?.colorVar ?? "--chart-other"})`,
                          }}
                        />
                      </Show>
                    )}
                  </For>
                </div>
              </div>
            );
          }}
        </For>
      </div>
    </ChartCard>
  );
}

export function ChartBadges(props: {
  readonly title?: string;
  readonly items: readonly BadgeItem[];
}) {
  return (
    <div class="chart-badges" aria-label={props.title}>
      <For each={props.items}>
        {(item) => (
          <div class={["chart-badge", { "is-udone": Boolean(item.highlight) }]}>
            <span class="chart-badge-label">{item.label}</span>
            <span class="chart-badge-value">{item.value}</span>
          </div>
        )}
      </For>
    </div>
  );
}
