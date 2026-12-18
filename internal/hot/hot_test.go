package hot

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithContext(t *testing.T) {
	tests := map[string]struct {
		code string
		want string
	}{
		"no HMR code is left alone": {
			code: `export const a = 1;`,
			want: `export const a = 1;`,
		},
		"HMR code gets a context": {
			code: `import.meta.hot.accept();`,
			want: `import { createHotContext as __udoneHot } from "/@udone/client";` +
				`import.meta.hot = __udoneHot("/src/a.tsx");import.meta.hot.accept();`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, WithContext("/@udone/client", "/src/a.tsx", tt.code))
		})
	}
}
