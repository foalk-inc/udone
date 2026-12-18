package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/appenv"
	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCli_Check(t *testing.T) {
	tests := map[string]struct {
		main     string
		want     string
		wantExit int
	}{
		"clean": {main: `const n: number = 1; console.log(n);`},
		"a type error": {
			main:     `const n: string = 1; console.log(n);`,
			want:     "src/main.ts:1:7: Type 'number' is not assignable to type 'string'.\n",
			wantExit: exitFound,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main})
			var in, out bytes.Buffer
			require.NoError(t, appenv.Write(&in, appenv.Env{App: filepath.ToSlash(app), Packages: filepath.ToSlash(t.TempDir())}))

			exit, err := cli([]string{"check", "-env", "-"}, &in, &out)

			require.NoError(t, err)
			assert.Equal(t, tt.wantExit, exit)
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func TestCli_Doc(t *testing.T) {
	tree := apptest.App(t, map[string]string{
		"kit/package.json": `{"name":"kit","type":"module","exports":{".":{"types":"./index.d.ts","default":"./index.js"}}}`,
		"kit/index.d.ts": `/**
 * Adds two numbers.
 * @param a first
 */
export declare function add(a: number, b: number): number;
/** A class. */
export declare class Box {
  /** gets */
  get(): void;
}
`,
		"@jsr/qumo__moq/package.json": `{"name":"@jsr/qumo__moq","type":"module","exports":{".":{"types":"./mod.d.ts","default":"./mod.js"}}}`,
		"@jsr/qumo__moq/mod.d.ts":     "/** A track. */\nexport declare const track: string;\n",
	})
	tests := map[string]struct {
		args []string
		want string
	}{
		"a package": {
			args: []string{"kit", "add"},
			want: `function add(a: number, b: number): number
  Adds two numbers.
  @param a first
`,
		},
		"a JSR package": {
			args: []string{"@qumo/moq", "track"},
			want: "const track: string\n  A track.\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{})
			var in, out bytes.Buffer
			require.NoError(t, appenv.Write(&in, appenv.Env{
				App: filepath.ToSlash(app), Packages: filepath.ToSlash(tree),
				JSR: map[string]string{"@qumo/moq": "@jsr/qumo__moq"},
			}))

			exit, err := cli(append([]string{"doc", "-env", "-"}, tt.args...), &in, &out)

			require.NoError(t, err)
			assert.Equal(t, 0, exit)
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func TestCli_Version(t *testing.T) {
	var out bytes.Buffer

	exit, err := cli([]string{"version"}, strings.NewReader(""), &out)

	require.NoError(t, err)
	assert.Equal(t, 0, exit)
	assert.Equal(t, "udonels dev\n", out.String(), "what udone compares with its own release")
}

func TestCli_Failures(t *testing.T) {
	tests := map[string]struct {
		args    []string
		stdin   string
		wantErr string
	}{
		"another command":    {args: []string{"lint"}, wantErr: `"lint" is neither a command nor the app's directory`},
		"another env":        {args: []string{"check", "-env", "-"}, stdin: `{"version":99}`, wantErr: "version 99"},
		"two directories":    {args: []string{"check", "a", "b"}, wantErr: "one directory at most"},
		"an env file":        {args: []string{"check", "-env", "app.json"}, wantErr: `-env takes "-"`},
		"doc, no package":    {args: []string{"doc", "-env", "-"}, wantErr: "doc: a package and at most one symbol"},
		"doc, too many args": {args: []string{"doc", "-env", "-", "a", "b", "c"}, wantErr: "doc: a package and at most one symbol"},
		"baseline, no data":  {args: []string{"check", "-env", "-", "-baseline", "widely"}, stdin: `{"version":1,"app":"/app"}`, wantErr: "udone did not fetch web-features"},
		"runs-in, no data":   {args: []string{"check", "-env", "-", "-runs-in"}, stdin: `{"version":1,"app":"/app"}`, wantErr: "udone did not fetch web-features"},
		"a bad baseline":     {args: []string{"check", "-baseline", "wide"}, wantErr: `-baseline is widely, newly or a year, such as 2024, not "wide"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer

			exit, err := cli(tt.args, strings.NewReader(tt.stdin), &out)

			assert.Equal(t, exitFailed, exit)
			assert.ErrorContains(t, err, tt.wantErr)
			assert.Empty(t, out.String())
		})
	}
}

func TestPrintRequirements(t *testing.T) {
	transition := baseline.Use{File: "src/main.ts", Line: 8, Col: 12, Status: baseline.Status{
		Key: "api.Document.startViewTransition", Features: []baseline.Feature{{Name: "View transitions"}},
	}}
	property := baseline.Use{By: "the tailwind plugin", Status: baseline.Status{
		Key: "css.at-rules.property", Features: []baseline.Feature{{Name: "@property"}},
	}}
	reqs := []baseline.Requirement{
		{Browser: baseline.Browser{ID: "chrome", Name: "Chrome"}, Version: "111", By: &transition},
		{Browser: baseline.Browser{ID: "safari", Name: "Safari"}, By: &transition},
		{Browser: baseline.Browser{ID: "firefox", Name: "Firefox"}, Version: "128", By: &property},
		{Browser: baseline.Browser{ID: "edge", Name: "Edge"}},
	}
	var out strings.Builder

	require.NoError(t, printRequirements(&out, reqs))

	assert.Equal(t, `Chrome   111   Document.startViewTransition (View transitions)  src/main.ts:8:12
Safari   none  Document.startViewTransition (View transitions)  src/main.ts:8:12
Firefox  128   @property                                        the tailwind plugin
Edge     any
`, out.String())
}
