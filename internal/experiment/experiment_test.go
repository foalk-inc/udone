package experiment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKnown_Read(t *testing.T) {
	table := known{{name: "prerender"}, {name: "islands", always: "0.9.0"}}
	tests := map[string]struct {
		names    []string
		on       Set
		warnings []string
	}{
		"none":      {},
		"one":       {names: []string{"prerender"}, on: Set{"prerender"}},
		"twice":     {names: []string{"prerender", "prerender"}, on: Set{"prerender"}},
		"unknown":   {names: []string{"prerender", "prerendr"}, on: Set{"prerender"}, warnings: []string{`udone.experiments: "prerendr" is not an experiment of this udone; it has "prerender"`}},
		"graduated": {names: []string{"islands"}, warnings: []string{`udone.experiments: "islands" is no longer needed: udone has done it for every app since 0.9.0; take it out of package.json`}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			on, warnings := table.read(tt.names)

			assert.Equal(t, tt.on, on)
			assert.Equal(t, tt.warnings, warnings)
		})
	}
}

func TestRead(t *testing.T) {
	on, warnings := Read([]string{Prerender})

	assert.True(t, on.On(Prerender))
	assert.False(t, on.On("other"))
	assert.Empty(t, warnings)
}

func TestKnown_Current_None(t *testing.T) {
	_, warnings := known{{name: "a", always: "1.0.0"}}.read([]string{"b"})

	assert.Equal(t, []string{`udone.experiments: "b" is not an experiment of this udone; it has none`}, warnings)
}
