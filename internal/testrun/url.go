package testrun

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

// defaultPorts are those of the special schemes of the URL standard, which
// a URL leaves out.
var defaultPorts = map[string]string{"http": "80", "https": "443", "ws": "80", "wss": "443", "ftp": "21"}

// urlParts are the parts of a URL as the URL class of the web names them.
type urlParts struct {
	Href     string `json:"href"`
	Protocol string `json:"protocol"`
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Hostname string `json:"hostname"`
	Port     string `json:"port"`
	Pathname string `json:"pathname"`
	Search   string `json:"search"`
	Hash     string `json:"hash"`
	Origin   string `json:"origin"`
}

// errInvalidURL is the URL class's TypeError.
var errInvalidURL = errors.New("Invalid URL") //nolint:staticcheck // the message the web gives, capitalized

// parseURL parses input against base, if not empty, as new URL(input, base)
// does, and returns its parts as JSON. It is Go's net/url with the URL
// standard's normalization of what tests meet: a lowercase scheme and host,
// no default port, and "/" for the empty path of a special scheme. It does
// not do IDNA, and percent-encodes as Go does.
func parseURL(input, base string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(input))
	if err != nil {
		return "", errInvalidURL
	}
	if base != "" {
		b, err := url.Parse(strings.TrimSpace(base))
		if err != nil || !b.IsAbs() {
			return "", errInvalidURL
		}
		u = b.ResolveReference(u)
	}
	if !u.IsAbs() {
		return "", errInvalidURL
	}
	scheme := strings.ToLower(u.Scheme)
	_, special := defaultPorts[scheme]
	p := urlParts{Protocol: scheme + ":"}
	if u.Opaque != "" {
		p.Pathname = u.Opaque
	} else {
		hostname, port := strings.ToLower(u.Hostname()), u.Port()
		if special && hostname == "" {
			return "", errInvalidURL
		}
		if port == defaultPorts[scheme] {
			port = ""
		}
		if strings.Contains(hostname, ":") {
			hostname = "[" + hostname + "]"
		}
		p.Hostname, p.Port, p.Host = hostname, port, hostname
		if port != "" {
			p.Host += ":" + port
		}
		if u.User != nil {
			p.Username = u.User.Username()
			p.Password, _ = u.User.Password()
		}
		p.Pathname = u.EscapedPath()
		if p.Pathname == "" && special {
			p.Pathname = "/"
		}
	}
	if u.RawQuery != "" {
		p.Search = "?" + u.RawQuery
	}
	if f := u.EscapedFragment(); f != "" {
		p.Hash = "#" + f
	}
	p.Href = p.Protocol
	if u.Opaque == "" && (p.Host != "" || special || u.Host != "" || strings.HasPrefix(strings.TrimSpace(input), scheme+"://")) {
		p.Href += "//"
		if p.Username != "" || p.Password != "" {
			p.Href += url.PathEscape(p.Username)
			if p.Password != "" {
				p.Href += ":" + url.PathEscape(p.Password)
			}
			p.Href += "@"
		}
		p.Href += p.Host
	}
	p.Href += p.Pathname + p.Search + p.Hash
	p.Origin = "null"
	if special && scheme != "file" {
		p.Origin = p.Protocol + "//" + p.Host
	}
	out, err := json.Marshal(p)
	return string(out), err
}
