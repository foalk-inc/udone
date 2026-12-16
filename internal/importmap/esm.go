package importmap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// The dev server can run a CommonJS file as an ES module of its own instead
// of through the loader: a module at a URL that does not change, which the
// browser caches with the code V8 compiled from it, where the loader's code
// comes from a blob: URL, compiled anew on every load. Like the loader, it
// needs neither eval nor unsafe-eval.

// Modules gives the CommonJS files of the map that can run as ES modules:
// those that, like every CommonJS file they require, start with a "use
// strict" directive, since a module is always strict. source gives a file's
// code.
func (r *Map) Modules(source func(file string) ([]byte, error)) (map[string]bool, error) {
	isStrict := make(map[string]bool, len(r.Requires))
	for file := range r.Requires {
		if !isScript(file) {
			continue
		}
		code, err := source(file)
		if err != nil {
			return nil, err
		}
		isStrict[file] = Strict(code)
	}
	modules := map[string]bool{}
	for file := range isStrict {
		if r.allStrict(file, isStrict) {
			modules[file] = true
		}
	}
	return modules, nil
}

// allStrict reports whether file and every CommonJS file it reaches are
// strict scripts.
func (r *Map) allStrict(file string, isStrict map[string]bool) bool {
	seen := map[string]bool{file: true}
	stack := []string{file}
	for len(stack) > 0 {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !isStrict[f] {
			return false
		}
		for _, target := range r.Requires[f] {
			if _, commonJS := r.Requires[target]; commonJS && !seen[target] {
				seen[target] = true
				stack = append(stack, target)
			}
		}
	}
	return true
}

// Module is the ES module that runs the CommonJS file, one of Modules,
// whose code is source, with module, exports, require and process, as the
// loader does, nodeEnv being process.env.NODE_ENV. It exports its run
// function as r, which runs the code the first time it is called and returns
// its module.exports. url gives the URL of another package file: each
// CommonJS file the code can require is one of Modules, which the module
// imports the r of, and an ES module it imports whole. All r needs is
// hoisted, so that it works even when a cycle of imports calls it before
// the module itself has run. The code starts on the first line, keeping its
// line numbers, with a hashbang made a comment, as it may only start a file.
func (r *Map) Module(file string, source []byte, nodeEnv string, url func(file string) string) (string, error) {
	var b strings.Builder
	b.WriteString("function __udone_code(module, exports, require, process) {")
	if rest, ok := bytes.CutPrefix(source, []byte("#!")); ok {
		b.WriteString("//")
		source = rest
	}
	b.Write(source)
	b.WriteString("\n}\n")
	requires := r.Requires[file]
	imported := map[string]string{} // a file -> its local name
	var cases strings.Builder
	for _, specifier := range slices.Sorted(maps.Keys(requires)) {
		target := requires[specifier]
		local, ok := imported[target]
		_, commonJS := r.Requires[target]
		if !ok {
			local = fmt.Sprintf("__udone_import_%d", len(imported))
			imported[target] = local
			quotedURL, err := json.Marshal(url(target))
			if err != nil {
				return "", err
			}
			switch {
			case commonJS:
				fmt.Fprintf(&b, "import { r as %s } from %s;\n", local, quotedURL)
			case path.Ext(target) == ".json":
				fmt.Fprintf(&b, "import %s from %s with { type: \"json\" };\n", local, quotedURL)
			default:
				fmt.Fprintf(&b, "import * as %s from %s;\n", local, quotedURL)
			}
		}
		quotedSpec, err := json.Marshal(specifier)
		if err != nil {
			return "", err
		}
		if commonJS {
			fmt.Fprintf(&cases, "case %s: return %s();\n", quotedSpec, local)
		} else {
			fmt.Fprintf(&cases, "case %s: return %s;\n", quotedSpec, local)
		}
	}
	name, err := json.Marshal(file)
	if err != nil {
		return "", err
	}
	env, err := json.Marshal(nodeEnv)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&b, `function __udone_require(specifier) {
switch (specifier) {
%s}
var error = new Error("Cannot find module '" + specifier + "' from " + %s);
error.code = "MODULE_NOT_FOUND";
throw error;
}
var __udone_module;
export function r() {
if (__udone_module === undefined) {
__udone_module = { exports: {} };
__udone_code.call(__udone_module.exports, __udone_module, __udone_module.exports, __udone_require, { env: { NODE_ENV: %s } });
}
return __udone_module.exports;
}
`, cases.String(), name, env)
	return b.String(), nil
}

// ModuleWrapper is Wrapper for a specifier, or a file of Relative, whose
// CommonJS file is one of modules: it imports the r of the file's module,
// at the URL url gives, instead of the loader.
func (r *Map) ModuleWrapper(specifier string, modules map[string]bool, url func(file string) string) (string, bool) {
	file := r.Imports[specifier]
	if !slices.Contains(r.CommonJS, specifier) {
		if !slices.Contains(r.Relative, specifier) {
			return "", false
		}
		file = specifier
	}
	if !modules[file] {
		return r.Wrapper(specifier)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "import { r } from %q;\n", url(file))
	b.WriteString("const m = r();\n")
	r.ReExport(&b, file)
	return b.String(), true
}

// Strict reports whether JavaScript source starts with a "use strict"
// directive, after any comments.
func Strict(source []byte) bool {
	s := string(source)
	for {
		s = strings.TrimLeft(s, " \t\r\n")
		switch {
		case strings.HasPrefix(s, "//"), strings.HasPrefix(s, "#!"):
			end := strings.IndexByte(s, '\n')
			if end < 0 {
				return false
			}
			s = s[end:]
		case strings.HasPrefix(s, "/*"):
			end := strings.Index(s, "*/")
			if end < 0 {
				return false
			}
			s = s[end+2:]
		default:
			for _, dir := range []string{`"use strict"`, `'use strict'`} {
				if rest, ok := strings.CutPrefix(s, dir); ok {
					return rest == "" || rest[0] == ';' || rest[0] == '\n' || rest[0] == '\r'
				}
			}
			return false
		}
	}
}

func isScript(file string) bool {
	switch path.Ext(file) {
	case ".js", ".mjs", ".cjs":
		return true
	}
	return false
}
