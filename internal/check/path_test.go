package check

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRelPath(t *testing.T) {
	const app = "C:/work/app"
	tests := map[string]struct {
		file     string
		foldCase bool
		want     string
	}{
		"in the app":                         {file: "C:/work/app/src/main.tsx", want: "src/main.tsx"},
		"in the app, folding case":           {file: "C:/work/app/src/main.tsx", foldCase: true, want: "src/main.tsx"},
		"another case, folding case":         {file: "c:/Work/App/src/main.tsx", foldCase: true, want: "src/main.tsx"},
		"another case, not folding case":     {file: "c:/Work/App/src/main.tsx", want: "c:/Work/App/src/main.tsx"},
		"a sibling sharing the name's start": {file: "C:/work/apple/main.tsx", foldCase: true, want: "C:/work/apple/main.tsx"},
		"outside":                            {file: "C:/work/lib/index.d.ts", foldCase: true, want: "C:/work/lib/index.d.ts"},
		"the app itself":                     {file: "C:/Work/App", foldCase: true, want: "C:/Work/App"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, relPath(app, tt.file, tt.foldCase))
		})
	}
}
