package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeReplicas writes one directory per report, each holding it as name,
// and returns the directories.
func writeReplicas(tb testing.TB, name string, reports ...string) []string {
	tb.Helper()
	dirs := make([]string, len(reports))
	for i, r := range reports {
		dirs[i] = filepath.Join(tb.TempDir(), "bench")
		require.NoError(tb, os.MkdirAll(dirs[i], 0o755))
		require.NoError(tb, os.WriteFile(filepath.Join(dirs[i], name), []byte(r), 0o644))
	}
	return dirs
}

// combined runs combine on dirs and decodes the report name it wrote.
func combined(tb testing.TB, dirs []string, name string) (map[string]any, []string) {
	tb.Helper()
	out := tb.TempDir()
	warnings, err := run(out, dirs)
	require.NoError(tb, err)
	data, err := os.ReadFile(filepath.Join(out, name))
	require.NoError(tb, err)
	var report map[string]any
	require.NoError(tb, json.Unmarshal(data, &report))
	return report, warnings
}

func TestRun_MedianAndRange(t *testing.T) {
	dirs := writeReplicas(t, "build.json",
		`{"commit": "abc", "builds": [{"tool": "vite", "medianMs": 290, "bytes": 100}, {"tool": "udone", "medianMs": 70, "bytes": 200}]}`,
		`{"commit": "abc", "builds": [{"tool": "udone", "medianMs": 75, "bytes": 200}, {"tool": "vite", "medianMs": 213, "bytes": 100}]}`,
		`{"commit": "abc", "builds": [{"tool": "vite", "medianMs": 274, "bytes": 100}, {"tool": "udone", "medianMs": 72, "bytes": 200}]}`,
	)

	report, warnings := combined(t, dirs, "build.json")
	assert.Empty(t, warnings)
	assert.Equal(t, []any{
		map[string]any{"tool": "vite", "medianMs": 274.0, "medianMsRange": []any{213.0, 290.0}, "bytes": 100.0},
		map[string]any{"tool": "udone", "medianMs": 72.0, "medianMsRange": []any{70.0, 75.0}, "bytes": 200.0},
	}, report["builds"], "rows matched by tool, not by place; a number that agrees has no range")
	assert.Equal(t, "abc", report["commit"])
}

func TestRun_ChangeIsMedianOfChanges(t *testing.T) {
	report := func(change, low, high string) string {
		return `{"rttMs": 0, "metrics": [{"name": "ready", "a": {"median": 100}, "b": {"median": 110}, "change": ` +
			change + `, "low": ` + low + `, "high": ` + high + `}]}`
	}
	dirs := writeReplicas(t, "pageload.json", report("16.4", "14", "18"), report("12.9", "11", "15"), report("12.7", "10", "14"))

	got, _ := combined(t, dirs, "pageload.json")
	m := got["metrics"].([]any)[0].(map[string]any)
	assert.Equal(t, 12.9, m["change"])
	assert.Equal(t, []any{12.7, 16.4}, m["changeRange"])
	assert.Equal(t, 11.0, m["low"])
	assert.Equal(t, []any{14.0, 18.0}, m["highRange"])
	assert.Equal(t, 100.0, m["a"].(map[string]any)["median"])
}

func TestRun_KeepsNumbersAsWritten(t *testing.T) {
	r := `{"ms": 240.30000000004657, "versions": ["node v22"]}`
	dirs := writeReplicas(t, "large.json", r, r, r)
	out := t.TempDir()

	_, err := run(out, dirs)
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(out, "large.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), `"ms": 240.30000000004657`)
	assert.Contains(t, string(data), "\t\"versions\": [\n\t\t\"node v22\"\n\t]")
}

func TestRun_DeterministicMismatchWarns(t *testing.T) {
	dirs := writeReplicas(t, "footprint.json",
		`{"tools": [{"name": "udone", "toolBytes": 10}]}`,
		`{"tools": [{"name": "udone", "toolBytes": 10}]}`,
		`{"tools": [{"name": "udone", "toolBytes": 12}]}`,
	)

	report, warnings := combined(t, dirs, "footprint.json")
	require.Len(t, warnings, 1)
	assert.Contains(t, warnings[0], "toolBytes differs between replicas: 10, 10, 12")
	tool := report["tools"].([]any)[0].(map[string]any)
	assert.Equal(t, 10.0, tool["toolBytes"])
	assert.Equal(t, []any{10.0, 12.0}, tool["toolBytesRange"])
}

func TestRun_Mismatch(t *testing.T) {
	tests := map[string]struct {
		reports []string
		wantErr string
	}{
		"commit": {
			reports: []string{`{"commit": "abc"}`, `{"commit": "abc"}`, `{"commit": "def"}`},
			wantErr: "abc in replica 1 but def in replica 3",
		},
		"machine": {
			reports: []string{`{"machine": "linux/amd64, 4 cpus"}`, `{"machine": "linux/amd64, 4 cpus"}`, `{"machine": "linux/arm64, 4 cpus"}`},
			wantErr: "4 cpus in replica 1 but linux/arm64, 4 cpus in replica 3",
		},
		"string list": {
			reports: []string{`{"installScripts": ["esbuild"]}`, `{"installScripts": []}`, `{"installScripts": ["esbuild"]}`},
			wantErr: "installScripts: differs between replica 1 and replica 2",
		},
		"missing row": {
			reports: []string{`{"r": [{"tool": "vite"}, {"tool": "udone"}]}`, `{"r": [{"tool": "vite"}, {"tool": "udone"}]}`, `{"r": [{"tool": "vite"}, {"tool": "bun"}]}`},
			wantErr: "row tool=udone (#1) missing in replica 3",
		},
		"another encoding": {
			reports: []string{`{"r": [{"encoding": "br", "ms": 1}]}`, `{"r": [{"encoding": "br", "ms": 2}]}`, `{"r": [{"encoding": "gzip", "ms": 3}]}`},
			wantErr: "row encoding=br (#1) missing in replica 3",
		},
		"kind": {
			reports: []string{`{"ms": 1}`, `{"ms": "1"}`, `{"ms": 1}`},
			wantErr: "a number in replica 1 but a string in replica 2",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dirs := writeReplicas(t, "r.json", tt.reports...)

			_, err := run(t.TempDir(), dirs)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestRun_VersionsDifferWarn(t *testing.T) {
	report := func(chrome, vite string) string {
		return `{"commit": "abc", "browser": "` + chrome + `", "versions": ["node v22", "` + vite + `"],
			"pageLoads": [{"browser": "` + chrome + `", "a": "vite", "ms": 1}]}`
	}
	dirs := writeReplicas(t, "build.json", report("Chrome/158", "vite 8"), report("Chrome/159", "vite 8"), report("Chrome/158", "vite 9"))

	report1, warnings := combined(t, dirs, "build.json")
	assert.Equal(t, "Chrome/158", report1["browser"], "replica 1's")
	assert.Equal(t, []any{"node v22", "vite 8"}, report1["versions"], "replica 1's")
	assert.Len(t, report1["pageLoads"], 1, "rows still match when their browser differs")
	assert.Equal(t, "Chrome/158", report1["pageLoads"].([]any)[0].(map[string]any)["browser"])
	require.Len(t, warnings, 3)
	assert.Contains(t, warnings[0], `build.json.browser differs between replicas: replica 1 has "Chrome/158", replica 2 "Chrome/159"`)
	assert.Contains(t, warnings[1], "build.json.versions differs between replicas")
	assert.Contains(t, warnings[2], `build.json.pageLoads[a=vite].browser differs`)
}

func TestRun_MissingReplicaReport(t *testing.T) {
	dirs := writeReplicas(t, "hmr.json", `{}`, `{}`, `{}`)
	require.NoError(t, os.WriteFile(filepath.Join(dirs[0], "large.json"), []byte(`{}`), 0o644))

	_, err := run(t.TempDir(), dirs)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "has hmr.json, large.json but")
}

func TestRun_NoReports(t *testing.T) {
	_, err := run(t.TempDir(), []string{t.TempDir()})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no reports")
}

func TestRun_RowsByNameAndOrder(t *testing.T) {
	// Rows named alike, as large.json's sizes are, match in their order.
	dirs := writeReplicas(t, "large.json",
		`{"r": [{"tool": "vite", "modules": 100, "ms": 1}, {"tool": "vite", "modules": 1000, "ms": 10}]}`,
		`{"r": [{"tool": "vite", "modules": 100, "ms": 2}, {"tool": "vite", "modules": 1000, "ms": 20}]}`,
		`{"r": [{"tool": "vite", "modules": 100, "ms": 3}, {"tool": "vite", "modules": 1000, "ms": 30}]}`,
	)

	report, warnings := combined(t, dirs, "large.json")
	assert.Empty(t, warnings)
	rows := report["r"].([]any)
	assert.Equal(t, 2.0, rows[0].(map[string]any)["ms"])
	assert.Equal(t, 20.0, rows[1].(map[string]any)["ms"])
}

func TestRun_OmittedFieldsAndCounts(t *testing.T) {
	dirs := writeReplicas(t, "p.json",
		`{"date": "2026-12-16", "stalled": {"udone": 1}, "kept": 30, "samples": [{"ms": 1}]}`,
		`{"date": "2026-12-17", "stalled": {}, "samples": [{"ms": 2}]}`,
		`{"date": "2026-12-16", "stalled": {"vite": 2}, "kept": 29, "samples": [{"ms": 3}]}`,
	)

	report, _ := combined(t, dirs, "p.json")
	assert.Equal(t, "2026-12-17", report["date"], "the latest date")
	assert.Equal(t, map[string]any{"udone": 1.0, "vite": 2.0}, report["stalled"], "stalled loads added up")
	assert.Equal(t, 29.0, report["kept"], "an omitted number is 0")
	assert.Equal(t, []any{0.0, 30.0}, report["keptRange"])
	assert.Len(t, report["samples"], 3, "samples put together")
}

func TestRun_Replicas(t *testing.T) {
	dirs := writeReplicas(t, "hmr.json", `{}`, `{}`)
	require.NoError(t, os.WriteFile(filepath.Join(dirs[0], replicaFile), []byte(`{"replica": 1, "run": 9, "attempt": 2}`), 0o644))

	report, _ := combined(t, dirs, "hmr.json")
	assert.Equal(t, []any{
		map[string]any{"replica": 1.0, "run": 9.0, "attempt": 2.0},
		map[string]any{"dir": "bench"},
	}, report["replicas"])
}

func TestMedian_Even(t *testing.T) {
	vs := []*node{{scalar: json.Number("4")}, {scalar: json.Number("1")}}

	assert.Equal(t, json.Number("2.5"), median(vs).scalar)
}
