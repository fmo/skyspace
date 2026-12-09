package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"testing/synctest"
)

func TestSaveFromSubdirectory(t *testing.T) {
	workingDir := t.TempDir()
	snapshotDir := t.TempDir()
	root := filepath.Join(workingDir, "root")
	nested := filepath.Join(root, "sub")
	if err := os.MkdirAll(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := save(filepath.Join(root, "outside-current-folder.txt"), 3); err != nil {
		t.Fatal(err)
	}
	if err := save(filepath.Join(nested, "inside.txt"), 5); err != nil {
		t.Fatal(err)
	}
	entries, err := SummarizeDirectory(nested)
	if err != nil {
		t.Fatal(err)
	}
	m := model{scanRoot: root, currentDir: nested, list: entries, snapshotDir: snapshotDir}
	seen := make(map[string]bool)
	for _, size := range []int{5, 9} {
		if size == 9 {
			if err := save(filepath.Join(nested, "inside.txt"), size); err != nil {
				t.Fatal(err)
			}
		}
		started := time.Now().UTC()
		updated, _ := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
		m = updated.(model)
		if m.state != browsing || m.saveError != nil {
			t.Fatalf("expected save to succeed in browsing, got %v", m.saveError)
		}
		if m.currentDir != nested || m.selected != 0 || !slices.Equal(m.list, entries) {
			t.Fatal("saving changed the current browser state")
		}
		matches, err := filepath.Glob(filepath.Join(snapshotDir, "root-*.json"))
		if err != nil || len(matches) != len(seen)+1 {
			t.Fatalf("expected one additional snapshot, found %v (error %v)", matches, err)
		}
		var outputPath string
		for _, path := range matches {
			if !seen[path] {
				outputPath = path
				seen[path] = true
				break
			}
		}
		if !strings.Contains(m.View().Content, outputPath) {
			t.Fatal("success should show the absolute saved path")
		}
		contents, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatal(err)
		}
		var got snapshot
		if err := json.Unmarshal(contents, &got); err != nil {
			t.Fatal(err)
		}
		want := []file{{Path: "outside-current-folder.txt", Size: 3}, {Path: "sub/inside.txt", Size: int64(size)}}
		if got.Root != root || !slices.Equal(got.Files, want) {
			t.Fatalf("snapshot must include the entire original root: %+v", got)
		}
		if got.ScannedAt.Before(started) || got.ScannedAt.After(time.Now()) || got.ScannedAt.Location() != time.UTC {
			t.Fatalf("expected a fresh UTC completion timestamp, got %v", got.ScannedAt)
		}
	}
}

func TestSaveFailureAndRetry(t *testing.T) {
	for _, failure := range []string{"inside root", "collection", "unwritable destination"} {
		t.Run(failure, func(t *testing.T) {
			root := t.TempDir()
			snapshotDir := t.TempDir()
			entries := []Entry{{name: "a"}, {name: "b"}}
			m := model{scanRoot: root, currentDir: root, snapshotDir: snapshotDir, selected: 1, list: entries}
			switch failure {
			case "inside root":
				m.snapshotDir = root
			case "collection":
				if err := os.Remove(root); err != nil {
					t.Fatal(err)
				}
			case "unwritable destination":
				m.snapshotDir = filepath.Join(snapshotDir, "regular-file")
				if err := os.WriteFile(m.snapshotDir, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			key := tea.KeyPressMsg{Code: 's', Text: "s"}
			updated, _ := m.Update(key)
			m = updated.(model)
			if m.state != browsing || m.saveError == nil || !strings.Contains(m.View().Content, m.saveError.Error()) {
				t.Fatal("save failure should be visible while browsing")
			}
			if m.currentDir != root || m.selected != 1 || !slices.Equal(m.list, entries) {
				t.Fatal("failed save changed browser state")
			}
			if failure == "collection" {
				if err := os.Mkdir(root, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			m.snapshotDir = snapshotDir
			updated, _ = m.Update(key)
			m = updated.(model)
			if m.state != browsing || m.saveError != nil || m.selected != 1 || !strings.Contains(m.View().Content, snapshotDir) {
				t.Fatal("retry should save, clear the error, and preserve selection")
			}
		})
	}
}

func TestIncreasingSnapshot(t *testing.T) {
	scanRoot := t.TempDir()
	snapshotDir := t.TempDir()

	if err := os.Mkdir(filepath.Join(scanRoot, "sub"), 0o700); err != nil {
		t.Fatalf("cant create sub dir: %v", err)
	}

	if err := save(filepath.Join(scanRoot, "a.txt"), 3); err != nil {
		t.Fatalf("cant create the file: %v", err)
	}

	m := model{scanRoot: scanRoot, snapshotDir: snapshotDir, currentDir: scanRoot}

	synctest.Test(t, func(t *testing.T) {
		key := tea.KeyPressMsg{Code: 's'}
		stem := filepath.Base(scanRoot) + "-20000101T000000Z"

		for _, name := range []string{stem + ".json", stem + "-1.json"} {
			updated, _ := m.Update(key)
			m = updated.(model)

			if m.saveError != nil {
				t.Fatal(m.saveError)
			}

			if _, err := os.Stat(filepath.Join(snapshotDir, name)); err != nil {
				t.Fatal(err)
			}
		}
	})
}
