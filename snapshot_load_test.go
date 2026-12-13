package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestGetSnapshotRoundTrip(t *testing.T) {
	for _, files := range [][]file{{}, {{Path: "sub/a.txt", Size: 3}, {Path: "zero.txt", Size: 0}}} {
		dir := t.TempDir()
		root := filepath.Join(dir, "root")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		want := snapshot{Root: root, ScannedAt: time.Now().UTC(), Files: files}
		snapshotDir := t.TempDir()
		output := filepath.Join(snapshotDir, "root-20261202T120000Z.json")
		if err := saveSnapshot(output, root, want); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := latestSnapshotForRoot(snapshotDir, root)
		if err != nil {
			t.Fatal(err)
		}
		if got.Root != want.Root || !got.ScannedAt.Equal(want.ScannedAt) || !slices.Equal(got.Files, files) || got.Files == nil {
			t.Fatalf("loaded snapshot: got %+v, want %+v", got, want)
		}
		after, err := os.ReadFile(output)
		if err != nil || string(after) != string(before) {
			t.Fatalf("loading modified the snapshot: %v", err)
		}
	}
}

func TestGetSnapshotInvalidFields(t *testing.T) {
	for _, field := range []struct {
		name  string
		key   string
		value any
	}{
		{"missing root", "root", nil},
		{"relative root", "root", "relative/root"},
		{"empty root", "root", ""},
		{"missing time", "scanned_at", nil},
		{"bad time", "scanned_at", "yesterday"},
		{"zero time", "scanned_at", "0001-01-01T00:00:00Z"},
		{"null files", "files", nil},
		{"wrong files type", "files", "files"},
		{"missing path", "files", []any{map[string]any{"size": 0}}},
		{"empty path", "files", []any{file{Path: "", Size: 0}}},
		{"absolute path", "files", []any{file{Path: "/outside.txt", Size: 0}}},
		{"escape path", "files", []any{file{Path: "../outside.txt", Size: 0}}},
		{"parent segment", "files", []any{file{Path: "sub/../a.txt", Size: 0}}},
		{"directory path", "files", []any{file{Path: ".", Size: 0}}},
		{"backslash path", "files", []any{file{Path: `sub\a.txt`, Size: 0}}},
		{"missing size", "files", []any{map[string]any{"path": "a.txt"}}},
		{"negative size", "files", []any{file{Path: "a.txt", Size: -1}}},
		{"duplicate path", "files", []any{file{Path: "a.txt", Size: 0}, file{Path: "a.txt", Size: 5}}},
	} {
		t.Run(field.name, func(t *testing.T) {
			dir := t.TempDir()
			data := map[string]any{"root": dir, "scanned_at": "2026-12-02T12:00:00Z", "files": []file{}}
			data[field.key] = field.value
			contents, err := json.Marshal(data)
			if err != nil {
				t.Fatal(err)
			}
			snapshotDir := t.TempDir()
			input := filepath.Join(snapshotDir, filepath.Base(dir)+"-20261202T120000Z.json")
			if err := os.WriteFile(input, contents, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := latestSnapshotForRoot(snapshotDir, dir); err == nil {
				t.Fatal("expected invalid snapshot to be rejected")
			}
		})
	}
}

func TestGetSnapshotInvalidDocument(t *testing.T) {
	root := t.TempDir()
	for _, contents := range []string{"", "{", "null", "{}", "{} {}", "[]"} {
		t.Run(contents, func(t *testing.T) {
			snapshotDir := t.TempDir()
			input := filepath.Join(snapshotDir, filepath.Base(root)+"-20261202T120000Z.json")
			if err := os.WriteFile(input, []byte(contents), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := latestSnapshotForRoot(snapshotDir, root); err == nil {
				t.Fatal("expected invalid document to be rejected")
			}
		})
	}
	if _, _, err := latestSnapshotForRoot(filepath.Join(root, "missing"), root); err == nil {
		t.Fatal("expected missing snapshot directory error")
	}
}

func TestGetSnapshotNewestForRoot(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(t.TempDir(), "shop")
	other := filepath.Join(t.TempDir(), "shop")
	start := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, fixture := range []struct {
		name   string
		root   string
		offset time.Duration
	}{
		{"shop-20261201T120000Z.json", root, 2 * time.Millisecond},
		{"shop-20261201T120000Z-1.json", root, time.Millisecond},
		{"shop-20261201T120001Z.json", other, time.Second},
	} {
		ss := snapshot{Root: fixture.root, ScannedAt: start.Add(fixture.offset), Files: []file{}}
		if err := saveSnapshot(filepath.Join(dir, fixture.name), fixture.root, ss); err != nil {
			t.Fatal(err)
		}
	}
	ss, path, err := latestSnapshotForRoot(dir, root)
	if err != nil {
		t.Fatal(err)
	}
	if ss.Root != root || !ss.ScannedAt.Equal(start.Add(2*time.Millisecond)) || filepath.Base(path) != "shop-20261201T120000Z.json" {
		t.Fatalf("unexpected snapshot %s for %s at %v", path, ss.Root, ss.ScannedAt)
	}
}
