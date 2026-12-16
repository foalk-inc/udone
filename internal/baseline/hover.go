package baseline

import (
	"slices"
	"strings"
)

// Hover is Markdown that shows s as caniuse.com does, for an editor's hover:
// how available it is, the first version of each browser that supports it,
// what its features are, and where to read more.
//
//	**Document.startViewTransition** · View transitions
//
//	Baseline 2025: newly available since 2025-10-14
//
//	| Chrome | Chrome Android | … | Safari on iOS |
//	| --- | --- | … | --- |
//	| 111 | 111 | … | 18 |
func (d *Data) Hover(s Status) string {
	var b strings.Builder
	name, features := Name(s.Key), s.FeatureNames()
	b.WriteString("**" + escape(name) + "**")
	if features != "" && features != name {
		b.WriteString(" · " + escape(features))
	}
	b.WriteString("\n\n")
	switch s.Level {
	case Widely:
		b.WriteString(since(s.baselineName()+": widely available", s.HighDate))
	case Newly:
		b.WriteString(since(s.baselineName()+": newly available", s.LowDate))
	default:
		b.WriteString("Limited availability: not in every browser of Baseline\n\n")
	}
	if finish(s.Key) {
		b.WriteString("A finish: it counts neither toward the browsers that run the app nor against -baseline.\n\n")
	}
	var names, separators, versions []string
	for _, browser := range d.Browsers {
		v, ok := s.Support[browser.ID]
		if !ok {
			v = "no"
		}
		names = append(names, browser.Name)
		separators = append(separators, "---")
		versions = append(versions, v)
	}
	for _, row := range [][]string{names, separators, versions} {
		b.WriteString("| " + strings.Join(row, " | ") + " |\n")
	}
	for _, f := range s.Features {
		if f.Description != "" {
			b.WriteString("\n" + escape(f.Description) + "\n")
		}
	}
	// Two features of a key may be one of caniuse.com's.
	var caniuse []string
	for _, f := range s.Features {
		for _, id := range f.Caniuse {
			if !slices.Contains(caniuse, id) {
				caniuse = append(caniuse, id)
			}
		}
	}
	links := []string{"[MDN](" + mdn(s.Key) + ")"}
	for _, id := range caniuse {
		label := "caniuse"
		if len(caniuse) > 1 {
			label += ": " + id
		}
		links = append(links, "["+label+"](https://caniuse.com/"+id+")")
	}
	b.WriteString("\n" + strings.Join(links, " · ") + "\n")
	return b.String()
}

// escape makes text, such as "<audio>", read as itself in Markdown.
var escape = strings.NewReplacer(
	`\`, `\\`, "*", `\*`, "_", `\_`, "`", "\\`", "<", `\<`, ">", `\>`, "[", `\[`, "]", `\]`, "|", `\|`,
).Replace

// since is the paragraph of status with the date it took effect, as a person
// reads it: "≤2017-03-27" as "2017-03-27 or earlier". Without a date, it is
// status alone.
func since(status, date string) string {
	switch rest, earlier := strings.CutPrefix(date, "≤"); {
	case date == "":
	case earlier:
		status += " since " + rest + " or earlier"
	default:
		status += " since " + date
	}
	return status + "\n\n"
}

// mdn is the page of MDN that documents key, where MDN keeps it: an interface
// and its members under Web/API, a global function on Window, and JavaScript's
// built-ins under Global_Objects.
func mdn(key string) string {
	const base = "https://developer.mozilla.org/docs/"
	switch {
	case strings.HasPrefix(key, "javascript.builtins."):
		rest := strings.TrimPrefix(key, "javascript.builtins.")
		return base + "Web/JavaScript/Reference/Global_Objects/" + strings.ReplaceAll(rest, ".", "/")
	case strings.HasPrefix(key, "css.properties."):
		prop, _, _ := strings.Cut(strings.TrimPrefix(key, "css.properties."), ".")
		return base + "Web/CSS/" + prop
	case strings.HasPrefix(key, "css.at-rules."):
		rule, _, _ := strings.Cut(strings.TrimPrefix(key, "css.at-rules."), ".")
		return base + "Web/CSS/@" + rule
	case strings.HasPrefix(key, "css.selectors."):
		sel, _, _ := strings.Cut(strings.TrimPrefix(key, "css.selectors."), ".")
		return base + "Web/CSS/:" + sel
	case strings.HasPrefix(key, "css.types."):
		rest := strings.TrimPrefix(key, "css.types.")
		if _, ok := unitName(rest); ok { // a unit, on the page of its type
			if rest == "flex" {
				return base + "Web/CSS/flex_value"
			}
			typ, _, _ := strings.Cut(rest, ".")
			return base + "Web/CSS/" + typ
		}
		return base + "Web/CSS/" + rest[strings.LastIndexByte(rest, '.')+1:]
	case strings.HasPrefix(key, "html.elements."):
		el, _, _ := strings.Cut(strings.TrimPrefix(key, "html.elements."), ".")
		return base + "Web/HTML/Element/" + el
	case strings.HasPrefix(key, "html.global_attributes."):
		attr, _, _ := strings.Cut(strings.TrimPrefix(key, "html.global_attributes."), ".")
		return base + "Web/HTML/Global_attributes/" + attr
	}
	rest := strings.TrimPrefix(key, "api.")
	if !strings.Contains(rest, ".") && rest != "" && rest != "console" && strings.ToLower(rest[:1]) == rest[:1] {
		return base + "Web/API/Window/" + rest // fetch, structuredClone
	}
	return base + "Web/API/" + strings.ReplaceAll(rest, ".", "/")
}
