// Command gen writes a synthetic app with many test files, for the
// ci-browser-options experiment: a copy of examples/solid, plus modules of
// pure logic tested with fakes, and a few tests of the DOM, audio, Solid
// components and the secure context. Usage: go run ./ci-bench/gen OUT
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// logicFiles is how many pure-logic modules, each with its test file.
const logicFiles = 140

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: gen OUT")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(out string) error {
	files := map[string]string{}
	for _, name := range []string{"package.json", "js.lock", "js.importmap.json", "index.html", "src/main.tsx", "src/Counter.tsx", "src/Label.tsx", "src/style.css"} {
		b, err := os.ReadFile(filepath.Join("examples", "solid", filepath.FromSlash(name)))
		if err != nil {
			return err
		}
		files[name] = string(b)
	}
	files["src/testing/assert.ts"] = assertTS
	files["src/testing/fakes.ts"] = fakesTS
	for i := range logicFiles {
		kind := kinds[i%len(kinds)]
		n := fmt.Sprintf("%03d", i)
		files["src/lib/"+kind.name+n+".ts"] = strings.ReplaceAll(kind.module, "NN", n)
		files["src/lib/"+kind.name+n+"_test.ts"] = strings.ReplaceAll(strings.ReplaceAll(kind.test, "NN", n), "KIND", kind.name)
	}
	for i := range 4 {
		files[fmt.Sprintf("src/dom/list%d_test.ts", i)] = strings.ReplaceAll(domTest, "NN", fmt.Sprint(i))
	}
	for i := range 3 {
		files[fmt.Sprintf("src/audio/tone%d_test.ts", i)] = strings.ReplaceAll(audioTest, "NN", fmt.Sprint(i+1))
	}
	for i := range 3 {
		files[fmt.Sprintf("src/ui/Counter%d.test.tsx", i)] = strings.ReplaceAll(solidTest, "NN", fmt.Sprint(i))
	}
	files["src/platform/secure_test.ts"] = secureTest
	for name, content := range files {
		p := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("wrote %d files to %s\n", len(files), out)
	return nil
}

type kind struct{ name, module, test string }

const assertTS = `export function assertEquals<T>(actual: T, expected: T, msg = ""): void {
  const a = JSON.stringify(actual), e = JSON.stringify(expected);
  if (a !== e) throw new Error(` + "`${msg}expected ${e}, got ${a}`" + `);
}
export function assert(cond: unknown, msg = "assertion failed"): asserts cond {
  if (!cond) throw new Error(msg);
}
export async function assertRejects(fn: () => Promise<unknown>): Promise<Error> {
  try { await fn(); } catch (e) { return e as Error; }
  throw new Error("expected a rejection");
}
`

const fakesTS = `export interface Clock { now(): number; }
export class FakeClock implements Clock {
  constructor(private t = 0) {}
  now(): number { return this.t; }
  advance(ms: number): void { this.t += ms; }
}
export interface Store { get(k: string): string | undefined; set(k: string, v: string): void; }
export class FakeStore implements Store {
  readonly data = new Map<string, string>();
  get(k: string): string | undefined { return this.data.get(k); }
  set(k: string, v: string): void { this.data.set(k, v); }
}
export interface Transport { send(body: string): Promise<number>; }
export class FakeTransport implements Transport {
  readonly sent: string[] = [];
  constructor(private status = 200) {}
  send(body: string): Promise<number> { this.sent.push(body); return Promise.resolve(this.status); }
}
`

var kinds = []kind{
	{"limiter", `import type { Clock } from "../testing/fakes.ts";
export class LimiterNN {
  private hits: number[] = [];
  constructor(private clock: Clock, private max: number, private windowMs: number) {}
  allow(): boolean {
    const now = this.clock.now();
    this.hits = this.hits.filter((t) => now - t < this.windowMs);
    if (this.hits.length >= this.max) return false;
    this.hits.push(now);
    return true;
  }
}
`, `import { test } from "udone:test";
import { assertEquals } from "../testing/assert.ts";
import { FakeClock } from "../testing/fakes.ts";
import { LimiterNN } from "./KINDNN.ts";
test("allows up to the maximum", () => {
  const l = new LimiterNN(new FakeClock(), 3, 1000);
  assertEquals([l.allow(), l.allow(), l.allow(), l.allow()], [true, true, true, false]);
});
test("allows again once the window passes", () => {
  const c = new FakeClock();
  const l = new LimiterNN(c, 1, 1000);
  l.allow();
  c.advance(1000);
  assertEquals(l.allow(), true);
});
test("a zero maximum allows nothing", () => {
  assertEquals(new LimiterNN(new FakeClock(), 0, 10).allow(), false);
});
`},
	{"cache", `import type { Clock, Store } from "../testing/fakes.ts";
export class CacheNN {
  constructor(private store: Store, private clock: Clock, private ttl: number) {}
  put(k: string, v: unknown): void {
    this.store.set(k, JSON.stringify({ v, at: this.clock.now() }));
  }
  get<T>(k: string): T | undefined {
    const raw = this.store.get(k);
    if (raw === undefined) return undefined;
    const { v, at } = JSON.parse(raw) as { v: T; at: number };
    return this.clock.now() - at < this.ttl ? v : undefined;
  }
}
`, `import { test } from "udone:test";
import { assertEquals } from "../testing/assert.ts";
import { FakeClock, FakeStore } from "../testing/fakes.ts";
import { CacheNN } from "./KINDNN.ts";
test("returns what was put", () => {
  const c = new CacheNN(new FakeStore(), new FakeClock(), 100);
  c.put("a", { n: NN });
  assertEquals(c.get("a"), { n: NN });
});
test("forgets after the ttl", () => {
  const clock = new FakeClock();
  const c = new CacheNN(new FakeStore(), clock, 100);
  c.put("a", 1);
  clock.advance(100);
  assertEquals(c.get("a"), undefined);
});
test("misses an unknown key", () => {
  assertEquals(new CacheNN(new FakeStore(), new FakeClock(), 1).get("x"), undefined);
});
`},
	{"queue", `import type { Transport } from "../testing/fakes.ts";
export class QueueNN {
  private pending: string[] = [];
  constructor(private transport: Transport, private batch: number) {}
  push(item: string): void { this.pending.push(item); }
  async flush(): Promise<number> {
    let sent = 0;
    while (this.pending.length > 0) {
      const part = this.pending.splice(0, this.batch);
      const status = await this.transport.send(JSON.stringify(part));
      if (status >= 500) { this.pending.unshift(...part); throw new Error("server error " + status); }
      sent += part.length;
    }
    return sent;
  }
}
`, `import { test } from "udone:test";
import { assertEquals, assertRejects } from "../testing/assert.ts";
import { FakeTransport } from "../testing/fakes.ts";
import { QueueNN } from "./KINDNN.ts";
test("sends in batches", async () => {
  const t = new FakeTransport();
  const q = new QueueNN(t, 2);
  for (const s of ["a", "b", "c"]) q.push(s);
  assertEquals(await q.flush(), 3);
  assertEquals(t.sent, ['["a","b"]', '["c"]']);
});
test("keeps the batch on a server error", async () => {
  const q = new QueueNN(new FakeTransport(503), 2);
  q.push("a");
  const e = await assertRejects(() => q.flush());
  assertEquals(e.message, "server error 503");
});
test("an empty queue sends nothing", async (t) => {
  await t.step("flush", async () => { assertEquals(await new QueueNN(new FakeTransport(), 1).flush(), 0); });
});
`},
	{"format", `export function durationNN(ms: number): string {
  const s = Math.floor(ms / 1000), m = Math.floor(s / 60), h = Math.floor(m / 60);
  const pad = (n: number) => String(n).padStart(2, "0");
  return h > 0 ? ` + "`${h}:${pad(m % 60)}:${pad(s % 60)}`" + ` : ` + "`${m}:${pad(s % 60)}`" + `;
}
export function countNN(n: number): string {
  return new Intl.NumberFormat("en-US", { notation: "compact" }).format(n);
}
export function listNN(items: string[]): string {
  return new Intl.ListFormat("en-US", { type: "conjunction" }).format(items);
}
`, `import { test } from "udone:test";
import { assertEquals } from "../testing/assert.ts";
import { countNN, durationNN, listNN } from "./KINDNN.ts";
test("formats minutes", () => assertEquals(durationNN(65_000), "1:05"));
test("formats hours", () => assertEquals(durationNN(3_725_000), "1:02:05"));
test("compacts counts", () => assertEquals(countNN(12_300), "12K"));
test("joins a list", () => assertEquals(listNN(["a", "b", "c"]), "a, b, and c"));
`},
	{"reducer", `export type State = { items: string[]; selected: number | null };
export type Action = { type: "add"; item: string } | { type: "remove"; index: number } | { type: "select"; index: number | null };
export function reduceNN(s: State, a: Action): State {
  switch (a.type) {
    case "add": return { ...s, items: [...s.items, a.item] };
    case "remove": return { items: s.items.filter((_, i) => i !== a.index), selected: s.selected === a.index ? null : s.selected };
    case "select": return { ...s, selected: a.index };
  }
}
`, `import { test } from "udone:test";
import { assertEquals } from "../testing/assert.ts";
import { reduceNN } from "./KINDNN.ts";
const empty = { items: [], selected: null };
test("adds", () => assertEquals(reduceNN(empty, { type: "add", item: "x" }).items, ["x"]));
test("removing the selected item clears the selection", () => {
  const s = { items: ["a", "b"], selected: 1 };
  assertEquals(reduceNN(s, { type: "remove", index: 1 }), { items: ["a"], selected: null });
});
test("selects", () => assertEquals(reduceNN(empty, { type: "select", index: NN }).selected, NN));
`},
	{"emitter", `export class EmitterNN<T> {
  private listeners = new Set<(v: T) => void>();
  on(fn: (v: T) => void): () => void { this.listeners.add(fn); return () => this.listeners.delete(fn); }
  emit(v: T): void { for (const fn of [...this.listeners]) fn(v); }
  get size(): number { return this.listeners.size; }
}
`, `import { test } from "udone:test";
import { assertEquals } from "../testing/assert.ts";
import { EmitterNN } from "./KINDNN.ts";
test("delivers to every listener", () => {
  const e = new EmitterNN<number>();
  const got: number[] = [];
  e.on((v) => got.push(v));
  e.on((v) => got.push(v * 2));
  e.emit(NN);
  assertEquals(got, [NN, NN * 2]);
});
test("stops delivering once off", () => {
  const e = new EmitterNN<number>();
  const off = e.on(() => { throw new Error("called"); });
  off();
  e.emit(1);
  assertEquals(e.size, 0);
});
`},
	{"retry", `import type { Clock } from "../testing/fakes.ts";
export class BackoffNN {
  constructor(private clock: Clock, private base: number, private cap: number) {}
  delay(attempt: number): number { return Math.min(this.cap, this.base * 2 ** attempt); }
  async run<T>(fn: () => Promise<T>, attempts: number, sleep: (ms: number) => Promise<void>): Promise<T> {
    let last: unknown;
    for (let i = 0; i < attempts; i++) {
      try { return await fn(); } catch (e) { last = e; await sleep(this.delay(i)); }
    }
    throw last;
  }
  started(): number { return this.clock.now(); }
}
`, `import { test } from "udone:test";
import { assertEquals, assertRejects } from "../testing/assert.ts";
import { FakeClock } from "../testing/fakes.ts";
import { BackoffNN } from "./KINDNN.ts";
test("doubles up to the cap", () => {
  const b = new BackoffNN(new FakeClock(), 100, 1000);
  assertEquals([0, 1, 2, 3, 4].map((i) => b.delay(i)), [100, 200, 400, 800, 1000]);
});
test("succeeds after failures", async () => {
  const slept: number[] = [];
  let n = 0;
  const v = await new BackoffNN(new FakeClock(), 10, 100).run(async () => { if (n++ < 2) throw new Error("no"); return NN; }, 5, async (ms) => { slept.push(ms); });
  assertEquals([v, slept], [NN, [10, 20]]);
});
test("gives up", async () => {
  const e = await assertRejects(() => new BackoffNN(new FakeClock(), 1, 1).run(() => Promise.reject(new Error("down")), 2, () => Promise.resolve()));
  assertEquals(e.message, "down");
});
`},
}

const domTest = `import { test } from "udone:test";
import { assertEquals } from "../testing/assert.ts";
test("renders a list into the document", () => {
  const ul = document.createElement("ul");
  for (const s of ["a", "b", "c"]) { const li = document.createElement("li"); li.textContent = s + NN; ul.append(li); }
  document.body.append(ul);
  assertEquals([...document.querySelectorAll("li")].map((li) => li.textContent), ["aNN", "bNN", "cNN"]);
});
test("lays out", () => {
  const div = document.createElement("div");
  div.style.width = "120px";
  div.style.padding = "4px";
  document.body.append(div);
  assertEquals(div.getBoundingClientRect().width, 128);
});
test("dispatches events", () => {
  const b = document.createElement("button");
  let clicks = 0;
  b.addEventListener("click", () => clicks++);
  b.click();
  assertEquals(clicks, 1);
});
`

const audioTest = `import { test } from "udone:test";
import { assert, assertEquals } from "../testing/assert.ts";
test("renders a tone offline", async () => {
  const ctx = new OfflineAudioContext(1, 4800 * NN, 48000);
  const osc = new OscillatorNode(ctx, { frequency: 440 * NN });
  osc.connect(ctx.destination);
  osc.start();
  const buf = await ctx.startRendering();
  assertEquals(buf.length, 4800 * NN);
  assert(buf.getChannelData(0).some((v) => Math.abs(v) > 0.5), "silent");
});
test("an AudioContext starts without a click", async () => {
  const ctx = new AudioContext();
  await ctx.resume();
  assertEquals(ctx.state, "running");
  await ctx.close();
});
`

const solidTest = `import { test } from "udone:test";
import { render } from "@solidjs/web";
import { assertEquals } from "../testing/assert.ts";
import Counter from "../Counter.tsx";
test("Counter NN counts clicks", async () => {
  const root = document.createElement("div");
  document.body.append(root);
  const dispose = render(() => <Counter title="t NN" items={["x", "y"]} />, root);
  assertEquals(root.querySelector("h1")?.textContent, "t NN");
  assertEquals(root.querySelectorAll("li").length, 2);
  const button = root.querySelector("button")!;
  for (let i = 0; i < 4; i++) button.click();
  await new Promise((r) => setTimeout(r, 0));
  assertEquals(root.querySelector("section")?.getAttribute("data-count"), "4");
  dispose();
});
`

const secureTest = `import { test } from "udone:test";
import { assert, assertEquals } from "../testing/assert.ts";
test("runs in a secure context", () => assert(isSecureContext, "not a secure context: " + location.origin));
test("hashes with SubtleCrypto", async () => {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode("udone"));
  assertEquals(new Uint8Array(d).length, 32);
});
`
