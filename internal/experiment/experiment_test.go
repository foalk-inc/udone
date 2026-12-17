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
		"packages": {names: []string{"packages"}, on: Set{"packages"}},
		"twice":    {names: []string{"prerender", "prerender"}, on: Set{"prerender"}},
		"unknown":  {names: []string{"prerender", "prerendr"}, on: Set{"prerender"}, warnings: []string{`udone.experiments: "prerendr" is not an experiment of this udone; it has "prerender", "packages"`}},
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
	on := Set{Prerender, Packages}

	assert.True(t, on.On(Prerender))
	assert.True(t, on.On(Packages))
	assert.False(t, on.On("other"))
}
