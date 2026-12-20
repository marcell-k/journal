package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

const clampColWidth = 15

var outcomeColWidth = 25 // int(float64(clampColWidth) * 1.2)

func (m tuiModel) viewBlocks() string {
	var b strings.Builder
	if m.blockFilter != "" {
		b.WriteString(dimStyle.Render("filter: " + m.blockFilter + "  (f: next project)"))
		b.WriteString("\n")
	}

	if len(m.blocks) == 0 {
		b.WriteString(dimStyle.Render("No blocks logged this week."))
		return b.String()
	}

	t := newDataTable(
		fmt.Sprintf("  %-10s %2s", "Date", "#"),
		"Start", "Type", "Project", "Length", "Focus", "Outcome",
	).StyleFunc(func(row, col int) lipgloss.Style {
		if row == table.HeaderRow {
			switch col {
			case 2: // Type
				return tableHeaderStyle.Align(lipgloss.Center)
			case 4, 5: // Length, Focus
				return numericHeaderStyle()
			}
			return tableHeaderStyle
		}
		blk := m.blocks[row]
		selected := row == m.blockCur
		switch col {
		case 2: // Type
			if selected {
				return rowSelectedStyle.Align(lipgloss.Center)
			}
			return tableCellStyle.Align(lipgloss.Center)
		case 3: // Project
			if selected {
				return rowSelectedStyle
			}
			return projectStyle(blk.project).Padding(0, 1)
		case 4: // Length
			base := tableCellStyle
			if !blk.closed { // open block: green length replaces the Status column
				base = okStyle.Padding(0, 1)
			}
			return numericCellStyle(selected, base)
		case 5: // Focus
			base := tableCellStyle
			if blk.focus != nil {
				base = focusStyle(*blk.focus)
			}
			return numericCellStyle(selected, base)
		default:
			if selected {
				return rowSelectedStyle
			}
			return tableCellStyle
		}
	})

	for i, blk := range m.blocks {
		marker := " "
		if i == m.blockCur {
			marker = "▶"
		}
		// Show the date only on the first row of each day.
		d := util.DateOnly(blk.date)
		if i > 0 && util.DateOnly(m.blocks[i-1].date) == d {
			d = ""
		}
		dateNum := fmt.Sprintf("%s %-10s %2d", marker, d, blk.blockNum)
		focus := emptyCell
		if blk.focus != nil {
			focus = formatFocus(*blk.focus)
		}
		// Open blocks: compute the length now, so the 5s tick keeps it live.
		length := emptyOr(blk.length)
		if !blk.closed {
			length = util.FormatDurationHM(time.Since(blk.startedAt))
		}
		t.Row(
			dateNum,
			blk.startedAt.Format("15:04"),
			typeGlyph(blk.blockType),
			emptyOr(truncate(blk.project, clampColWidth)),
			emptyOr(truncate(length, clampColWidth)),
			truncate(focus, clampColWidth),
			emptyOr(truncate(blk.outcome, outcomeColWidth)),
		)
	}

	b.WriteString(t.Render())
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(m.blocksFooter()))
	b.WriteString("\n")
	return b.String()
}

// blocksFooter summarises the current week (respecting the project filter).
func (m tuiModel) blocksFooter() string {
	weekStart := util.CurrentWeekStart()
	var n, focusN int
	var deep, shallow time.Duration
	var focusSum float64
	for _, blk := range m.blocks {
		if util.DateOnly(blk.date) < weekStart {
			continue
		}
		n++
		d := blk.duration
		if !blk.closed {
			d = time.Since(blk.startedAt)
		}
		if blk.blockType == "shallow" {
			shallow += d
		} else {
			deep += d
		}
		if blk.focus != nil {
			focusSum += *blk.focus
			focusN++
		}
	}
	avg := emptyCell
	if focusN > 0 {
		avg = fmt.Sprintf("%.1f", focusSum/float64(focusN))
	}
	return fmt.Sprintf("this week: %d blocks  •  deep %s  •  shallow %s  •  avg focus %s",
		n, util.FormatDurationHM(deep), util.FormatDurationHM(shallow), avg)
}

func (m tuiModel) viewBlockDetail() string {
	d := m.blockDetail

	var b strings.Builder
	header := fmt.Sprintf("Block #%d (id=%d) — %s (%s)", d.blockNum, d.id, util.DateOnly(d.date), d.day)
	if d.closedAt != nil {
		closedTime := *d.closedAt
		if ct, err := util.ParseTimestamp(*d.closedAt); err == nil {
			closedTime = ct.In(util.DisplayLocation).Format(util.TimeLayout)
		}
		header += fmt.Sprintf(" — closed %s", closedTime)
	}
	b.WriteString(bannerStyle.Render(header))
	b.WriteString("\n")

	row := func(label, val string) {
		fmt.Fprintf(&b, "%-16s %s\n", label+":", emptyOr(val))
	}

	row("Project", d.project)
	row("Outcome", d.outcome)
	row("Context reload", d.contextReload)
	row("Deliverable", d.deliverable)
	row("Done", d.doneNotes)
	row("Not done", d.notDoneNotes)
	row("Next step", d.nextStep)
	row("Files/links", d.filesLinks)
	row("Note", d.notes)
	focus := emptyCell
	if d.focus != nil {
		focus = strconv.FormatFloat(*d.focus, 'f', 1, 64)
	}
	row("Focus quality", focus)
	row("Tweak", d.tweak)
	// One dim summary line: created → closed · duration
	created := d.createdAt
	var createdT time.Time
	createdOK := false
	if ct, err := util.ParseTimestamp(d.createdAt); err == nil {
		created = ct.In(util.DisplayLocation).Format(util.DateTimeLayout)
		createdT, createdOK = ct, true
	}
	line := created + " → open"
	if d.closedAt != nil {
		closed, dur := *d.closedAt, ""
		if ct2, err := util.ParseTimestamp(*d.closedAt); err == nil {
			closed = ct2.In(util.DisplayLocation).Format(util.TimeLayout)
			if createdOK {
				dur = " · " + util.FormatDuration(ct2.Sub(createdT))
			}
		}
		line = created + " → " + closed + dur
	}
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(line))
	b.WriteString("\n")

	return b.String()
}
