package importmap

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRuntime(t *testing.T) {
	tests := map[string]struct {
		plugins []string
		want    string
		wantErr string
	}{
		"none":                          {plugins: []string{"commonjs"}},
		"react":                         {plugins: []string{"commonjs", "react", "react-refresh"}, want: ReactPlugin},
		"preact with preact-compat":     {plugins: []string{"preact", "preact-compat"}, want: PreactPlugin},
		"solid":                         {plugins: []string{"solid"}, want: SolidPlugin},
		"hono":                          {plugins: []string{"hono"}, want: HonoPlugin},
		"vue":                           {plugins: []string{"vue"}, want: VuePlugin},
		"two runtimes":                  {plugins: []string{"react", "solid"}, wantErr: "more than one runtime: react, solid"},
		"react-refresh without runtime": {plugins: []string{"react-refresh"}, wantErr: `the react-refresh plugin works on the react runtime`},
		"react-refresh on preact":       {plugins: []string{"preact", "react-refresh"}, wantErr: `the react-refresh plugin works on the react runtime`},
		"preact-compat on react":        {plugins: []string{"preact-compat", "react"}, wantErr: `the preact-compat plugin works on the preact runtime`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := Runtime(tt.plugins)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRuntimeOf(t *testing.T) {
	tests := map[string]string{
		"react":            ReactPlugin,
		"react-dom/client": ReactPlugin,
		"react-router":     "",
		"preact":           PreactPlugin,
		"preact/hooks":     PreactPlugin,
		"preact-iso":       "",
		"solid-js/store":   SolidPlugin,
		"@solidjs/web":     SolidPlugin,
		"hono/jsx/dom":     HonoPlugin,
		"hono/jsx":         HonoPlugin,
		"hono/client":      "",
		"hono":             "",
	}
	for specifier, want := range tests {
		t.Run(specifier, func(t *testing.T) {
			assert.Equal(t, want, RuntimeOf(specifier))
		})
	}
}

func TestRendersInPlace(t *testing.T) {
	tests := map[string]bool{
		ReactPlugin:  true,
		PreactPlugin: true,
		SolidPlugin:  false,
		HonoPlugin:   false,
		VuePlugin:    true,
		"":           false,
	}
	for runtime, want := range tests {
		t.Run(runtime, func(t *testing.T) {
			assert.Equal(t, want, RendersInPlace(runtime))
		})
	}
}

func TestCompileName(t *testing.T) {
	tests := map[string]string{
		"src/main.tsx":             "main.tsx",
		"src/components/Hello.vue": "src/components/Hello.vue",
	}
	for rel, want := range tests {
		t.Run(rel, func(t *testing.T) {
			assert.Equal(t, want, CompileName(rel))
		})
	}
}
