// HMR client: the subset of `import.meta.hot` that solid-js/refresh uses.
const modules = new Map(); // id -> { data, callbacks, accepted }

export function createHotContext(id) {
  let mod = modules.get(id);
  if (!mod) modules.set(id, (mod = { data: {} }));
  // Each evaluation registers its own callbacks.
  mod.callbacks = [];
  mod.disposers = [];
  mod.accepted = false;
  return {
    data: mod.data,
    // Runs before the next version is evaluated.
    dispose(callback) {
      mod.disposers.push(callback);
    },
    accept(callback) {
      mod.accepted = true;
      if (callback) mod.callbacks.push(callback);
    },
    invalidate() {
      location.reload();
    },
  };
}

function showError(message) {
  let box = document.getElementById("udone-error");
  if (!message) return box?.remove();
  if (!box) {
    box = document.createElement("pre");
    box.id = "udone-error";
    box.style.cssText =
      "position:fixed;inset:auto 0 0 0;margin:0;padding:12px;background:#300;color:#fdd;white-space:pre-wrap";
    document.body.append(box);
  }
  box.textContent = message;
}

let seq = 0;

async function apply({ type, id, message }) {
  if (type === "error") return showError(message);
  showError();
  if (type === "css") {
    let linked = false;
    for (const link of document.querySelectorAll('link[rel="stylesheet"]:not([data-udone-old])')) {
      if (!link.getAttribute("href")) continue;
      if (new URL(link.href).pathname !== id) continue;
      linked = true;
      // The old sheet stays until the new one has loaded, so that the page
      // does not flash unstyled while it is compiled.
      const next = link.cloneNode();
      next.href = `${id}?t=${Date.now()}-${++seq}`;
      // It replaces every sheet before it: one still loading when this one
      // was added would otherwise stay.
      next.onload = () => {
        for (const old of document.querySelectorAll("link[data-udone-old]")) {
          const earlier = old.compareDocumentPosition(next) & Node.DOCUMENT_POSITION_FOLLOWING;
          if (earlier && new URL(old.href).pathname === id) old.remove();
        }
      };
      next.onerror = () => {
        next.remove();
        delete link.dataset.udoneOld;
      };
      link.dataset.udoneOld = "";
      link.after(next);
    }
    // A sheet that another sheet @imports has no link of its own to swap.
    if (!linked && [...document.styleSheets].some((sheet) => imports(sheet, id))) location.reload();
    return;
  }
  const mod = modules.get(id);
  if (type !== "update" || !mod?.accepted) return location.reload();
  // The callbacks of the running version receive the new module.
  const callbacks = mod.callbacks;
  for (const dispose of mod.disposers) dispose(mod.data);
  const next = await import(`${id}?t=${Date.now()}-${++seq}`);
  for (const callback of callbacks) callback(next);
  console.log(`[udone] updated ${id}`);
}

// imports tells whether sheet @imports, at any depth, the sheet at path.
function imports(sheet, path) {
  let rules;
  try {
    rules = sheet.cssRules;
  } catch {
    return false; // another origin's
  }
  for (const rule of rules) {
    if (!(rule instanceof CSSImportRule) || !rule.styleSheet) continue;
    if (rule.styleSheet.href && new URL(rule.styleSheet.href).pathname === path) return true;
    if (imports(rule.styleSheet, path)) return true;
  }
  return false;
}

let queue = Promise.resolve();
const proto = location.protocol === "https:" ? "wss:" : "ws:";
const socket = new WebSocket(`${proto}//${location.host}/@udone/ws`);
socket.onmessage = (event) => {
  queue = queue.then(() => apply(JSON.parse(event.data))).catch((e) => showError(String(e)));
};
