The release build puts udone-solid.wasm here, and `go:embed` builds it into
the binary. A build without it needs `UDONE_WASM`.

PROTOTYPE (vue-vize-prototype branch): udone-vue.wasm goes here too, for apps
with the vue plugin; without it they need `UDONE_VUE_WASM`.
