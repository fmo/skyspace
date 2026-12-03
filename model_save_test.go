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
)

func TestSaveFromSubdirectory(t *testing.T) {
	workingDir := t.TempDir()
	t.Chdir(workingDir)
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
	m := model{scanRoot: root, currentDir: nested, list: entries}
	for _, size := range []int{5, 9} {
		if err := save(filepath.Join(nested, "inside.txt"), size); err != nil {
			t.Fatal(err)
		}
		opened, _ := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
		m = opened.(model)
		if !strings.Contains(m.View().Content, workingDir) {
			t.Fatal("prompt should show the working directory for relative paths")
		}
		m.pathInput.SetValue("saved.json")
		started := time.Now().UTC()
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		m = updated.(model)
		if m.state != browsing || m.saveError != nil || m.pathInput.Value() != "" {
			t.Fatalf("successful save should close and clear the prompt: %+v", m)
		}
		if m.currentDir != nested || m.selected != 0 || !slices.Equal(m.list, entries) {
			t.Fatal("saving changed the current browser state")
		}
		outputPath := filepath.Join(workingDir, "saved.json")
		if !strings.Contains(m.View().Content, "Snapshot saved: "+outputPath) {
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

func TestSavePromptFailureAndRetry(t *testing.T) {
	for _, failure := range []string{"empty path", "inside root", "collection", "missing output parent"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "root")
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
			outputPath := filepath.Join(dir, "saved.json")
			previous := []byte(`{"previous":"snapshot"}`)
			if err := os.WriteFile(outputPath, previous, 0o600); err != nil {
				t.Fatal(err)
			}
			entries := []Entry{{name: "a.txt", size: 3}, {name: "b.txt", size: 5}}
			original := model{scanRoot: root, currentDir: root, list: entries, selected: 1}
			opened, _ := original.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
			m := opened.(model)
			input := outputPath
			switch failure {
			case "empty path":
				input = ""
			case "inside root":
				input = filepath.Join(root, "rejected.json")
			case "collection":
				if err := os.Remove(root); err != nil {
					t.Fatal(err)
				}
			case "missing output parent":
				// A nonexistent parent fails saving after collection succeeds.
				input = filepath.Join(dir, "missing", "saved.json")
			}
			m.pathInput.SetValue(input)
			updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			m = updated.(model)
			if m.state != savePrompt || m.saveError == nil || m.pathInput.Value() != input {
				t.Fatal("failure should keep the entered path editable and show an error")
			}
			if m.currentDir != original.currentDir || m.selected != original.selected || !slices.Equal(m.list, entries) {
				t.Fatal("failure changed the browser state")
			}
			contents, err := os.ReadFile(outputPath)
			if err != nil || string(contents) != string(previous) {
				t.Fatalf("failure changed previous snapshot: contents %q, error %v", contents, err)
			}
			if !strings.Contains(m.View().Content, "Error:") {
				t.Fatal("failure should be visible alongside the prompt")
			}
			if failure == "collection" {
				if err := os.Mkdir(root, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			m.pathInput.SetValue(outputPath)
			updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			m = updated.(model)
			if m.state != browsing || m.saveError != nil || m.selected != original.selected || !strings.Contains(m.View().Content, "Snapshot saved:") {
				t.Fatal("retry should save, clear error, and preserve selection")
			}
		})
	}
}
