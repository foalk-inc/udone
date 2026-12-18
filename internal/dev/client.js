// HMR client of the dev server. It follows internal/hot's hot.js, in the
// same module, whose createHotContext and update it uses.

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
    for (const link of document.querySelectorAll('link[rel="stylesheet"]:not([data-udone-old])')) {
      if (!link.getAttribute("href")) continue;
      if (new URL(link.href).pathname !== id) continue;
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
    return;
  }
  if (type !== "update" || !(await update(id, `${id}?t=${Date.now()}-${++seq}`))) return location.reload();
  console.log(`[udone] updated ${id}`);
}

let queue = Promise.resolve();
const proto = location.protocol === "https:" ? "wss:" : "ws:";
const socket = new WebSocket(`${proto}//${location.host}/@udone/ws`);
socket.onmessage = (event) => {
  queue = queue.then(() => apply(JSON.parse(event.data))).catch((e) => showError(String(e)));
};
// A server that stops and comes back has not seen the modules this page
// runs, so the page reloads once it is back.
socket.onclose = async () => {
  for (;;) {
    await new Promise((resolve) => setTimeout(resolve, 1000));
    try {
      await fetch("/@udone/client", { cache: "no-store" });
      break;
    } catch {
      // not back yet
    }
  }
  location.reload();
};
