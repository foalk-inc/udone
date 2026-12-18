package ghpkg

import (
	"slices"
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
		strings.Repeat("A", 40) + "\trefs/tags/upper",
		sha('e') + "\trefs/tags/peeled-only^{}",
		sha('d') + "\trefs/heads/main",
	}, "\n") + "\n"

	tags := parseGitTags([]byte(out))

	assert.Equal(t, map[string]TagRef{
		"v1.0.0": {RefSHA: sha('a'), CommitSHA: sha('a')},
		"v1.1.0": {RefSHA: sha('b'), CommitSHA: sha('c')},
	}, tags)
}

func TestGitEnv(t *testing.T) {
	t.Setenv("GIT_ASKPASS", "editor-askpass")
	t.Setenv("SSH_ASKPASS", "editor-askpass")
	t.Setenv("GIT_SSH", "")
	t.Setenv("GIT_SSH_COMMAND", "")
	const batchSSH = "GIT_SSH_COMMAND=ssh -o ControlMaster=no -o BatchMode=yes"

	tests := map[string]struct {
		userSSH  bool
		batchSSH bool
	}{
		"no ssh command configured": {userSSH: false, batchSSH: true},
		"core.sshCommand kept":      {userSSH: true, batchSSH: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			env := gitEnv(tt.userSSH)

			assert.Contains(t, env, "GIT_TERMINAL_PROMPT=0")
			assert.Contains(t, env, "GIT_ASKPASS=")
			assert.NotContains(t, env, "GIT_ASKPASS=editor-askpass")
			assert.NotContains(t, env, "SSH_ASKPASS=editor-askpass")
			assert.Equal(t, tt.batchSSH, slices.Contains(env, batchSSH))
		})
	}
}
