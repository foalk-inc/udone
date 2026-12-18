package ghpkg

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseGitTags(t *testing.T) {
	sha := func(c byte) string { return strings.Repeat(string(c), 40) }
	out := strings.Join([]string{
		sha('a') + "\trefs/tags/v1.0.0",
		sha('b') + "\trefs/tags/v1.1.0",
		sha('c') + "\trefs/tags/v1.1.0^{}",
		"short\trefs/tags/bad",
		sha('d') + "\trefs/heads/main",
	}, "\n") + "\n"

	tags := parseGitTags([]byte(out))

	assert.Equal(t, map[string]TagRef{
		"v1.0.0": {RefSHA: sha('a'), CommitSHA: sha('a')},
		"v1.1.0": {RefSHA: sha('b'), CommitSHA: sha('c')},
	}, tags)
}
