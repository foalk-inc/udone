package ghpkg

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// netrc is the subset of a netrc file udone reads: machine credentials, keyed
// by lowercased machine name. As in cmd/go, the default entry and anything
// after it are ignored: a dependency can name any host, and none should be
// sent a password meant for another.
type netrc struct {
	machines map[string]netrcCred
}

type netrcCred struct {
	login, password string
}

// UseNetrc makes HTTP requests send Basic authentication from the netrc file
// at path. A missing file leaves credentials unset.
func (s *Source) UseNetrc(path string) (err error) {
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("netrc: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	// Read one byte more than the limit so the parser sees truncation.
	data, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil {
		return fmt.Errorf("netrc: %w", err)
	}
	if len(data) > 1<<20 {
		return errors.New("netrc: file exceeds 1 MiB")
	}
	parsed, err := parseNetrc(data)
	if err != nil {
		return fmt.Errorf("netrc: %w", err)
	}
	s.netrc = parsed
	return nil
}

// UseDefaultNetrc loads credentials from $NETRC when set, or from ~/.netrc
// (~/_netrc on Windows, falling back to ~/.netrc). A missing file is not an
// error.
func (s *Source) UseDefaultNetrc() error {
	if path := os.Getenv("NETRC"); path != "" {
		return s.UseNetrc(path)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("netrc: %w", err)
	}
	if runtime.GOOS == "windows" {
		win := filepath.Join(home, "_netrc")
		if _, err := os.Stat(win); err == nil {
			return s.UseNetrc(win)
		}
	}
	return s.UseNetrc(filepath.Join(home, ".netrc"))
}

// authorize adds Basic authentication from the netrc entry for req's host,
// when one is configured, and only over HTTPS.
func (s *Source) authorize(req *http.Request) {
	if req.URL.Scheme != "https" {
		return
	}
	if user, pass, ok := s.netrc.credentials(req.URL.Hostname()); ok {
		req.SetBasicAuth(user, pass)
	}
}

// credentials returns the Basic authentication credentials for host, if any.
func (n *netrc) credentials(host string) (login, password string, ok bool) {
	if n == nil {
		return "", "", false
	}
	host = strings.ToLower(host)
	cred, ok := n.machines[host]
	if !ok || (cred.login == "" && cred.password == "") {
		return "", "", false
	}
	return cred.login, cred.password, true
}

func parseNetrc(data []byte) (*netrc, error) {
	n := &netrc{machines: map[string]netrcCred{}}
	l := netrcLexer{data: data}
	current := ""
	hasCurrent := false
	set := func(key, value string) {
		c := n.machines[current]
		switch key {
		case "login":
			c.login = value
		case "password":
			c.password = value
		}
		n.machines[current] = c
	}
	for {
		tok, ok, err := l.next()
		if err != nil {
			return nil, err
		}
		if !ok {
			return n, nil
		}
		switch tok {
		case "machine":
			name, ok, err := l.next()
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New(`"machine" without a name`)
			}
			current = strings.ToLower(name)
			hasCurrent = true
			if _, ok := n.machines[current]; !ok {
				n.machines[current] = netrcCred{}
			}
		case "default":
			return n, nil
		case "login", "password", "account", "port":
			value, ok, err := l.next()
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, fmt.Errorf("%q without a value", tok)
			}
			if !hasCurrent {
				return nil, fmt.Errorf("%q before machine", tok)
			}
			if tok == "login" || tok == "password" {
				set(tok, value)
			}
		case "macdef":
			_, ok, err := l.next()
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, errors.New(`"macdef" without a name`)
			}
			l.skipMacro()
		default:
			return nil, fmt.Errorf("unexpected token %q", tok)
		}
	}
}

type netrcLexer struct {
	data []byte
	pos  int
}

// next returns the next whitespace-separated token, skipping comments and
// quoting. ok is false at end of input.
func (l *netrcLexer) next() (tok string, ok bool, err error) {
	for {
		l.skipSpace()
		if l.pos >= len(l.data) {
			return "", false, nil
		}
		if l.data[l.pos] == '#' {
			l.skipLine()
			continue
		}
		break
	}
	if l.data[l.pos] == '"' {
		l.pos++
		var b strings.Builder
		for l.pos < len(l.data) {
			c := l.data[l.pos]
			l.pos++
			switch c {
			case '"':
				return b.String(), true, nil
			case '\\':
				if l.pos >= len(l.data) {
					return "", false, errors.New("unterminated escape")
				}
				b.WriteByte(l.data[l.pos])
				l.pos++
			case '\n':
				return "", false, errors.New("newline in quoted string")
			default:
				b.WriteByte(c)
			}
		}
		return "", false, errors.New("unterminated quoted string")
	}
	start := l.pos
	var b strings.Builder
	for l.pos < len(l.data) {
		c := l.data[l.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			break
		}
		if c == '\\' && l.pos+1 < len(l.data) {
			b.Write(l.data[start:l.pos])
			l.pos++
			b.WriteByte(l.data[l.pos])
			l.pos++
			start = l.pos
			continue
		}
		l.pos++
	}
	b.Write(l.data[start:l.pos])
	return b.String(), true, nil
}

func (l *netrcLexer) skipSpace() {
	for l.pos < len(l.data) {
		switch l.data[l.pos] {
		case ' ', '\t', '\r', '\n':
			l.pos++
		default:
			return
		}
	}
}

func (l *netrcLexer) skipLine() {
	for l.pos < len(l.data) && l.data[l.pos] != '\n' {
		l.pos++
	}
	if l.pos < len(l.data) {
		l.pos++
	}
}

// skipMacro advances past a macdef body, which ends at the next blank line.
func (l *netrcLexer) skipMacro() {
	l.skipLine()
	for l.pos < len(l.data) {
		lineStart := l.pos
		for l.pos < len(l.data) && l.data[l.pos] != '\n' {
			l.pos++
		}
		line := l.data[lineStart:l.pos]
		if l.pos < len(l.data) {
			l.pos++
		}
		if len(strings.Trim(string(line), " \t\r")) == 0 {
			return
		}
	}
}
