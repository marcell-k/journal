package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// emptyCell is the shared placeholder for missing or optional values.
const emptyCell = "–"

// emptyOr renders an empty or model-level "-" value as the shared placeholder.
func emptyOr(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || trimmed == "-" {
		return emptyCell
	}
	return s
}

// sectionHeader renders the "=== Section ===" style used above grouped content.
func sectionHeader(title string) string {
	return headerStyle.Render("=== " + title + " ===")
}

// newDataTable builds a table with the shared border and header treatment.
func newDataTable(headers ...string) *table.Table {
	return table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(tableBorderStyle).
		Headers(headers...)
}

// numericHeaderStyle aligns a table header with right-aligned numeric cells.
func numericHeaderStyle() lipgloss.Style {
	return tableHeaderStyle.Align(lipgloss.Right)
}

// numericCellStyle right-aligns a table cell, preserving row selection styling.
func numericCellStyle(selected bool, base lipgloss.Style) lipgloss.Style {
	if selected {
		return rowSelectedStyle.Align(lipgloss.Right)
	}
	return base.Align(lipgloss.Right)
}
