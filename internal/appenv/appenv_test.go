package appenv

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWrite_Read(t *testing.T) {
	want := Env{
		App: "/app", Packages: "/cache/trees/abc", JSXImportSource: "react",
		Plugins:     []string{"react"},
		WebFeatures: "/cache/web-features/data.json",
	}
	var b bytes.Buffer
	require.NoError(t, Write(&b, want))

	got, err := Read(&b)

	require.NoError(t, err)
	want.Version = version
	assert.Equal(t, want, got)
}

func TestRead_Errors(t *testing.T) {
	tests := map[string]struct {
		in      string
		wantErr string
	}{
		"another version": {in: `{"version":2,"app":"/app"}`, wantErr: "udone describes the app in version 2"},
		"not JSON":        {in: `udone: no js.lock`, wantErr: "reading what udone says of the app"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Read(strings.NewReader(tt.in))

			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}
