package lab

import (
	"context"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Output runs name in dir and returns what it printed, trimmed, or an error
// with that output in it.
func Output(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out)), nil
}

// Machine names the OS, architecture and CPUs, for a report.
func Machine() string {
	return fmt.Sprintf("%s/%s, %d cpus", runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
}

// Vite is the path of Vite's command in an app, run with node.
const Vite = "node_modules/vite/bin/vite.js"

// Versions are Node's and Vite's in the Vite app at dir, for a report.
func Versions(ctx context.Context, dir string) []string {
	var out []string
	for _, c := range []struct {
		name string
		args []string
	}{
		{"node", []string{"--version"}},
		{"vite", []string{Vite, "--version"}},
	} {
		v, err := Output(ctx, dir, "node", c.args...)
		if err != nil {
			v = "unknown" // a label in the report; the benchmark itself has run
		}
		out = append(out, c.name+" "+v)
	}
	return out
}

// Up waits up to a minute for url to answer 200.
func Up(ctx context.Context, url string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close() // not actionable: only the status counts
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s never answered: %w", url, ctx.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// FreePort is a port on 127.0.0.1 that nothing listens on now.
func FreePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = ln.Close() }() // not actionable: frees the port for the server
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// DirSize returns the regular file count and total bytes below dir.
func DirSize(dir string) (files int, bytes int64, err error) {
	err = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files++
		bytes += info.Size()
		return nil
	})
	return files, bytes, err
}
