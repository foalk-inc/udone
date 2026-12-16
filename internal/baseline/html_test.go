package baseline

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestData_HTMLUses(t *testing.T) {
	tests := map[string]struct {
		page string
		want []string // "line:col key"
	}{
		"a <style> element, as a style sheet": {
			page: "<!doctype html>\n<style>\n  .a:has(img) { display: grid }\n</style>",
			want: []string{"3:5 css.selectors.has", "3:17 css.properties.display", "3:26 css.properties.display.grid"},
		},
		"a style attribute, as declarations": {
			page: `<div class="a" style="display: grid; color: color-mix(in oklch, red, blue)"></div>`,
			want: []string{"1:23 css.properties.display", "1:32 css.properties.display.grid", "1:38 css.properties.color", "1:45 css.types.color.color-mix"},
		},
		"a style attribute in single quotes, in any case": {
			page: `<p STYLE='opacity: 1'>`,
			want: []string{"1:11 css.properties.opacity"},
		},
		"a style attribute unquoted": {
			page: `<p style=opacity:1>`,
			want: []string{"1:10 css.properties.opacity"},
		},
		"each <style>, and the text between them is no style": {
			page: "<style>.a { opacity: 0 }</style>\n<p>display: grid</p>\n<style>.b { opacity: 1 }</style>",
			want: []string{"1:13 css.properties.opacity", "3:13 css.properties.opacity"},
		},
		"other attributes and comments are no style": {
			page: `<!-- <style>.a { opacity: 0 }</style> --><p title="display: grid" data-style="opacity: 1">`,
			want: nil,
		},
		"a script is no style": {
			page: `<script>const css = "<style>.a { opacity: 0 }</style>";</script>`,
			want: nil,
		},
	}
	d, err := Parse([]byte(cssData))
	require.NoError(t, err)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			page := []byte(tt.page)

			got := d.HTMLUses("index.html", page)

			assert.Equal(t, tt.page, string(page), "the page is left as it was")
			var uses []string
			for _, u := range got {
				assert.Equal(t, "index.html", u.File)
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

const htmlData = `{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": {
    "html.elements.dialog": {"kind": "feature", "name": "html.elements.dialog", "status": {"by_compat_key": {"html.elements.dialog": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.img": {"kind": "feature", "name": "html.elements.img", "status": {"by_compat_key": {"html.elements.img": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.img.loading": {"kind": "feature", "name": "html.elements.img.loading", "status": {"by_compat_key": {"html.elements.img.loading": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.input": {"kind": "feature", "name": "html.elements.input", "status": {"by_compat_key": {"html.elements.input": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.input.type_date": {"kind": "feature", "name": "html.elements.input.type_date", "status": {"by_compat_key": {"html.elements.input.type_date": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.link": {"kind": "feature", "name": "html.elements.link", "status": {"by_compat_key": {"html.elements.link": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.link.rel": {"kind": "feature", "name": "html.elements.link.rel", "status": {"by_compat_key": {"html.elements.link.rel": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.link.rel.modulepreload": {"kind": "feature", "name": "html.elements.link.rel.modulepreload", "status": {"by_compat_key": {"html.elements.link.rel.modulepreload": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.link.rel.preload": {"kind": "feature", "name": "html.elements.link.rel.preload", "status": {"by_compat_key": {"html.elements.link.rel.preload": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.global_attributes.popover": {"kind": "feature", "name": "html.global_attributes.popover", "status": {"by_compat_key": {"html.global_attributes.popover": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.global_attributes.hidden": {"kind": "feature", "name": "html.global_attributes.hidden", "status": {"by_compat_key": {"html.global_attributes.hidden": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.global_attributes.hidden.until-found": {"kind": "feature", "name": "html.global_attributes.hidden.until-found", "status": {"by_compat_key": {"html.global_attributes.hidden.until-found": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.iframe": {"kind": "feature", "name": "html.elements.iframe", "status": {"by_compat_key": {"html.elements.iframe": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.iframe.allow": {"kind": "feature", "name": "html.elements.iframe.allow", "status": {"by_compat_key": {"html.elements.iframe.allow": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.iframe.allow.camera": {"kind": "feature", "name": "html.elements.iframe.allow.camera", "status": {"by_compat_key": {"html.elements.iframe.allow.camera": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.iframe.allow.fullscreen": {"kind": "feature", "name": "html.elements.iframe.allow.fullscreen", "status": {"by_compat_key": {"html.elements.iframe.allow.fullscreen": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.script.type.importmap": {"kind": "feature", "name": "html.elements.script.type.importmap", "status": {"by_compat_key": {"html.elements.script.type.importmap": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "html.elements.style": {"kind": "feature", "name": "html.elements.style", "status": {"by_compat_key": {"html.elements.style": {"baseline": "high", "support": {"chrome": "1"}}}}}
  }
}`

func TestData_HTMLUses_Elements(t *testing.T) {
	tests := map[string]struct {
		page string
		want []string // "line:col key"
	}{
		"an element, at its name": {page: "<p>\n<DIALOG open></dialog>", want: []string{"2:2 html.elements.dialog"}},
		"an element's attribute, at its name": {
			page: `<img src="a.png"  loading="lazy">`,
			want: []string{"1:2 html.elements.img", "1:19 html.elements.img.loading"},
		},
		"a global attribute and its value": {
			page: `<div popover hidden="until-found"></div>`,
			want: []string{"1:6 html.global_attributes.popover", "1:14 html.global_attributes.hidden", "1:22 html.global_attributes.hidden.until-found"},
		},
		"an input's type": {
			page: `<input type=DATE>`,
			want: []string{"1:2 html.elements.input", "1:13 html.elements.input.type_date"},
		},
		"a hint's value, nothing: a browser that does not know it ignores it": {
			page: `<link rel="modulepreload preload" href="/a.js">`,
			want: []string{"1:2 html.elements.link", "1:7 html.elements.link.rel"},
		},
		"each word of a policy": {
			page: `<iframe allow="camera 'self'; fullscreen"></iframe>`,
			want: []string{"1:2 html.elements.iframe", "1:9 html.elements.iframe.allow", "1:16 html.elements.iframe.allow.camera", "1:31 html.elements.iframe.allow.fullscreen"},
		},
		"a <style>, an element too": {page: "<style></style>", want: []string{"1:2 html.elements.style"}},
		"an element attribute value without its parent attribute key": {
			page: `<script type="importmap">{}</script>`,
			want: []string{"1:15 html.elements.script.type.importmap"},
		},
		"what the data has not, nothing":  {page: `<section data-x="dialog"><dialog-box></dialog-box></section>`},
		"a comment and a script, nothing": {page: `<!-- <dialog> --><script>"<dialog>"</script>`},
	}
	d, err := Parse([]byte(htmlData))
	require.NoError(t, err)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := d.HTMLUses("index.html", []byte(tt.page))

			var uses []string
			for _, u := range got {
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestData_HTMLUses_LeavesThePageAsItWas(t *testing.T) {
	d, err := Parse([]byte(cssData))
	require.NoError(t, err)
	page := make([]byte, 0, 64) // room past its end, where a lexer may write
	page = append(page, "<style>.a { opacity: 0 }</style><style>.b{}</style>"...)
	spare := page[:cap(page)]
	spare[len(page)] = 'x'

	d.HTMLUses("index.html", page)

	assert.Equal(t, "<style>.a { opacity: 0 }</style><style>.b{}</style>", string(page))
	assert.Equal(t, byte('x'), spare[len(page)], "nor what follows it")
}
