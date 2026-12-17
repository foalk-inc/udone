package ghpkg

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"golang.org/x/mod/sumdb/dirhash"
)

// maxArchive bounds what is downloaded: a whole repository's files,
// compressed.
const maxArchive = 256 << 20

// archiveLimits bounds what an archive unpacks to, so that a small archive of
// many or large files (a decompression bomb) cannot exhaust memory or disk.
type archiveLimits struct {
	file, unpacked int64
	files          int
}

var defaultLimits = archiveLimits{file: 128 << 20, unpacked: 512 << 20, files: 50_000}

// Unpack reads archive, a gzipped tar of a repository's files under one top
// directory, writes the files into dir and returns their hash: see Hash.
func Unpack(archive []byte, dir string) (string, error) {
	files, sum, err := read(archive, defaultLimits)
	if err != nil {
		return "", err
	}
	for name, content := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(file, content, 0o644); err != nil {
			return "", err
		}
	}
	return sum, nil
}

// Hash returns the hash of the files in archive, and its package.json: Go's
// h1, the SHA-256 of the sorted lines "<SHA-256 of a file>  <its path>". So
// the hash depends on the files only, not on the archive's bytes, which hosts
// do not promise to keep (GitHub's changed once, in 2023) and which differ
// with the top directory's name. Links and empty directories are not files:
// they are left out.
func Hash(archive []byte) (sum string, manifest []byte, err error) {
	files, sum, err := read(archive, defaultLimits)
	if err != nil {
		return "", nil, err
	}
	manifest, ok := files["package.json"]
	if !ok {
		return "", nil, errors.New("archive: no package.json at the top of the repository")
	}
	return sum, manifest, nil
}

func read(archive []byte, lim archiveLimits) (files map[string][]byte, sum string, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, "", fmt.Errorf("archive: %w", err)
	}
	defer func() { err = errors.Join(err, zr.Close()) }()
	tr := tar.NewReader(zr)
	files = map[string][]byte{}
	var names []string
	var unpacked int64
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("archive: %w", err)
		}
		// Only regular files are read: links, symbolic or hard, and devices
		// are never followed nor made.
		if header.Typeflag != tar.TypeReg {
			continue
		}
		_, name, ok := strings.Cut(header.Name, "/") // drop the top directory
		if !ok || !safeName(name) {
			return nil, "", fmt.Errorf("archive: unsafe path %q", header.Name)
		}
		if _, dup := files[name]; dup {
			return nil, "", fmt.Errorf("archive: %s twice", name)
		}
		if len(names) >= lim.files {
			return nil, "", fmt.Errorf("archive: more than %d files", lim.files)
		}
		// What is left of the total bounds the read too, so the check
		// below never needs more than one byte past it.
		budget := min(lim.file, lim.unpacked-unpacked)
		data, err := io.ReadAll(io.LimitReader(tr, budget+1))
		if err != nil {
			return nil, "", fmt.Errorf("archive: %w", err)
		}
		if int64(len(data)) > lim.file {
			return nil, "", fmt.Errorf("archive: %s exceeds %d bytes", name, lim.file)
		}
		unpacked += int64(len(data))
		if unpacked > lim.unpacked {
			return nil, "", fmt.Errorf("archive: files of more than %d bytes in all", lim.unpacked)
		}
		files[name] = data
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, "", errors.New("archive: no files")
	}
	sum, err = dirhash.Hash1(names, func(name string) (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(files[name])), nil
	})
	return files, sum, err
}

// safeName reports whether name, a path in an archive below its top
// directory, stays inside the directory it is unpacked into on every
// system: relative, with no "..", no empty or "." element, no backslash
// (a separator on Windows) and no colon (a volume name or stream there).
func safeName(name string) bool {
	return name != "" && !strings.ContainsAny(name, "\\:") && path.Clean(name) == name &&
		filepath.IsLocal(name) && filepath.IsLocal(filepath.FromSlash(name))
}
