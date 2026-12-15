package testrun

import (
	"os"
	"strings"
)

// Chrome's sandbox on Linux needs unprivileged user namespaces, unless a
// setuid helper or an AppArmor profile stands in, as a distribution's
// package installs; chrome-headless-shell's zip has neither. Where the system
// forbids those namespaces, or udone runs as root, which Chrome refuses
// to sandbox, the browser would crash at once, so it runs without the
// sandbox. That is safe enough for what it runs: the app's own tests and
// the packages in its js.lock, the code that udone dev already serves to
// the developer's everyday browser, and that test runners on Node or Deno
// run with every permission. Where the system allows it, as on Windows,
// macOS and most Linux desktops, the sandbox stays.

// userns are the settings, under /proc/sys, by which Linux forbids
// unprivileged user namespaces, and the value that forbids them.
var userns = []struct{ file, forbids, name string }{
	// Ubuntu 23.10 and later: only programs with an AppArmor profile.
	{"/proc/sys/kernel/apparmor_restrict_unprivileged_userns", "1", "kernel.apparmor_restrict_unprivileged_userns"},
	// Debian before 11, and kernels patched as it did.
	{"/proc/sys/kernel/unprivileged_userns_clone", "0", "kernel.unprivileged_userns_clone"},
	{"/proc/sys/user/max_user_namespaces", "0", "user.max_user_namespaces"},
}

// noSandbox says why the browser must run without its sandbox on goos, as
// the user euid, with the system's settings read by readFile; "" if it need
// not.
func noSandbox(goos string, euid int, readFile func(string) ([]byte, error)) string {
	if goos != "linux" {
		return ""
	}
	if euid == 0 {
		return "udone runs as root, where Chrome has no sandbox"
	}
	for _, s := range userns {
		content, err := readFile(s.file)
		if err == nil && strings.TrimSpace(string(content)) == s.forbids {
			return "this system forbids unprivileged user namespaces (" + s.name + "=" + s.forbids + ")"
		}
	}
	// A container's seccomp filter, as Docker's default one, refuses the
	// namespaces to a user without CAP_SYS_ADMIN, whatever the settings say.
	if status, err := readFile("/proc/self/status"); err == nil {
		for line := range strings.SplitSeq(string(status), "\n") {
			if mode, ok := strings.CutPrefix(line, "Seccomp:"); ok && strings.TrimSpace(mode) != "0" {
				return "udone runs under a seccomp filter, as in a container, which may forbid user namespaces"
			}
		}
	}
	return ""
}

// noSandboxHint is what to do when the browser exits saying it has no
// sandbox it can use: what udone found did not forbid the sandbox, and the
// browser could not have it.
const noSandboxHint = "the browser found no sandbox it can use: this system does not let it make user namespaces. " +
	"Allow them (in Docker, --security-opt seccomp=unconfined, or a profile that allows clone with CLONE_NEWUSER), " +
	"or start a Chromium with --no-sandbox and set UDONE_BROWSER to its DevTools endpoint"

// sandboxArgs are the browser's arguments for its sandbox on this machine,
// and why it runs without it, if it does.
func sandboxArgs(goos string) ([]string, string) {
	why := noSandbox(goos, os.Geteuid(), os.ReadFile)
	if why == "" {
		return nil, ""
	}
	return []string{"--no-sandbox"}, why
}
