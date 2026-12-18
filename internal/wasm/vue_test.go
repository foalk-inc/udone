package wasm_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/wasm"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// vueHelper is udone-vue.wasm, from UDONE_VUE_WASM or beside udone-solid.wasm.
// PROTOTYPE: CI does not build it, so the test is skipped without it.
func vueHelper(t *testing.T) *wasm.Helper {
	t.Helper()
	solid, cache := wasmtest.Paths(t)
	path := os.Getenv("UDONE_VUE_WASM")
	if path == "" {
		path = filepath.Join(filepath.Dir(solid), "udone-vue.wasm")
	}
	binary, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		t.Skip("udone-vue.wasm is not built: see VUE-PROTOTYPE.md")
	}
	require.NoError(t, err)
	h := wasm.New(context.Background(), binary, cache, slog.New(slog.DiscardHandler))
	t.Cleanup(func() { assert.NoError(t, h.Close(context.Background())) })
	return h
}

const counter = `<script setup lang="ts">
import { ref } from "vue";
const count = ref<number>(0);
</script>

<template>
  <button type="button" @click="count++">count is {{ count }}</button>
</template>

<style scoped>
button { color: red; }
</style>
`

func TestHelper_Compile_Vue(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	h := vueHelper(t)

	tests := map[string]struct {
		source     string
		production bool
		want       []string
		wantNot    []string
		wantErr    string
	}{
		"script setup, scoped style": {
			source:  counter,
			want:    []string{`from "vue"`, "export default _sfc_main", `__scopeId = "data-v-`, "button[data-v-", "__VUE_HMR_RUNTIME__"},
			wantNot: []string{"<number>"},
		},
		"production": {
			source:     counter,
			production: true,
			want:       []string{"data-v-"},
			wantNot:    []string{"__VUE_HMR_RUNTIME__", "import.meta.hot"},
		},
		"scss":       {source: "<template><p/></template><style lang=\"scss\">p { a: b }</style>", wantErr: `<style lang="scss"> is not supported`},
		"css module": {source: "<template><p/></template><style module>p { a: b }</style>", wantErr: "<style module> is not supported"},
		"vapor":      {source: "<script setup vapor>const a = 1</script><template><p/></template>", wantErr: "<script vapor> is not supported"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var code string
			var err error
			if tt.production {
				code, err = h.Production().Compile(ctx, "src/A.vue", []byte(tt.source))
			} else {
				code, err = h.Compile(ctx, "src/A.vue", []byte(tt.source))
			}

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				assert.ErrorContains(t, err, "src/A.vue")
				return
			}
			require.NoError(t, err)
			for _, want := range tt.want {
				assert.Contains(t, code, want)
			}
			for _, not := range tt.wantNot {
				assert.NotContains(t, code, not)
			}
		})
	}
}
