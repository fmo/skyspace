package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestArrowKeys(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create dir: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "sub2"), 0o700); err != nil {
		t.Fatalf("cant create dir: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant get the summary: %v", err)
	}

	m := model{
		scanRoot: dir,
		list:     result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got := updated.(model)

	if got.selected != 1 {
		t.Fatalf("expected: 1, got: %d", got.selected)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	got = updated.(model)

	if got.selected != 0 {
		t.Fatalf("expected: 0, got: %d", got.selected)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	got = updated.(model)

	if got.selected != 0 {
		t.Fatalf("expected: 0, got: %d", got.selected)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got = updated.(model)

	if got.selected != 1 {
		t.Fatalf("expected: 1, got: %d", got.selected)
	}
}

func TestEmptyFolder(t *testing.T) {
	dir := t.TempDir()

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant get the summary: %v", err)
	}

	m := model{
		scanRoot: dir,
		list:     result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	got := updated.(model)

	if got.selected != 0 {
		t.Fatalf("expected: 0, got: %d", got.selected)
	}

	updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	got = updated.(model)

	if got.selected != 0 {
		t.Fatalf("expected: 0, got: %d", got.selected)
	}
}

func TestEnteringFoldersInTheList(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := save(filepath.Join(dir, "sub", "a.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "b.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant summirize: %v", err)
	}

	m := model{
		scanRoot:   dir,
		currentDir: dir,
		list:       result,
	}

	if m.list[m.selected].name != "another" {
		t.Fatalf("sub directory should be selected, selected: %s", m.list[m.selected].name)
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	want := []Entry{{name: "b.txt", sizeBytes: 3, kind: "file"}}

	if !reflect.DeepEqual(want, got.list) {
		t.Fatalf("result and list are not matching, want: %v, got: %v", want, got.list)
	}
}

func TestEnteringSecondLevelFoldersInTheList(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another", "deep"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := save(filepath.Join(dir, "sub", "a.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "b.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "deep", "ab.txt"), 33); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant summirize: %v", err)
	}

	m := model{
		scanRoot:   dir,
		currentDir: dir,
		list:       result,
	}

	if m.list[m.selected].name != "another" {
		t.Fatalf("sub directory should be selected, selected: %s", m.list[m.selected].name)
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.list[got.selected].name != "ab.txt" {
		t.Fatalf("expected name ab, got: %s", got.list[m.selected].name)
	}
}

func TestNavigation(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another", "deep"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := save(filepath.Join(dir, "sub", "a.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "b.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "deep", "ab.txt"), 33); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant summirize: %v", err)
	}

	m := model{
		scanRoot:   dir,
		currentDir: dir,
		list:       result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.currentDir != filepath.Join(dir, "another") {
		t.Fatalf("got: %s, expected: %s", got.currentDir, filepath.Join(dir, "another"))
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	want := filepath.Join(dir, "another", "deep")

	if got.currentDir != want {
		t.Fatalf("got: %s, expected: %s", got.currentDir, want)
	}
}

func TestEnterEmptyFolder(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant summirize: %v", err)
	}

	m := model{
		scanRoot:   dir,
		currentDir: dir,
		list:       result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.currentDir != filepath.Join(dir, "sub") {
		t.Fatalf("nav should not change")
	}
}

func TestEnterOnFile(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "another", "deep"), 0o700); err != nil {
		t.Fatalf("cant create folders: %v", err)
	}

	if err := save(filepath.Join(dir, "sub", "a.txt"), 3); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "b.txt"), 333); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	if err := save(filepath.Join(dir, "another", "deep", "ab.txt"), 33); err != nil {
		t.Fatalf("cant save the file: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant summirize: %v", err)
	}

	m := model{
		scanRoot:   dir,
		currentDir: dir,
		list:       result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.list[got.selected].name != "b.txt" {
		t.Fatalf("expected: b.txt, got: %s", got.list[got.selected].name)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.currentDir != filepath.Join(dir, "another") {
		t.Fatalf("nav should not change")
	}
}

func TestBackspace(t *testing.T) {
	dir := t.TempDir()

	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatalf("cant create the sub dir: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(dir, "deep"), 0o700); err != nil {
		t.Fatalf("cant create the sub dir: %v", err)
	}

	if err := save(filepath.Join(dir, "deep", "a.txt"), 4); err != nil {
		t.Fatalf("cant create a.txt: %v", err)
	}

	result, err := SummarizeDirectory(dir)
	if err != nil {
		t.Fatalf("cant summirize: %v", err)
	}

	m := model{
		scanRoot:   dir,
		currentDir: dir,
		list:       result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.list[got.selected].name != "a.txt" {
		t.Fatalf("expected: %v, got: %v", "a.txt", got.list[got.selected].name)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})

	got = updated.(model)

	if got.list[got.selected].name != "deep" {
		t.Fatalf("expected: %v, got: %v", "deep", got.list[got.selected].name)
	}
}

func TestNavigationRoundTrip(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "b", "deep")
	if err := os.MkdirAll(child, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "a"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := save(filepath.Join(child, "file.txt"), 5); err != nil {
		t.Fatal(err)
	}
	entries, err := SummarizeDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	// Select the empty folder, which sorts after b, to check cursor reset.
	m := model{scanRoot: root, currentDir: root, list: entries, selected: 1}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)
	if got.currentDir != filepath.Join(root, "a") || got.selected != 0 || len(got.list) != 0 {
		t.Fatalf("enter empty folder: %+v", got)
	}
	if !strings.Contains(got.View().Content, "Total: 0") {
		t.Fatal("empty folder must display total 0")
	}
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	got = updated.(model)
	if got.currentDir != root || got.selected != 0 || !slices.Equal(got.list, entries) {
		t.Fatalf("return from empty folder: %+v", got)
	}
	for _, want := range []string{filepath.Join(root, "b"), child} {
		updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		got = updated.(model)
		if got.currentDir != want || got.selected != 0 || !strings.Contains(got.View().Content, "Total: 5") {
			t.Fatalf("enter %s: %+v", want, got)
		}
	}
	for _, want := range []string{filepath.Join(root, "b"), root} {
		updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
		got = updated.(model)
		if got.currentDir != want || got.selected != 0 {
			t.Fatalf("backspace to %s: %+v", want, got)
		}
	}
}

func TestNavigationRootBoundary(t *testing.T) {
	t.Chdir(t.TempDir())
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	m := model{scanRoot: root, currentDir: root}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	if got := updated.(model); !reflect.DeepEqual(got, m) {
		t.Fatalf("backspace changed the original root: %+v", got)
	}
}

func TestNavigationFailureAndRecovery(t *testing.T) {
	for _, key := range []rune{tea.KeyEnter, tea.KeyBackspace} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			root := t.TempDir()
			child := filepath.Join(root, "child")
			if err := os.Mkdir(child, 0o700); err != nil {
				t.Fatal(err)
			}
			m := model{scanRoot: root, currentDir: root, selected: 1,
				list: []Entry{{name: "file.txt", kind: "file", sizeBytes: 9},
					{name: "child", kind: "folder"}}}
			missing := child
			if key == tea.KeyBackspace {
				m.currentDir = filepath.Join(child, "deep")
			}
			if err := os.Remove(missing); err != nil {
				t.Fatal(err)
			}
			updated, _ := m.Update(tea.KeyPressMsg{Code: key})
			got := updated.(model)
			if got.browseError == nil {
				t.Fatal("expected a navigation error")
			}
			if got.currentDir != m.currentDir || got.selected != m.selected || !slices.Equal(got.list, m.list) {
				t.Fatalf("failed navigation changed current state: %+v", got)
			}
			view := got.View().Content
			if !strings.Contains(view, "Error:") || !strings.Contains(view, "file.txt") || !strings.Contains(view, "Total: 9 bytes") || !strings.Contains(view, m.currentDir) {
				t.Fatalf("error must appear alongside current view: %s", view)
			}
			if err := os.Mkdir(missing, 0o700); err != nil {
				t.Fatal(err)
			}
			updated, _ = got.Update(tea.KeyPressMsg{Code: key})
			got = updated.(model)
			if got.browseError != nil || got.currentDir != child || got.selected != 0 || len(got.list) != 0 {
				t.Fatalf("successful recovery did not replace state and clear error: %+v", got)
			}
		})
	}
}
