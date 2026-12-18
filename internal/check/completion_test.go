package check_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/foalk-inc/udone/internal/apptest"
	"github.com/foalk-inc/udone/internal/baseline"
	"github.com/foalk-inc/udone/internal/check"
	"github.com/foalk-inc/udone/internal/tsgo/lsp/lsproto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// availability is web-features' data.json with features of each level.
const availability = `{
  "browsers": {
    "chrome": {"name": "Chrome"}, "chrome_android": {"name": "Chrome Android"}, "edge": {"name": "Edge"},
    "firefox": {"name": "Firefox"}, "firefox_android": {"name": "Firefox for Android"},
    "safari": {"name": "Safari"}, "safari_ios": {"name": "Safari on iOS"}
  },
  "features": {
    "view-transitions": {"kind": "feature", "name": "View transitions", "status": {"by_compat_key": {
      "api.Document.startViewTransition": {"baseline": "low", "baseline_low_date": "2025-10-14", "support": {"chrome": "111"}}}}},
    "adopt": {"kind": "feature", "name": "Adopt", "status": {"by_compat_key": {
      "api.Document.adoptNode": {"baseline": false, "support": {"chrome": "1"}}}}},
    "create": {"kind": "feature", "name": "Create", "status": {"by_compat_key": {
      "api.Document.createElement": {"baseline": "high", "baseline_low_date": "2015-07-29", "support": {"chrome": "1"}}}}},
    "clone": {"kind": "feature", "name": "Clone", "status": {"by_compat_key": {
      "api.structuredClone": {"baseline": "low", "baseline_low_date": "2022-03-14", "support": {"chrome": "98"}}}}},
    "idle": {"kind": "feature", "name": "Idle", "status": {"by_compat_key": {
      "api.Window.requestIdleCallback": {"baseline": false, "support": {"chrome": "47"}}}}},
    "at": {"kind": "feature", "name": "At", "status": {"by_compat_key": {
      "javascript.builtins.Array.at": {"baseline": "low", "baseline_low_date": "2022-03-14", "support": {"chrome": "92"}}}}}
  }
}`

func TestFeatureCompletions(t *testing.T) {
	tests := map[string]struct {
		main   string
		at     string // where the editor completes: just after this text
		labels []string
		want   map[string]string // label -> description; none where left out
	}{
		"members of document, after the dot": {
			main:   "document.\nexport {};",
			at:     "document.",
			labels: []string{"startViewTransition", "adoptNode", "createElement", "title"},
			want:   map[string]string{"startViewTransition": "Baseline 2025", "adoptNode": "Limited availability"},
		},
		"members of document, a name begun": {
			main:   "document.st\nexport {};",
			at:     "document.st",
			labels: []string{"startViewTransition"},
			want:   map[string]string{"startViewTransition": "Baseline 2025"},
		},
		"names in scope, on the line after a member": {
			main:   "document.title\nstruc\nexport {};",
			at:     "document.title\n",
			labels: []string{"structuredClone"},
			want:   map[string]string{"structuredClone": "Baseline 2022"},
		},
		"a member of a built-in": {
			main:   "[1].\nexport {};",
			at:     "[1].",
			labels: []string{"at", "map"},
			want:   map[string]string{"at": "Baseline 2022"},
		},
		"globals": {
			main:   "struc\nexport {};",
			at:     "struc",
			labels: []string{"structuredClone", "requestIdleCallback", "document"},
			want:   map[string]string{"structuredClone": "Baseline 2022", "requestIdleCallback": "Limited availability"},
		},
		"a global the app shadows is the app's": {
			main:   "const structuredClone = 1;\nstruc\nexport {};",
			at:     "\nstruc",
			labels: []string{"structuredClone"},
			want:   map[string]string{},
		},
		"a member of the app's own object": {
			main:   "const o = { at: 1 };\no.\nexport {};",
			at:     "o.",
			labels: []string{"at"},
			want:   map[string]string{},
		},
	}
	d, err := baseline.Parse([]byte(availability))
	require.NoError(t, err)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			app := apptest.App(t, map[string]string{"src/main.ts": tt.main})
			program, _, err := check.NewProgram(check.Config{AppDir: app, PkgDir: t.TempDir()})
			require.NoError(t, err)
			file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.ts")))
			require.NotNil(t, file)
			var items []*lsproto.CompletionItem
			for _, label := range tt.labels {
				items = append(items, &lsproto.CompletionItem{Label: label})
			}

			check.FeatureCompletions(t.Context(), program, file, strings.Index(tt.main, tt.at)+len(tt.at), items, d)

			got := map[string]string{}
			for _, item := range items {
				if item.LabelDetails != nil && item.LabelDetails.Description != nil {
					got[item.Label] = *item.LabelDetails.Description
				}
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFeatureCompletions_KeepsADescription(t *testing.T) {
	app := apptest.App(t, map[string]string{"src/main.ts": "document.\nexport {};"})
	program, _, err := check.NewProgram(check.Config{AppDir: app, PkgDir: t.TempDir()})
	require.NoError(t, err)
	file := program.GetSourceFile(filepath.ToSlash(filepath.Join(app, "src", "main.ts")))
	d, err := baseline.Parse([]byte(availability))
	require.NoError(t, err)
	module, signature := "./module", "(): void"
	kept := &lsproto.CompletionItem{Label: "startViewTransition", LabelDetails: &lsproto.CompletionItemLabelDetails{Description: &module}}
	detailed := &lsproto.CompletionItem{Label: "adoptNode", LabelDetails: &lsproto.CompletionItemLabelDetails{Detail: &signature}}

	check.FeatureCompletions(t.Context(), program, file, len("document."), []*lsproto.CompletionItem{kept, detailed}, d)

	assert.Equal(t, "./module", *kept.LabelDetails.Description, "an import's module is not replaced")
	assert.Equal(t, "Limited availability", *detailed.LabelDetails.Description)
	assert.Equal(t, "(): void", *detailed.LabelDetails.Detail, "the signature stays")
}
