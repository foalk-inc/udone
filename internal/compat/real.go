package compat

import "path/filepath"

// Real is path with the links on its way followed, in Windows's long form:
// how esbuild names the files it resolves (#350). A directory compared with
// those must be real too. The part of path that does not exist yet is kept as
// it is, and so is path if nothing of it can be followed.
func Real(path string) string {
	if path == "" {
		return ""
	}
	rest := ""
	for dir := path; ; {
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return path
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = parent
	}
}
