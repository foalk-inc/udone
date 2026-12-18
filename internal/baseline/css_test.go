package baseline_test

import (
	"fmt"
	"testing"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cssData is web-features' data.json with the CSS keys the tests look for,
// each a feature of its own, named after its key.
const cssData = `{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": {
    "css.properties.display": {"kind": "feature", "name": "css.properties.display", "status": {"by_compat_key": {"css.properties.display": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.display.grid": {"kind": "feature", "name": "css.properties.display.grid", "status": {"by_compat_key": {"css.properties.display.grid": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.container-type": {"kind": "feature", "name": "css.properties.container-type", "status": {"by_compat_key": {"css.properties.container-type": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.container-type.inline-size": {"kind": "feature", "name": "css.properties.container-type.inline-size", "status": {"by_compat_key": {"css.properties.container-type.inline-size": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.color": {"kind": "feature", "name": "css.properties.color", "status": {"by_compat_key": {"css.properties.color": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.opacity": {"kind": "feature", "name": "css.properties.opacity", "status": {"by_compat_key": {"css.properties.opacity": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.text-wrap": {"kind": "feature", "name": "css.properties.text-wrap", "status": {"by_compat_key": {"css.properties.text-wrap": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.text-wrap.balance": {"kind": "feature", "name": "css.properties.text-wrap.balance", "status": {"by_compat_key": {"css.properties.text-wrap.balance": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media": {"kind": "feature", "name": "css.at-rules.media", "status": {"by_compat_key": {"css.at-rules.media": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.prefers-color-scheme": {"kind": "feature", "name": "css.at-rules.media.prefers-color-scheme", "status": {"by_compat_key": {"css.at-rules.media.prefers-color-scheme": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.container": {"kind": "feature", "name": "css.at-rules.container", "status": {"by_compat_key": {"css.at-rules.container": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.font-face": {"kind": "feature", "name": "css.at-rules.font-face", "status": {"by_compat_key": {"css.at-rules.font-face": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.font-face.font-display": {"kind": "feature", "name": "css.at-rules.font-face.font-display", "status": {"by_compat_key": {"css.at-rules.font-face.font-display": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.import": {"kind": "feature", "name": "css.at-rules.import", "status": {"by_compat_key": {"css.at-rules.import": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.import.layer": {"kind": "feature", "name": "css.at-rules.import.layer", "status": {"by_compat_key": {"css.at-rules.import.layer": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.keyframes": {"kind": "feature", "name": "css.at-rules.keyframes", "status": {"by_compat_key": {"css.at-rules.keyframes": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.apply": {"kind": "feature", "name": "css.at-rules.apply", "status": {"by_compat_key": {"css.at-rules.apply": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.starting-style": {"kind": "feature", "name": "css.at-rules.starting-style", "status": {"by_compat_key": {"css.at-rules.starting-style": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.selectors.has": {"kind": "feature", "name": "css.selectors.has", "status": {"by_compat_key": {"css.selectors.has": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.selectors.before": {"kind": "feature", "name": "css.selectors.before", "status": {"by_compat_key": {"css.selectors.before": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.selectors.hover": {"kind": "feature", "name": "css.selectors.hover", "status": {"by_compat_key": {"css.selectors.hover": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.selectors.nesting": {"kind": "feature", "name": "css.selectors.nesting", "status": {"by_compat_key": {"css.selectors.nesting": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.color.color-mix": {"kind": "feature", "name": "css.types.color.color-mix", "status": {"by_compat_key": {"css.types.color.color-mix": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.color.oklch": {"kind": "feature", "name": "css.types.color.oklch", "status": {"by_compat_key": {"css.types.color.oklch": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.clamp": {"kind": "feature", "name": "css.types.clamp", "status": {"by_compat_key": {"css.types.clamp": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.round": {"kind": "feature", "name": "css.types.round", "status": {"by_compat_key": {"css.types.round": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.corner-shape-value.round": {"kind": "feature", "name": "css.types.corner-shape-value.round", "status": {"by_compat_key": {"css.types.corner-shape-value.round": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.length.rem": {"kind": "feature", "name": "css.types.length.rem", "status": {"by_compat_key": {"css.types.length.rem": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.length.Q": {"kind": "feature", "name": "css.types.length.Q", "status": {"by_compat_key": {"css.types.length.Q": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.length.cqi": {"kind": "feature", "name": "css.types.length.cqi", "status": {"by_compat_key": {"css.types.length.cqi": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.length.container_query_length_units": {"kind": "feature", "name": "css.types.length.container_query_length_units", "status": {"by_compat_key": {"css.types.length.container_query_length_units": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.length.viewport_percentage_units_dynamic": {"kind": "feature", "name": "css.types.length.viewport_percentage_units_dynamic", "status": {"by_compat_key": {"css.types.length.viewport_percentage_units_dynamic": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.angle.turn": {"kind": "feature", "name": "css.types.angle.turn", "status": {"by_compat_key": {"css.types.angle.turn": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.resolution.dppx": {"kind": "feature", "name": "css.types.resolution.dppx", "status": {"by_compat_key": {"css.types.resolution.dppx": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.types.flex": {"kind": "feature", "name": "css.types.flex", "status": {"by_compat_key": {"css.types.flex": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.width": {"kind": "feature", "name": "css.at-rules.media.width", "status": {"by_compat_key": {"css.at-rules.media.width": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.range_syntax": {"kind": "feature", "name": "css.at-rules.media.range_syntax", "status": {"by_compat_key": {"css.at-rules.media.range_syntax": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.height": {"kind": "feature", "name": "css.properties.height", "status": {"by_compat_key": {"css.properties.height": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.properties.rotate": {"kind": "feature", "name": "css.properties.rotate", "status": {"by_compat_key": {"css.properties.rotate": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.color-gamut": {"kind": "feature", "name": "css.at-rules.media.color-gamut", "status": {"by_compat_key": {"css.at-rules.media.color-gamut": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.color-gamut.p3": {"kind": "feature", "name": "css.at-rules.media.color-gamut.p3", "status": {"by_compat_key": {"css.at-rules.media.color-gamut.p3": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.display-mode": {"kind": "feature", "name": "css.at-rules.media.display-mode", "status": {"by_compat_key": {"css.at-rules.media.display-mode": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "css.at-rules.media.display-mode.picture-in-picture": {"kind": "feature", "name": "css.at-rules.media.display-mode.picture-in-picture", "status": {"by_compat_key": {"css.at-rules.media.display-mode.picture-in-picture": {"baseline": "high", "support": {"chrome": "1"}}}}}
  }
}`

func TestCSSUses(t *testing.T) {
	tests := map[string]struct {
		css      string
		tailwind bool
		want     []string // "line:col key"
	}{
		"a property and a keyword of its value": {
			css:  ".a { display: grid; }",
			want: []string{"1:6 css.properties.display", "1:15 css.properties.display.grid"},
		},
		"names in any case": {
			css:  ".a { DISPLAY: Grid }",
			want: []string{"1:6 css.properties.display", "1:15 css.properties.display.grid"},
		},
		"!important is not a keyword": {
			css:  ".a { opacity: 1 !important }",
			want: []string{"1:6 css.properties.opacity"},
		},
		"a function, by the shortest key it ends": {
			css:  ".a { color: color-mix(in oklch, red, oklch(0.5 0.1 200)); opacity: round(0.5, 1) }",
			want: []string{"1:6 css.properties.color", "1:13 css.types.color.color-mix", "1:38 css.types.color.oklch", "1:59 css.properties.opacity", "1:68 css.types.round"},
		},
		"an at-rule and its media feature": {
			css:  "@media (prefers-color-scheme: dark) { .a { color: red } }",
			want: []string{"1:1 css.at-rules.media", "1:9 css.at-rules.media.prefers-color-scheme", "1:44 css.properties.color"},
		},
		"units of values, by their own key or their group's": {
			css:  ".a { height: calc(100dvh - 2rem); rotate: 0.25turn; grid-template-columns: 1fr 10px }",
			want: []string{"1:6 css.properties.height", "1:19 css.types.length.viewport_percentage_units_dynamic", "1:28 css.types.length.rem", "1:35 css.properties.rotate", "1:43 css.types.angle.turn", "1:76 css.types.flex"},
		},
		"units in any case, and numbers with exponents": {
			css:  ".a { height: 2REM; rotate: 1e1turn; width: 1Q }",
			want: []string{"1:6 css.properties.height", "1:14 css.types.length.rem", "1:20 css.properties.rotate", "1:28 css.types.angle.turn", "1:44 css.types.length.Q"},
		},
		"a unit in a custom property": {
			css:  ".a { --h: 50cqi }",
			want: []string{"1:11 css.types.length.container_query_length_units"},
		},
		"a media query's range syntax, once, and its units": {
			css:  "@media (400px <= width <= 50rem) and (2dppx <= resolution) { .a { color: red } }",
			want: []string{"1:1 css.at-rules.media", "1:15 css.at-rules.media.range_syntax", "1:18 css.at-rules.media.width", "1:27 css.types.length.rem", "1:39 css.types.resolution.dppx", "1:67 css.properties.color"},
		},
		"a value of a media feature, by the feature's key": {
			css:  "@media (color-gamut: p3) and (display-mode: picture-in-picture), (prefers-color-scheme: dark) { .a { color: red } }",
			want: []string{"1:1 css.at-rules.media", "1:9 css.at-rules.media.color-gamut", "1:22 css.at-rules.media.color-gamut.p3", "1:31 css.at-rules.media.display-mode", "1:45 css.at-rules.media.display-mode.picture-in-picture", "1:67 css.at-rules.media.prefers-color-scheme", "1:102 css.properties.color"},
		},
		"a media feature with a colon is no range": {
			css:  "@media (min-width: 40rem) { .a { color: red } }",
			want: []string{"1:1 css.at-rules.media", "1:20 css.types.length.rem", "1:34 css.properties.color"},
		},
		"a CSS module's own words are no use": {
			css:  ".a { composes: b from \"./c.module.css\" }\n:global(.d) { color: red }",
			want: []string{"2:15 css.properties.color"},
		},
		"an @import and its layer": {
			css:  `@import "theme.css" layer(base);`,
			want: []string{"1:1 css.at-rules.import", "1:21 css.at-rules.import.layer"},
		},
		"a descriptor of @font-face, not a property": {
			css:  "@font-face { font-display: swap }",
			want: []string{"1:1 css.at-rules.font-face", "1:14 css.at-rules.font-face.font-display"},
		},
		"pseudo-classes and pseudo-elements": {
			css:  ".a:has(> img)::before, a:HOVER { color: red }",
			want: []string{"1:3 css.selectors.has", "1:14 css.selectors.before", "1:25 css.selectors.hover", "1:34 css.properties.color"},
		},
		"nesting with &": {
			css:  ".a { &:hover { color: red } }",
			want: []string{"1:6 css.selectors.nesting", "1:7 css.selectors.hover", "1:16 css.properties.color"},
		},
		"nesting without &": {
			css:  ".a { .b { color: red } }",
			want: []string{"1:6 css.selectors.nesting", "1:11 css.properties.color"},
		},
		"a conditional rule nested in a rule": {
			css:  ".a { @media (prefers-color-scheme: dark) { color: red } }",
			want: []string{"1:6 css.at-rules.media", "1:6 css.selectors.nesting", "1:14 css.at-rules.media.prefers-color-scheme", "1:44 css.properties.color"},
		},
		"a conditional rule at the top is not nested": {
			css:  "@media (prefers-color-scheme: dark) { .a { color: red } }",
			want: []string{"1:1 css.at-rules.media", "1:9 css.at-rules.media.prefers-color-scheme", "1:44 css.properties.color"},
		},
		"keyframes are not nested rules": {
			css:  "@keyframes fade { from { opacity: 0 } }",
			want: []string{"1:1 css.at-rules.keyframes", "1:26 css.properties.opacity"},
		},
		"a custom property: only its functions": {
			css:  ":root { --c: oklch(0.5 0.1 200); --d: grid }",
			want: []string{"1:14 css.types.color.oklch"},
		},
		"comments, strings and url() are not CSS": {
			css:  `/* .a { display: grid } */ .b { content: "display: grid; }"; background: url(grid.png) }`,
			want: nil,
		},
		"lines and columns": {
			css:  ".a {\n  display: grid;\n}",
			want: []string{"2:3 css.properties.display", "2:12 css.properties.display.grid"},
		},
		"CSS's @apply, without Tailwind": {
			css:  ".a { @apply --b; }",
			want: []string{"1:6 css.at-rules.apply"},
		},
		"Tailwind's @apply, and what its blocks declare": {
			css:      ".a { @apply underline; }\n@utility tab { text-wrap: balance }",
			tailwind: true,
			want:     []string{"2:16 css.properties.text-wrap", "2:27 css.properties.text-wrap.balance"},
		},
		"@starting-style": {
			css:  "@starting-style { .a { opacity: 0 } }",
			want: []string{"1:1 css.at-rules.starting-style", "1:24 css.properties.opacity"},
		},
	}
	d, err := baseline.Parse([]byte(cssData))
	require.NoError(t, err)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := d.CSSUses("src/app.css", []byte(tt.css), tt.tailwind)

			var uses []string
			for _, u := range got {
				assert.Equal(t, "src/app.css", u.File)
				uses = append(uses, fmt.Sprintf("%d:%d %s", u.Line, u.Col, u.Key))
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}

func TestCSSUses_Guarded(t *testing.T) {
	tests := map[string]struct {
		css  string
		want []string // "key", with " guarded" when the use is
	}{
		"what @supports tests, inside it": {
			css:  "@supports (display: grid) { .a { display: grid } }",
			want: []string{"css.properties.display guarded", "css.properties.display.grid guarded"},
		},
		"what it does not test, inside it": {
			css:  "@supports (display: grid) { .a { container-type: inline-size } }",
			want: []string{"css.properties.container-type", "css.properties.container-type.inline-size"},
		},
		"a selector it tests": {
			css:  "@supports selector(:has(a)) { .a:has(b) { color: red } }",
			want: []string{"css.selectors.has guarded", "css.properties.color"},
		},
		"each of several it tests": {
			css:  "@supports (display: grid) and (container-type: inline-size) { .a { display: grid; container-type: inline-size } }",
			want: []string{"css.properties.display guarded", "css.properties.display.grid guarded", "css.properties.container-type guarded", "css.properties.container-type.inline-size guarded"},
		},
		"what it tests under not": {
			css:  "@supports not (display: grid) { .a { display: grid } }",
			want: []string{"css.properties.display", "css.properties.display.grid"},
		},
		"after its block": {
			css:  "@supports (display: grid) { } .a { display: grid }",
			want: []string{"css.properties.display", "css.properties.display.grid"},
		},
	}
	d, err := baseline.Parse([]byte(cssData))
	require.NoError(t, err)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := d.CSSUses("src/app.css", []byte(tt.css), false)

			var uses []string
			for _, u := range got {
				use := u.Key
				if u.Guarded {
					use += " guarded"
				}
				uses = append(uses, use)
			}
			assert.Equal(t, tt.want, uses)
		})
	}
}
