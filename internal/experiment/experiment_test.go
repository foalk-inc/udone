package experiment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRead(t *testing.T) {
	tests := map[string]struct {
		names    []string
		on       Set
		warnings []string
	}{
		"none":     {},
		"one":      {names: []string{"prerender"}, on: Set{"prerender"}},
		"retired":  {names: []string{"packages"}, warnings: []string{`udone.experiments: "packages" is no experiment since udone 0.6.0, which does it for every app: remove it`}},
		"twice":    {names: []string{"prerender", "prerender"}, on: Set{"prerender"}},
		"unknown":  {names: []string{"prerender", "prerendr"}, on: Set{"prerender"}, warnings: []string{`udone.experiments: "prerendr" is not an experiment of this udone; it has "prerender"`}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			on, warnings := Read(tt.names)

			assert.Equal(t, tt.on, on)
			assert.Equal(t, tt.warnings, warnings)
		})
	}
}

func TestSet_On(t *testing.T) {
	on := Set{Prerender}

	assert.True(t, on.On(Prerender))
	assert.False(t, on.On("other"))
}
