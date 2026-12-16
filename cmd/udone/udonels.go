package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/foalk-inc/udone/internal/appenv"
	"github.com/foalk-inc/udone/internal/dev"
	"github.com/foalk-inc/udone/internal/upgrade"
)

// udonelsName is udonels' file name on this system.
func udonelsName() string {
	if runtime.GOOS == "windows" {
		return "udonels.exe"
	}
	return "udonels"
}

// executable is this udone's file, symlinks resolved: what upgrade replaces.
func executable() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(self)
}

// besideUdone is where udonels goes: beside this udone's file, which upgrade
// replaces too, so that an editor finds it on the PATH as well.
func besideUdone() (string, error) {
	self, err := executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(self), udonelsName()), nil
}

// udonels finds udonels, which checks types: UDONELS names it, or else it is
// the one beside this udone, if it is of this udone's release. Otherwise udone
// downloads it from its own release, checked against its SHA256SUMS, and puts
// it beside itself, or in the cache where it cannot write there. So udone
// stays small for whoever never checks a type.
func udonels(ctx context.Context, cacheDir string) (string, error) {
	if name := os.Getenv("UDONELS"); name != "" {
		return name, nil
	}
	beside, err := besideUdone()
	if err != nil {
		return "", err
	}
	if version == "dev" {
		if _, err := os.Stat(beside); err == nil {
			return beside, nil
		}
		return "", errors.New("this udone was built from source: build udonels beside it (go build ./cmd/udonels), or name it in UDONELS")
	}
	if udonelsVersion(ctx, beside) == version {
		return beside, nil
	}
	cached := filepath.Join(cacheDir, "udonels", version, udonelsName())
	if _, err := os.Stat(cached); err == nil {
		return cached, nil
	}
	binary, err := upgrade.Download(ctx, upgrade.Release(version), upgrade.Asset("udonels"))
	if err != nil {
		return "", fmt.Errorf("udonels: %w", err)
	}
	if upgrade.Install(beside, binary) == nil {
		fmt.Fprintf(os.Stderr, "downloaded udonels %s, which checks types, to %s\n", version, beside)
		return beside, nil
	}
	if err := upgrade.Install(cached, binary); err != nil {
		return "", fmt.Errorf("udonels: %w", err)
	}
	fmt.Fprintf(os.Stderr, "downloaded udonels %s, which checks types, to %s: udone cannot write beside itself, so an editor will not find it on the PATH\n", version, cached)
	return cached, nil
}

// udonelsVersion is the release of the udonels at name, or empty when there
// is none or it does not say.
func udonelsVersion(ctx context.Context, name string) string {
	out, err := exec.CommandContext(ctx, name, "version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(out)), "udonels"))
}

// runUdonels runs udonels check, at name, on env, writing what it prints to
// stdout and stderr. found is whether it found anything to fix.
func runUdonels(ctx context.Context, name string, env appenv.Env, args []string, stdout, stderr io.Writer) (found bool, err error) {
	var in bytes.Buffer
	if err := appenv.Write(&in, env); err != nil {
		return false, err
	}
	cmd := exec.CommandContext(ctx, name, append([]string{"check", "-env", "-"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = &in, stdout, stderr
	err = cmd.Run()
	if ctx.Err() != nil {
		return false, ctx.Err() // stopped, as on Windows with status 1
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
		return false, nil
	case errors.As(err, &exit) && exit.ExitCode() == 1:
		return true, nil
	case errors.As(err, &exit) && exit.ExitCode() == 2:
		return false, errUdonelsFailed // it has said why
	}
	return false, fmt.Errorf("udonels: %w", err) // such as killed by a signal
}

// errUdonelsFailed is that udonels failed and has said why on its stderr.
var errUdonelsFailed = errors.New("udonels failed")

// devCheck runs udonels check, at name, on env for dev: the type errors, and
// the browsers that run the app when env has web-features.
func devCheck(ctx context.Context, name string, env appenv.Env) (dev.Checked, error) {
	var args []string
	if env.WebFeatures != "" {
		args = append(args, "-runs-in") // its sentence comes last
	}
	var out, errOut strings.Builder
	_, err := runUdonels(ctx, name, env, args, &out, &errOut)
	if errors.Is(err, errUdonelsFailed) {
		return dev.Checked{}, errors.New(strings.TrimSpace(errOut.String()))
	}
	if err != nil {
		return dev.Checked{}, err
	}
	var lines []string
	for line := range strings.Lines(out.String()) {
		lines = append(lines, strings.TrimRight(line, "\r\n"))
	}
	var checked dev.Checked
	if len(args) > 0 && len(lines) > 0 {
		checked.Browsers, lines = lines[len(lines)-1], lines[:len(lines)-1]
	}
	checked.Errors = lines
	return checked, nil
}
