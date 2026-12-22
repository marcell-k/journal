package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

const (
	sleepNoteColWidth = 22
	sleepWaterMax     = 3.5
	sleepWaterBarW    = 7 // each cell is 0.5 L
)

// waterBar renders a day's water intake as a mini histogram. Colors follow the
// Metrics distribution scale (red -> gold -> green); values above the 3.5 L
// scale fill the bar and get a blue up arrow instead of overflowing.
func waterBar(value float64) string {
	label := fmt.Sprintf("%.1f", value)
	if value > sleepWaterMax {
		label += " " + trendStyle.Render("↑")
	}
	st := mutedFocus(value / sleepWaterMax * 10)
	return barTrack(value, sleepWaterMax, sleepWaterBarW, st) + " " + label
}

func (m tuiModel) viewSleep() string {
	var b strings.Builder

	if len(m.sleep) == 0 {
		b.WriteString(dimStyle.Render("No checkins logged this week — press n to add one."))
		return b.String()
	}

	rows, curRow := m.sleepRows()

	t := newDataTable("  Date", "Sleep (h)", "Quality", "Feel", "Water (L)", "Notes").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				if col >= 1 && col <= 3 { // Sleep, Quality, Feel
					return numericHeaderStyle()
				}
				return tableHeaderStyle
			}
			s := rows[row]
			if s.missing {
				base := dimStyle.Padding(0, 1)
				if col >= 1 && col <= 3 { // Sleep, Quality, Feel
					return base.Align(lipgloss.Right)
				}
				return base
			}
			selected := row == curRow
			switch col {
			case 1: // Sleep
				return numericCellStyle(selected, tableCellStyle)
			case 2: // Quality
				return numericCellStyle(selected, focusStyle(s.quality))
			case 3: // Feel
				return numericCellStyle(selected, focusStyle(s.feel))
			case 4: // Water, already colored by the bar renderer
				return tableCellStyle
			default:
				if selected {
					return rowSelectedStyle
				}
				return tableCellStyle
			}
		})

	var sumHours, sumWater float64
	var sumQuality, sumFeel float64
	var waterN int
	for i, s := range rows {
		marker := " "
		if i == curRow {
			marker = "▶"
		}
		dateCell := fmt.Sprintf("%s %s %s", marker, s.date, s.weekday)
		if s.missing {
			t.Row(dateCell, emptyCell, emptyCell, emptyCell, emptyCell, emptyCell)
			continue
		}
		waterStr := emptyCell
		if s.hasWater {
			waterStr = waterBar(s.water)
			sumWater += s.water
			waterN++
		}
		notesStr := emptyCell
		if note := oneLine(s.notes); note != "" {
			notesStr = truncate(note, sleepNoteColWidth)
		}
		t.Row(
			dateCell,
			fmt.Sprintf("%.1f", s.hours),
			formatRating(s.quality),
			formatRating(s.feel),
			waterStr,
			notesStr,
		)

		sumHours += s.hours
		sumQuality += s.quality
		sumFeel += s.feel
	}
	n := float64(len(m.sleep))
	avgWaterStr := emptyCell
	if waterN > 0 {
		avgWaterStr = fmt.Sprintf("%.1fL", sumWater/float64(waterN))
	}
	b.WriteString(t.Render())
	b.WriteString("\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf(
		"avg sleep %.1fh  •  quality %.1f  •  feel %.1f  •  water %s  •  %d days (last %d weeks)",
		sumHours/n, sumQuality/n, sumFeel/n, avgWaterStr, len(m.sleep), weeksToShow,
	)))
	b.WriteString("\n")

	return b.String()
}

func (m tuiModel) viewSleepDetail() string {
	s := m.sleepDetail

	var b strings.Builder
	b.WriteString(bannerStyle.Render(fmt.Sprintf("Checkin — %s (%s)", s.date, s.weekday)))
	b.WriteString("\n")

	detailRow(&b, "Sleep", fmt.Sprintf("%.1f h", s.hours))
	detailRow(&b, "Quality", ratingStyle(s.quality).Render(formatRating(s.quality)))
	detailRow(&b, "Feel", ratingStyle(s.feel).Render(formatRating(s.feel)))
	water := emptyCell
	if s.hasWater {
		water = waterBar(s.water)
	}
	detailRow(&b, "Water", water)

	b.WriteString("\n")
	b.WriteString(subHeaderStyle.Render("Notes"))
	b.WriteString("\n")
	if note := strings.TrimSpace(s.notes); note == "" {
		b.WriteString(dimStyle.Render("No notes."))
		b.WriteString("\n")
	} else {
		for _, line := range wrapText(note, m.contentWidth()) {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}

	if s.createdAt != "" {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("logged " + util.FormatLocalTimestamp(s.createdAt, util.DateTimeLayout)))
		b.WriteString("\n")
	}

	return b.String()
}

func (m tuiModel) sleepRows() (rows []tuiSleep, curRow int) {
	const layout = "2006-01-02"
	now := util.Now()

	top := now.Format(layout)
	if len(m.sleep) > 0 && m.sleep[0].date > top {
		top = m.sleep[0].date // a check-in logged for a future day
	}
	bottom := util.MondayOf(now).AddDate(0, 0, -7*(weeksToShow-1)).Format(layout)

	logged := make(map[string]int, len(m.sleep))
	for i, s := range m.sleep {
		logged[s.date] = i
	}

	d, err := time.Parse(layout, top)
	if err != nil {
		return m.sleep, m.sleepCur
	}
	for ; d.Format(layout) >= bottom; d = d.AddDate(0, 0, -1) {
		ds := d.Format(layout)
		if i, ok := logged[ds]; ok {
			if i == m.sleepCur {
				curRow = len(rows)
			}
			rows = append(rows, m.sleep[i])
		} else {
			rows = append(rows, tuiSleep{date: ds, weekday: d.Format("Mon"), missing: true})
		}
	}
	return rows, curRow
}
