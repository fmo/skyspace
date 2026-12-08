package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type viewState int

const (
	browsing viewState = iota
	comparing
)

type model struct {
	snapshotDir       string
	state             viewState
	saveError         error
	saveMessage       string
	scanRoot          string
	currentDir        string
	list              []Entry
	browseError       error
	selected          int
	compareError      error
	compareMessage    string
	changes           []fileChange
	comparisonPath    string
	comparisonSavedAt time.Time
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if key.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.state == comparing {
			switch key.String() {
			case "esc":
				m.closeComparePrompt()
				m.changes = nil
				m.comparisonPath = ""
				m.comparisonSavedAt = time.Time{}
			case "q":
				return m, tea.Quit
			}
			return m, nil
		}
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "s":
			m.saveMessage = ""
			m.saveError = nil
			m.submitSnapshot()
			m.state = browsing
			return m, nil
		case "down":
			if m.selected < len(m.list)-1 {
				m.selected++
			}
		case "c":
			m.compareMessage = ""
			m.compareError = nil
			m.state = comparing
			m.compare()
			return m, nil
		case "backspace":
			if m.scanRoot == m.currentDir {
				return m, nil
			}
			m.navigate(filepath.Dir(m.currentDir))
			return m, nil
		case "enter":
			if len(m.list) == 0 {
				return m, nil
			}
			selected := m.list[m.selected]
			if selected.kind != "folder" {
				return m, nil
			}
			m.navigate(filepath.Join(m.currentDir, selected.name))
			return m, nil
		case "up":
			if m.selected > 0 {
				m.selected--
			}
		}
	}

	return m, nil
}

func (m *model) closeComparePrompt() {
	m.state = browsing
	m.compareError = nil
}

func (m *model) compare() {
	snapshotPath := m.snapshotDir
	if strings.TrimSpace(snapshotPath) == "" {
		m.compareError = fmt.Errorf("enter a snapshot path")
		return
	}
	snapshotPath = filepath.Clean(snapshotPath)
	ss, err := getSnapshot(snapshotPath, m.scanRoot)
	if err != nil {
		m.compareError = fmt.Errorf("cant get the snapshot: %w", err)
		return
	}

	scanRoot, err := filepath.Abs(m.scanRoot)
	if err != nil {
		m.compareError = fmt.Errorf("cant resolve scan root: %w", err)
		return
	}
	if ss.Root != scanRoot {
		m.compareError = fmt.Errorf("snapshot root does not match scan root: want %s, got %s", scanRoot, ss.Root)
		return
	}
	files, err := CollectFiles(scanRoot, scanRoot)
	if err != nil {
		m.compareError = fmt.Errorf("cant collect snapshot: %w", err)
		return
	}

	m.changes = compareFiles(ss.Files, files)
	snapshotPath, err = getSnapshotFile(snapshotPath, scanRoot)
	if err != nil {
		m.compareError = fmt.Errorf("cant get snapshot file: %w", err)
	}
	m.comparisonPath = snapshotPath
	m.comparisonSavedAt = ss.ScannedAt
	m.compareError = nil
	m.state = comparing
}

func (m *model) submitSnapshot() {
	base := filepath.Base(m.scanRoot)
	if base == "" {
		m.saveError = fmt.Errorf("need the scan root")
		return
	}

	snapshotFile := fmt.Sprintf("%s-%s.json", base, time.Now().UTC().Format("20060102T150405Z"))

	outputPath := filepath.Join(m.snapshotDir, snapshotFile)
	if strings.TrimSpace(outputPath) == "" {
		m.saveError = fmt.Errorf("enter an output path")
		return
	}

	outputPath = filepath.Clean(outputPath)
	files, err := CollectFiles(m.scanRoot, m.scanRoot)
	if err != nil {
		m.saveError = fmt.Errorf("cant collect snapshot: %w", err)
		return
	}
	if err := saveSnapshot(outputPath, m.scanRoot, snapshot{
		Root: m.scanRoot, ScannedAt: time.Now().UTC(), Files: files,
	}); err != nil {
		m.saveError = err
		return
	}
	m.saveMessage = "Snapshot saved: " + outputPath
}

// navigate replaces the current directory only after it has been read successfully.
func (m *model) navigate(path string) {
	list, err := SummarizeDirectory(path)
	if err != nil {
		m.browseError = err
		return
	}
	m.currentDir = path
	m.list = list
	m.selected = 0
	m.browseError = nil
}
