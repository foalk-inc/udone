package build

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// minifiedBundle bundles the modules of files, from main.js, as bundle does
// the app's: minified, with every bare specifier left to the import map.
func minifiedBundle(t *testing.T, files map[string]string) []byte {
	t.Helper()
	result := api.Build(api.BuildOptions{
		EntryPoints:      []string{"main.js"},
		Bundle:           true,
		Write:            false,
		Format:           api.FormatESModule,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsNone,
		LogLevel:      api.LogLevelSilent,
		Plugins: []api.Plugin{{Name: "files", Setup: func(b api.PluginBuild) {
			b.OnResolve(api.OnResolveOptions{Filter: `.*`}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				name := strings.TrimPrefix(args.Path, "./")
				if _, ok := files[name]; ok {
					return api.OnResolveResult{Path: name, Namespace: "files"}, nil
				}
				return api.OnResolveResult{Path: args.Path, External: true}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "files"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				code := files[args.Path]
				return api.OnLoadResult{Contents: &code, Loader: api.LoaderJS}, nil
			})
		}}},
	})
	require.Empty(t, result.Errors)
	return result.OutputFiles[0].Contents
}

// takenNames is what each module of taken is taken for: "*" if whole, else
// each name, with the members read of it.
func takenNames(taken map[string]*uses) map[string][]string {
	got := map[string][]string{}
	for module, u := range taken {
		got[module] = []string{}
		if u.whole {
			got[module] = append(got[module], importmap.WholeModule)
		}
		for _, name := range slices.Sorted(maps.Keys(u.names)) {
			if read := u.names[name]; read != nil {
				name += "." + strings.Join(slices.Sorted(maps.Keys(read)), ",")
			}
			got[module] = append(got[module], name)
		}
	}
	return got
}

func TestMinifiedImports(t *testing.T) {
	tests := map[string]struct {
		files map[string]string
		want  map[string][]string // nil if minifiedImports cannot tell
	}{
		"names, members and an import that is never read": {
			files: map[string]string{
				"main.js": `import{a,b}from"m";import{z}from"z";import{used}from"./other.js";console.log(a(),b,z.string(),z?.number,used);`,
				// esbuild drops unused, but not the import of what it reads.
				"other.js": `import{c}from"m";import{d}from"z";export const used=1;export function unused(){return c(d)}`,
			},
			want: map[string][]string{"m": {"a", "b", "c."}, "z": {"d.", "z.number,string"}},
		},
		"a name as a value and as members, from two modules": {
			files: map[string]string{
				"main.js":  `import{z}from"z";import"./other.js";console.log(z.string());`,
				"other.js": `import{z as y}from"z";export const all=y;console.log(all);`,
			},
			want: map[string][]string{"z": {"z"}},
		},
		"words that are no use of a name": {
			files: map[string]string{
				"main.js": `import{a,b,c,d}from"m";import"side";
const o={a:1,b(){return 2},[c]:3,get d(){return 4}};
class K{a(){return o}static b=1;#c=2;get d(){return this.#c}}
label:for(const x of[1,2]){if(x)continue label;break}
console.log("a.b c",'d',` + "`${a}.${b?.x}`" + `,/a"b'c[/]d/g.test(o)?1/2:new K,K);`,
			},
			want: map[string][]string{"m": {"a", "b.x", "c"}, "side": {}},
		},
		"a regular expression after a statement's parenthesis": {
			files: map[string]string{
				"main.js": `import{a,b}from"m";export function f(x){while(x.y)/"/.test(x)&&a();return b.c}`,
			},
			want: map[string][]string{"m": {"a", "b.c"}},
		},
		"a module's URL, which importsOf finds in a string too": {
			files: map[string]string{"main.js": `import{a}from"m";console.log(a,'new URL("m", import.meta.url)');`},
			want:  map[string][]string{"m": {"*", "a"}},
		},
		"import * as": {
			files: map[string]string{"main.js": `import*as n from"m";console.log(n.a,n);`},
		},
		"an import()": {
			files: map[string]string{"main.js": `import{a}from"m";console.log(a,import("m"));`},
		},
		"a re-export": {
			files: map[string]string{"main.js": `export{a}from"m";`},
		},
		"a name only written where it may name a property": {
			files: map[string]string{
				"main.js":  `import"./other.js";const o={e:1,t:2,r:3,n:4,i:5,s:6,a:7,o:8,c:9,l:10};console.log(o);`,
				"other.js": `import{x}from"m";export function unused(){return x}`,
			},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			code := minifiedBundle(t, tt.files)
			target := func(specifier string) (string, bool) {
				return specifier, specifier == "m" || specifier == "z" || specifier == "side"
			}

			taken, ok := minifiedImports(code, target)

			if tt.want == nil {
				assert.False(t, ok, "%s", code)
				return
			}
			require.True(t, ok, "%s", code)
			assert.Equal(t, tt.want, takenNames(taken), "%s", code)
			assert.Equal(t, takenNames(importsOf(code, target)), takenNames(taken), "as importsOf reads it")
		})
	}
}

func TestScanMinified_NotAsEsbuildWrites(t *testing.T) {
	tests := map[string]string{
		"a string that does not end":     `import{a}from"m";a("x);`,
		"a regular expression too":       `import{a}from"m";a(/x);`,
		"a bracket that does not close":  `import{a}from"m";a(function(){`,
		"a bracket that closes another":  `import{a}from"m";a([)];`,
		"an import written otherwise":    `import{a}from'm';a();`,
		"eval, which reads names freely": `import{a}from"m";eval("a()");`,
	}
	for name, code := range tests {
		t.Run(name, func(t *testing.T) {
			_, ok := minifiedImports([]byte(code), func(specifier string) (string, bool) { return specifier, true })

			assert.False(t, ok)
		})
	}
}

// The app's script, which esbuild wrote, is read without being parsed
// again: here esbuild would refuse it, and the module would keep all it has.
func TestShaker_Run_AppNotParsed(t *testing.T) {
	files := map[string][]byte{"p@1.0.0/index.js": []byte(`export const a="a-mark",b="b-mark";`)}
	made := &importmap.Map{
		Imports:   map[string]string{"p": "p@1.0.0/index.js"},
		Integrity: map[string]string{"p@1.0.0/index.js": ""},
	}
	shake := &shaker{effects: sideEffects{"p@1.0.0": {all: true}}}
	_, err := joinESModules(files, made, shake)
	require.NoError(t, err)

	_, err = shake.run([][]byte{[]byte(`import{a as e}from"p";let t=e;let t=1;console.log(t);`)})

	require.NoError(t, err)
	assert.Contains(t, string(files["p@1.0.0/index.js"]), "a-mark")
	assert.NotContains(t, string(files["p@1.0.0/index.js"]), "b-mark")
}
