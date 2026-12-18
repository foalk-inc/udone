package importmap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/foalk-inc/udone/internal/npm"
)

// packageOf returns the package name for specifier or a pkgDir-relative path,
// preferring the longest matching name in packages and falling back to
// PackageName.
func packageOf(specifier string, packages []npm.Package) string {
	best := ""
	for _, p := range packages {
		if (specifier == p.Name || strings.HasPrefix(specifier, p.Name+"/")) && len(p.Name) > len(best) {
			best = p.Name
		}
	}
	if best != "" {
		return best
	}
	return PackageName(specifier)
}

// resolveGitPackage resolves a bare specifier naming a git package (where
// npm.IsGit is true) via its package.json "exports". esbuild's built-in
// resolver treats slashes in host/owner/repo as subpaths of the first segment.
func resolveGitPackage(pkgDir string, packages []npm.Package, specifier string, conditions []string) (string, bool, error) {
	if pkgDir == "" {
		return "", false, nil
	}
	var matched string
	for _, p := range packages {
		if !npm.IsGit(p) {
			continue
		}
		if (specifier == p.Name || strings.HasPrefix(specifier, p.Name+"/")) && len(p.Name) > len(matched) {
			matched = p.Name
		}
	}
	if matched == "" {
		return "", false, nil
	}
	sub := "."
	if specifier != matched {
		sub = "./" + strings.TrimPrefix(specifier, matched+"/")
	}
	pkgRoot := filepath.Join(pkgDir, filepath.FromSlash(matched))
	content, err := os.ReadFile(filepath.Join(pkgRoot, "package.json"))
	if err != nil {
		return "", true, err
	}
	var m struct {
		Exports json.RawMessage `json:"exports"`
	}
	if err := json.Unmarshal(content, &m); err != nil {
		return "", true, fmt.Errorf("%s/package.json: %w", matched, err)
	}
	if len(m.Exports) == 0 {
		return "", true, fmt.Errorf("%s: package.json has no \"exports\"", matched)
	}
	relTarget, err := resolveExportTarget(m.Exports, sub, conditions)
	if err != nil {
		return "", true, fmt.Errorf("%s: %w", specifier, err)
	}
	target := filepath.Join(pkgRoot, filepath.FromSlash(strings.TrimPrefix(relTarget, "./")))
	rel, err := filepath.Rel(pkgRoot, target)
	if err != nil || !filepath.IsLocal(rel) {
		return "", true, fmt.Errorf("%s: export target %q escapes package", specifier, relTarget)
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		return "", true, fmt.Errorf("%s: export target %q is not a file", specifier, relTarget)
	}
	return target, true, nil
}

func resolveExportTarget(raw json.RawMessage, sub string, conditions []string) (string, error) {
	var single string
	if json.Unmarshal(raw, &single) == nil {
		if sub != "." {
			return "", fmt.Errorf("subpath %q is not exported", sub)
		}
		return single, nil
	}
	var entries map[string]json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return "", fmt.Errorf("unreadable \"exports\": %w", err)
	}
	if target, ok := entries[sub]; ok {
		if resolved := pickCondition(target, conditions); resolved != "" {
			return resolved, nil
		}
		return "", fmt.Errorf("no matching export condition for %q", sub)
	}
	if sub == "." {
		hasSubpath := false
		for k := range entries {
			if strings.HasPrefix(k, ".") {
				hasSubpath = true
				break
			}
		}
		if !hasSubpath {
			if resolved := pickCondition(raw, conditions); resolved != "" {
				return resolved, nil
			}
		}
	}
	bestPrefix := ""
	var bestVal json.RawMessage
	for key, val := range entries {
		prefix, ok := strings.CutSuffix(key, "*")
		if !ok || !strings.HasPrefix(sub, prefix) {
			continue
		}
		if len(prefix) > len(bestPrefix) {
			bestPrefix = prefix
			bestVal = val
		}
	}
	if bestPrefix != "" {
		if resolved := pickCondition(bestVal, conditions); resolved != "" {
			star := strings.TrimPrefix(sub, bestPrefix)
			return strings.Replace(resolved, "*", star, 1), nil
		}
	}
	return "", fmt.Errorf("subpath %q is not exported", sub)
}

func pickCondition(raw json.RawMessage, conditions []string) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var conds map[string]json.RawMessage
	if json.Unmarshal(raw, &conds) != nil {
		return ""
	}
	order := append([]string{}, conditions...)
	order = append(order, "browser", "import", "default")
	for _, c := range order {
		if next, ok := conds[c]; ok {
			if s := pickCondition(next, conditions); s != "" {
				return s
			}
		}
	}
	return ""
}
