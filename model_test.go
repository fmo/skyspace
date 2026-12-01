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
		mainDir: dir,
		list:    result,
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
		mainDir: dir,
		list:    result,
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
		mainDir: dir,
		nav:     dir,
		list:    result,
	}

	if m.list[m.selected].entityName != "another" {
		t.Fatalf("sub directory should be selected, selected: %s", m.list[m.selected].entityName)
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	want := []Entry{{entityName: "b.txt", size: 3, entityType: "file"}}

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
		mainDir: dir,
		nav:     dir,
		list:    result,
	}

	if m.list[m.selected].entityName != "another" {
		t.Fatalf("sub directory should be selected, selected: %s", m.list[m.selected].entityName)
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.list[got.selected].entityName != "ab.txt" {
		t.Fatalf("expected name ab, got: %s", got.list[m.selected].entityName)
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
		mainDir: dir,
		nav:     dir,
		list:    result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.nav != filepath.Join(dir, "another") {
		t.Fatalf("got: %s, expected: %s", got.nav, filepath.Join(dir, "another"))
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	want := filepath.Join(dir, "another", "deep")

	if got.nav != want {
		t.Fatalf("got: %s, expected: %s", got.nav, want)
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
		mainDir: dir,
		nav:     dir,
		list:    result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.nav != filepath.Join(dir, "sub") {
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
		mainDir: dir,
		nav:     dir,
		list:    result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.list[got.selected].entityName != "b.txt" {
		t.Fatalf("expected: b.txt, got: %s", got.list[got.selected].entityName)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got = updated.(model)

	if got.nav != filepath.Join(dir, "another") {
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
		mainDir: dir,
		nav:     dir,
		list:    result,
	}

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)

	if got.list[got.selected].entityName != "a.txt" {
		t.Fatalf("expected: %v, got: %v", "a.txt", got.list[got.selected].entityName)
	}

	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})

	got = updated.(model)

	if got.list[got.selected].entityName != "deep" {
		t.Fatalf("expected: %v, got: %v", "deep", got.list[got.selected].entityName)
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
	m := model{mainDir: root, nav: root, list: entries, selected: 1}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got := updated.(model)
	if got.nav != filepath.Join(root, "a") || got.selected != 0 || len(got.list) != 0 {
		t.Fatalf("enter empty folder: %+v", got)
	}
	if !strings.Contains(got.View().Content, "Total: 0") {
		t.Fatal("empty folder must display total 0")
	}
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	got = updated.(model)
	if got.nav != root || got.selected != 0 || !slices.Equal(got.list, entries) {
		t.Fatalf("return from empty folder: %+v", got)
	}
	for _, want := range []string{filepath.Join(root, "b"), child} {
		updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		got = updated.(model)
		if got.nav != want || got.selected != 0 || !strings.Contains(got.View().Content, "Total: 5") {
			t.Fatalf("enter %s: %+v", want, got)
		}
	}
	for _, want := range []string{filepath.Join(root, "b"), root} {
		updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
		got = updated.(model)
		if got.nav != want || got.selected != 0 {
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
	m := model{mainDir: root, nav: root}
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
			m := model{mainDir: root, nav: root, selected: 1,
				list: []Entry{{entityName: "file.txt", entityType: "file", size: 9},
					{entityName: "child", entityType: "folder"}}}
			missing := child
			if key == tea.KeyBackspace {
				m.nav = filepath.Join(child, "deep")
			}
			if err := os.Remove(missing); err != nil {
				t.Fatal(err)
			}
			updated, _ := m.Update(tea.KeyPressMsg{Code: key})
			got := updated.(model)
			if got.error == nil {
				t.Fatal("expected a navigation error")
			}
			if got.nav != m.nav || got.selected != m.selected || !slices.Equal(got.list, m.list) {
				t.Fatalf("failed navigation changed current state: %+v", got)
			}
			view := got.View().Content
			if !strings.Contains(view, "Error:") || !strings.Contains(view, "file.txt") || !strings.Contains(view, "Total: 9 bytes") || !strings.Contains(view, m.nav) {
				t.Fatalf("error must appear alongside current view: %s", view)
			}
			if err := os.Mkdir(missing, 0o700); err != nil {
				t.Fatal(err)
			}
			updated, _ = got.Update(tea.KeyPressMsg{Code: key})
			got = updated.(model)
			if got.error != nil || got.nav != child || got.selected != 0 || len(got.list) != 0 {
				t.Fatalf("successful recovery did not replace state and clear error: %+v", got)
			}
		})
	}
}

func TestSavePromptState(t *testing.T) {
	m := model{mainDir: "/root", nav: "/root/sub", selected: 1,
		list: []Entry{{entityName: "a"}, {entityName: "b"}}}
	updated, _ := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	got := updated.(model)
	if got.state != savePrompt || !strings.Contains(got.View().Content, "Output path:") {
		t.Fatal("s should open the save prompt")
	}
	for _, key := range []rune{tea.KeyUp, tea.KeyDown, tea.KeyEnter, tea.KeyBackspace, 'q', 's'} {
		updated, _ := got.Update(tea.KeyPressMsg{Code: key})
		got = updated.(model)
		if got.state != savePrompt || got.nav != m.nav || got.selected != m.selected || !slices.Equal(got.list, m.list) {
			t.Fatalf("key %v triggered a browser action in the prompt: %+v", key, got)
		}
	}
	updated, _ = got.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got = updated.(model)
	if !reflect.DeepEqual(got, m) {
		t.Fatalf("cancel should restore browsing state: got %+v, want %+v", got, m)
	}
}

func TestSavePromptEditing(t *testing.T) {
	m := model{mainDir: "/root", nav: "/root/sub"}
	opened, _ := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m = opened.(model)
	for _, step := range []struct {
		key  tea.KeyPressMsg
		want string
	}{
		{tea.KeyPressMsg{Code: tea.KeyBackspace}, ""},
		{tea.KeyPressMsg{Text: "/tmp/"}, "/tmp/"},
		{tea.KeyPressMsg{Code: 'q', Text: "q"}, "/tmp/q"},
		{tea.KeyPressMsg{Code: 's', Text: "s"}, "/tmp/qs"},
		{tea.KeyPressMsg{Code: 'ş', Text: "ş"}, "/tmp/qsş"},
		{tea.KeyPressMsg{Code: tea.KeyBackspace}, "/tmp/qs"},
		{tea.KeyPressMsg{Text: " scan.json"}, "/tmp/qs scan.json"},
		{tea.KeyPressMsg{Code: tea.KeyDown}, "/tmp/qs scan.json"},
	} {
		updated, _ := m.Update(step.key)
		m = updated.(model)
		if m.state != savePrompt || m.pathInput.Value() != step.want || m.nav != "/root/sub" {
			t.Fatalf("key %+v: got path %q, want %q; model: %+v", step.key, m.pathInput.Value(), step.want, m)
		}
		if !strings.Contains(m.View().Content, "Output path:") {
			t.Fatal("prompt does not display the entered path")
		}
	}
	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got := updated.(model)
	if got.state != browsing || got.pathInput.Value() != "" || got.nav != m.nav {
		t.Fatalf("cancel did not clear input and preserve directory: %+v", got)
	}
}

func TestSavePromptCtrlC(t *testing.T) {
	opened, _ := (model{}).Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m := opened.(model)
	m.pathInput.SetValue("/tmp/snapshot.json")
	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("Ctrl+C should request quitting while editing")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("Ctrl+C should return the quit command")
	}
	if !reflect.DeepEqual(updated.(model), m) {
		t.Fatal("Ctrl+C should not edit the output path")
	}
}

func TestSavePromptPasteAndCursorEditing(t *testing.T) {
	opened, focus := (model{}).Update(tea.KeyPressMsg{Code: 's', Text: "s"})
	m := opened.(model)
	if focus == nil || !m.pathInput.Focused() {
		t.Fatal("opening the prompt should focus its text input")
	}
	if !strings.Contains(m.View().Content, "path/to/snapshot.json") {
		t.Fatal("empty prompt should display the placeholder path")
	}
	updated, _ := m.Update(tea.PasteMsg{Content: "/tmp/a.json"})
	m = updated.(model)
	for range len(".json") {
		updated, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
		m = updated.(model)
	}
	updated, _ = m.Update(tea.KeyPressMsg{Code: 'b', Text: "b"})
	m = updated.(model)
	if got := m.pathInput.Value(); got != "/tmp/ab.json" {
		t.Fatalf("paste and editing at cursor: got %q, want /tmp/ab.json", got)
	}
}
