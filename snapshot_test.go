package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestSaveSnapshot(t *testing.T) {
	dir := t.TempDir()
	scanDir := filepath.Join(dir, "root")
	if err := os.MkdirAll(filepath.Join(scanDir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}

	for path, contents := range map[string]string{
		"a.txt":     "abc",
		"sub/b.txt": "12345",
		"zero.txt":  "",
	} {
		if err := os.WriteFile(filepath.Join(scanDir, path), []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	files, err := CollectFiles(scanDir, scanDir)
	if err != nil {
		t.Fatal(err)
	}

	scannedAt := time.Date(2026, time.December, 1, 12, 0, 0, 0, time.UTC)
	outputPath := filepath.Join(dir, "snapshot.json")
	if err := saveSnapshot(outputPath, scanDir, snapshot{
		Root:      scanDir,
		ScannedAt: scannedAt,
		Files:     files,
	}); err != nil {
		t.Fatalf("save snapshot: %v", err)
	}

	contents, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}

	// Decode the documented JSON fields independently of the production tags.
	var got struct {
		Root      string `json:"root"`
		ScannedAt string `json:"scanned_at"`
		Files     []struct {
			Path string `json:"path"`
			Size int64  `json:"size"`
		} `json:"files"`
	}
	if err := json.Unmarshal(contents, &got); err != nil {
		t.Fatalf("decode saved JSON: %v", err)
	}
	if got.Root != scanDir || !filepath.IsAbs(got.Root) {
		t.Errorf("root: got %q, want absolute path %q", got.Root, scanDir)
	}
	if got.ScannedAt != "2026-12-01T12:00:00Z" {
		t.Errorf("scanned_at: got %q, want UTC completion timestamp", got.ScannedAt)
	}

	want := []file{
		{Path: "a.txt", Size: 3},
		{Path: "sub/b.txt", Size: 5},
		{Path: "zero.txt", Size: 0},
	}
	var savedFiles []file
	for _, entry := range got.Files {
		savedFiles = append(savedFiles, file{Path: entry.Path, Size: entry.Size})
	}
	if !slices.Equal(savedFiles, want) {
		t.Errorf("files: got %+v, want %+v", savedFiles, want)
	}
}

func TestSaveSnapshotFailurePreservesDestination(t *testing.T) {
	for _, failure := range []string{"encoding", "rename"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			scanDir := filepath.Join(dir, "root")
			if err := os.Mkdir(scanDir, 0o700); err != nil {
				t.Fatal(err)
			}
			outputPath := filepath.Join(dir, "saved.json")
			preservedPath := outputPath
			data := snapshot{Root: scanDir, ScannedAt: time.Now().UTC(), Files: []file{}}
			if failure == "encoding" {
				// time.Time rejects years outside the JSON timestamp range.
				data.ScannedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
			} else {
				// A file cannot replace a nonempty directory during rename.
				if err := os.Mkdir(outputPath, 0o700); err != nil {
					t.Fatal(err)
				}
				preservedPath = filepath.Join(outputPath, "previous.json")
			}
			previous := []byte(`{"previous":"snapshot"}`)
			if err := os.WriteFile(preservedPath, previous, 0o600); err != nil {
				t.Fatal(err)
			}

			if err := saveSnapshot(outputPath, scanDir, data); err == nil {
				t.Fatal("expected save failure")
			}
			got, err := os.ReadFile(preservedPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(previous) {
				t.Errorf("previous contents changed: got %q, want %q", got, previous)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			if !slices.Equal(names, []string{"root", "saved.json"}) {
				t.Errorf("unexpected files after failure (temporary file leaked): %v", names)
			}
		})
	}
}

func TestSaveSnapshotRejectsInsideRoot(t *testing.T) {
	for _, parent := range []string{".", "nested", "..backup"} {
		t.Run(parent, func(t *testing.T) {
			scanDir := t.TempDir()
			outputDir := filepath.Join(scanDir, parent)
			if err := os.MkdirAll(outputDir, 0o700); err != nil {
				t.Fatal(err)
			}
			outputPath := filepath.Join(outputDir, "saved.json")
			previous := []byte(`{"previous":"snapshot"}`)
			if err := os.WriteFile(outputPath, previous, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := saveSnapshot(outputPath, scanDir, snapshot{Root: scanDir}); err == nil {
				t.Fatal("expected rejection for output inside the scan root")
			}
			contents, err := os.ReadFile(outputPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(contents) != string(previous) {
				t.Error("rejection modified the existing snapshot")
			}
			entries, err := os.ReadDir(outputDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "saved.json" {
				t.Errorf("rejection left unexpected files: %v", entries)
			}
		})
	}
}

func TestSaveSnapshotEmptyFiles(t *testing.T) {
	for _, withSymlinks := range []bool{false, true} {
		name := "empty root"
		if withSymlinks {
			name = "symlinks only"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			scanDir := filepath.Join(dir, "root")
			if err := os.Mkdir(scanDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if withSymlinks {
				target := filepath.Join(dir, "outside.txt")
				if err := os.WriteFile(target, []byte("excluded"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, filepath.Join(scanDir, "file-link")); err != nil {
					t.Fatal(err)
				}
				// Following this directory link would also introduce a cycle.
				if err := os.Symlink(dir, filepath.Join(scanDir, "directory-link")); err != nil {
					t.Fatal(err)
				}
			}
			files, err := CollectFiles(scanDir, scanDir)
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 0 {
				t.Fatalf("expected no regular files, got %+v", files)
			}
			outputPath := filepath.Join(dir, "saved.json")
			if err := saveSnapshot(outputPath, scanDir, snapshot{
				Root: scanDir, ScannedAt: time.Now().UTC(), Files: files,
			}); err != nil {
				t.Fatal(err)
			}
			contents, err := os.ReadFile(outputPath)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Files json.RawMessage `json:"files"`
			}
			if err := json.Unmarshal(contents, &got); err != nil {
				t.Fatal(err)
			}
			if string(got.Files) != "[]" {
				t.Errorf("files: got %s, want []", got.Files)
			}
		})
	}
}
