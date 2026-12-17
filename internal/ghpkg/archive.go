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

const (
	maxArchive = 256 << 20 // a whole repository's files, compressed
	maxFile    = 128 << 20
)

// Unpack reads archive, a gzipped tar of a repository's files under one top
// directory, writes the files into dir and returns their hash: see Hash.
func Unpack(archive []byte, dir string) (string, error) {
	files, sum, err := read(archive)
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
	files, sum, err := read(archive)
	if err != nil {
		return "", nil, err
	}
	manifest, ok := files["package.json"]
	if !ok {
		return "", nil, errors.New("archive: no package.json at the top of the repository")
	}
	return sum, manifest, nil
}

func read(archive []byte) (files map[string][]byte, sum string, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, "", fmt.Errorf("archive: %w", err)
	}
	defer func() { _ = zr.Close() }()
	tr := tar.NewReader(zr)
	files = map[string][]byte{}
	var names []string
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("archive: %w", err)
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		_, name, ok := strings.Cut(header.Name, "/") // drop the top directory
		if !ok || name == "" || !filepath.IsLocal(name) || path.Clean(name) != name {
			return nil, "", fmt.Errorf("archive: unsafe path %q", header.Name)
		}
		if _, dup := files[name]; dup {
			return nil, "", fmt.Errorf("archive: %s twice", name)
		}
		data, err := io.ReadAll(io.LimitReader(tr, maxFile+1))
		if err != nil {
			return nil, "", fmt.Errorf("archive: %w", err)
		}
		if len(data) > maxFile {
			return nil, "", fmt.Errorf("archive: %s exceeds %d bytes", name, maxFile)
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
