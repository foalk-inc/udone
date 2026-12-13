package testrun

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
