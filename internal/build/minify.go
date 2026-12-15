package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/foalk-inc/udone/internal/files"
)

// minifier minifies package files, as an ES module or as the body of a
// CommonJS function. Both set process.env.NODE_ENV to "production", as the
// page does.
//
// What it minifies it keeps in the file pack, if pack and esbuild are not
// empty, so that the next build of the same packages reads it there instead.
// The pack is one file, read on first use and written by keep: a build reads
// it once rather than a file for each package file, and, for each package
// file it holds, need not read the package file either.
//
// A package file's entry is keyed by the file's name and the hash the record
// gives it, which hostPackages checks the file has before minifying it, so
// the pack holds the minified code of the very file the record names: a file
// changed in the tree since then is not read, and so cannot reach the
// output. Any other code is keyed by itself. Both keys hold esbuild's version
// and the options too, which is all else the result depends on. The pack
// carries a hash of the rest of it, so that one truncated or damaged on disk
// is left out whole, rather than served.
//
// A minifier is not safe for concurrent use.
type minifier struct {
	pack    string
	esbuild string // the version of esbuild, as esbuildVersion gives it

	read     bool
	kept     map[string][]byte // the pack as read, by entry
	used     map[string][]byte // by entry: what keep writes
	minified bool              // whether it minified code it keeps
}

// packageFile is the package file, minified as format, or as it is if it is
// not a script. hash is the hash the record gives the file, and source reads
// it, checking it has that hash: only what passes that check is minified and
// kept, so that a kept entry stands for the file itself.
func (m *minifier) packageFile(file, hash string, format api.Format, source func() ([]byte, error)) ([]byte, error) {
	if !isScript(file) {
		return source()
	}
	options := minifyOptions(file, format)
	entry := m.entry("file", options, []byte(hash))
	if code, ok := m.lookup(entry); ok {
		return code, nil
	}
	code, err := source()
	if err != nil {
		return nil, err
	}
	return m.transform(entry, file, code, options)
}

// minify minifies source, which udone made, as format. A file that is not a
// script is returned as it is.
func (m *minifier) minify(file string, source []byte, format api.Format) ([]byte, error) {
	if !isScript(file) {
		return source, nil
	}
	options := minifyOptions(file, format)
	entry := m.entry("source", options, source)
	if code, ok := m.lookup(entry); ok {
		return code, nil
	}
	return m.transform(entry, file, source, options)
}

func minifyOptions(file string, format api.Format) api.TransformOptions {
	return api.TransformOptions{
		Loader: api.LoaderJS, Format: format, Sourcefile: file,
		Charset:          api.CharsetUTF8,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true,
		LegalComments: api.LegalCommentsInline,
		Define:        map[string]string{"process.env.NODE_ENV": `"production"`},
		LogLevel:      api.LogLevelSilent,
	}
}

// transform minifies source with options, and keeps the result as entry.
func (m *minifier) transform(entry, file string, source []byte, options api.TransformOptions) ([]byte, error) {
	result := api.Transform(string(source), options)
	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("minifying %s: %s", file, result.Errors[0].Text)
	}
	if entry != "" {
		m.use(entry, result.Code)
		m.minified = true
	}
	return result.Code, nil
}

// entry is the key in the pack of what minifying with options gives, for
// the kind of key and what identifies the input, or "" if m keeps nothing.
func (m *minifier) entry(kind string, options api.TransformOptions, input []byte) string {
	if m.pack == "" || m.esbuild == "" {
		return ""
	}
	key := sha256.New()
	key.Write(fmt.Appendf(nil, "%s\x00%s\x00%#v\x00", kind, m.esbuild, options)) // %#v prints a map sorted
	key.Write(input)
	return hex.EncodeToString(key.Sum(nil))
}

// lookup is the code the pack keeps as entry, if any.
func (m *minifier) lookup(entry string) ([]byte, bool) {
	if entry == "" {
		return nil, false
	}
	if !m.read {
		m.read, m.kept = true, readPack(m.pack)
	}
	code, ok := m.kept[entry]
	if ok {
		m.use(entry, code)
	}
	return code, ok
}

func (m *minifier) use(entry string, code []byte) {
	if m.used == nil {
		m.used = map[string][]byte{}
	}
	m.used[entry] = code
}

// keep writes into the pack what this build minified and read, if it
// minified anything: then the pack holds what the next build of the same
// packages reads, and no more.
func (m *minifier) keep() {
	if m.minified {
		keep(m.pack, writePack(m.used))
	}
}

// minifiedHeader starts a pack of minified code.
const minifiedHeader = "udone minified 1"

// writePack is a pack of entries: a line of minifiedHeader, a space and the
// sha256 of the rest in hex, then each entry, sorted: its key, a space, the
// length of its code in bytes and a newline, then the code.
func writePack(entries map[string][]byte) []byte {
	var body bytes.Buffer
	for _, entry := range slices.Sorted(maps.Keys(entries)) {
		code := entries[entry]
		body.WriteString(entry + " " + strconv.Itoa(len(code)) + "\n")
		body.Write(code)
	}
	sum := sha256.Sum256(body.Bytes())
	return append([]byte(minifiedHeader+" "+hex.EncodeToString(sum[:])+"\n"), body.Bytes()...)
}

// readPack is the entries of the pack that writePack wrote in name, or nil
// if there is none, or it has another header, or its hash does not match
// what follows, or it cannot be read whole.
func readPack(name string) map[string][]byte {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	first, rest, ok := bytes.Cut(data, []byte("\n"))
	if !ok {
		return nil
	}
	sum, ok := bytes.CutPrefix(first, []byte(minifiedHeader+" "))
	if want := sha256.Sum256(rest); !ok || string(sum) != hex.EncodeToString(want[:]) {
		return nil
	}
	kept := map[string][]byte{}
	for len(rest) > 0 {
		line, after, ok := bytes.Cut(rest, []byte("\n"))
		entry, size, _ := bytes.Cut(line, []byte(" "))
		n, err := strconv.Atoi(string(size))
		if !ok || err != nil || n < 0 || n > len(after) {
			return nil
		}
		kept[string(entry)], rest = after[:n:n], after[n:]
	}
	return kept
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

// keep writes code to name, for a later build. Failing only makes that build
// slower, so it is not reported.
func keep(name string, code []byte) {
	if os.MkdirAll(filepath.Dir(name), 0o755) == nil {
		_, _ = files.Replace(name, code) // not actionable: see above
	}
}
