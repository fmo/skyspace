package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type viewState int

const (
	browsing viewState = iota
	savePrompt
	comparePrompt
	comparing
)

type model struct {
	state             viewState
	pathInput         textinput.Model
	snapshotBaseDir   string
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
		if m.state == savePrompt && key.String() == "esc" {
			m.closeSavePrompt()
			return m, nil
		}
		if m.state == savePrompt && key.String() == "enter" {
			m.submitSnapshot()
			return m, nil
		}
		if m.state == comparePrompt && key.String() == "enter" {
			m.compare()
			return m, nil
		}
		if m.state == comparePrompt && key.String() == "esc" {
			m.closeComparePrompt()
			return m, nil
		}
	}
	if m.state == savePrompt || m.state == comparePrompt {
		var cmd tea.Cmd
		m.pathInput, cmd = m.pathInput.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q":
			return m, tea.Quit
		case "s":
			workingDir, err := os.Getwd()
			if err != nil {
				m.browseError = fmt.Errorf("cant resolve working directory: %w", err)
				return m, nil
			}
			m.snapshotBaseDir = workingDir
			m.saveMessage = ""
			m.saveError = nil
			m.state = savePrompt
			m.pathInput = textinput.New()
			m.pathInput.Prompt = "Output path: "
			m.pathInput.Placeholder = "/path/to/snapshot.json"
			m.pathInput.SetWidth(40)
			inputStyles := m.pathInput.Styles()
			inputStyles.Focused.Prompt = pathStyle
			inputStyles.Focused.Placeholder = mutedStyle
			m.pathInput.SetStyles(inputStyles)
			return m, m.pathInput.Focus()
		case "down":
			if m.selected < len(m.list)-1 {
				m.selected++
			}
		case "c":
			workingDir, err := os.Getwd()
			if err != nil {
				m.compareError = fmt.Errorf("cant resolve working directory: %w", err)
				return m, nil
			}
			m.snapshotBaseDir = workingDir
			m.compareMessage = ""
			m.compareError = nil
			m.state = comparePrompt
			m.pathInput = textinput.New()
			m.pathInput.Prompt = "Snapshot path: "
			m.pathInput.Placeholder = "/path/to/snapshot.json"
			m.pathInput.SetWidth(40)
			inputStyles := m.pathInput.Styles()
			inputStyles.Focused.Prompt = pathStyle
			inputStyles.Focused.Placeholder = mutedStyle
			m.pathInput.SetStyles(inputStyles)
			return m, m.pathInput.Focus()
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

func (m *model) closeSavePrompt() {
	m.state = browsing
	m.pathInput.Blur()
	m.pathInput = textinput.Model{}
	m.snapshotBaseDir = ""
	m.saveError = nil
}

func (m *model) closeComparePrompt() {
	m.state = browsing
	m.pathInput.Blur()
	m.pathInput = textinput.Model{}
	m.snapshotBaseDir = ""
	m.compareError = nil
}

func (m *model) compare() {
	snapshotPath := m.pathInput.Value()
	if strings.TrimSpace(snapshotPath) == "" {
		m.compareError = fmt.Errorf("enter a snapshot path")
		return
	}
	if !filepath.IsAbs(snapshotPath) {
		snapshotPath = filepath.Join(m.snapshotBaseDir, snapshotPath)
	}
	snapshotPath = filepath.Clean(snapshotPath)
	ss, err := getSnapshot(snapshotPath)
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
	m.comparisonPath = snapshotPath
	m.comparisonSavedAt = ss.ScannedAt
	m.compareError = nil
	m.pathInput.Blur()
	m.state = comparing
}

func (m *model) submitSnapshot() {
	outputPath := m.pathInput.Value()
	if strings.TrimSpace(outputPath) == "" {
		m.saveError = fmt.Errorf("enter an output path")
		return
	}
	if !filepath.IsAbs(outputPath) {
		outputPath = filepath.Join(m.snapshotBaseDir, outputPath)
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
	m.closeSavePrompt()
	m.saveMessage = "Snapshot saved: " + outputPath
}

// navigate replaces the current directory only after it has been read successfully.
func (m *model) navigate(path string) {
	entries, err := SummarizeDirectory(path)
	if err != nil {
		m.browseError = err
		return
	}
	m.currentDir = path
	m.list = entries
	m.selected = 0
	m.browseError = nil
}
