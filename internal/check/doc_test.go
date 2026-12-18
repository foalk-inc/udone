package check_test

import (
	"fmt"
	"maps"
	"path/filepath"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var kitDocs = map[string]string{
	"kit/package.json": `{"name":"kit","type":"module","exports":{".":{"types":"./index.d.ts","default":"./index.js"},"./sub":{"types":"./sub.d.ts","default":"./sub.js"}}}`,
	"kit/sub.d.ts":     "/** A subpath. */\nexport declare const sub: number;\n",
	"kit/index.d.ts": `/**
 * Adds two numbers.
 * @param a first
 * @param b second
 * @returns sum
 */
export declare function add(a: number, b: number): number;
/** Identity. */
export declare function id<T>(x: T): T;
/** A value. */
export type Value = { n: number; label?: string; };
/** A generic pair. */
export type Pair<T> = [T, T];
/** A class. */
export declare class Box<T> {
  /** inner value */
  value: T;
  /** A static. */
  static count: number;
  /** makes a box */
  constructor(value: T);
  /** gets */
  get(x: number): T;
}
/** A shape. */
export interface Shape {
  /** width */
  readonly w: number;
  h?: number;
}
/** A colour. */
export declare enum Color {
  /** red */
  Red = 1,
  Blue = 2,
}
export declare const pi: 3.14;
/** A runner. */
export declare class Runner<T extends () => (a: number) => void> {
  /** takes the function */
  constructor(fn: T, times?: number);
}
export { type Value as Renamed } from "dep";
export declare namespace Util {
  /** hi there */
  function hi(): void;
}
`,
	"dep/package.json": `{"name":"dep","types":"./index.d.ts"}`,
	"dep/index.d.ts":   `export type Value = { n: number };`,
}

func TestDoc(t *testing.T) {
	files := map[string]string{
		"@jsr/qumo__moq/package.json": `{"name":"@jsr/qumo__moq","type":"module","exports":{".":{"types":"./mod.d.ts","default":"./mod.js"}}}`,
		"@jsr/qumo__moq/mod.d.ts":     "/** A track. */\nexport declare const track: string;\n",
	}
	maps.Copy(files, kitDocs)
	tree := apptest.App(t, files)
	app := apptest.App(t, map[string]string{})
	cfg := check.Config{AppDir: app, PkgDir: tree, JSR: map[string]string{"@qumo/moq": "@jsr/qumo__moq"}}
	header := fmt.Sprintf("kit (%s)\n\n", filepath.ToSlash(filepath.Join(tree, "kit", "index.d.ts")))
	tests := map[string]struct {
		pkg    string
		symbol string
		want   string
	}{
		"a JSR package": {
			pkg:  "@qumo/moq",
			want: fmt.Sprintf("@qumo/moq (%s)\n\nconst track: string\n  A track.\n", filepath.ToSlash(filepath.Join(tree, "@jsr", "qumo__moq", "mod.d.ts"))),
		},
		"a package": {
			pkg: "kit",
			want: header + `class Box<T>
  A class.

enum Color
  A colour.

type Pair<T> = [T, T]
  A generic pair.

type Renamed = { n: number; }

class Runner<T extends () => (a: number) => void>
  A runner.

interface Shape
  A shape.

namespace Util

type Value = { n: number; label?: string; }
  A value.

function add(a: number, b: number): number
  Adds two numbers.
  @param a first
  @param b second
  @returns sum

function id<T>(x: T): T
  Identity.

const pi: 3.14
`,
		},
		"a function": {
			pkg:    "kit",
			symbol: "add",
			want: `function add(a: number, b: number): number
  Adds two numbers.
  @param a first
  @param b second
  @returns sum
`,
		},
		"a generic function": {
			pkg:    "kit",
			symbol: "id",
			want: `function id<T>(x: T): T
  Identity.
`,
		},
		"a type": {
			pkg:    "kit",
			symbol: "Value",
			want: `type Value = { n: number; label?: string; }
  A value.
`,
		},
		"a generic type": {
			pkg:    "kit",
			symbol: "Pair",
			want: `type Pair<T> = [T, T]
  A generic pair.
`,
		},
		"a renamed export": {
			pkg:    "kit",
			symbol: "Renamed",
			want: `type Renamed = { n: number; }
`,
		},
		"a class": {
			pkg:    "kit",
			symbol: "Box",
			want: `class Box<T>
  A class.
  constructor(value: T)
    makes a box
  value: T
    inner value
  get(x: number): T
    gets
  static count: number
    A static.
`,
		},
		"a class whose type parameter has arrows": {
			pkg:    "kit",
			symbol: "Runner",
			want: `class Runner<T extends () => (a: number) => void>
  A runner.
  constructor(fn: T, times?: number)
    takes the function
`,
		},
		"a member": {
			pkg:    "kit",
			symbol: "Box.get",
			want: `get(x: number): T
  gets
`,
		},
		"an interface": {
			pkg:    "kit",
			symbol: "Shape",
			want: `interface Shape
  A shape.
  readonly w: number
    width
  h?: number
`,
		},
		"an enum": {
			pkg:    "kit",
			symbol: "Color",
			want: `enum Color
  A colour.
  Red = 1
    red
  Blue = 2
`,
		},
		"a namespace": {
			pkg:    "kit",
			symbol: "Util",
			want: `namespace Util
  function hi(): void
    hi there
`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := check.Doc(t.Context(), cfg, tt.pkg, tt.symbol)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDoc_Subpath(t *testing.T) {
	tree := apptest.App(t, kitDocs)
	app := apptest.App(t, map[string]string{})
	cfg := check.Config{AppDir: app, PkgDir: tree}

	got, err := check.Doc(t.Context(), cfg, "kit/sub", "")

	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("kit/sub (%s)\n\nconst sub: number\n  A subpath.\n", filepath.ToSlash(filepath.Join(tree, "kit", "sub.d.ts"))), got)
}

func TestDoc_Errors(t *testing.T) {
	tree := apptest.App(t, kitDocs)
	app := apptest.App(t, map[string]string{})
	cfg := check.Config{AppDir: app, PkgDir: tree}
	tests := map[string]struct {
		pkg, symbol string
		want        string
	}{
		"no package":          {want: "doc: no package named"},
		"no such package":     {pkg: "nope", want: `doc: package "nope" is not in the app's packages`},
		"no such export":      {pkg: "kit", symbol: "nope", want: `doc: package "kit" has no export "nope"`},
		"no such member":      {pkg: "kit", symbol: "Box.nope", want: `doc: "Box" has no member "nope"`},
		"no such deep member": {pkg: "kit", symbol: "Box.nope.x", want: `doc: "Box" has no member "nope"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := check.Doc(t.Context(), cfg, tt.pkg, tt.symbol)

			assert.Empty(t, got)
			assert.EqualError(t, err, tt.want)
		})
	}
}
