package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSummarize(t *testing.T) {
	odd := summarize([]float64{30, 10, 20})
	assert.Equal(t, stat{Median: 20, Min: 10, Max: 30}, odd)

	even := summarize([]float64{40, 10, 30, 20})
	assert.Equal(t, stat{Median: 25, Min: 10, Max: 40}, even)
}

func TestHandlerHeadersAndGzip(t *testing.T) {
	dir := t.TempDir()
	wasmFile := filepath.Join(dir, "udone.wasm")
	require.NoError(t, os.WriteFile(wasmFile, []byte("fake-wasm-bytes"), 0o644))

	h := gzipped(newHandler(config{wasmPath: wasmFile}))

	t.Run("udone has no COOP/COEP headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/udone/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Header().Get("Cross-Origin-Opener-Policy"))
		assert.Empty(t, rec.Header().Get("Cross-Origin-Embedder-Policy"))
	})

	t.Run("sandpack has no COOP/COEP headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/sandpack/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Header().Get("Cross-Origin-Opener-Policy"))
		assert.Empty(t, rec.Header().Get("Cross-Origin-Embedder-Policy"))
	})

	t.Run("webcontainer sets required COOP/COEP headers", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/webcontainer/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "same-origin", rec.Header().Get("Cross-Origin-Opener-Policy"))
		assert.Equal(t, "require-corp", rec.Header().Get("Cross-Origin-Embedder-Policy"))
	})

	t.Run("gzipped wasm preserves content type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/udone/wasm/udone.wasm", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/wasm", rec.Header().Get("Content-Type"))
		assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
		zr, err := gzip.NewReader(rec.Body)
		require.NoError(t, err)
		defer func() { _ = zr.Close() }()
		body, err := io.ReadAll(zr)
		require.NoError(t, err)
		assert.Equal(t, "fake-wasm-bytes", string(body))
	})
}

func TestGzipped(t *testing.T) {
	tests := map[string]struct {
		method   string
		header   map[string]string
		status   int
		wantGzip bool
	}{
		"a body":       {method: http.MethodGet, status: http.StatusOK, wantGzip: true},
		"not modified": {method: http.MethodGet, status: http.StatusNotModified},
		"no content":   {method: http.MethodGet, status: http.StatusNoContent},
		"a head":       {method: http.MethodHead, status: http.StatusOK},
		"a range":      {method: http.MethodGet, header: map[string]string{"Range": "bytes=0-3"}, status: http.StatusPartialContent},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			h := gzipped(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				if tt.status == http.StatusOK || tt.status == http.StatusPartialContent {
					_, err := io.WriteString(w, "body")
					assert.NoError(t, err)
				}
			}))
			req := httptest.NewRequest(tt.method, "/", nil)
			req.Header.Set("Accept-Encoding", "gzip")
			for k, v := range tt.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, "Accept-Encoding", rec.Header().Get("Vary"))
			if !tt.wantGzip {
				assert.Empty(t, rec.Header().Get("Content-Encoding"))
				assert.NotContains(t, rec.Body.String(), "\x1f\x8b", "no gzip stream")
				return
			}
			assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
			zr, err := gzip.NewReader(rec.Body)
			require.NoError(t, err)
			body, err := io.ReadAll(zr)
			require.NoError(t, err)
			assert.Equal(t, "body", string(body))
		})
	}
}

func TestReportJSON(t *testing.T) {
	rep := report{
		Date:    "2026-12-11",
		Commit:  "abc1234",
		Browser: "Chrome/158.0",
		Machine: "linux/amd64, 4 cpus",
		Runs:    3,
		Edits:   5,
		Engines: []engineReport{{Name: "udone", COOPCOEP: false}},
	}
	b, err := json.Marshal(rep)
	require.NoError(t, err)
	assert.Contains(t, string(b), `"coop_coep_required":false`)
	assert.Contains(t, string(b), `"date":"2026-12-11"`)
	assert.Contains(t, string(b), `"commit":"abc1234"`)
	assert.Contains(t, string(b), `"machine":"linux/amd64, 4 cpus"`)
}
