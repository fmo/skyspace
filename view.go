package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m model) View() tea.View {
	var view strings.Builder
	fmt.Fprintf(&view, "SkySpace\nDirectory: %s\n\n", m.nav)
	if m.error != nil {
		fmt.Fprintf(&view, "Error: %v\n\n", m.error)
	}
	var total int64
	nameWidth, kindWidth, sizeWidth := 24, 6, len("Bytes")
	for _, entry := range m.list {
		nameWidth = max(nameWidth, lipgloss.Width(entry.entityName))
		kindWidth = max(kindWidth, lipgloss.Width(entry.entityType))
		sizeWidth = max(sizeWidth, len(strconv.FormatInt(entry.size, 10)))
	}
	if len(m.list) > 0 {
		fmt.Fprintf(&view, "  %s  %s  %*s\n", padColumn("Name", nameWidth), padColumn("Type", kindWidth), sizeWidth, "Bytes")
		fmt.Fprintf(&view, "  %s\n", strings.Repeat("─", nameWidth+kindWidth+sizeWidth+4))
	}
	for index, entity := range m.list {
		total += entity.size
		marker := " "
		if index == m.selected {
			marker = ">"
		}
		fmt.Fprintf(&view, "%s %s  %s  %*d\n", marker, padColumn(entity.entityName, nameWidth), padColumn(entity.entityType, kindWidth), sizeWidth, entity.size)
	}
	if len(m.list) == 0 {
		view.WriteString("No files or folders to display\n")
	}
	fmt.Fprintf(&view, "\nTotal: %d bytes\n\n", total)

	if m.state == savePrompt {
		fmt.Fprintf(&view, "Save snapshot\nRelative paths start at: %s\n%s\n", m.outputBaseDir, m.pathInput.View())
		if m.saveError != nil {
			fmt.Fprintf(&view, "Error: %v\n", m.saveError)
		}
		view.WriteString("Enter save • Esc cancel • Ctrl+C quit\n")
	} else {
		if m.saveStatus != "" {
			fmt.Fprintf(&view, "%s\n\n", m.saveStatus)
		}
		view.WriteString("↑/↓ select • Enter open • Backspace parent • s save snapshot • q/Ctrl+C quit\n")
	}

	return tea.NewView(view.String())
}

// padColumn uses terminal display width so Unicode names align with other rows.
func padColumn(value string, width int) string {
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}
