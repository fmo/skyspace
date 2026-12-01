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
	fmt.Fprintf(&view, "%s\n%s\n\n", titleStyle.Render("SkySpace"), pathStyle.Render("Directory: "+m.nav))
	if m.error != nil {
		fmt.Fprintf(&view, "%s\n\n", errorStyle.Render(fmt.Sprintf("Error: %v", m.error)))
	}
	var total int64
	nameWidth, kindWidth, sizeWidth := 24, 6, len("Bytes")
	for _, entry := range m.list {
		nameWidth = max(nameWidth, lipgloss.Width(entry.entityName))
		kindWidth = max(kindWidth, lipgloss.Width(entry.entityType))
		sizeWidth = max(sizeWidth, len(strconv.FormatInt(entry.size, 10)))
	}
	if len(m.list) > 0 {
		header := fmt.Sprintf("  %s  %s  %*s", padColumn("Name", nameWidth), padColumn("Type", kindWidth), sizeWidth, "Bytes")
		fmt.Fprintln(&view, mutedStyle.Render(header))
		fmt.Fprintln(&view, mutedStyle.Render("  "+strings.Repeat("─", nameWidth+kindWidth+sizeWidth+4)))
	}
	for index, entity := range m.list {
		total += entity.size
		marker := " "
		if index == m.selected {
			marker = ">"
		}
		row := fmt.Sprintf("%s %s  %s  %*d", marker, padColumn(entity.entityName, nameWidth), padColumn(entity.entityType, kindWidth), sizeWidth, entity.size)
		if index == m.selected {
			row = selectedStyle.Render(row)
		} else if entity.entityType == "folder" {
			row = folderStyle.Render(row)
		}
		fmt.Fprintln(&view, row)
	}
	if len(m.list) == 0 {
		fmt.Fprintln(&view, mutedStyle.Render("No files or folders to display"))
	}
	fmt.Fprintf(&view, "\n%s\n\n", totalStyle.Render(fmt.Sprintf("Total: %d bytes", total)))

	if m.state == savePrompt {
		fmt.Fprintf(&view, "%s\n%s\n%s\n", titleStyle.Render("Save snapshot"), mutedStyle.Render("Relative paths start at: "+m.outputBaseDir), m.pathInput.View())
		if m.saveError != nil {
			fmt.Fprintln(&view, errorStyle.Render(fmt.Sprintf("Error: %v", m.saveError)))
		}
		fmt.Fprintln(&view, mutedStyle.Render("Enter save • Esc cancel • Ctrl+C quit"))
	} else {
		if m.saveStatus != "" {
			fmt.Fprintf(&view, "%s\n\n", successStyle.Render(m.saveStatus))
		}
		fmt.Fprintln(&view, mutedStyle.Render("↑/↓ select • Enter open • Backspace parent • s save snapshot • q/Ctrl+C quit"))
	}

	return tea.NewView(view.String())
}

// padColumn uses terminal display width so Unicode names align with other rows.
func padColumn(value string, width int) string {
	return value + strings.Repeat(" ", max(0, width-lipgloss.Width(value)))
}
