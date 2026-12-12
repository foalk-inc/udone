package build

import (
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/importmap"
)

// hostPackages writes every package file of made, minified, below
// @udone/npm/<hash>/ in outDir, with the same "name@version/path" layout as
// the CDN, so that the page loads its packages from its own origin. Each
// file is read from the unpacked tree in pkgDir and must have the hash the
// record gives it, the hash of the file as published; the map it returns
// holds the hashes of the files as written instead.
//
// hash is of every file written, so the directory's URL changes whenever a
// file does, and a host can keep them all for good, like the app's scripts.
// A package's relative imports still find their files.
//
// The module of a CommonJS file that a specifier names and no other file
// requires is what the specifier loads: it exports what the wrapper would,
// and the map lists the specifier no longer in CommonJS, which is what needs
// a wrapper. That saves the page a request for each.
//
// Minifying keeps what esbuild calls legal comments, such as React's
// @license header. Files that are not JavaScript are copied as they are.
func hostPackages(outDir, pkgDir string, m minifier, made *importmap.Map) (dir string, hosted *importmap.Map, err error) {
	files := slices.Sorted(maps.Keys(made.Integrity))
	codes := make(map[string][]byte, len(files))
	bodies := map[string][]byte{} // each CommonJS file's code, minified
	for _, file := range files {
		treePath, err := importmap.TreePath(file)
		if err != nil {
			return "", nil, fmt.Errorf("package file %s: %w", file, err)
		}
		source, err := os.ReadFile(filepath.Join(pkgDir, filepath.FromSlash(treePath)))
		if err != nil {
			return "", nil, fmt.Errorf("package file %s: %w", file, err)
		}
		if integrity(source) != made.Integrity[file] {
			return "", nil, fmt.Errorf("%s in the cache does not match js.importmap.json; delete %s and build again", file, pkgDir)
		}
		_, commonJS := made.Requires[file]
		if !commonJS || !isScript(file) {
			if codes[file], err = m.minify(file, source, api.FormatESModule); err != nil {
				return "", nil, err
			}
			continue
		}
		// Minified first on its own, where process.env.NODE_ENV is replaced:
		// in the function commonJSModule puts it in, process is a parameter.
		if bodies[file], err = m.minify(file, source, api.FormatCommonJS); err != nil {
			return "", nil, err
		}
	}
	hosted = withoutForwarders(made, bodies)
	direct := directEntries(hosted)
	for file, body := range bodies {
		if _, ok := hosted.Requires[file]; !ok {
			continue // a forwarder
		}
		if codes[file], err = commonJSModule(m, file, body, hosted, direct[file]); err != nil {
			return "", nil, err
		}
	}
	hosted.CommonJS = slices.DeleteFunc(slices.Clone(hosted.CommonJS), func(specifier string) bool {
		return direct[hosted.Imports[specifier]]
	})
	// Each file of Relative now exports what its wrapper would, so the ES
	// module that imports it needs no entry in the import map.
	hosted.Relative = nil
	whole := sha256.New()
	for _, file := range slices.Sorted(maps.Keys(codes)) {
		whole.Write(fmt.Appendf(nil, "%s\x00%d\x00", file, len(codes[file])))
		whole.Write(codes[file])
	}
	dir = udone + "/npm/" + hex.EncodeToString(whole.Sum(nil)[:4]) + "/"
	for file, code := range codes {
		hosted.Integrity[file] = integrity(code)
		if err := writeFile(outDir, dir+file, string(code)); err != nil {
			return "", nil, err
		}
	}
	return dir, hosted, nil
}

// forwarder matches the minified code of a CommonJS file that only replaces
// its exports with another file's: module.exports = require("./x").
var forwarder = regexp.MustCompile(`^(?:"use strict";)?module\.exports=require\(("(?:[^"\\]|\\.)*")\);?\s*$`)

// withoutForwarders is made without the CommonJS files that only forward to
// another file, which is what a package's entry that picks its build by
// process.env.NODE_ENV comes to once that is set: what requires a forwarder
// requires its file instead, and a specifier that names one points at its
// file. Requiring the file directly runs the same code at the same moment
// and returns the same exports. bodies holds each CommonJS file's minified
// code.
func withoutForwarders(made *importmap.Map, bodies map[string][]byte) *importmap.Map {
	to := map[string]string{} // forwarder -> the file it forwards to
	for file, body := range bodies {
		m := forwarder.FindSubmatch(body)
		if m == nil {
			continue
		}
		var specifier string
		if json.Unmarshal(m[1], &specifier) != nil {
			continue
		}
		if slices.Contains(made.Relative, file) {
			continue // an ES module imports it by its URL
		}
		if target, ok := made.Requires[file][specifier]; ok && target != file {
			if _, isCJS := made.Requires[target]; isCJS {
				to[file] = target
			}
		}
	}
	// Break any cycle of forwarders so at least one member remains in the output.
	for _, file := range slices.Sorted(maps.Keys(to)) {
		seen := map[string]bool{}
		cur := file
		for {
			next, ok := to[cur]
			if !ok {
				break
			}
			if seen[next] {
				delete(to, cur)
				break
			}
			seen[cur] = true
			cur = next
		}
	}
	resolve := func(file string) string {
		for {
			next, ok := to[file]
			if !ok {
				return file
			}
			file = next
		}
	}
	hosted := *made
	hosted.Imports, hosted.Integrity = maps.Clone(made.Imports), map[string]string{}
	hosted.Requires, hosted.Exports, hosted.Fetch = map[string]map[string]string{}, map[string][]string{}, nil
	for file, hash := range made.Integrity {
		if _, ok := to[file]; !ok {
			hosted.Integrity[file] = hash
		}
	}
	for file, requires := range made.Requires {
		if _, ok := to[file]; ok {
			continue
		}
		hosted.Requires[file] = map[string]string{}
		for specifier, target := range requires {
			hosted.Requires[file][specifier] = resolve(target)
		}
	}
	for _, specifier := range made.CommonJS {
		file := resolve(made.Imports[specifier])
		hosted.Imports[specifier] = file
		names := append(slices.Clone(hosted.Exports[file]), made.Exports[made.Imports[specifier]]...)
		slices.Sort(names)
		hosted.Exports[file] = slices.Compact(names)
	}
	for _, file := range made.Relative {
		hosted.Exports[file] = made.Exports[file]
	}
	for _, file := range made.Fetch {
		if _, ok := to[file]; !ok {
			hosted.Fetch = append(hosted.Fetch, file)
		}
	}
	return &hosted
}

// directEntries are the CommonJS files that specifiers name and no CommonJS
// file requires. Only the specifiers' wrappers import their modules, so a
// module that runs its file when the module itself runs, as each wrapper
// does, runs it at the same moment.
func directEntries(made *importmap.Map) map[string]bool {
	required := map[string]bool{}
	for _, requires := range made.Requires {
		for _, target := range requires {
			required[target] = true
		}
	}
	direct := map[string]bool{}
	for _, specifier := range made.CommonJS {
		if file := made.Imports[specifier]; !required[file] {
			direct[file] = true
		}
	}
	return direct
}

// isScript reports whether a package file is JavaScript, which hostPackages
// minifies.
func isScript(file string) bool {
	switch path.Ext(file) {
	case ".js", ".mjs", ".cjs":
		return true
	}
	return false
}

// minifier minifies package files, as an ES module or as the body of a
// CommonJS function. Both set process.env.NODE_ENV to "production", as the
// page does.
//
// What it minifies it keeps in dir, by a hash of esbuild's version, the
// options and the source, which is all the result depends on, so that a
// build of the same packages reads it there instead. It keeps nothing if
// either is empty.
type minifier struct {
	dir     string
	esbuild string // the version of esbuild, as esbuildVersion gives it
}

func (m minifier) minify(file string, source []byte, format api.Format) ([]byte, error) {
	if !isScript(file) {
		return source, nil
	}
	options := api.TransformOptions{
		Loader: api.LoaderJS, Format: format, Sourcefile: file,
		Charset:          api.CharsetUTF8,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsInline,
		Define:        map[string]string{"process.env.NODE_ENV": `"production"`},
		LogLevel:      api.LogLevelSilent,
	}
	kept := m.path(options, source)
	if kept != "" {
		if code, err := os.ReadFile(kept); err == nil {
			return code, nil
		}
	}
	result := api.Transform(string(source), options)
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("minifying %s: %s", file, result.Errors[0].Text)
	}
	if kept != "" {
		keep(kept, result.Code)
	}
	return result.Code, nil
}

// path is where m keeps what minifying source with options gives, or "" if
// it keeps nothing.
func (m minifier) path(options api.TransformOptions, source []byte) string {
	if m.dir == "" || m.esbuild == "" {
		return ""
	}
	key := sha256.New()
	key.Write(fmt.Appendf(nil, "%s\x00%#v\x00", m.esbuild, options)) // %#v prints a map sorted
	key.Write(source)
	return filepath.Join(m.dir, hex.EncodeToString(key.Sum(nil))+".js")
}

// esbuildVersion is the version of esbuild built into udone, or "" if the
// binary does not say, as a test binary does not, or if it is a local
// directory, which can change.
func esbuildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, dep := range info.Deps {
		if dep.Path != "github.com/evanw/esbuild" {
			continue
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}
		if dep.Sum == "" {
			return ""
		}
		return dep.Version + " " + dep.Sum
	}
	return ""
}

// keep writes code to name, for a later build, by a rename so that no build
// reads it half written. Failing only makes that build slower, so it is not
// reported.
func keep(name string, code []byte) {
	if os.MkdirAll(filepath.Dir(name), 0o755) != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(name), "*.tmp")
	if err != nil {
		return
	}
	_, err = f.Write(code)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), name)
	}
	if err != nil {
		_ = os.Remove(f.Name()) // not actionable: a leftover only takes space
	}
}

// commonJSModule converts the CommonJS file to an ES module that the browser
// loads like any other, so that it needs no loader: the module exports r,
// which runs the file's code once, on the first call, and returns its
// module.exports, as the loader's require does. It imports the r of each
// CommonJS file the code can require, and the namespace of each ES module,
// and its require returns those, so the code runs when it is first required,
// as in Node. A file of made.Relative also exports what its wrapper would,
// for the ES module that imports it.
//
// The code runs in a function with module, exports, require and process, as
// the loader runs it. A file that starts with "use strict" is that function's
// body; any other is the source of a new Function, as in the loader, since a
// module is always strict. All r needs is hoisted, so that it works even when
// a cycle of imports calls it before the module itself has run.
//
// A direct module, one that specifiers load with no wrapper, runs the code
// when it runs itself and exports what the wrapper would instead of r.
//
// body is the file's code, minified as CommonJS, and m minifies the module.
func commonJSModule(m minifier, file string, body []byte, made *importmap.Map, direct bool) ([]byte, error) {
	requires := made.Requires[file]
	var b strings.Builder
	var cases strings.Builder
	for i, specifier := range slices.Sorted(maps.Keys(requires)) {
		target := requires[specifier]
		url := relativeURL(path.Dir(file), target)
		quotedURL, _ := json.Marshal(url)
		quotedSpec, _ := json.Marshal(specifier)
		if _, commonJS := made.Requires[target]; commonJS {
			fmt.Fprintf(&b, "import { r as __udone_%d } from %s;\n", i, quotedURL)
			fmt.Fprintf(&cases, "case %s: return __udone_%d();\n", quotedSpec, i)
		} else if path.Ext(target) == ".json" {
			fmt.Fprintf(&b, "import __udone_%d from %s with { type: \"json\" };\n", i, quotedURL)
			fmt.Fprintf(&cases, "case %s: return __udone_%d;\n", quotedSpec, i)
		} else {
			fmt.Fprintf(&b, "import * as __udone_%d from %s;\n", i, quotedURL)
			fmt.Fprintf(&cases, "case %s: return __udone_%d;\n", quotedSpec, i)
		}
	}
	name, err := json.Marshal(file)
	if err != nil {
		return nil, err
	}
	b.WriteString(`function __udone_require(specifier) {
switch (specifier) {
` + cases.String() + `}
var error = new Error("Cannot find module '" + specifier + "' from " + ` + string(name) + `);
error.code = "MODULE_NOT_FOUND";
throw error;
}
var __udone_module;
function __udone_run() {
if (__udone_module === undefined) {
__udone_module = { exports: {} };
__udone_code.call(__udone_module.exports, __udone_module, __udone_module.exports, __udone_require, { env: { NODE_ENV: "production" } });
}
return __udone_module.exports;
}
`)
	if direct {
		b.WriteString("const m = __udone_run();\n")
		made.ReExport(&b, file)
	} else {
		b.WriteString("export { __udone_run as r };\n")
		if slices.Contains(made.Relative, file) {
			// An ES module of the package imports the file by its URL, and
			// so runs it then, as a bundler does.
			b.WriteString("const m = __udone_run();\n")
			made.ReExport(&b, file)
		}
	}
	head := b.String()
	if strict(body) {
		return m.minify(file, []byte(head+"function __udone_code(module, exports, require, process) {\n"+string(body)+"\n}\n"), api.FormatESModule)
	}
	quoted, err := json.Marshal(string(body))
	if err != nil {
		return nil, err
	}
	return m.minify(file, []byte(head+`function __udone_code(module, exports, require, process) {
return new Function("module", "exports", "require", "process", `+string(quoted)+`).call(this, module, exports, require, process);
}
`), api.FormatESModule)
}

// strict reports whether JavaScript source starts with a "use strict"
// directive, after any comments.
func strict(source []byte) bool {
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

// integrity is the Subresource Integrity hash of content, as the record
// writes it.
func integrity(content []byte) string {
	sum := sha512.Sum384(content)
	return "sha384-" + base64.StdEncoding.EncodeToString(sum[:])
}
