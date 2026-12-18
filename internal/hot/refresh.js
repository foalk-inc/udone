// React Fast Refresh, with the react-refresh plugin. A classic script, so it
// runs before any module: React DOM looks for the DevTools hook when it loads,
// before react-refresh's runtime may have, so a hook must already be there to
// hold it. The runtime takes it from the hook later.
(() => {
  if (!window.__REACT_DEVTOOLS_GLOBAL_HOOK__) {
    let id = 0;
    window.__REACT_DEVTOOLS_GLOBAL_HOOK__ = {
      renderers: new Map(),
      supportsFiber: true,
      inject(renderer) {
        this.renderers.set(++id, renderer);
        return id;
      },
      onScheduleFiberRoot() {},
      onCommitFiberRoot() {},
      onCommitFiberUnmount() {},
    };
  }
  // As hot.js's reload, which this classic script cannot import.
  const reload = () => (window.__udoneReload ? window.__udoneReload() : location.reload());
  let runtime;
  const registered = new WeakSet();
  const signatures = new Map(); // id -> latest signature
  // A module can be updated in place only if all it exports are components.
  const boundary = (exports) => {
    const values = Object.values(exports);
    return values.length > 0 && values.every((value) => runtime.isLikelyComponentType(value));
  };
  // Each compiled module with components calls this, see internal/jsx.
  window.__udoneRefresh = (r, url, signature) => {
    if (!runtime) {
      runtime = r;
      runtime.injectIntoGlobalHook(window);
    }
    // The module's path, which its URL has with a query in the dev server,
    // and after the # in the playground, whose URLs are data: URLs.
    const hash = url.indexOf("#");
    const id = (hash < 0 ? url : url.slice(hash + 1)).replace(/\?.*/, "");
    signatures.set(id, signature);
    const register = (type, name) => {
      registered.add(type);
      runtime.register(type, `${id} ${name}`);
      runtime.setSignature(type, signatures.get(id));
    };
    // Exports the module's own names miss, such as an anonymous default.
    const registerExports = (exports) => {
      for (const [name, value] of Object.entries(exports)) {
        if (!registered.has(value) && runtime.isLikelyComponentType(value)) register(value, `exports ${name}`);
      }
    };
    return {
      register,
      accept(hot) {
        import(url)
          .then((exports) => {
            if (!boundary(exports)) return; // not accepted: an edit reloads
            registerExports(exports);
            hot.accept((next) => {
              if (!boundary(next)) return reload();
              registerExports(next);
              // At once: each module comes in its own message, so a delay
              // would have nothing to gather and only slow the edit down.
              runtime.performReactRefresh();
            });
          })
          .catch(() => {});
      },
    };
  };
})();
