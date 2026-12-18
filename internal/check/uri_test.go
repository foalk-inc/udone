package check

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestURIRemap(t *testing.T) {
	r := &uriRemap{app: "C:/app", tree: "C:/cache/trees/abc", foldCase: true}
	tests := map[string]struct {
		uri  string
		find func(string) (string, bool)
		want string
	}{
		"a package file, out": {
			uri:  "file:///C:/app/node_modules/kit/index.d.ts",
			find: r.outward,
			want: "file:///C:/cache/trees/abc/kit/index.d.ts",
		},
		"a package file, back": {
			uri:  "file:///C:/cache/trees/abc/kit/index.d.ts",
			find: r.inward,
			want: "file:///C:/app/node_modules/kit/index.d.ts",
		},
		"a package file, case kept": {
			uri:  "file:///c:/APP/Node_Modules/kit/index.d.ts",
			find: r.outward,
			want: "file:///C:/cache/trees/abc/kit/index.d.ts",
		},
		"a file of the app": {
			uri:  "file:///C:/app/src/main.ts",
			find: r.outward,
			want: "file:///C:/app/src/main.ts",
		},
		"a file whose name starts as the cache": {
			uri:  "file:///C:/cache/trees/abcd/kit/index.d.ts",
			find: r.inward,
			want: "file:///C:/cache/trees/abcd/kit/index.d.ts",
		},
		"a file with spaces": {
			uri:  "file:///C:/app/node_modules/kit/my%20file.d.ts",
			find: r.outward,
			want: "file:///C:/cache/trees/abc/kit/my%20file.d.ts",
		},
		"no file URI": {
			uri:  "untitled:Untitled-1",
			find: r.outward,
			want: "untitled:Untitled-1",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, r.uri(tt.uri, tt.find))
		})
	}
}

func TestURIRemap_JSON(t *testing.T) {
	r := &uriRemap{app: "C:/app", tree: "C:/cache/trees/abc", foldCase: true}
	tests := map[string]struct {
		find func(string) (string, bool)
		json string
		want string
	}{
		"a location": {
			find: r.outward,
			json: `{"uri":"file:///C:/app/node_modules/kit/index.d.ts","range":{"start":{"line":0,"character":0}}}`,
			want: `{"range":{"start":{"character":0,"line":0}},"uri":"file:///C:/cache/trees/abc/kit/index.d.ts"}`,
		},
		"hover text, left alone": {
			find: r.outward,
			json: `{"contents":{"kind":"markdown","value":"[index.d.ts](file:///C:/app/node_modules/kit/index.d.ts)"}}`,
			want: `{"contents":{"kind":"markdown","value":"[index.d.ts](file:///C:/app/node_modules/kit/index.d.ts)"}}`,
		},
		"a workspace edit's map keys": {
			find: r.outward,
			json: `{"changes":{"file:///C:/app/node_modules/kit/index.d.ts":[{"newText":"x"}]}}`,
			want: `{"changes":{"file:///C:/cache/trees/abc/kit/index.d.ts":[{"newText":"x"}]}}`,
		},
		"a location link": {
			find: r.inward,
			json: `{"targetUri":"file:///C:/cache/trees/abc/kit/index.d.ts","targetRange":{},"targetSelectionRange":{}}`,
			want: `{"targetRange":{},"targetSelectionRange":{},"targetUri":"file:///C:/app/node_modules/kit/index.d.ts"}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.JSONEq(t, tt.want, string(r.rewriteJSON([]byte(tt.json), tt.find)))
		})
	}
}
