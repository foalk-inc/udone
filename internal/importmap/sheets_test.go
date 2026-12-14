package importmap

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
)

func TestMap_Sheet(t *testing.T) {
	made := &Map{
		Imports: map[string]string{"greet/style.css": "greet@1.0.0/style.css", "greet": "greet@1.0.0/index.js"},
		Styles:  []string{"greet/style.css"},
	}
	app := fstest.MapFS{"src/theme.css": {Data: []byte(`p {}`)}}
	url := func(file string) string { return "/npm/" + file }
	tests := map[string]struct {
		css, want, err string
	}{
		"a string": {
			css:  `@import "greet/style.css"; p { color: red }`,
			want: `@import "/npm/greet@1.0.0/style.css"; p { color: red }`,
		},
		"url() and what follows it": {
			css:  "@import url('greet/style.css') layer(base) screen;\n@import url(greet/style.css);",
			want: "@import url('/npm/greet@1.0.0/style.css') layer(base) screen;\n@import url(/npm/greet@1.0.0/style.css);",
		},
		"upper case, as CSS allows": {
			css:  `@IMPORT "greet/style.css"; @import URL('greet/style.css');`,
			want: `@IMPORT "/npm/greet@1.0.0/style.css"; @import URL('/npm/greet@1.0.0/style.css');`,
		},
		"what the browser loads as written": {
			css:  `@import "./a.css"; @import "/src/b.css"; @import "https://example.com/c.css"; @import "theme.css"; p { background: url(greet/style.css) }`,
			want: `@import "./a.css"; @import "/src/b.css"; @import "https://example.com/c.css"; @import "theme.css"; p { background: url(greet/style.css) }`,
		},
		"in a comment": {
			css:  `/* @import "greet/style.css"; */ @import "greet/style.css";`,
			want: `/* @import "greet/style.css"; */ @import "/npm/greet@1.0.0/style.css";`,
		},
		"a sheet the record does not have": {
			css:  `@import "other/style.css"; @import "greet/style.css";`,
			want: `@import "other/style.css"; @import "/npm/greet@1.0.0/style.css";`,
			err:  `src/style.css imports "other/style.css", which is neither a file beside it nor a style sheet in js.importmap.json; if it is a package's, run udone tidy`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := made.Sheet(app, "src/style.css", []byte(tt.css), url)

			if tt.err != "" {
				assert.EqualError(t, err, tt.err)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.want, string(got))
		})
	}
}
