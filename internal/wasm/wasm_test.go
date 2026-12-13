package wasm_test

import (
	"context"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/foalk-inc/udone/internal/wasm"
	"github.com/foalk-inc/udone/internal/wasm/wasmtest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelper_Compile(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	h := wasmtest.Helper(t)

	tests := map[string]struct {
		source  string
		want    string
		wantErr bool
	}{
		"component":    {source: `export default function A(): JSX.Element { return <p>a</p>; }`, want: "import.meta.hot"},
		"types":        {source: `export const a: number = 1;`, want: "export const a = 1;"},
		"syntax error": {source: `export default function A() { return <p></q>; }`, wantErr: true},
		"empty":        {source: ``, want: ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code, err := h.Compile(ctx, "A.tsx", []byte(tt.source))

			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Contains(t, code, tt.want)
		})
	}
}

func TestProduction_Compile(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	h := wasmtest.Helper(t)
	source := []byte(`export default function Counter(props: { label: string }): JSX.Element { return <p>{props.label}</p>; }`)

	development, err := h.Compile(ctx, "Counter.tsx", source)
	require.NoError(t, err)
	production, err := h.Production().Compile(ctx, "Counter.tsx", source)
	require.NoError(t, err)

	assert.Contains(t, development, "import.meta.hot")
	assert.NotContains(t, production, "import.meta.hot", "production code has no hot module code")
	assert.NotContains(t, production, "solid-js/refresh")
	assert.NotContains(t, production, "Counter", "the output must be minified")
}

func TestHelper_Compile_Cancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	h := wasmtest.Helper(t)
	cancelled, stop := context.WithCancel(ctx)
	stop()

	_, err := h.Compile(cancelled, "a.tsx", []byte(`export const a = 1;`))
	assert.ErrorIs(t, err, context.Canceled)

	_, err = h.Compile(ctx, "a.tsx", []byte(`export const a = 1;`))
	assert.NoError(t, err, "a cancelled call must leave the compiler usable")
}

func TestHelper_Close(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute) // the first test may compile the WASM
	defer cancel()
	path, cache := wasmtest.Paths(t)
	binary, err := os.ReadFile(path)
	require.NoError(t, err)
	h := wasm.New(ctx, binary, cache, slog.New(slog.DiscardHandler))
	_, err = h.Compile(ctx, "a.tsx", []byte(`export const a = 1;`))
	require.NoError(t, err)

	require.NoError(t, h.Close(ctx))

	_, err = h.Compile(ctx, "a.tsx", []byte(`export const a = 1;`))
	assert.Error(t, err, "a closed helper must refuse work")
}

func TestHelper_Resolve_NotWasm(t *testing.T) {
	h := wasm.New(t.Context(), []byte("not wasm"), "", slog.New(slog.DiscardHandler))

	_, err := h.Resolve(t.Context(), []byte(`{}`))

	assert.ErrorContains(t, err, "compile wasm", "the module is compiled on first use")
}

func TestHelper_Close_Unused(t *testing.T) {
	h := wasm.New(t.Context(), []byte("not wasm"), "", slog.New(slog.DiscardHandler))

	require.NoError(t, h.Close(t.Context()), "a helper never used has nothing to release")

	_, err := h.Compile(t.Context(), "a.tsx", []byte(`export const a = 1;`))
	assert.Error(t, err, "a closed helper must refuse work")
}

func TestHelper_InvalidInputLeavesUsable(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	h := wasmtest.Helper(t)

	_, err := h.Compile(ctx, "bad\tname.tsx", []byte(`export const a = 1;`))
	assert.Error(t, err)

	_, err = h.Compile(ctx, "bad.tsx", []byte{0xff, 0xfe})
	assert.Error(t, err)

	code, err := h.Compile(ctx, "ok.tsx", []byte(`export const a: number = 1;`))
	require.NoError(t, err)
	assert.Contains(t, code, "export const a = 1;")
}
