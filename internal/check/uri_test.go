package check_test

import (
	"testing"

	"github.com/foalk-inc/udone/internal/check"
	"github.com/stretchr/testify/assert"
)

func TestURIRemap(t *testing.T) {
	r := check.URIRemap{App: "C:/app", Tree: "C:/cache/trees/abc", JSR: map[string]string{"@qumo/moq": "@jsr/qumo__moq"}}
	tests := map[string]struct {
		uri     string
		outward bool
		want    string
	}{
		"a package file, out": {
			uri:     "file:///C:/app/node_modules/kit/index.d.ts",
			outward: true,
			want:    "file:///C:/cache/trees/abc/kit/index.d.ts",
		},
		"a package file, back": {
			uri:  "file:///C:/cache/trees/abc/kit/index.d.ts",
			want: "file:///C:/app/node_modules/kit/index.d.ts",
		},
		"a package file, case kept": {
			uri:     "file:///c:/APP/Node_Modules/kit/index.d.ts",
			outward: true,
			want:    "file:///C:/cache/trees/abc/kit/index.d.ts",
		},
		"a JSR package file, out": {
			uri:     "file:///C:/app/node_modules/@qumo/moq/mod.d.ts",
			outward: true,
			want:    "file:///C:/cache/trees/abc/@jsr/qumo__moq/mod.d.ts",
		},
		"a JSR package file, back": {
			uri:  "file:///C:/cache/trees/abc/@jsr/qumo__moq/mod.d.ts",
			want: "file:///C:/app/node_modules/@qumo/moq/mod.d.ts",
		},
		"a JSR package's directory, back": {
			uri:  "file:///C:/cache/trees/abc/@jsr/qumo__moq",
			want: "file:///C:/app/node_modules/@qumo/moq",
		},
		"a package named as a JSR package begins, back": {
			uri:  "file:///C:/cache/trees/abc/@jsr/qumo__moqx/mod.d.ts",
			want: "file:///C:/app/node_modules/@jsr/qumo__moqx/mod.d.ts",
		},
		"a file of the app": {
			uri:     "file:///C:/app/src/main.ts",
			outward: true,
			want:    "file:///C:/app/src/main.ts",
		},
		"a file whose name starts as the cache": {
			uri:  "file:///C:/cache/trees/abcd/kit/index.d.ts",
			want: "file:///C:/cache/trees/abcd/kit/index.d.ts",
		},
		"a file with spaces": {
			uri:     "file:///C:/app/node_modules/kit/my%20file.d.ts",
			outward: true,
			want:    "file:///C:/cache/trees/abc/kit/my%20file.d.ts",
		},
		"no file URI": {
			uri:     "untitled:Untitled-1",
			outward: true,
			want:    "untitled:Untitled-1",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := r.Inward(tt.uri)
			if tt.outward {
				got = r.Outward(tt.uri)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestURIRemap_CaseSensitive(t *testing.T) {
	r := check.URIRemap{App: "/app", Tree: "/cache/trees/abc", CaseSensitive: true}

	assert.Equal(t, "file:///app/Node_Modules/kit/index.d.ts", r.Outward("file:///app/Node_Modules/kit/index.d.ts"))
}

func TestURIRemap_JSON(t *testing.T) {
	r := check.URIRemap{App: "C:/app", Tree: "C:/cache/trees/abc", JSR: map[string]string{"@qumo/moq": "@jsr/qumo__moq"}}
	tests := map[string]struct {
		outward bool
		json    string
		want    string
	}{
		"a location": {
			outward: true,
			json:    `{"uri":"file:///C:/app/node_modules/kit/index.d.ts","range":{"start":{"line":0,"character":0}}}`,
			want:    `{"range":{"start":{"character":0,"line":0}},"uri":"file:///C:/cache/trees/abc/kit/index.d.ts"}`,
		},
		"a location in a JSR package": {
			outward: true,
			json:    `{"uri":"file:///C:/app/node_modules/@qumo/moq/mod.d.ts"}`,
			want:    `{"uri":"file:///C:/cache/trees/abc/@jsr/qumo__moq/mod.d.ts"}`,
		},
		"a location, its case changed": {
			outward: true,
			json:    `{"uri":"file:///C:/APP/NODE_MODULES/kit/index.d.ts"}`,
			want:    `{"uri":"file:///C:/cache/trees/abc/kit/index.d.ts"}`,
		},
		"hover text, left alone": {
			outward: true,
			json:    `{"contents":{"kind":"markdown","value":"[index.d.ts](file:///C:/app/node_modules/kit/index.d.ts)"}}`,
			want:    `{"contents":{"kind":"markdown","value":"[index.d.ts](file:///C:/app/node_modules/kit/index.d.ts)"}}`,
		},
		"a workspace edit's map keys": {
			outward: true,
			json:    `{"changes":{"file:///C:/app/node_modules/kit/index.d.ts":[{"newText":"x"}]}}`,
			want:    `{"changes":{"file:///C:/cache/trees/abc/kit/index.d.ts":[{"newText":"x"}]}}`,
		},
		"a location link": {
			json: `{"targetUri":"file:///C:/cache/trees/abc/kit/index.d.ts","targetRange":{},"targetSelectionRange":{}}`,
			want: `{"targetRange":{},"targetSelectionRange":{},"targetUri":"file:///C:/app/node_modules/kit/index.d.ts"}`,
		},
		"a document of a JSR package": {
			json: `{"textDocument":{"uri":"file:///c%3A/cache/trees/ABC/@jsr/qumo__moq/mod.d.ts"}}`,
			want: `{"textDocument":{"uri":"file:///C:/app/node_modules/@qumo/moq/mod.d.ts"}}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := r.InwardJSON(tt.json)
			if tt.outward {
				got = r.OutwardJSON(tt.json)
			}
			assert.JSONEq(t, tt.want, got)
		})
	}
}

func TestURIRemap_Decodes(t *testing.T) {
	tests := map[string]struct {
		remap   check.URIRemap
		outward bool
		json    string
		want    bool
	}{
		"a message with node_modules": {
			remap:   check.URIRemap{App: "/app", Tree: "/cache/trees/abc"},
			outward: true,
			json:    `{"uri":"file:///app/node_modules/kit/index.d.ts"}`,
			want:    true,
		},
		"a message with node_modules, its case changed": {
			remap:   check.URIRemap{App: "/app", Tree: "/cache/trees/abc"},
			outward: true,
			json:    `{"uri":"file:///app/NODE_MODULES/kit/index.d.ts"}`,
			want:    true,
		},
		"a message with node_modules, its case changed, where case counts": {
			remap:   check.URIRemap{App: "/app", Tree: "/cache/trees/abc", CaseSensitive: true},
			outward: true,
			json:    `{"uri":"file:///app/NODE_MODULES/kit/index.d.ts"}`,
		},
		"a keystroke": {
			remap:   check.URIRemap{App: "/app", Tree: "/cache/trees/abc"},
			outward: true,
			json:    `{"uri":"file:///app/src/main.ts","contentChanges":[{"text":"x"}]}`,
		},
		"a message with the tree": {
			remap: check.URIRemap{App: "/app", Tree: "/cache/trees/abc"},
			json:  `{"uri":"file:///cache/trees/ABC/kit/index.d.ts"}`,
			want:  true,
		},
		"a message without the tree": {
			remap: check.URIRemap{App: "/app", Tree: "/cache/trees/abc"},
			json:  `{"uri":"file:///app/node_modules/kit/index.d.ts"}`,
		},
		"a tree whose name a URI escapes": {
			remap: check.URIRemap{App: "/app", Tree: "/cache/trees/a b"},
			json:  `{"uri":"file:///app/src/main.ts"}`,
			want:  true,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.remap.Decodes(tt.json, tt.outward))
		})
	}
}
