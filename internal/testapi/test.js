// udone:test, the test API, and the harnesses that run one test file: in a
// browser page, reporting to udone test over a WebSocket, or in udone's own
// engine, reporting through a function the engine gives.
const registered = [];

// test takes what Deno.test takes: (name, fn), (fn), ({ name, fn, ignore,
// only, browser }), (name, options, fn) and (options, fn). A test with
// browser: true runs in the browser; the others run in udone's engine.
export function test(a, b, c) {
  registered.push(definition(a, b, c, "test"));
}

function definition(a, b, c, what) {
  let d;
  if (typeof a === "string" && typeof b === "function") d = { name: a, fn: b };
  else if (typeof a === "string" && typeof c === "function") d = { ...b, name: a, fn: c };
  else if (typeof a === "function") d = { name: a.name, fn: a };
  else if (a && typeof b === "function") d = { name: b.name, ...a, fn: b };
  else d = { ...a };
  if (typeof d.fn !== "function") throw new TypeError(`${what}: no function to run`);
  if (!d.name) throw new TypeError(`${what}: the function has no name; give one`);
  return d;
}

let send = () => {};
// origin is where the tests run: the page's URL, or the engine's.
let origin = "";
// errors holds the uncaught errors of the running test, which fail it.
let errors = null;

class Context {
  constructor(name, parent) {
    this.name = name;
    this.parent = parent;
    this.origin = origin;
  }
  // step runs a step and reports whether it passed, as Deno's does.
  async step(a, b, c) {
    const d = definition(a, b, c, "t.step");
    return (await run(d, `${this.fullName}/${d.name}`, this)) !== "fail";
  }
  get fullName() {
    return this.parent ? `${this.parent.fullName}/${this.name}` : this.name;
  }
}

async function run(d, fullName, parent) {
  if (d.ignore) {
    send({ type: "ignore", name: fullName });
    return "ignore";
  }
  send({ type: "start", name: fullName });
  const t = new Context(d.name, parent);
  const outer = errors;
  errors = [];
  const start = performance.now();
  let error = null;
  let failedStep = false;
  const wrapped = send;
  send = (m) => {
    if (m.type === "fail" && m.name.startsWith(fullName + "/")) failedStep = true;
    wrapped(m);
  };
  try {
    await d.fn(t);
  } catch (e) {
    error = e;
  }
  send = wrapped;
  await new Promise((resolve) => setTimeout(resolve, 0)); // for a late rejection
  const ms = performance.now() - start;
  if (error === null && errors.length > 0) error = errors[0];
  errors = outer;
  if (error !== null) {
    send({ type: "fail", name: fullName, ms, error: describe(error) });
    return "fail";
  }
  if (failedStep) {
    send({ type: "fail", name: fullName, ms, error: { message: "a step failed" } });
    return "fail";
  }
  send({ type: "pass", name: fullName, ms });
  return "pass";
}

function describe(e) {
  if (e instanceof Error) return { message: `${e.name}: ${e.message}`, stack: e.stack ?? "" };
  return { message: `Uncaught ${typeof e === "string" ? e : JSON.stringify(e) ?? String(e)}` };
}

function uncaught(e) {
  if (errors !== null) errors.push(e);
  else send({ type: "uncaught", error: describe(e) });
}

function text(args) {
  return args
    .map((a) => {
      if (typeof a === "string") return a;
      if (a instanceof Error) return a.stack ?? String(a);
      try {
        return JSON.stringify(a) ?? String(a);
      } catch {
        return String(a);
      }
    })
    .join(" ");
}

// runTests imports the test file file and runs those of its tests that
// mine says this harness runs, of those whose names match the regular
// expression pattern, if any; the others go to other(d), if given. It
// reports each test as it ends, then done.
async function runTests(file, pattern, mine, other) {
  try {
    await import(`/${file}`);
  } catch (e) {
    send({ type: "load", error: describe(e) });
    send({ type: "done" });
    return;
  }
  const only = registered.filter((d) => d.only);
  const match = pattern ? new RegExp(pattern) : null;
  for (const d of only.length > 0 ? only : registered) {
    if (match && !match.test(d.name)) continue;
    if (mine(d)) await run(d, d.name, undefined);
    else if (other) other(d);
  }
  if (only.length > 0) send({ type: "only" });
  send({ type: "done" });
}

// runFile runs the test file file in this page: every test with all, else
// only those with browser: true. udone's harness page calls it; tests do
// not.
export async function runFile(file, pattern, all) {
  const proto = location.protocol === "https:" ? "wss:" : "ws:";
  const socket = new WebSocket(`${proto}//${location.host}/@udone/test/ws?file=${encodeURIComponent(file)}`);
  await new Promise((resolve, reject) => {
    socket.onopen = resolve;
    socket.onerror = reject;
  });
  origin = location.href;
  send = (m) => socket.send(JSON.stringify(m));
  addEventListener("error", (event) => uncaught(event.error ?? event.message));
  addEventListener("unhandledrejection", (event) => uncaught(event.reason));
  captureConsole();
  await runTests(file, pattern, (d) => all || d.browser === true);
}

// runEngine runs the tests of the test file file that do not ask for the
// browser, in udone's engine, which gives report, a function of one JSON
// string, and calls __udoneUncaught with what a timer throws. Each test
// that asks for the browser is reported as one, for the browser to run.
// udone's engine calls it; tests do not.
export async function runEngine(file, pattern, url, report) {
  origin = url;
  send = (m) => report(JSON.stringify(m));
  globalThis.__udoneUncaught = uncaught;
  captureConsole();
  await runTests(file, pattern, (d) => d.browser !== true, (d) => send({ type: "browser", name: d.name }));
}

function captureConsole() {
  for (const level of ["log", "info", "warn", "error", "debug"]) {
    const original = console[level];
    console[level] = (...args) => {
      send({ type: "console", level, text: text(args) });
      original.apply(console, args);
    };
  }
}
