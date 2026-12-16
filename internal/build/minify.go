package build

import (
	"fmt"

	"github.com/evanw/esbuild/pkg/api"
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
	return packKey(input, kind, m.esbuild, fmt.Sprintf("%#v", options)) // %#v prints a map sorted
}

// lookup is the code the pack keeps as entry, if any.
func (m *minifier) lookup(entry string) ([]byte, bool) {
	if entry == "" {
		return nil, false
	}
	if !m.read {
		m.read, m.kept = true, readPack(m.pack, minifiedHeader)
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

// minifiedHeader starts a pack of minified code.
const minifiedHeader = "udone minified 1"

// keep writes into the pack what this build minified and read, if it
// minified anything: then the pack holds what the next build of the same
// packages reads, and no more.
func (m *minifier) keep() {
	if m.minified {
		keep(m.pack, writePack(minifiedHeader, m.used))
	}
}
