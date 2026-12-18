# Vue plugin: prototype (not for merging)

This branch (`vue-vize-prototype`) holds a small prototype of a `"vue"` runtime
plugin, `"udone": { "plugins": ["vue"] }`, that compiles `.vue` single-file
components with [vize](https://github.com/ubugeeei/vize), a Rust compiler for
Vue. **Vue support is deferred until vize is stable.** The branch is kept so
the work isn't lost. Don't open a PR from it as it is.

## What's here

- `vue/`: the crate `udone-vue`, a wasm32-wasip1 build of
  `vize_atelier_sfc = "=0.918.0"` behind the same stdin/stdout `serve`
  protocol as `udone-solid`. It has its own `Cargo.lock`. The repo's
  `Cargo.lock` is untouched.
- `cmd/udone/main.go`: when the app's runtime is `vue`, a second
  `wasm.Helper` is made for `udone-vue.wasm` (embedded as
  `embed/udone-vue.wasm`, or `UDONE_VUE_WASM`). Other apps never load it.
  `vueCompilerSet` sends `.vue` files to it and everything else to the plain
  TS compiler.
- `internal/importmap`: the `vue` plugin (a runtime that `^vue(/|$)` imports
  point to). It renders in place, as React does. `.vue` is a compiled
  extension (also in `internal/compat`), and is built as `.js`.
  `CompileName` gives a `.vue` its app-relative path, not its base name, so
  that the scope id and HMR id are hashes of the path, as in
  `@vitejs/plugin-vue`.
- `internal/tidy`: reads `.vue` files for imports.
- `demos/vue`: a counter app shaped like create-vite's `vue-ts` template.
- `internal/wasm/vue_test.go`: compiles one SFC (dev and production) and
  checks the errors listed below. It skips when `udone-vue.wasm` isn't built.
  CI doesn't build it.
- `vue/compare/`: the differential harness against `@vue/compiler-sfc`
  (needs Node, dev tool only). See its README.

## How the compile works

`compile_sfc_for_embedding` runs with the app-relative path as the filename.
The scope id is set explicitly to `generate_bundler_scope_id(path)`, which
also serves as the HMR id. The output is then extended with:

- the compiled CSS, put into a `<style data-vue-id="…">` that the next version
  of the module replaces. In `udone build` the CSS stays inside the JS bundle
  and isn't extracted to a `.css` file;
- in dev, `_sfc_main.__hmrId` and `import.meta.hot.accept(next =>
  __VUE_HMR_RUNTIME__.reload(id, next.default))`. Vue's dev build then swaps
  the component in place (its state resets).

The Go side strips any leftover TypeScript with esbuild, and minifies for
production (the existing `wasm.Helper` path).

`script.inline_template` is NOT set: it selects the standalone output for a
global Vue, and breaks the result.

## Tried and working

```sh
cargo +1.100 build --release --target wasm32-wasip1 --manifest-path vue/Cargo.toml --target-dir target
go test ./internal/wasm -run TestHelper_Compile_Vue          # PASS (2.6 s, mostly the first wasm load)
UDONE_WASM=… UDONE_VUE_WASM=target/wasm32-wasip1/release/udone-vue.wasm udone tidy demos/vue   # writes js.lock, vue 3.5.47
… udone build demos/vue    # 0.63 s; dist/src/main.js 1.3 kB with both components and their CSS
… udone dev demos/vue      # /src/App.vue served compiled; an edit logs "hmr: update" in 7–14 ms
```

The built `dist/` was bundled and run in happy-dom (no browser). It renders
both components with their `data-v-*` attributes and scoped styles, and two
clicks show "count is 2". A `<style lang="scss">` in dev returns
`500 src/Bad.vue: <style lang="scss"> is not supported by udone's Vue plugin
yet: write plain CSS`.

HMR wasn't tried in a browser. The code it relies on is Vue's own
`__VUE_HMR_RUNTIME__`, which `vue.runtime.esm-bundler.js` sets when
`process.env.NODE_ENV` isn't `"production"`, and udone's dev page defines
that.

## Not supported (rejected with a clear error, not compiled wrong)

- `<style lang="scss|less|stylus">`: vize has an SCSS path, but udone would
  need to supply the preprocessors
- `<style module>`
- `<style src>`, `<script src>`
- `<script vapor>` / `<script setup vapor>`: Vapor output breaks on the
  Vue 3.5 runtime
- `<script lang="tsx|jsx">`

## Not done

- `udone check`: `.vue` files aren't type-checked, and the editor/udonels
  knows nothing of them (would need Volar-like virtual files)
- template-only hot swap (`rerender` rather than `reload`, so state survives).
  TODO. Today a template edit reloads the component and resets its state
- CSS extraction in `udone build` (CSS ships in JS, so there's a flash before
  the module runs, and prerendered pages have no component CSS)
- source maps: vize's map doesn't cover the assembly step, and nothing
  composes it
- `udone new -template vue`, the playground, docs, CHANGELOG
- prerender: `importmap.go`'s esbuild loader still passes base names, so
  scope ids there wouldn't match the browser's
- `__VUE_OPTIONS_API__` / `__VUE_PROD_DEVTOOLS__` /
  `__VUE_PROD_HYDRATION_MISMATCH_DETAILS__` aren't defined. Vue falls back
  to defaults (with a console warning in dev)

## Research numbers (from the evaluation before this prototype)

- About 2,200 real `.vue` files (element-plus, primevue, nuxt-ui, vitepress,
  vue-router, vue-core, compiler-sfc's own specs) were compared against
  `@vue/compiler-sfc` 3.5.47 in dev, prod and SSR. Server-rendered HTML had
  no meaningful differences: the remaining mismatches are comments, attribute
  order, and whitespace in style values. vize failed where the official
  compiler succeeded only for 4–5 compiler-sfc spec fixtures. 56 Vapor files
  were skipped.
- vize compiles a file in about 10–14 ms (WASI under Node, one process per
  file).
- `@vue/compiler-sfc` without Node (goja/QuickJS in Go) was 14–17× slower,
  short of the goal.
- vize must be a wasm of its own. Solid's compiler and vize both embed oxc,
  and one combined module took the first compile from 1.7 s to 5.5 s.
- `udone-vue.wasm` is 10.2 MB (udone-solid.wasm is 4.6 MB). A clean release
  build takes 4–14 minutes on the dev machine.

## Before it could ship

1. **vize maintenance risk.** vize is alpha, with effectively one author. Its
   Rust API changes between releases, so it's pinned exactly (`=0.918.0`).
   Shipping needs either a stable vize or a willingness to fork it.
2. **Pinning and upgrades.** Every vize bump should rerun the differential
   test.
3. **A CI differential test.** Run `vue/compare` on a fixed corpus in CI
   (Node there is fine), and fail on new HTML mismatches. Build
   `udone-vue.wasm` in CI and the release, and embed it.
4. **SCSS/Less**, via vize's SCSS path or a Go preprocessor (dart-sass needs
   Node).
5. **CSS modules** (`<style module>`): `compat.CSSModule` could produce the
   class map.
6. **HMR ids and rerender**: template-only updates with
   `__VUE_HMR_RUNTIME__.rerender`, and component ids that survive renames.
7. **Source maps** for dev and the build.
8. **CSS extraction** in `udone build`, and the Vue feature flags defined.
9. **Type checking** of `.vue` in `udone check` and udonels.
