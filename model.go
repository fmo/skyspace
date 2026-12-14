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
	scanRoot          string // Directory opened at startup. Saving and comparing always use this root.
	currentDir        string // Directory currently shown in the browser.
	snapshotDir       string // Directory where the snapshots are stored
	changes           []fileChange
	state             viewState
	saveError         error
	saveMessage       string
	list              []Entry
	browseError       error
	selected          int
	compareError      error
	compareMessage    string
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
			m.compareError = nil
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
	snapshotDir := m.snapshotDir
	if strings.TrimSpace(snapshotDir) == "" {
		m.compareError = fmt.Errorf("enter a snapshot path")
		return
	}
	snapshotDir = filepath.Clean(snapshotDir)
	scanRoot, err := filepath.Abs(m.scanRoot)
	if err != nil {
		m.compareError = fmt.Errorf("cant resolve scan root: %w", err)
		return
	}
	snapshot, snapshotPath, err := latestSnapshotForRoot(snapshotDir, scanRoot)
	if err != nil {
		m.compareError = err
		return
	}
	currentFiles, err := CollectFiles(scanRoot, scanRoot)
	if err != nil {
		m.compareError = fmt.Errorf("cant collect snapshot: %w", err)
		return
	}

	m.changes = compareFiles(snapshot.Files, currentFiles)
	m.comparisonPath = snapshotPath
	m.comparisonSavedAt = snapshot.ScannedAt
	m.compareError = nil
	m.state = comparing
}

func (m *model) submitSnapshot() {
	scanRootName := filepath.Base(m.scanRoot)
	if scanRootName == "" {
		m.saveError = fmt.Errorf("need the scan root")
		return
	}

	snapshotPath, err := nextSnapshotPath(m.snapshotDir, scanRootName)
	if err != nil {
		m.saveError = fmt.Errorf("cant create the file: %w", err)
		return
	}

	if strings.TrimSpace(snapshotPath) == "" {
		m.saveError = fmt.Errorf("enter an output path")
		return
	}

	snapshotPath = filepath.Clean(snapshotPath)
	files, err := CollectFiles(m.scanRoot, m.scanRoot)
	if err != nil {
		m.saveError = fmt.Errorf("cant collect snapshot: %w", err)
		return
	}
	if err := saveSnapshot(snapshotPath, m.scanRoot, snapshot{
		Root: m.scanRoot, ScannedAt: time.Now().UTC(), Files: files,
	}); err != nil {
		m.saveError = err
		return
	}
	m.saveMessage = "Snapshot saved: " + snapshotPath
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
