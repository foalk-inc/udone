// Package hot holds the page's side of hot module replacement, which the dev
// server and the playground's preview share: import.meta.hot and the update
// of a module that accepts its next version (hot.js), and React Fast Refresh
// (refresh.js). Only how an update reaches the page differs.
package hot

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// Module is a module of JavaScript, hot.js, that gives modules their
// import.meta.hot and updates them. Its exports are createHotContext,
// update and reload. A page's HMR client starts with it.
//
//go:embed hot.js
var Module string

// Refresh is a classic script, refresh.js, for React Fast Refresh with the
// react-refresh plugin. A page has it before any module.
//
//go:embed refresh.js
var Refresh string

// WithContext gives the module id the import.meta.hot that its code expects,
// from the client module that the page imports as client. Code without HMR
// is left as it is.
func WithContext(client, id, code string) string {
	if !strings.Contains(code, "import.meta.hot") {
		return code
	}
	return `import { createHotContext as __udoneHot } from ` + quote(client) + `;` +
		`import.meta.hot = __udoneHot(` + quote(id) + `);` + code
}

// quote renders s as a JavaScript string literal.
func quote(s string) string {
	b, _ := json.Marshal(s) // not actionable: a string always marshals
	return string(b)
}
