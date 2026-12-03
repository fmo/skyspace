package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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

func TestComparisonResultsControls(t *testing.T) {
	original := model{scanRoot: "/root", currentDir: "/root/sub/deep", selected: 1,
		list: []Entry{{name: "a.txt", size: 3}, {name: "b.txt", size: 5}}}
	m := original
	m.state = comparing
	m.changes = []fileChange{{Path: "new.txt", Status: changeAdded, AfterSize: 3, Delta: 3}}
	m.comparisonPath = "/tmp/before.json"
	m.comparisonSavedAt = time.Now().UTC()

	for _, key := range []rune{tea.KeyUp, tea.KeyDown, tea.KeyEnter, tea.KeyBackspace, 's', 'c'} {
		updated, cmd := m.Update(tea.KeyPressMsg{Code: key})
		got := updated.(model)
		if cmd != nil || !reflect.DeepEqual(got, m) {
			t.Fatalf("key %v should not act on browser state while showing results", key)
		}
	}
	for _, key := range []tea.KeyPressMsg{{Code: 'q', Text: "q"}, {Code: 'c', Mod: tea.ModCtrl}} {
		_, cmd := m.Update(key)
		if cmd == nil {
			t.Fatalf("%v should quit", key)
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%v did not return a quit command", key)
		}
	}
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got := updated.(model)
	if cmd != nil || !reflect.DeepEqual(got, original) {
		t.Fatalf("Esc should restore browsing and clear comparison state: %+v", got)
	}
	// The no-changes report must support the same return flow.
	m.changes = nil
	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !reflect.DeepEqual(updated.(model), original) {
		t.Fatal("Esc from an empty report should restore browsing")
	}
}

func TestComparisonPromptLabelsAndCancel(t *testing.T) {
	original := model{scanRoot: "/root", currentDir: "/root/sub", selected: 1,
		list: []Entry{{name: "a"}, {name: "b"}}}
	opened, _ := original.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	m := opened.(model)
	if m.pathInput.Prompt != "Snapshot path: " || !strings.Contains(m.View().Content, "Enter compare") {
		t.Fatal("comparison prompt must identify its input and action")
	}
	m.pathInput.SetValue("before.json")
	m.compareError = fmt.Errorf("test load error")
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !reflect.DeepEqual(updated.(model), original) {
		t.Fatal("cancel should clear prompt errors and preserve browsing")
	}
}
