package ghpkg

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// netrcEntry is a machine's credentials in a netrc file.
type netrcEntry struct {
	machine, login, password string
}

// UseDefaultNetrc makes HTTPS requests send Basic authentication from the
// netrc file: $NETRC when set, or ~/.netrc (~/_netrc first on Windows). A
// missing file is not an error.
func (s *Source) UseDefaultNetrc() error {
	if path := os.Getenv("NETRC"); path != "" {
		return s.useNetrc(path)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("netrc: %w", err)
	}
	if runtime.GOOS == "windows" {
		win := filepath.Join(home, "_netrc")
		if _, err := os.Stat(win); err == nil {
			return s.useNetrc(win)
		}
	}
	return s.useNetrc(filepath.Join(home, ".netrc"))
}

func (s *Source) useNetrc(path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("netrc: %w", err)
	}
	s.netrc = parseNetrc(string(data))
	return nil
}

// authorize adds Basic authentication from the netrc entry for req's host,
// when there is one, and only over HTTPS.
func (s *Source) authorize(req *http.Request) {
	if req.URL.Scheme != "https" {
		return
	}
	for _, e := range s.netrc {
		if strings.EqualFold(e.machine, req.URL.Hostname()) {
			req.SetBasicAuth(e.login, e.password)
			return
		}
	}
}

// parseNetrc reads the machine entries of a netrc file as cmd/go does: tokens
// split on white space, macdef bodies skipped up to a blank line, and nothing
// read from the default entry on, since a dependency can name any host and
// none should be sent a password meant for another. An entry without both a
// login and a password is left out. Quotes are not parsed: a quoted value
// fails over HTTP, and the user's git, which reads netrc itself, answers.
func parseNetrc(data string) []netrcEntry {
	var entries []netrcEntry
	var e netrcEntry
	inMacro := false
	for line := range strings.SplitSeq(data, "\n") {
		if inMacro {
			if strings.TrimSpace(line) == "" {
				inMacro = false
			}
			continue
		}
		f := strings.Fields(line)
		for i := 0; i < len(f); i += 2 {
			if f[i] == "default" {
				return entries
			}
			if i+1 == len(f) {
				break
			}
			switch f[i] {
			case "machine":
				e = netrcEntry{machine: f[i+1]}
			case "login":
				e.login = f[i+1]
			case "password":
				e.password = f[i+1]
			case "macdef":
				inMacro = true
			}
			if e.machine != "" && e.login != "" && e.password != "" {
				entries = append(entries, e)
				e = netrcEntry{}
			}
		}
	}
	return entries
}
