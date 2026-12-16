package compat

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Real is path with the links on its way followed: how esbuild names the
// files it resolves (#350). The spelling of everything else is kept, which
// filepath.EvalSymlinks does not do on Windows: there it expands 8.3 short
// names ("RUNNER~1"), and esbuild does not. A part of path that does not
// exist is kept as it is, and so is path if its links lead in a loop.
func Real(path string) string {
	if path == "" {
		return ""
	}
	if runtime.GOOS == "windows" {
		path = strings.TrimPrefix(strings.TrimPrefix(path, `\\?\`), `\??\`)
	}
	links := 0
	if real, ok := followLinks(filepath.Clean(path), &links); ok {
		return real
	}
	return path
}

// followLinks walks path's components, replacing each link it meets with
// what it links to.
func followLinks(path string, links *int) (string, bool) {
	vol := filepath.VolumeName(path)
	rest := path[len(vol):]
	sep := string(filepath.Separator)
	dir := vol
	if strings.HasPrefix(rest, sep) {
		dir += sep
		rest = rest[len(sep):]
	}
	parts := strings.Split(rest, sep)
	for i, part := range parts {
		if part == "" || part == "." {
			continue
		}
		next := filepath.Join(dir, part)
		fi, err := os.Lstat(next)
		if err != nil {
			return filepath.Join(append([]string{dir}, parts[i:]...)...), true
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			dir = next
			continue
		}
		if *links++; *links > 255 {
			return "", false
		}
		target, err := os.Readlink(next)
		if err != nil {
			return filepath.Join(append([]string{dir}, parts[i:]...)...), true
		}
		if runtime.GOOS == "windows" {
			target = strings.TrimPrefix(strings.TrimPrefix(target, `\\?\`), `\??\`)
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(dir, target)
		}
		return followLinks(filepath.Clean(filepath.Join(append([]string{target}, parts[i+1:]...)...)), links)
	}
	return dir, true
}
