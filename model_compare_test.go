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

func TestCompareSubmissionFailureAndRetry(t *testing.T) {
	for _, failure := range []string{"empty", "missing", "invalid JSON", "different root", "scan failure"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			root := filepath.Join(dir, "root")
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
			baseline := snapshot{Root: root, ScannedAt: time.Now().UTC(), Files: []file{{Path: "gone.txt", Size: 5}}}
			if failure == "different root" {
				baseline.Root = filepath.Join(dir, "other")
			}
			contents, err := json.Marshal(baseline)
			if err != nil {
				t.Fatal(err)
			}
			if failure == "invalid JSON" {
				contents = []byte("{")
			}
			input := filepath.Join(dir, "before.json")
			if err := os.WriteFile(input, contents, 0o600); err != nil {
				t.Fatal(err)
			}
			original := model{scanRoot: root, currentDir: filepath.Join(root, "sub"), selected: 1,
				list: []Entry{{name: "a"}, {name: "b"}}}
			opened, _ := original.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
			m := opened.(model)
			m.snapshotBaseDir = dir
			value := "before.json"
			switch failure {
			case "empty":
				value = ""
			case "missing":
				value = "missing.json"
			case "scan failure":
				if err := os.Remove(root); err != nil {
					t.Fatal(err)
				}
			}
			m.pathInput.SetValue(value)
			updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			m = updated.(model)
			if m.state != comparePrompt || m.compareError == nil || m.pathInput.Value() != value || !m.pathInput.Focused() {
				t.Fatalf("failure must leave an editable prompt: %+v", m)
			}
			if m.currentDir != original.currentDir || m.selected != original.selected || !slices.Equal(m.list, original.list) {
				t.Fatal("failed submission changed browser state")
			}
			if !strings.Contains(m.View().Content, "Error:") {
				t.Fatal("prompt must display the submission error")
			}

			// Correct the input/file and retry without reopening the prompt.
			if failure == "scan failure" {
				if err := os.Mkdir(root, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			baseline.Root = root
			contents, err = json.Marshal(baseline)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(input, contents, 0o600); err != nil {
				t.Fatal(err)
			}
			m.pathInput.SetValue("before.json")
			updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			m = updated.(model)
			want := []fileChange{{Path: "gone.txt", Status: changeRemoved, BeforeSize: 5, Delta: -5}}
			if m.state != comparing || m.compareError != nil || !slices.Equal(m.changes, want) || m.pathInput.Focused() {
				t.Fatalf("retry must open results and clear the error: %+v", m)
			}
			if m.comparisonPath != input || !m.comparisonSavedAt.Equal(baseline.ScannedAt) {
				t.Fatal("report metadata must identify the loaded snapshot and its saved timestamp")
			}
			if m.currentDir != original.currentDir || m.selected != original.selected || !slices.Equal(m.list, original.list) {
				t.Fatal("successful submission changed browser state")
			}
			after, err := os.ReadFile(input)
			if err != nil || string(after) != string(contents) {
				t.Fatal("comparison modified the saved snapshot")
			}
		})
	}
}
