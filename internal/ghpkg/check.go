package ghpkg

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// Check reports what in the package in dir keeps it from being one udone
// can use from its source: "exports" that do not resolve to files, CommonJS,
// style sheets imported by modules, imports that only resolve in the
// author's app, and packages imported but not declared. It reads the source
// as written, before Prepare.
func Check(dir string) ([]string, error) {
	content, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, err
	}
	var problems []string
	report := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	var m struct {
		Type                 string            `json:"type"`
		Dependencies         map[string]string `json:"dependencies"`
		PeerDependencies     map[string]string `json:"peerDependencies"`
		OptionalDependencies map[string]string `json:"optionalDependencies"`
	}
	if err := json.Unmarshal(content, &m); err != nil {
		return nil, fmt.Errorf("package.json: %w", err)
	}
	if m.Type == "commonjs" {
		report(`package.json: "type": "commonjs"; a package is ES modules only`)
	}
	parsed, err := parseOrdered(content)
	if err != nil {
		return nil, fmt.Errorf("package.json: %w", err)
	}
	exports, ok := parsed.(*object).get("exports")
	if !ok {
		report(`package.json: no "exports"; name the modules the package offers, such as "exports": "./src/index.ts"`)
	} else {
		checkExports(dir, exports, report)
	}

	err = filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "node_modules" || strings.HasPrefix(entry.Name(), ".") && name != dir {
				return filepath.SkipDir
			}
			return nil
		}
		if !isModule(name) || isTest(entry.Name()) {
			return nil
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		source, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		checkModule(rel, source, func(spec string) bool {
			p := packageName(spec)
			_, a := m.Dependencies[p]
			_, b := m.PeerDependencies[p]
			_, c := m.OptionalDependencies[p]
			return a || b || c
		}, report)
		return nil
	})
	return problems, err
}

func isModule(name string) bool {
	if strings.HasSuffix(name, ".d.ts") {
		return false
	}
	switch filepath.Ext(name) {
	case ".ts", ".tsx", ".mts", ".js", ".jsx", ".mjs", ".cjs":
		return true
	}
	return false
}

// isTest reports what only the package's own tests load.
func isTest(base string) bool {
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	return strings.HasSuffix(stem, ".test") || strings.HasSuffix(stem, "_test") || strings.HasSuffix(stem, ".spec")
}

// anyImport finds what esbuild's output imports, in double quotes.
var anyImport = regexp.MustCompile(`(\bfrom\s*|\bimport\s*\(\s*|\bimport\s*)"([^"]*)"`)

var requireCall = regexp.MustCompile(`\brequire\s*\(|\bmodule\.exports\b|\bexports\.[A-Za-z_$]`)

func checkModule(rel string, source []byte, declared func(spec string) bool, report func(string, ...any)) {
	if strings.HasSuffix(rel, ".cjs") {
		report("%s: CommonJS; a package is ES modules only", rel)
		return
	}
	loader := api.LoaderTS
	switch filepath.Ext(rel) {
	case ".tsx", ".jsx":
		loader = api.LoaderTSX
	case ".js", ".mjs":
		loader = api.LoaderJS
	}
	result := api.Transform(string(source), api.TransformOptions{Loader: loader, Format: api.FormatESModule, JSX: api.JSXPreserve})
	if len(result.Errors) > 0 {
		report("%s: %s", rel, result.Errors[0].Text)
		return
	}
	code := string(result.Code)
	if requireCall.MatchString(code) {
		report("%s: uses require or module.exports; a package is ES modules only", rel)
	}
	for _, m := range anyImport.FindAllStringSubmatch(code, -1) {
		spec := m[2]
		switch {
		case strings.HasSuffix(spec, ".css"):
			report("%s: imports %s; a module imports no style sheet: name it in \"exports\" and let the app load it", rel, spec)
		case strings.HasPrefix(spec, "@/"), strings.HasPrefix(spec, "/"):
			report("%s: imports %s, which resolves only in an app; import it by a relative path", rel, spec)
		case strings.HasPrefix(spec, "."):
			joined := path.Join(path.Dir(rel), spec)
			if joined == ".." || strings.HasPrefix(joined, "../") {
				report("%s: imports %s, which escapes the package directory", rel, spec)
			}
		case strings.HasPrefix(spec, "node:"):
		case !declared(spec):
			report("%s: imports %s, which package.json's dependencies and peerDependencies do not declare", rel, packageName(spec))
		}
	}
}

// packageName is the package a bare specifier is of.
func packageName(spec string) string {
	parts := strings.SplitN(spec, "/", 3)
	if strings.HasPrefix(spec, "@") && len(parts) > 1 {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

// checkExports reports targets that are not files of the package, and
// conditions in an order that never picks some of them.
func checkExports(dir string, exports any, report func(string, ...any)) {
	target := func(where, t string) {
		switch {
		case !strings.HasPrefix(t, "./"):
			report("exports%s: %q does not start with ./", where, t)
		case strings.Contains(t, "*"):
			report("exports%s: %q is a pattern, which this experiment does not check", where, t)
		case strings.HasSuffix(t, ".cjs"):
			report("exports%s: %q is CommonJS; a package is ES modules only", where, t)
		default:
			if info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(t))); err != nil || info.IsDir() {
				report("exports%s: %q is not a file of the package", where, t)
			}
		}
	}
	var conditions func(where string, o *object)
	value := func(where string, v any) {
		switch v := v.(type) {
		case string:
			target(where, v)
		case *object:
			conditions(where, v)
		case json.RawMessage:
			if strings.TrimSpace(string(v)) != "null" {
				report("exports%s: arrays and other values are not read; give one target or conditions", where)
			}
		}
	}
	conditions = func(where string, o *object) {
		for i, key := range o.keys {
			at := where + "[" + key + "]"
			switch {
			case key == "require":
				report("exports%s: a package is ES modules only; drop the require condition", at)
				continue
			case key == "default" && i != len(o.keys)-1:
				report("exports%s: default is not last, so the conditions after it are never picked", at)
			case key == "types" && i != 0:
				report("exports%s: types is not first, so TypeScript may pick another condition", at)
			}
			value(at, o.values[key])
		}
	}
	switch v := exports.(type) {
	case *object:
		if len(v.keys) > 0 && strings.HasPrefix(v.keys[0], ".") {
			for _, key := range v.keys {
				if !strings.HasPrefix(key, ".") {
					report("exports: %q mixes a condition with subpaths", key)
					continue
				}
				value("["+key+"]", v.values[key])
			}
			return
		}
		conditions("", v)
	default:
		value("", v)
	}
}
