package testrun

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCandidates(t *testing.T) {
	env := map[string]string{`ProgramFiles(x86)`: `C:\Program Files (x86)`, "LocalAppData": `C:\Users\u\AppData\Local`}

	got := candidates("windows", func(name string) string { return env[name] })

	assert.Equal(t, []string{
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Users\u\AppData\Local\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
	}, got, "the paths below ProgramFiles, which is not set, are left out")
	assert.Empty(t, candidates("linux", func(string) string { return "" }))
}

func TestFindBrowser(t *testing.T) {
	edge := `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`
	tests := map[string]struct {
		name    string
		goos    string
		files   []string
		path    map[string]string // on the PATH, by name
		want    string
		wantErr string
	}{
		"installed":                 {goos: "windows", files: []string{edge}, want: edge},
		"on the PATH":               {goos: "linux", path: map[string]string{"chromium": "/usr/bin/chromium"}, want: "/usr/bin/chromium"},
		"installed before the PATH": {goos: "windows", files: []string{edge}, path: map[string]string{"chrome": `C:\bin\chrome.exe`}, want: edge},
		"named by path":             {name: "/opt/c/chrome", goos: "linux", files: []string{"/opt/c/chrome"}, want: "/opt/c/chrome"},
		"named, on the PATH":        {name: "msedge", goos: "linux", path: map[string]string{"msedge": "/usr/bin/msedge"}, want: "/usr/bin/msedge"},
		"named, nowhere":            {name: "nope", goos: "linux", wantErr: "-browser nope: no such file"},
		"none":                      {goos: "linux", wantErr: "no Chrome, Edge or Chromium found"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			env := map[string]string{`ProgramFiles(x86)`: `C:\Program Files (x86)`}
			stat := func(p string) error {
				for _, f := range tt.files {
					if f == p {
						return nil
					}
				}
				return errors.New("no such file")
			}
			lookPath := func(n string) (string, error) {
				if p, ok := tt.path[n]; ok {
					return p, nil
				}
				return "", errors.New("not found")
			}

			got, err := findBrowser(tt.name, tt.goos, func(n string) string { return env[n] }, stat, lookPath)

			if tt.wantErr != "" {
				assert.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestActivePort(t *testing.T) {
	tests := map[string]struct {
		content string
		want    string
		ok      bool
	}{
		"written":           {content: "53111\n/devtools/browser/0d6c\n", want: "ws://127.0.0.1:53111/devtools/browser/0d6c", ok: true},
		"with CRLF":         {content: "53111\r\n/devtools/browser/0d6c\r\n", want: "ws://127.0.0.1:53111/devtools/browser/0d6c", ok: true},
		"being written":     {content: "53111\n"},
		"empty":             {content: ""},
		"not a port":        {content: "x\n/devtools/browser/0d6c\n"},
		"not the browser's": {content: "53111\n/devtools/page/0d6c\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := activePort(tt.content)

			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}
