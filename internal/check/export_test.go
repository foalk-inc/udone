package check

import "github.com/foalk-inc/udone/internal/tsgo/vfs/vfstest"

// NewProgram is newProgram, for the tests of FeatureAt, which a language
// server gives a program of its own.
var NewProgram = newProgram

// URIRemap is how the language server sees the app at App, whose
// node_modules are the package tree at Tree, with the JSR packages of JSR,
// on a file system that compares names case-sensitively or not, for the
// tests of the URIs it rewrites.
type URIRemap struct {
	App, Tree     string
	JSR           map[string]string
	CaseSensitive bool
}

// overlay is the overlay the language server sees the app through.
func (m URIRemap) overlay() *overlay {
	return &overlay{FS: vfstest.FromMap[string](nil, m.CaseSensitive), app: m.App, tree: m.Tree, jsr: m.JSR}
}

// Outward is the URI uri as the server sends it to the editor.
func (m URIRemap) Outward(uri string) string { return outwardRewrite(m.overlay()).uri(uri) }

// Inward is the URI uri from the editor as the server reads it.
func (m URIRemap) Inward(uri string) string { return inwardRewrite(m.overlay()).uri(uri) }

// OutwardJSON is the message data as the server sends it to the editor.
func (m URIRemap) OutwardJSON(data string) string {
	return string(outwardRewrite(m.overlay()).rewriteJSON([]byte(data)))
}

// InwardJSON is the message data from the editor as the server reads it.
func (m URIRemap) InwardJSON(data string) string {
	return string(inwardRewrite(m.overlay()).rewriteJSON([]byte(data)))
}

// Decodes reports whether the message data is decoded to rewrite its URIs,
// as the server sends it to the editor when outward, or reads it.
func (m URIRemap) Decodes(data string, outward bool) bool {
	if outward {
		return outwardRewrite(m.overlay()).mayHave([]byte(data))
	}
	return inwardRewrite(m.overlay()).mayHave([]byte(data))
}
