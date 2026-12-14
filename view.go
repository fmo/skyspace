package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	if m.state == comparing {
		return m.compareView()
	}

	var view strings.Builder
	fmt.Fprintf(&view, "%s\n%s\n\n", titleStyle.Render("SkySpace"), pathStyle.Render("Directory: "+m.currentDir))
	if m.browseError != nil {
		fmt.Fprintf(&view, "%s\n\n", errorStyle.Render(fmt.Sprintf("Error: %v", m.browseError)))
	}
	var total int64
	nameWidth, kindWidth, sizeWidth := 24, 6, len("Bytes")
	for _, entry := range m.list {
		nameWidth = max(nameWidth, lipgloss.Width(entry.name))
		kindWidth = max(kindWidth, lipgloss.Width(entry.kind))
		sizeWidth = max(sizeWidth, len(strconv.FormatInt(entry.sizeBytes, 10)))
	}
	if len(m.list) > 0 {
		header := fmt.Sprintf("  %s  %s  %*s", padColumn("Name", nameWidth), padColumn("Type", kindWidth), sizeWidth, "Bytes")
		fmt.Fprintln(&view, mutedStyle.Render(header))
		fmt.Fprintln(&view, mutedStyle.Render("  "+strings.Repeat("─", nameWidth+kindWidth+sizeWidth+4)))
	}
	for index, entity := range m.list {
		total += entity.sizeBytes
		marker := " "
		if index == m.selected {
			marker = ">"
		}
		row := fmt.Sprintf("%s %s  %s  %*d", marker, padColumn(entity.name, nameWidth), padColumn(entity.kind, kindWidth), sizeWidth, entity.sizeBytes)
		if index == m.selected {
			row = selectedStyle.Render(row)
		} else if entity.kind == "folder" {
			row = folderStyle.Render(row)
		}
		fmt.Fprintln(&view, row)
	}
	if len(m.list) == 0 {
		fmt.Fprintln(&view, mutedStyle.Render("No files or folders to display"))
	}
	fmt.Fprintf(&view, "\n%s\n\n", totalStyle.Render(fmt.Sprintf("Total: %d bytes", total)))

	if m.compareError != nil {
		fmt.Fprintf(&view, "%s\n\n", errorStyle.Render(m.compareError.Error()))
	}
	if m.saveError != nil {
		fmt.Fprintf(&view, "%s\n\n", errorStyle.Render(m.saveError.Error()))
	}

	if m.saveMessage != "" {
		fmt.Fprintf(&view, "%s\n\n", successStyle.Render(m.saveMessage))
	}
	fmt.Fprintln(&view, mutedStyle.Render("↑/↓ select • Enter open • Backspace parent • s save • c compare • q/Ctrl+C quit"))

	return tea.NewView(view.String())
}

func (m model) compareView() tea.View {
	var view strings.Builder

	fmt.Fprintln(&view, titleStyle.Render("Changes since saved snapshot"))
	fmt.Fprintln(&view, pathStyle.Render("Root: "+m.scanRoot))
	fmt.Fprintln(&view, "Compared with: "+m.comparisonPath)
	fmt.Fprintf(&view, "Saved at: %s\n\n", m.comparisonSavedAt.UTC().Format("2006-01-02 15:04:05 UTC"))

	if len(m.changes) == 0 {
		fmt.Fprintln(&view, mutedStyle.Render("No changes since this snapshot."))
	} else {
		statusWidth, pathWidth, deltaWidth := 7, 24, len("Change (bytes)")
		for _, change := range m.changes {
			statusWidth = max(statusWidth, lipgloss.Width(string(change.Status)))
			pathWidth = max(pathWidth, lipgloss.Width(change.Path))
			deltaWidth = max(deltaWidth, len(formatDelta(change.Delta)))
		}
		header := fmt.Sprintf("%s  %s  %*s", padColumn("Status", statusWidth), padColumn("Path", pathWidth), deltaWidth, "Change (bytes)")
		fmt.Fprintln(&view, mutedStyle.Render(header))
		fmt.Fprintln(&view, mutedStyle.Render(strings.Repeat("─", statusWidth+pathWidth+deltaWidth+4)))
		for _, change := range m.changes {
			row := fmt.Sprintf("%s  %s  %*s", padColumn(string(change.Status), statusWidth), padColumn(change.Path, pathWidth), deltaWidth, formatDelta(change.Delta))
			switch change.Status {
			case changeAdded, changeGrown:
				row = successStyle.Render(row)
			case changeRemoved, changeShrunk:
				row = errorStyle.Render(row)
			}
			fmt.Fprintln(&view, row)
		}
	}
	fmt.Fprintln(&view, "\n"+mutedStyle.Render("Esc back to browsing • q/Ctrl+C quit"))

	return tea.NewView(view.String())
}

func formatDelta(delta int64) string {
	if delta > 0 {
		return "+" + strconv.FormatInt(delta, 10)
	}
	return strconv.FormatInt(delta, 10)
}

// padColumn uses terminal display width so Unicode names align with other rows.
func padColumn(value string, width int) string {
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}
