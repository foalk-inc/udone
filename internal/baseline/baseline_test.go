package baseline_test

import (
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// data is web-features' data.json, cut down to what the tests read.
const data = `{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": {
    "fetch": {"kind": "feature", "name": "Fetch", "status": {"by_compat_key": {
      "api.fetch": {"baseline": "high", "baseline_low_date": "≤2017-03-27", "baseline_high_date": "≤2019-09-27",
        "support": {"chrome": "42", "chrome_android": "42", "edge": "≤14", "firefox": "39", "firefox_android": "39", "safari": "10.1", "safari_ios": "10.3"}}}}},
    "view-transitions": {"kind": "feature", "name": "View transitions", "caniuse": ["view-transitions"],
      "description": "View transitions allow you to create animated visual transitions between different states of a document.", "status": {"by_compat_key": {
      "api.Document.startViewTransition": {"baseline": "low", "baseline_low_date": "2025-10-14",
        "support": {"chrome": "111", "chrome_android": "111", "edge": "111", "firefox": "144", "firefox_android": "144", "safari": "18", "safari_ios": "18"}}}}},
    "navigation": {"kind": "feature", "name": "Navigation API", "status": {"by_compat_key": {
      "api.Navigation.navigate": {"baseline": false,
        "support": {"chrome": "102", "chrome_android": "102", "edge": "102", "firefox": "147", "firefox_android": "147"}}}}},
    "audio": {"kind": "feature", "name": "Audio", "status": {"by_compat_key": {
      "api.HTMLMediaElement.play": {"baseline": "high", "baseline_low_date": "2015-07-29", "support": {"chrome": "3"}}}}},
    "video": {"kind": "feature", "name": "Video", "status": {"by_compat_key": {
      "api.HTMLMediaElement.play": {"baseline": "high", "baseline_low_date": "2015-07-29", "support": {"chrome": "3"}}}}},
    "array-at": {"kind": "feature", "name": "Array at()", "status": {"by_compat_key": {
      "javascript.builtins.Array.at": {"baseline": "high", "baseline_low_date": "2022-03-14", "baseline_high_date": "2024-09-14",
        "support": {"chrome": "92", "chrome_android": "92", "edge": "92", "firefox": "90", "firefox_android": "90", "safari": "15.4", "safari_ios": "15.4"}}}}},
    "html-audio": {"kind": "feature", "name": "<audio>", "caniuse": ["audio"], "description": "The <audio> element plays *sound*.", "status": {"by_compat_key": {
      "api.HTMLMediaElement.pause": {"baseline": "high", "baseline_low_date": "2015-07-29", "support": {"chrome": "3"}}}}},
    "html-video": {"kind": "feature", "name": "<video>", "caniuse": ["video"], "status": {"by_compat_key": {
      "api.HTMLMediaElement.pause": {"baseline": "high", "baseline_low_date": "2015-07-29", "support": {"chrome": "3"}}}}},
    "ad-selection": {"kind": "feature", "name": "Ad selection", "caniuse": ["ad-auctions"], "status": {"by_compat_key": {
      "api.Navigator.runAdAuction": {"baseline": false, "support": {"chrome": "115"}}}}},
    "protected-audience": {"kind": "feature", "name": "Protected Audience", "caniuse": ["ad-auctions"], "status": {"by_compat_key": {
      "api.Navigator.runAdAuction": {"baseline": false, "support": {"chrome": "115"}}}}},
    "undated": {"kind": "feature", "name": "Undated", "status": {"by_compat_key": {
      "api.Undated": {"baseline": "high", "support": {"chrome": "1"}}}}},
    "old": {"kind": "moved", "redirect_target": "fetch"}
  }
}`

func load(t *testing.T) *baseline.Data {
	t.Helper()
	d, err := baseline.Parse([]byte(data))
	require.NoError(t, err)
	return d
}

func use(t *testing.T, d *baseline.Data, key string, line int) baseline.Use {
	t.Helper()
	s, ok := d.Lookup(key)
	require.True(t, ok, key)
	return baseline.Use{File: "src/main.ts", Line: line, Col: 1, Status: s}
}

func TestParse(t *testing.T) {
	d := load(t)

	s, ok := d.Lookup("api.Document.startViewTransition")
	require.True(t, ok)
	assert.Equal(t, baseline.Status{
		Key: "api.Document.startViewTransition", Level: baseline.Newly, LowDate: "2025-10-14",
		Features: []baseline.Feature{{
			ID: "view-transitions", Name: "View transitions", Caniuse: []string{"view-transitions"},
			Description: "View transitions allow you to create animated visual transitions between different states of a document.",
		}},
		Support: map[string]string{"chrome": "111", "chrome_android": "111", "edge": "111", "firefox": "144", "firefox_android": "144", "safari": "18", "safari_ios": "18"},
	}, s)
	assert.Equal(t, "Chrome", d.Browsers[0].Name)
	assert.Len(t, d.Browsers, 7)
	play, ok := d.Lookup("api.HTMLMediaElement.play")
	require.True(t, ok)
	assert.Equal(t, "Audio, Video", play.FeatureNames(), "a key in two features names both, in the order of their IDs")
}

func TestParse_VersionNotNumbers(t *testing.T) {
	_, err := baseline.Parse([]byte(strings.Replace(data, `"safari": "18"`, `"safari": "TP"`, 1)))

	assert.ErrorContains(t, err, `api.Document.startViewTransition: safari: version "TP" is not numbers`)
}

func TestParseTarget(t *testing.T) {
	tests := map[string]struct {
		s       string
		want    *baseline.Target
		wantErr string
	}{
		"widely":   {s: "widely", want: &baseline.Target{Level: baseline.Widely}},
		"newly":    {s: "newly", want: &baseline.Target{Level: baseline.Newly}},
		"a year":   {s: "2024", want: &baseline.Target{Level: baseline.Newly, Year: 2024}},
		"none":     {},
		"a word":   {s: "often", wantErr: `-baseline is widely, newly or a year, such as 2024, not "often"`},
		"too soon": {s: "1999", wantErr: `not "1999"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := baseline.ParseTarget(tt.s)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTarget_Allows(t *testing.T) {
	d := load(t)
	fetch, _ := d.Lookup("api.fetch")
	transition, _ := d.Lookup("api.Document.startViewTransition")
	navigate, _ := d.Lookup("api.Navigation.navigate")
	tests := map[string]struct {
		target baseline.Target
		want   []bool // fetch, transition, navigate
	}{
		"widely":     {target: baseline.Target{Level: baseline.Widely}, want: []bool{true, false, false}},
		"newly":      {target: baseline.Target{Level: baseline.Newly}, want: []bool{true, true, false}},
		"2025":       {target: baseline.Target{Level: baseline.Newly, Year: 2025}, want: []bool{true, true, false}},
		"2024":       {target: baseline.Target{Level: baseline.Newly, Year: 2024}, want: []bool{true, false, false}},
		"2017, ≤ in": {target: baseline.Target{Level: baseline.Newly, Year: 2017}, want: []bool{true, false, false}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := []bool{tt.target.Allows(fetch), tt.target.Allows(transition), tt.target.Allows(navigate)}

			assert.Equal(t, tt.want, got)
		})
	}
}

func TestViolations(t *testing.T) {
	d := load(t)
	uses := []baseline.Use{use(t, d, "api.fetch", 1), use(t, d, "api.Document.startViewTransition", 2), use(t, d, "api.Navigation.navigate", 3)}

	got := d.Violations(baseline.Target{Level: baseline.Widely}, uses)

	assert.Equal(t, []string{
		`src/main.ts:2:1: Document.startViewTransition (View transitions) is Baseline 2025 (newly available), beyond the baseline of "widely": Chrome 111, Chrome Android 111, Edge 111, Firefox 144, Firefox for Android 144, Safari 18, Safari on iOS 18`,
		`src/main.ts:3:1: Navigation.navigate (Navigation API) is not Baseline (limited availability), beyond the baseline of "widely": Chrome 102, Chrome Android 102, Edge 102, Firefox 147, Firefox for Android 147, Safari no, Safari on iOS no`,
	}, got)
}

func TestRequirements(t *testing.T) {
	d := load(t)
	fetch, transition, navigate := use(t, d, "api.fetch", 1), use(t, d, "api.Document.startViewTransition", 2), use(t, d, "api.Navigation.navigate", 3)

	got, err := d.Requirements([]baseline.Use{fetch, transition, navigate})

	require.NoError(t, err)
	versions := map[string]string{}
	by := map[string]string{}
	for _, r := range got {
		versions[r.ID] = r.Version
		by[r.ID] = r.By.Key
	}
	assert.Equal(t, map[string]string{
		"chrome": "111", "chrome_android": "111", "edge": "111", "firefox": "147", "firefox_android": "147", "safari": "", "safari_ios": "",
	}, versions, "the newest version any use needs; none where one is not supported")
	assert.Equal(t, "api.Navigation.navigate", by["safari"])
	assert.Equal(t, "api.Document.startViewTransition", by["chrome"])

	only, err := d.Requirements([]baseline.Use{fetch})
	require.NoError(t, err)
	assert.Equal(t, "14", only[2].Version, "≤ is dropped")
	none, err := d.Requirements(nil)
	require.NoError(t, err)
	assert.Nil(t, none[0].By, "nothing used, nothing needed")
}

func TestRequirements_Finishes(t *testing.T) {
	tests := map[string]struct {
		key     string
		counted bool
	}{
		"a finishing value":                     {key: "css.properties.text-wrap.pretty"},
		"a keyword of a finishing property":     {key: "css.properties.cursor.pointer"},
		"a finishing property":                  {key: "css.properties.text-wrap-style"},
		"a value that lays the page out":        {key: "css.properties.text-wrap.nowrap", counted: true},
		"a property named like a finishing one": {key: "css.properties.cursors", counted: true},
		"an HTML attribute":                     {key: "html.elements.iframe.loading"},
		"neither CSS nor HTML":                  {key: "api.Navigation.navigate", counted: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := load(t)
			u := baseline.Use{File: "src/app.css", Line: 1, Col: 1, Status: baseline.Status{Key: tt.key, Support: map[string]string{"chrome": "117"}}}

			reqs, err := d.Requirements([]baseline.Use{u})
			violations := d.Violations(baseline.Target{Level: baseline.Widely}, []baseline.Use{u})

			require.NoError(t, err)
			assert.Equal(t, tt.counted, reqs[3].By != nil, "whether Firefox, which supports it not, needs it")
			assert.Equal(t, tt.counted, len(violations) == 1, "whether it is beyond the baseline")
		})
	}
}

func TestData_Needs(t *testing.T) {
	d := load(t)

	got, err := d.Needs("udone's import map", "api.fetch")

	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "api.fetch", got[0].Key)
	assert.Equal(t, "udone's import map", got[0].Pos(), "what needs it stands where a file would")
	reqs, err := d.Requirements(got)
	require.NoError(t, err)
	assert.Equal(t, "udone's import map", reqs[0].By.Pos())

	_, err = d.Needs("udone's import map", "api.Nothing")
	assert.ErrorContains(t, err, "web-features has no api.Nothing, which udone's import map needs")
}

func TestRequirements_VersionsAsNumbers(t *testing.T) {
	tests := map[string]struct {
		a, b, want string
	}{
		"more digits":     {a: "9.1", b: "10", want: "10"},
		"a minor version": {a: "15", b: "15.4", want: "15.4"},
		"a later minor":   {a: "1.10", b: "1.5", want: "1.10"},
		"≤ is dropped":    {a: "≤11", b: "≤5", want: "11"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			d := load(t)
			a, b := use(t, d, "api.fetch", 1), use(t, d, "api.fetch", 2)
			a.Support = map[string]string{"safari": tt.a}
			b.Support = map[string]string{"safari": tt.b}

			got, err := d.Requirements([]baseline.Use{a, b})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got[5].Version)
		})
	}
}

func TestRequirements_VersionNotNumbers(t *testing.T) {
	d := load(t)
	u := use(t, d, "api.fetch", 1)
	u.Support = map[string]string{"chrome": "preview"}

	_, err := d.Requirements([]baseline.Use{u})

	assert.ErrorContains(t, err, `api.fetch: chrome: version "preview" is not numbers`)
}

func TestName(t *testing.T) {
	tests := map[string]string{
		"api.Document.startViewTransition":                   "Document.startViewTransition",
		"javascript.builtins.Array.at":                       "Array.at",
		"api.ResizeObserver.ResizeObserver":                  "ResizeObserver()",
		"api.structuredClone":                                "structuredClone",
		"css.properties.display":                             "display",
		"css.properties.display.grid":                        "display: grid",
		"css.at-rules.starting-style":                        "@starting-style",
		"css.at-rules.media.prefers-color-scheme":            "@media prefers-color-scheme",
		"css.at-rules.font-face.font-display":                "@font-face font-display",
		"css.selectors.has":                                  ":has",
		"css.selectors.nesting":                              "&",
		"css.types.color.color-mix":                          "color-mix()",
		"css.types.clamp":                                    "clamp()",
		"css.types.length.rem":                               "rem unit",
		"css.types.length.Q":                                 "Q unit",
		"css.types.length.viewport_percentage_units_dynamic": "dv* units",
		"css.types.angle.turn":                               "turn unit",
		"css.types.flex":                                     "fr unit",
		"css.at-rules.media.color-gamut.p3":                  "@media (color-gamut: p3)",
		"css.at-rules.media.range_syntax":                    "@media range syntax",
		"html.elements.dialog":                               "<dialog>",
		"html.elements.img.loading":                          "<img loading>",
		"html.elements.script.type.importmap":                `<script type="importmap">`,
		"html.elements.input.type_date":                      `<input type="date">`,
		"html.elements.input.type_color.list":                `<input type="color" list>`,
		"html.elements.link.rel.preload.as-fetch":            "html.elements.link.rel.preload.as-fetch",
		"html.global_attributes.popover":                     "popover",
		"html.global_attributes.hidden.until-found":          `hidden="until-found"`,
		"html.elements.a.b.c.d":                              "html.elements.a.b.c.d",
		"css.something-new.x":                                "css.something-new.x",
	}
	for key, want := range tests {
		t.Run(key, func(t *testing.T) {
			assert.Equal(t, want, baseline.Name(key))
		})
	}
}

func TestStatus_Title(t *testing.T) {
	tests := map[string]struct {
		status baseline.Status
		want   string
	}{
		"the key, then its feature": {
			status: baseline.Status{Key: "api.Document.startViewTransition", Features: []baseline.Feature{{Name: "View transitions"}}},
			want:   "Document.startViewTransition (View transitions)",
		},
		"the key, then each of its features": {
			status: baseline.Status{Key: "api.HTMLMediaElement.play", Features: []baseline.Feature{{Name: "Audio"}, {Name: "Video"}}},
			want:   "HTMLMediaElement.play (Audio, Video)",
		},
		"the key alone, where its feature is named the same": {
			status: baseline.Status{Key: "css.at-rules.starting-style", Features: []baseline.Feature{{Name: "@starting-style"}}},
			want:   "@starting-style",
		},
		"the key alone, with no feature": {
			status: baseline.Status{Key: "css.properties.display"},
			want:   "display",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.status.Title())
		})
	}
}

func TestStatus_Brief(t *testing.T) {
	tests := map[string]struct {
		status baseline.Status
		want   string
	}{
		"newly available, with its year":   {status: baseline.Status{Level: baseline.Newly, LowDate: "2025-10-14"}, want: "Baseline 2025"},
		"newly available, with no date":    {status: baseline.Status{Level: baseline.Newly}, want: "Baseline"},
		"not in every browser of Baseline": {status: baseline.Status{Level: baseline.Limited}, want: "Limited availability"},
		"widely available: nothing to say": {status: baseline.Status{Level: baseline.Widely, LowDate: "2015-07-29"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.status.Brief())
		})
	}
}

func TestSummary(t *testing.T) {
	by := &baseline.Use{File: "src/a.css", Line: 1, Col: 1}
	req := func(name, version string, use *baseline.Use) baseline.Requirement {
		return baseline.Requirement{Browser: baseline.Browser{Name: name}, Version: version, By: use}
	}
	tests := map[string]struct {
		reqs      []baseline.Requirement
		runs, not string
	}{
		"mobile browsers that need what their desktop ones do go unsaid": {
			reqs: []baseline.Requirement{
				req("Chrome", "111", by), req("Chrome Android", "111", by), req("Edge", "111", by),
				req("Firefox", "128", by), req("Firefox for Android", "128", by),
				req("Safari", "16.4", by), req("Safari on iOS", "16.4", by),
			},
			runs: "Chrome 111, Edge 111, Firefox 128, Safari 16.4",
		},
		"a mobile browser that needs another version is said": {
			reqs: []baseline.Requirement{req("Safari", "16.4", by), req("Safari on iOS", "17", by)},
			runs: "Safari 16.4, Safari on iOS 17",
		},
		"a browser no version will do": {
			reqs: []baseline.Requirement{req("Chrome", "111", by), req("Firefox", "", by), req("Firefox for Android", "", by)},
			runs: "Chrome 111",
			not:  "Firefox",
		},
		"a browser any version will do goes unsaid": {
			reqs: []baseline.Requirement{req("Chrome", "", nil), req("Safari", "16.4", by)},
			runs: "Safari 16.4",
		},
		"none": {},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			runs, not := baseline.Summary(tt.reqs)

			assert.Equal(t, tt.runs, runs)
			assert.Equal(t, tt.not, not)
		})
	}
}

func TestRunsIn(t *testing.T) {
	by := &baseline.Use{File: "src/a.css", Line: 1, Col: 1}
	req := func(name, version string, use *baseline.Use) baseline.Requirement {
		return baseline.Requirement{Browser: baseline.Browser{Name: name}, Version: version, By: use}
	}
	tests := map[string]struct {
		reqs []baseline.Requirement
		want string
	}{
		"versions":                     {reqs: []baseline.Requirement{req("Chrome", "111", by), req("Safari", "16.4", by)}, want: "Runs in Chrome 111, Safari 16.4"},
		"a browser no version will do": {reqs: []baseline.Requirement{req("Chrome", "111", by), req("Firefox", "", by)}, want: "Runs in Chrome 111; not in Firefox"},
		"no browser will do":           {reqs: []baseline.Requirement{req("Firefox", "", by)}, want: "Runs in none of Firefox"},
		"any browser will do":          {reqs: []baseline.Requirement{req("Chrome", "", nil)}, want: "Runs in any browser"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.want, baseline.RunsIn(tt.reqs))
		})
	}
}
