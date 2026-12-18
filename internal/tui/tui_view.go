package tui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/charmbracelet/lipgloss"
)

// Outer padding so rounded terminal corners don't clip content.
const (
	padX = 2 // columns left/right
	padY = 1 // rows top/bottom
)

var frameStyle = lipgloss.NewStyle().Padding(padY, padX)

func (m tuiModel) View() string {
	return frameStyle.Render(m.viewInner())
}

func (m tuiModel) viewInner() string {
	var b strings.Builder
	b.WriteString(m.headerBar())
	b.WriteString("\n")

	tabs := make([]string, tabCount)
	for i, name := range tabNames {
		if i == m.tab {
			tabs[i] = activeTabStyle.Render(name)
		} else {
			tabs[i] = inactiveTabStyle.Render(name)
		}
	}
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
	b.WriteString("\n\n")

	switch m.mode {
	case modeForm:
		b.WriteString(m.viewForm())
	case modeStartProj:
		b.WriteString(m.viewStartProject())
	case modeBlockDetail:
		b.WriteString(m.viewBlockDetail())
	case modeConfirm:
		b.WriteString(m.viewConfirmDelete())
	case modeHelp:
		b.WriteString(m.viewHelp())
	default:
		switch m.tab {
		case tabBlocks:
			b.WriteString(m.viewBlocks())
		case tabGoals:
			b.WriteString(m.viewGoals())
		case tabSleep:
			b.WriteString(m.viewSleep())
		case tabProjects:
			b.WriteString(m.viewProjects())
		case tabMetrics:
			b.WriteString(m.viewMetrics())
		}
	}

	body := b.String()

	var f strings.Builder
	if m.err != nil {
		f.WriteString(errStyle.Render("Error: " + m.err.Error()))
		f.WriteString("\n")
	}
	if m.status != "" {
		f.WriteString(okStyle.Render(m.status))
		f.WriteString("\n")
	}
	f.WriteString(dimStyle.Render(m.helpLine()))
	footer := f.String()

	// Pad so the footer lands on the last row
	pad := m.height - lipgloss.Height(body) - lipgloss.Height(footer) + 1
	if pad < 1 {
		pad = 1 // content taller than the window: keep one separator line
	}
	return body + strings.Repeat("\n", pad) + footer
}

const (
	headerProjectMax    = 18 // project name cap in the header
	progressBarMaxWidth = 24
)

var barPendingStyle = lipgloss.NewStyle().Foreground(colGold)

func (m tuiModel) headerBar() string {
	now := util.Now()

	if m.openBlock == nil {
		// The shortcuts only make sense on the Blocks tab.
		if m.tab == tabBlocks {
			return dimStyle.Render("○ no open block  ·  n: start deep  ·  s: log shallow")
		}
		return dimStyle.Render("○ no open block")
	}

	ob := m.openBlock
	elapsed := max(now.Sub(ob.startedAt), 0)
	planned := time.Duration(blockLenMins) * time.Minute
	endsAt := ob.startedAt.Add(planned)
	remaining := endsAt.Sub(now)

	width := m.width
	if width <= 0 {
		width = 100
	}

	project := truncate(oneLine(ob.project), min(max(width/5, 8), headerProjectMax))
	head := typeGlyph(ob.blockType) + " " + fmt.Sprintf("#%d", ob.blockNum) + "  " +
		projectStyle(project).Bold(true).Render(project)

	var tail string
	if width >= 40 {
		if ob.blockType == "shallow" {
			// Shallow blocks have no planned length or end time.
			tail = "  " + dimStyle.Render(util.FormatDuration(elapsed))
		} else {
			meta := dimStyle.Render(fmt.Sprintf("%d/%dm", int(elapsed.Minutes()), blockLenMins))
			status := dimStyle.Render("ends " + endsAt.Format("15:04"))
			if remaining < 0 {
				status = errStyle.Render("over " + util.FormatDuration(remaining))
			}
			tail = "  " + meta + "  " + status
		}
	}

	// The outcome is the first thing to give up when the line gets tight.
	if width >= 72 {
		budget := min(width-lipgloss.Width(head)-lipgloss.Width(tail)-len("  ·  "), 20)
		if budget >= 8 {
			tail += "  ·  " + dimStyle.Render(truncate(oneLine(ob.outcome), budget))
		}
	}

	// Deep blocks have a planned length; shallow blocks don't.
	if ob.blockType != "shallow" && width >= 56 {
		barWidth := min(width-lipgloss.Width(head)-lipgloss.Width(tail)-2, progressBarMaxWidth)
		if barWidth >= 8 {
			head += "  " + progressBar(elapsed, planned, barWidth)
		}
	}

	return head + tail
}

// progressBar draws elapsed/planned as a filled bar with a dim track, using
// the same glyphs as the metrics charts.
func progressBar(elapsed, planned time.Duration, width int) string {
	st := okStyle
	switch {
	case elapsed > planned:
		st = errStyle
	case elapsed >= planned*3/4:
		st = barPendingStyle
	}
	return barTrack(float64(elapsed), float64(planned), width, st)
}

// oneLine collapses whitespace so multi-line fields fit on the header row.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func (m tuiModel) helpLine() string {
	switch m.mode {
	case modeForm:
		help := "tab/↓: next field  •  shift+tab/↑: prev field  •  enter (last field): save  •  esc: cancel"
		if m.f.notesField >= 0 && m.f.field == m.f.notesField {
			help = "tab/↓: next field  •  enter: new line  •  ctrl+s: save  •  esc: cancel"
		} else if m.f.waterField >= 0 && m.f.field == m.f.waterField {
			help += "  •  h/l: -0.5/+0.5 L"
		}
		return help
	case modeConfirm:
		return "y/enter: confirm delete  •  n/esc: cancel"
	case modeStartProj:
		return "↑↓/jk: move  •  enter: pick project  •  esc: cancel"
	case modeBlockDetail:
		return "esc/enter/q: back to list"
	case modeHelp:
		return "any key: close help  •  ctrl+c: quit"
	}
	switch m.tab {
	case tabBlocks:
		return "?: help  •  ctrl+n/b: switch section  •  ↑↓/jk: move  •  enter: view block  •  n: new  •  s: log shallow  •  u: update  •  c: close  •  d: delete  •  f: filter project  •  r: reload  •  q: quit"
	case tabGoals:
		return "?: help  •  ctrl+n/b: switch section  •  ↑↓/jk: move  •  ctrl+j/k: reorder  •  n: new  •  u: update  •  d: delete  •  enter/space: toggle done  •  r: reload  •  q: quit"
	case tabSleep:
		return "?: help  •  ctrl+n/b: switch section  •  ↑↓/jk: move  •  n: new  •  u: update  •  d: delete  •  r: reload  •  q: quit"
	case tabProjects:
		return "?: help  •  ctrl+n/b: switch section  •  ↑↓/jk: move  •  enter: edit project notes  •  n: new  •  u: rename  •  d: delete  •  r: reload  •  q: quit"
	default:
		return "?: help  •  ctrl+n/b: switch section  •  r: reload  •  q: quit"
	}
}

func focusStyle(n float64) lipgloss.Style {
	switch {
	case n <= 0:
		return tableCellStyle
	case n <= 3:
		return focusLowStyle
	case n <= 7:
		return focusMidStyle
	default:
		return focusHighStyle
	}
}

func formatFocus(f float64) string {
	if f == math.Trunc(f) {
		return strconv.Itoa(int(f))
	}
	return strconv.FormatFloat(f, 'f', 1, 64)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}
