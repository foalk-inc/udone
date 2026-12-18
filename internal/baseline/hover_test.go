package baseline_test

import (
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/baseline"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHover(t *testing.T) {
	tests := map[string]struct {
		key  string
		want string
	}{
		"newly available, with caniuse": {
			key: "api.Document.startViewTransition",
			want: `**Document.startViewTransition** · View transitions

Baseline 2025: newly available since 2025-10-14

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 111 | 111 | 111 | 144 | 144 | 18 | 18 |

View transitions allow you to create animated visual transitions between different states of a document.

[MDN](https://developer.mozilla.org/docs/Web/API/Document/startViewTransition) · [caniuse](https://caniuse.com/view-transitions)
`,
		},
		"widely available, a global function, dates on or before": {
			key: "api.fetch",
			want: `**fetch** · Fetch

Baseline 2017: widely available since 2019-09-27 or earlier

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 42 | 42 | ≤14 | 39 | 39 | 10.1 | 10.3 |

[MDN](https://developer.mozilla.org/docs/Web/API/Window/fetch)
`,
		},
		"limited availability": {
			key: "api.Navigation.navigate",
			want: `**Navigation.navigate** · Navigation API

Limited availability: not in every browser of Baseline

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 102 | 102 | 102 | 147 | 147 | no | no |

[MDN](https://developer.mozilla.org/docs/Web/API/Navigation/navigate)
`,
		},
		"a method of a JavaScript built-in": {
			key: "javascript.builtins.Array.at",
			want: `**Array.at** · Array at()

Baseline 2022: widely available since 2024-09-14

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 92 | 92 | 92 | 90 | 90 | 15.4 | 15.4 |

[MDN](https://developer.mozilla.org/docs/Web/JavaScript/Reference/Global_Objects/Array/at)
`,
		},
		"text that is Markdown, and two caniuse features": {
			key: "api.HTMLMediaElement.pause",
			want: `**HTMLMediaElement.pause** · \<audio\>, \<video\>

Baseline 2015: widely available

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 3 | no | no | no | no | no | no |

The \<audio\> element plays \*sound\*.

[MDN](https://developer.mozilla.org/docs/Web/API/HTMLMediaElement/pause) · [caniuse: audio](https://caniuse.com/audio) · [caniuse: video](https://caniuse.com/video)
`,
		},
		"two features of one caniuse feature, linked once": {
			key: "api.Navigator.runAdAuction",
			want: `**Navigator.runAdAuction** · Ad selection, Protected Audience

Limited availability: not in every browser of Baseline

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 115 | no | no | no | no | no | no |

[MDN](https://developer.mozilla.org/docs/Web/API/Navigator/runAdAuction) · [caniuse](https://caniuse.com/ad-auctions)
`,
		},
		"no dates": {
			key: "api.Undated",
			want: `**Undated**

Baseline: widely available

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | no | no | no | no | no | no |

[MDN](https://developer.mozilla.org/docs/Web/API/Undated)
`,
		},
		"in two features": {
			key: "api.HTMLMediaElement.play",
			want: `**HTMLMediaElement.play** · Audio, Video

Baseline 2015: widely available

| Chrome | Chrome Android | Edge | Firefox | Firefox for Android | Safari | Safari on iOS |
| --- | --- | --- | --- | --- | --- | --- |
| 3 | no | no | no | no | no | no |

[MDN](https://developer.mozilla.org/docs/Web/API/HTMLMediaElement/play)
`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := load(t)
			s, ok := d.Lookup(tt.key)
			require.True(t, ok)

			got := d.Hover(s)

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHover_CSSPropertyLink(t *testing.T) {
	d, err := baseline.Parse([]byte(cssData))
	require.NoError(t, err)
	s, ok := d.Lookup("css.properties.display")
	require.True(t, ok)
	assert.Contains(t, d.Hover(s), "https://developer.mozilla.org/docs/Web/CSS/display")
}

func TestHover_HTMLLinks(t *testing.T) {
	d, err := baseline.Parse([]byte(htmlData))
	require.NoError(t, err)
	tests := map[string]string{
		"html.elements.img.loading":                 "https://developer.mozilla.org/docs/Web/HTML/Element/img",
		"html.global_attributes.hidden.until-found": "https://developer.mozilla.org/docs/Web/HTML/Global_attributes/hidden",
	}
	for key, want := range tests {
		t.Run(key, func(t *testing.T) {
			s, ok := d.Lookup(key)
			require.True(t, ok)

			assert.Contains(t, d.Hover(s), want)
		})
	}
}

func TestHover_Finish(t *testing.T) {
	tests := map[string]struct {
		key  string
		want bool
	}{
		"a finish":     {key: "css.properties.text-wrap.pretty", want: true},
		"not a finish": {key: "css.properties.text-wrap.nowrap"},
	}
	d := load(t)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := d.Hover(baseline.Status{Key: tt.key})

			assert.Equal(t, tt.want, strings.Contains(got, "it counts neither toward the browsers that run the app nor against -baseline"))
		})
	}
}
