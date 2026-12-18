package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"

	"github.com/foalk-inc/udone/internal/files"
)

// A pack is one file of the cache that keeps many entries for the next
// build of an app, as cachedCompiler keeps compiled modules and minifier
// minified package files: read whole once, and written whole by keep, since
// a thousand entries kept as a thousand files cost more to open than to make
// again.

// packKey is the key of an entry made from fields and input: a hash of each
// field, ended by a NUL, then of input.
func packKey(input []byte, fields ...string) string {
	key := sha256.New()
	for _, field := range fields {
		key.Write([]byte(field + "\x00"))
	}
	key.Write(input)
	return hex.EncodeToString(key.Sum(nil))
}

// writePack is a pack of entries: a line of header, a space and the sha256
// of the rest in hex, then each entry, sorted: its key, a space, the length
// of its code in bytes and a newline, then the code.
func writePack(header string, entries map[string][]byte) []byte {
	var body bytes.Buffer
	for _, entry := range slices.Sorted(maps.Keys(entries)) {
		code := entries[entry]
		body.WriteString(entry + " " + strconv.Itoa(len(code)) + "\n")
		body.Write(code)
	}
	sum := sha256.Sum256(body.Bytes())
	return append([]byte(header+" "+hex.EncodeToString(sum[:])+"\n"), body.Bytes()...)
}

// readPack is the entries of the pack that writePack wrote in name with
// header, or nil if there is none, or it has another header, or its hash
// does not match what follows, or it cannot be read whole.
func readPack(name, header string) map[string][]byte {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil
	}
	first, rest, ok := bytes.Cut(data, []byte("\n"))
	if !ok {
		return nil
	}
	sum, ok := bytes.CutPrefix(first, []byte(header+" "))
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
