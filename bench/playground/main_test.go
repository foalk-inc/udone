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

func TestNewHandler(t *testing.T) {
	h := newHandler(config{})
	tests := map[string]struct {
		path string
		coop string
		coep string
	}{
		"udone":        {path: "/udone/"},
		"sandpack":     {path: "/sandpack/"},
		"webcontainer": {path: "/webcontainer/", coop: "same-origin", coep: "require-corp"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.coop, rec.Header().Get("Cross-Origin-Opener-Policy"))
			assert.Equal(t, tt.coep, rec.Header().Get("Cross-Origin-Embedder-Policy"))
		})
	}
}

func TestGzipped(t *testing.T) {
	dir := t.TempDir()
	wasmFile := filepath.Join(dir, "udone.wasm")
	require.NoError(t, os.WriteFile(wasmFile, []byte("fake-wasm-bytes"), 0o644))
	h := gzipped(newHandler(config{wasmPath: wasmFile}))

	t.Run("200 wasm preserves content type", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/udone/wasm/udone.wasm", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/wasm", rec.Header().Get("Content-Type"))
		assert.Equal(t, "gzip", rec.Header().Get("Content-Encoding"))
		zr, err := gzip.NewReader(rec.Body)
		require.NoError(t, err)
		defer func() { assert.NoError(t, zr.Close()) }()
		body, err := io.ReadAll(zr)
		require.NoError(t, err)
		assert.Equal(t, "fake-wasm-bytes", string(body))
	})

	statusCases := map[string]int{
		"304 not modified omits gzip": http.StatusNotModified,
		"204 no content omits gzip":   http.StatusNoContent,
	}
	for name, code := range statusCases {
		t.Run(name, func(t *testing.T) {
			srv := gzipped(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(code)
			}))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Accept-Encoding", "gzip")
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			assert.Equal(t, code, rec.Code)
			assert.Empty(t, rec.Header().Get("Content-Encoding"))
			assert.Empty(t, rec.Body.Bytes())
		})
	}

	t.Run("HEAD omits gzip", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodHead, "/udone/wasm/udone.wasm", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Empty(t, rec.Header().Get("Content-Encoding"))
	})

	t.Run("Range request returns 206 uncompressed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/udone/wasm/udone.wasm", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set("Range", "bytes=0-3")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusPartialContent, rec.Code)
		assert.Empty(t, rec.Header().Get("Content-Encoding"))
		assert.Equal(t, "fake", rec.Body.String())
	})
}

func TestReport_JSON(t *testing.T) {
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
