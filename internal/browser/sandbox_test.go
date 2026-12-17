package browser

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNoSandbox(t *testing.T) {
	tests := map[string]struct {
		goos  string
		euid  int
		files map[string]string
		want  string
	}{
		"windows":  {goos: "windows", euid: -1},
		"mac":      {goos: "darwin", euid: 0, want: ""},
		"allowed":  {goos: "linux", euid: 1001, files: map[string]string{"/proc/sys/kernel/apparmor_restrict_unprivileged_userns": "0\n"}},
		"no files": {goos: "linux", euid: 1001},
		"root":     {goos: "linux", euid: 0, want: "udone runs as root"},
		"ubuntu 24.04": {
			goos: "linux", euid: 1001, files: map[string]string{"/proc/sys/kernel/apparmor_restrict_unprivileged_userns": "1\n"},
			want: "this system forbids unprivileged user namespaces (kernel.apparmor_restrict_unprivileged_userns=1)",
		},
		"old debian": {
			goos: "linux", euid: 1001, files: map[string]string{"/proc/sys/kernel/unprivileged_userns_clone": "0\n"},
			want: "(kernel.unprivileged_userns_clone=0)",
		},
		"none at all": {
			goos: "linux", euid: 1001, files: map[string]string{"/proc/sys/user/max_user_namespaces": "0\n"},
			want: "(user.max_user_namespaces=0)",
		},
		"docker, not root": {
			goos: "linux", euid: 1001, files: map[string]string{
				"/proc/sys/kernel/apparmor_restrict_unprivileged_userns": "0\n",
				"/proc/self/status": "Name:\tudone\nNoNewPrivs:\t0\nSeccomp:\t2\nSeccomp_filters:\t1\n",
			},
			want: "udone runs under a seccomp filter",
		},
		"no seccomp":      {goos: "linux", euid: 1001, files: map[string]string{"/proc/self/status": "Name:\tudone\nSeccomp:\t0\nSeccomp_filters:\t0\n"}},
		"debian, allowed": {goos: "linux", euid: 1001, files: map[string]string{"/proc/sys/kernel/unprivileged_userns_clone": "1\n", "/proc/sys/user/max_user_namespaces": "63000\n"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			readFile := func(name string) ([]byte, error) {
				if content, ok := tt.files[name]; ok {
					return []byte(content), nil
				}
				return nil, errors.New("no such file")
			}

			got := noSandbox(tt.goos, tt.euid, readFile)

			if tt.want == "" {
				assert.Empty(t, got)
				return
			}
			assert.Contains(t, got, tt.want)
		})
	}
}

func TestExitedEarly(t *testing.T) {
	const chrome = "[1:1:FATAL:zygote_host_impl_linux.cc(132)] No usable sandbox! If you are running on Ubuntu 23.10+ or another Linux distro that has disabled unprivileged user namespaces with AppArmor, see https://chromium.googlesource.com/chromium/src/+/main/docs/security/apparmor-userns-restrictions.md. Otherwise see https://chromium.googlesource.com/chromium/src/+/main/docs/linux/suid_sandbox_development.md for more information on developing with the (older) SUID sandbox. If you want to live dangerously and need an immediate workaround, you can try using --no-sandbox.\n"

	got := exitedEarly("signal: trace/breakpoint trap", chrome)

	assert.ErrorContains(t, got, "the browser exited (signal: trace/breakpoint trap) before it listened:\n[1:1:FATAL")
	assert.ErrorContains(t, got, "\nthe browser found no sandbox it can use: this system does not let it make user namespaces.", "says how to get past it, since udone takes no --no-sandbox")
	assert.NotContains(t, exitedEarly("exit status 127", "error while loading shared libraries: libnss3.so").Error(), "sandbox")
}
