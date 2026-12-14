package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestCompareRetriesAfterSnapshotAppears(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	original := model{
		scanRoot: root, currentDir: sub, snapshotDir: t.TempDir(),
		list: []Entry{{name: "a"}, {name: "b"}}, selected: 1,
	}
	compareKey := tea.KeyPressMsg{Code: 'c', Text: "c"}
	updated, _ := original.Update(compareKey)
	m := updated.(model)
	if m.state != browsing || !strings.Contains(m.View().Content, "No snapshot for this folder yet.") {
		t.Fatalf("expected to stay in browsing with a missing-snapshot message, got %q", m.View().Content)
	}
	if m.currentDir != sub || m.selected != original.selected || !slices.Equal(m.list, original.list) {
		t.Fatal("failed comparison changed browser state")
	}

	scannedAt := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	baseline := snapshot{Root: root, ScannedAt: scannedAt, Files: []file{{Path: "gone.txt", Size: 5}}}
	filename := filepath.Base(root) + "-20261201T120000Z.json"
	path := filepath.Join(m.snapshotDir, filename)
	if err := saveSnapshot(path, root, baseline); err != nil {
		t.Fatal(err)
	}

	updated, _ = m.Update(compareKey)
	m = updated.(model)
	want := []fileChange{{Path: "gone.txt", Status: changeRemoved, BeforeSize: 5, Delta: -5}}
	if m.state != comparing || m.compareError != nil || !slices.Equal(m.changes, want) {
		t.Fatalf("expected retry to report gone.txt removed, got state %v, changes %v, error %v", m.state, m.changes, m.compareError)
	}
	if m.comparisonPath != path || !m.comparisonSavedAt.Equal(scannedAt) {
		t.Fatal("retry reported the wrong snapshot")
	}
	if m.currentDir != sub || m.selected != original.selected || !slices.Equal(m.list, original.list) {
		t.Fatal("successful comparison changed browser state")
	}
}

func TestComparisonResultsControls(t *testing.T) {
	original := model{scanRoot: "/root", currentDir: "/root/sub/deep", selected: 1,
		list: []Entry{{name: "a.txt", sizeBytes: 3}, {name: "b.txt", sizeBytes: 5}}}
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
