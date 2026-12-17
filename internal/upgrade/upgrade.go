// Package upgrade replaces the udone binary with one from a release, checked
// the way the installers check it.
//
// Like them it does not run gh to verify where the binary was built: gh fails
// when it is not logged in, which is not the binary's fault. The command
// prints how to do it.
package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Repo is where udone's releases are.
const Repo = "udone-dev/udone"

// Release is where the files of version, such as 0.2.0, are downloaded from.
// An empty version is the latest release.
func Release(version string) string {
	if version == "" {
		return "https://github.com/" + Repo + "/releases/latest/download"
	}
	return "https://github.com/" + Repo + "/releases/download/v" + strings.TrimPrefix(version, "v")
}

// Asset is the name of the release's binary of command, udone or udonels,
// for this system.
func Asset(command string) string {
	name := command + "-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

// Options say what to replace with what.
type Options struct {
	Release    string // the URL the release's files are below
	Asset      string // the binary's name in the release
	Executable string // the file to replace
}

// Run replaces o.Executable with the release's binary, and reports whether it
// did: it does not when the file is that binary already. Nothing is replaced
// unless the download matches the release's SHA256SUMS.
func Run(ctx context.Context, o Options) (replaced bool, err error) {
	sums, err := download(ctx, o.Release+"/SHA256SUMS")
	if err != nil {
		return false, err
	}
	want, err := checksum(sums, o.Asset)
	if err != nil {
		return false, err
	}
	removeOld(o.Executable)
	current, err := os.ReadFile(o.Executable)
	if err != nil {
		return false, err
	}
	if sum(current) == want {
		return false, nil
	}
	binary, err := download(ctx, o.Release+"/"+o.Asset)
	if err != nil {
		return false, err
	}
	if got := sum(binary); got != want {
		return false, fmt.Errorf("checksum mismatch for %s: expected %s, got %s", o.Asset, want, got)
	}
	if err := Install(o.Executable, binary); err != nil {
		return false, err
	}
	return true, nil
}

// Download returns the release's asset, checked against the release's
// SHA256SUMS, as the installers check udone.
func Download(ctx context.Context, release, asset string) ([]byte, error) {
	sums, err := download(ctx, release+"/SHA256SUMS")
	if err != nil {
		return nil, err
	}
	want, err := checksum(sums, asset)
	if err != nil {
		return nil, err
	}
	binary, err := download(ctx, release+"/"+asset)
	if err != nil {
		return nil, err
	}
	if got := sum(binary); got != want {
		return nil, fmt.Errorf("checksum mismatch for %s: expected %s, got %s", asset, want, got)
	}
	return binary, nil
}

// Install writes binary to file, as an executable. It is renamed into place
// from a file of its own, so that no other udone runs half of it, even one
// installing it at the same time.
func Install(file string, binary []byte) (err error) {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	next, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*.new")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(next.Name()))
		}
	}()
	if _, err := next.Write(binary); err != nil {
		return errors.Join(err, next.Close())
	}
	if err := next.Close(); err != nil {
		return err
	}
	if err := os.Chmod(next.Name(), 0o755); err != nil {
		return err
	}
	if renameErr := os.Rename(next.Name(), file); renameErr == nil || runtime.GOOS != "windows" {
		return renameErr
	}
	// A running program cannot be written over on Windows, but it can be
	// renamed: aside, to a name of its own, as the one an earlier upgrade
	// moved aside may still run.
	removeOld(file)
	aside, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*.old")
	if err != nil {
		return err
	}
	if err := aside.Close(); err != nil {
		return errors.Join(err, os.Remove(aside.Name()))
	}
	if err := os.Rename(file, aside.Name()); err != nil {
		return errors.Join(err, os.Remove(aside.Name()))
	}
	if err := os.Rename(next.Name(), file); err != nil {
		return errors.Join(err, os.Rename(aside.Name(), file))
	}
	removeOld(file)
	return nil
}

// removeOld deletes what upgrades moved file aside to, file.old and
// file.*.old, as far as it can: one whose program still runs cannot be
// deleted on Windows, and goes at a later upgrade.
func removeOld(file string) {
	dir, base := filepath.Dir(file), filepath.Base(file)+"."
	entries, err := os.ReadDir(dir)
	if err != nil {
		return // not actionable: nothing in dir can be deleted then either
	}
	for _, e := range entries {
		if name := e.Name(); strings.HasPrefix(name, base) && strings.HasSuffix(name, ".old") {
			_ = os.Remove(filepath.Join(dir, name)) // not actionable: still running, it goes next time
		}
	}
}

// limit is more than any release file is.
const limit = 256 << 20

var httpClient = &http.Client{Timeout: 2 * time.Minute}

func download(ctx context.Context, url string) (body []byte, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, res.Status)
	}
	body, err = io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if len(body) > limit {
		return nil, fmt.Errorf("download %s: exceeds %d bytes", url, limit)
	}
	return body, nil
}

// ErrNoAsset is that the release has no file of the name asked for.
var ErrNoAsset = errors.New("not in the release")

// checksum is the SHA-256 that sums, a SHA256SUMS file, gives for name.
func checksum(sums []byte, name string) (string, error) {
	for line := range strings.Lines(string(sums)) {
		if fields := strings.Fields(line); len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("the release's SHA256SUMS has no entry for %s: %w", name, ErrNoAsset)
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
