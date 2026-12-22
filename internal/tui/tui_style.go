package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// emptyCell is the shared placeholder for missing or optional values.
const emptyCell = "–"

// detailLabelWidth is the label column width shared by read-only detail views.
const detailLabelWidth = 16

// detailRow writes one "Label: value" line of a read-only detail view.
func detailRow(b *strings.Builder, label, val string) {
	fmt.Fprintf(b, "%-*s %s\n", detailLabelWidth, label+":", emptyOr(val))
}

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

var (
	subHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(colBlue)
	trendStyle     = lipgloss.NewStyle().Foreground(colBlue)

	mutedGoodStyle = lipgloss.NewStyle().Foreground(colSoftGreen)
	mutedMidStyle  = lipgloss.NewStyle().Foreground(colSoftGold)
	mutedBadStyle  = lipgloss.NewStyle().Foreground(colSoftRed)
)

func mutedFocus(n float64) lipgloss.Style {
	switch {
	case n <= 0:
		return dimStyle
	case n <= 3:
		return mutedBadStyle
	case n <= 7:
		return mutedMidStyle
	default:
		return mutedGoodStyle
	}
}

// barTrack draws a filled bar plus a dim track so the scale is visible.
func barTrack(value, top float64, width int, st lipgloss.Style) string {
	w := 0
	if top > 0 {
		w = int(math.Round(value / top * float64(width)))
	}
	w = min(max(w, 0), width)
	return st.Render(strings.Repeat("■", w)) + tableBorderStyle.Render(strings.Repeat("·", width-w))
}
