// The subset of `import.meta.hot` that solid-js/refresh and udone's React
// refresh use, and the update of a module that accepts its next version. The
// dev server's client and the playground's preview both start with it.
const modules = new Map(); // id -> { data, callbacks, disposers, accepted }

// reload shows the app again from the start: the page's own __udoneReload if
// it has one, as the playground's preview, which cannot reload itself.
export function reload() {
  if (globalThis.__udoneReload) globalThis.__udoneReload();
  else location.reload();
}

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
      reload();
    },
  };
}

// update evaluates the next version of the module id, from url, and hands it
// to the callbacks of the running version. It is false, and evaluates
// nothing, if the running version does not accept it.
export async function update(id, url) {
  const mod = modules.get(id);
  if (!mod?.accepted) return false;
  const callbacks = mod.callbacks;
  for (const dispose of mod.disposers) dispose(mod.data);
  const next = await import(url);
  for (const callback of callbacks) callback(next);
  return true;
}
