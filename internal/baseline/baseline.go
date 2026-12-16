// Package baseline tells which browsers support the web features an app uses,
// from the data of web-features (https://github.com/web-platform-dx/web-features),
// which caniuse.com and MDN show as Baseline.
//
// A feature of the web platform, such as an API or a method of a JavaScript
// built-in, is named by its key in MDN's browser-compat-data, such as
// "api.Document.startViewTransition" or "javascript.builtins.Array.at".
package baseline

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/foalk-inc/udone/internal/npm"
)

// Package is the release of web-features udone reads, pinned like a package of
// js.lock: it changes only with udone.
var Package = func() npm.Package {
	p := npm.Package{ID: "web-features@3.50.0", Name: "web-features", Version: "3.50.0"}
	p.Dist.Tarball = "https://registry.npmjs.org/web-features/-/web-features-3.50.0.tgz"
	p.Dist.Integrity = "sha512-fCdpO289HrqPqVqJScta63XIu1MNXlSKK1luCy9M8so/GPfDchj4ZDBnYJoUKC2Tw4XlcWszo9eG/MhZA9a1Jw=="
	return p
}()

// Level is how widely a feature is available.
type Level int

const (
	Limited Level = iota // not in every browser of Baseline's set
	Newly                // in each of them, since its LowDate
	Widely               // in each of them for 30 months, since its HighDate
)

// Status is the support of one key.
type Status struct {
	Key string // such as "api.Document.startViewTransition"
	// Features are the web features it belongs to, in the order of their
	// IDs: one, or for some, such as "api.HTMLMediaElement.play", more.
	Features []Feature
	Level    Level
	// LowDate and HighDate are when it became newly and widely available,
	// as "2006-01-02", or empty. They may start with "≤": on or before.
	LowDate, HighDate string
	// Support is the first version of each browser, by its ID in Data's
	// Browsers, that supports it; a browser that does not is left out.
	// A version may start with "≤": that one or an earlier one.
	Support map[string]string
}

// Title is how a message names s: its key as written in code, then its
// features, such as "Document.startViewTransition (View transitions)", or
// the key alone where the features' names say the same, as for
// "@starting-style".
func (s Status) Title() string {
	name, features := Name(s.Key), s.FeatureNames()
	if features == "" || features == name {
		return name
	}
	return name + " (" + features + ")"
}

// Feature is a web feature of web-features.
type Feature struct {
	ID          string   // such as "view-transitions"
	Name        string   // such as "View transitions"
	Description string   // a sentence or two, in plain text
	Caniuse     []string // its features on caniuse.com, by ID, if any
}

// FeatureNames are the names of s's features, such as "View transitions",
// or "Audio, Video" for a key in two.
func (s Status) FeatureNames() string {
	var names []string
	for _, f := range s.Features {
		names = append(names, f.Name)
	}
	return strings.Join(names, ", ")
}

// Browser is one of Baseline's set.
type Browser struct {
	ID   string // such as "chrome_android"
	Name string // such as "Chrome Android"
}

// Data is what web-features says of each key.
type Data struct {
	Browsers []Browser // in the order of web-features
	keys     map[string]Status
	// cssFunctions are the keys of CSS's functions, by name: browser-compat-data
	// puts each among the types, as "css.types.color.color-mix", so the
	// shortest key a name ends is taken, "css.types.round" for round().
	cssFunctions map[string]string
}

// Load reads web-features' data.json.
func Load(file string) (*Data, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	return Parse(content)
}

// Parse reads the content of web-features' data.json.
func Parse(content []byte) (*Data, error) {
	type status struct {
		Baseline         any               `json:"baseline"` // false, "low" or "high"
		BaselineLowDate  string            `json:"baseline_low_date"`
		BaselineHighDate string            `json:"baseline_high_date"`
		Support          map[string]string `json:"support"`
	}
	var raw struct {
		Browsers map[string]struct {
			Name string `json:"name"`
		} `json:"browsers"`
		Features map[string]struct {
			Kind        string   `json:"kind"`
			Name        string   `json:"name"`
			Description string   `json:"description"`
			Caniuse     []string `json:"caniuse"`
			Status      struct {
				ByCompatKey map[string]status `json:"by_compat_key"`
			} `json:"status"`
		} `json:"features"`
	}
	if err := json.Unmarshal(content, &raw); err != nil {
		return nil, fmt.Errorf("web-features: %w", err)
	}
	d := &Data{keys: map[string]Status{}}
	for _, id := range browserOrder {
		if b, ok := raw.Browsers[id]; ok {
			d.Browsers = append(d.Browsers, Browser{ID: id, Name: b.Name})
		}
	}
	if len(d.Browsers) != len(browserOrder) {
		return nil, errors.New("web-features: browsers are not the ones expected")
	}
	// In the order of their IDs, so that a key in two features names them
	// the same way each time.
	for _, id := range slices.Sorted(maps.Keys(raw.Features)) {
		f := raw.Features[id]
		if f.Kind != "feature" {
			continue // moved or split: the features it went to hold its keys
		}
		feature := Feature{ID: id, Name: f.Name, Description: f.Description, Caniuse: f.Caniuse}
		for key, s := range f.Status.ByCompatKey {
			if old, ok := d.keys[key]; ok {
				old.Features = append(old.Features, feature)
				d.keys[key] = old
				continue
			}
			for browser, v := range s.Support {
				if _, err := parseVersion(v); err != nil {
					return nil, fmt.Errorf("web-features: %s: %s: %w", key, browser, err)
				}
			}
			level := Limited
			switch s.Baseline {
			case "low":
				level = Newly
			case "high":
				level = Widely
			}
			d.keys[key] = Status{
				Key: key, Features: []Feature{feature}, Level: level,
				LowDate: s.BaselineLowDate, HighDate: s.BaselineHighDate, Support: s.Support,
			}
		}
	}
	d.cssFunctions = map[string]string{}
	for key := range d.keys {
		rest, ok := strings.CutPrefix(key, "css.types.")
		if !ok {
			continue
		}
		name := rest[strings.LastIndexByte(rest, '.')+1:]
		// Prefer css.types.<name>.<name> (e.g. css.types.color.color) over the
		// parent type key css.types.<name>, otherwise take the shortest key.
		exactFn := rest == name+"."+name
		if old, ok := d.cssFunctions[name]; !ok {
			d.cssFunctions[name] = key
		} else {
			oldExact := strings.TrimPrefix(old, "css.types.") == name+"."+name
			if (exactFn && !oldExact) || (exactFn == oldExact && (len(key) < len(old) || len(key) == len(old) && key < old)) {
				d.cssFunctions[name] = key
			}
		}
	}
	return d, nil
}

// browserOrder is Baseline's set of browsers, as web-features orders them.
var browserOrder = []string{"chrome", "chrome_android", "edge", "firefox", "firefox_android", "safari", "safari_ios"}

// Lookup returns the status of key.
func (d *Data) Lookup(key string) (Status, bool) {
	s, ok := d.keys[key]
	return s, ok
}

// Name is how key is written in code, such as "Document.startViewTransition"
// for "api.Document.startViewTransition", "ResizeObserver()" for its
// constructor, "api.ResizeObserver.ResizeObserver", "display: grid" for
// "css.properties.display.grid", "color-mix()" for
// "css.types.color.color-mix", or <script type="importmap"> for
// "html.elements.script.type.importmap".
func Name(key string) string {
	switch {
	case strings.HasPrefix(key, "css."):
		return cssName(key)
	case strings.HasPrefix(key, "html."):
		return htmlName(key)
	}
	name := strings.TrimPrefix(strings.TrimPrefix(key, "api."), "javascript.builtins.")
	if owner, member, ok := strings.Cut(name, "."); ok && owner == member {
		return owner + "()"
	}
	return name
}

// htmlName is how a key of HTML is written in a page, such as
// <script type="importmap"> for "html.elements.script.type.importmap",
// <input type="date"> for "html.elements.input.type_date", or popover for
// the global attribute "html.global_attributes.popover", or the key itself
// for one deeper than that.
func htmlName(key string) string {
	if rest, ok := strings.CutPrefix(key, "html.global_attributes."); ok {
		attr, value, ok := strings.Cut(rest, ".")
		switch {
		case !ok:
			return attr
		case !strings.Contains(value, "."):
			return attr + `="` + value + `"`
		}
		return key
	}
	parts := strings.Split(strings.TrimPrefix(key, "html.elements."), ".")
	name, rest := "<"+parts[0], parts[1:]
	if len(rest) > 0 && parts[0] == "input" {
		if value, ok := strings.CutPrefix(rest[0], "type_"); ok {
			name, rest = name+` type="`+value+`"`, rest[1:]
		}
	}
	switch len(rest) {
	case 0:
	case 1:
		name += " " + rest[0]
	case 2:
		name += " " + rest[0] + `="` + rest[1] + `"`
	default:
		return key
	}
	return name + ">"
}

// cssName is how a key of CSS is written in a style sheet, or the key itself
// for a group it does not know.
func cssName(key string) string {
	group, name, _ := strings.Cut(strings.TrimPrefix(key, "css."), ".")
	switch group {
	case "properties":
		if property, keyword, ok := strings.Cut(name, "."); ok {
			return property + ": " + keyword
		}
		return name
	case "at-rules":
		if feature, value, ok := strings.Cut(strings.TrimPrefix(name, "media."), "."); ok && strings.HasPrefix(name, "media.") && !strings.Contains(value, ".") {
			return "@media (" + feature + ": " + value + ")" // a value of a media feature
		}
		// "@media range syntax" for css.at-rules.media.range_syntax
		return "@" + strings.ReplaceAll(strings.Replace(name, ".", " ", 1), "_", " ")
	case "selectors":
		if name == "nesting" {
			return "&"
		}
		return ":" + name
	case "types":
		if u, ok := unitName(name); ok {
			return u
		}
		return name[strings.LastIndex(name, ".")+1:] + "()"
	}
	return key
}

// unitGroups are the names of the units browser-compat-data keys together.
var unitGroups = map[string]string{
	"viewport_percentage_units_dynamic": "dv* units",
	"viewport_percentage_units_large":   "lv* units",
	"viewport_percentage_units_small":   "sv* units",
	"container_query_length_units":      "cq* units",
}

// unitName is how a key of a unit among CSS's types is written, such as
// "rem unit" for length.rem, if it is one.
func unitName(name string) (string, bool) {
	if name == "flex" {
		return "fr unit", true
	}
	typ, unit, ok := strings.Cut(name, ".")
	if !ok || strings.Contains(unit, ".") || typ != "length" && typ != "angle" && typ != "resolution" {
		return "", false
	}
	if group, ok := unitGroups[unit]; ok {
		return group, true
	}
	return unit + " unit", true
}

// describe says how available s is, such as "Baseline 2025 (newly
// available)" or "not Baseline (limited availability)".
func (s Status) describe() string {
	switch s.Level {
	case Widely:
		return s.baselineName() + " (widely available)"
	case Newly:
		return s.baselineName() + " (newly available)"
	}
	return "not Baseline (limited availability)"
}

// baselineName is "Baseline" and the year s became newly available, such as
// "Baseline 2025", or "Baseline" alone when that is not known.
func (s Status) baselineName() string {
	if y := year(s.LowDate); y != "" {
		return "Baseline " + y
	}
	return "Baseline"
}

// Brief is a few words on how available s is, for where there is room for
// little, as beside a completion: "Baseline 2025" when newly available,
// "Limited availability" when not in every browser of Baseline, and nothing
// when widely available, as most of the web platform is.
func (s Status) Brief() string {
	switch s.Level {
	case Newly:
		return s.baselineName()
	case Limited:
		return "Limited availability"
	}
	return ""
}

// year is the year of date, or empty when it has none.
func year(date string) string {
	date = strings.TrimPrefix(date, "≤")
	if len(date) < 4 {
		return ""
	}
	return date[:4]
}

// Target is the availability asked of the features an app uses: udone check
// -baseline names it, widely, newly or a year, such as 2024.
type Target struct {
	Level Level
	Year  int // when Level is Newly and Year is not 0: newly available in that year or earlier
}

// ParseTarget reads a target as -baseline names it: "widely", "newly" or a
// year, such as "2024". It returns nil when there is none: s is empty.
func ParseTarget(s string) (*Target, error) {
	switch s {
	case "":
		return nil, nil
	case "widely":
		return &Target{Level: Widely}, nil
	case "newly":
		return &Target{Level: Newly}, nil
	}
	y, err := strconv.Atoi(s)
	if err != nil || y < 2015 || y > time.Now().Year()+1 {
		return nil, fmt.Errorf("-baseline is widely, newly or a year, such as 2024, not %q", s)
	}
	return &Target{Level: Newly, Year: y}, nil
}

func (t Target) String() string {
	switch {
	case t.Level == Widely:
		return `"widely"`
	case t.Year != 0:
		return strconv.Itoa(t.Year)
	}
	return `"newly"`
}

// Allows reports whether a feature of status s meets t.
func (t Target) Allows(s Status) bool {
	if s.Level < t.Level {
		return false
	}
	if t.Year == 0 || s.LowDate == "" {
		return true
	}
	y, err := strconv.Atoi(year(s.LowDate))
	return err == nil && y <= t.Year
}

// Use is where an app uses a key.
type Use struct {
	File      string // relative to the app, with slashes
	Line, Col int    // from 1; Col counts UTF-16 units, as editors do
	// By is what needs the feature when no file uses it, such as "the
	// tailwind plugin", in place of File, Line and Col.
	By string
	Status
}

// Pos is where u is, as "path:line:col", or what needs it.
func (u Use) Pos() string {
	if u.By != "" {
		return u.By
	}
	return fmt.Sprintf("%s:%d:%d", u.File, u.Line, u.Col)
}

// Needs returns the uses of keys that by needs, though no file of the app
// uses them, such as import maps, which udone's pages load modules through.
func (d *Data) Needs(by string, keys ...string) ([]Use, error) {
	var uses []Use
	for _, key := range keys {
		s, ok := d.Lookup(key)
		if !ok {
			return nil, fmt.Errorf("web-features has no %s, which %s needs", key, by)
		}
		uses = append(uses, Use{By: by, Status: s})
	}
	return uses, nil
}

// Violations returns one line per use that t does not allow, as
// "path:line:col: message", in the order of uses.
func (d *Data) Violations(t Target, uses []Use) []string {
	var lines []string
	for _, u := range uses {
		if t.Allows(u.Status) || finish(u.Key) {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s: %s is %s, beyond the baseline of %s: %s",
			u.Pos(), u.Title(), u.describe(), t, d.support(u.Status)))
	}
	return lines
}

// support lists the first version of each browser that supports s, such as
// "Chrome 111, Chrome Android 111, …, Safari 18, Safari on iOS 18", with
// "no" for a browser that does not.
func (d *Data) support(s Status) string {
	var parts []string
	for _, b := range d.Browsers {
		v, ok := s.Support[b.ID]
		if !ok {
			v = "no"
		}
		parts = append(parts, b.Name+" "+v)
	}
	return strings.Join(parts, ", ")
}

// finishes are the keys of CSS and HTML that only finish how a page looks,
// feels or loads, with what they hold, such as cursor's keywords or
// loading="lazy": a browser that does not know one skips it, and lays the
// page out and runs it as before.
var finishes = map[string]bool{
	"css.properties.accent-color":              true,
	"css.properties.caret-color":               true,
	"css.properties.caret-shape":               true,
	"css.properties.cursor":                    true,
	"css.properties.hyphenate-character":       true,
	"css.properties.hyphens":                   true,
	"css.properties.outline":                   true, // dated by its rounded corners
	"css.properties.scroll-behavior":           true,
	"css.properties.scrollbar-color":           true,
	"css.properties.scrollbar-width":           true,
	"css.properties.text-decoration-thickness": true,
	"css.properties.text-rendering":            true,
	"css.properties.text-underline-offset":     true,
	"css.properties.text-wrap-style":           true,
	"css.properties.text-wrap.balance":         true,
	"css.properties.text-wrap.pretty":          true,
	"css.properties.text-wrap.stable":          true,
	"html.elements.iframe.loading":             true,
	"html.elements.img.loading":                true,
}

// finish reports whether key, or a key it is under, is one of finishes, so
// that it counts neither toward the browsers that run the app nor against a
// Baseline.
func finish(key string) bool {
	for {
		if finishes[key] {
			return true
		}
		i := strings.LastIndexByte(key, '.')
		if i < 0 {
			return false
		}
		key = key[:i]
	}
}

// Requirement is the earliest version of a browser that supports every
// feature an app uses.
type Requirement struct {
	Browser
	Version string // empty when a feature is supported by no version; "≤" is dropped
	By      *Use   // the use that needs Version (or no version), or nil when none needs any
}

// Requirements returns, for each browser in d, the earliest version that
// supports every use.
func (d *Data) Requirements(uses []Use) ([]Requirement, error) {
	var reqs []Requirement
	for _, b := range d.Browsers {
		r := Requirement{Browser: b}
		var newest []int
		for i, u := range uses {
			if finish(u.Key) {
				continue
			}
			v, ok := u.Support[b.ID]
			if !ok {
				r.Version, r.By = "", &uses[i]
				break
			}
			parts, err := parseVersion(v)
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", u.Key, b.ID, err)
			}
			if r.By == nil || slices.Compare(parts, newest) > 0 {
				r.Version, r.By, newest = strings.TrimPrefix(v, "≤"), &uses[i], parts
			}
		}
		reqs = append(reqs, r)
	}
	return reqs, nil
}

// Summary is reqs in words: runs is the browsers that run the app, from
// the version each needs, such as "Chrome 111, Edge 111, Safari 16.4", and
// not is the browsers that no version of runs it, such as "Firefox". A
// mobile browser that needs what its desktop one does, such as Safari on
// iOS, goes without saying, and so does a browser that any version runs.
func Summary(reqs []Requirement) (runs, not string) {
	desktop := map[string]string{} // the version each desktop browser needs, by name
	for _, r := range reqs {
		desktop[r.Name] = r.Version
	}
	var yes, no []string
	for _, r := range reqs {
		if r.By == nil {
			continue
		}
		if base, ok := desktopName(r.Name); ok {
			if v, ok := desktop[base]; ok && v == r.Version {
				continue
			}
		}
		if r.Version == "" {
			no = append(no, r.Name)
			continue
		}
		yes = append(yes, r.Name+" "+r.Version)
	}
	return strings.Join(yes, ", "), strings.Join(no, ", ")
}

// RunsIn is a sentence of the browsers that run the app, from reqs, such as
// "Runs in Chrome 111, Edge 111, Firefox 128, Safari 16.4", or "Runs in
// Chrome 111; not in Firefox" when no version of Firefox runs it.
func RunsIn(reqs []Requirement) string {
	runs, not := Summary(reqs)
	switch {
	case runs == "" && not == "":
		return "Runs in any browser"
	case runs == "":
		return "Runs in none of " + not
	case not == "":
		return "Runs in " + runs
	}
	return "Runs in " + runs + "; not in " + not
}

// desktopName is the name of the desktop browser that a mobile one, such
// as "Chrome Android" or "Safari on iOS", is the mobile version of.
func desktopName(name string) (string, bool) {
	for _, suffix := range []string{" for Android", " Android", " on iOS"} {
		if base, ok := strings.CutSuffix(name, suffix); ok {
			return base, true
		}
	}
	return "", false
}

// parseVersion reads a version of web-features, such as "15.4" or "≤79", as
// its numbers.
func parseVersion(v string) ([]int, error) {
	var parts []int
	for part := range strings.SplitSeq(strings.TrimPrefix(v, "≤"), ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("version %q is not numbers", v)
		}
		parts = append(parts, n)
	}
	return parts, nil
}

// Sort orders uses by position.
func Sort(uses []Use) {
	slices.SortStableFunc(uses, func(a, b Use) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col))
	})
}
