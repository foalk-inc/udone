# Differential test of vize against @vue/compiler-sfc (dev tool, needs Node)

PROTOTYPE. Compiles each `.vue` with vize (through `driver/`, a WASI build of
`compile_sfc_for_embedding`) and with `@vue/compiler-sfc`, evaluates both
modules with the same stubs, renders with `vue/server-renderer`, and compares
the module shape, the HTML and the CSS.

```sh
# the driver: a wasm32-wasip1 CLI, one file per run
cargo +1.100 build --release --target wasm32-wasip1 --manifest-path vue/compare/driver/Cargo.toml --target-dir target
# the official compiler and renderer, in a directory of their own
npm i --prefix /tmp/vuecmp @vue/compiler-sfc@3.5.47 vue@3.5.47 typescript esbuild postcss
# list.tsv: one "<project>\t<absolute path to .vue>" per line
node vue/compare/compare.mjs /tmp/vuecmp target/wasm32-wasip1/release/vizewasi.wasm list.tsv out.jsonl dev,prod,ssr
node vue/compare/summarize.cjs out.jsonl
```

`FULL=1` passes the full path as the filename (as udone does) instead of the
base name. The driver preopens `C:\` as `/c` (Windows); change `preopens` in
compare.mjs elsewhere.
