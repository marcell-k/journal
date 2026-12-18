package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/charmbracelet/lipgloss"
	"github.com/guptarohit/asciigraph"
)

// ---------- metrics charts & view ----------

// toPlotSeries turns missing samples into NaN so the plot skips them.
func toPlotSeries(values []float64, has []bool) []float64 {
	out := make([]float64, len(values))
	for i, v := range values {
		if has[i] {
			out[i] = v
		} else {
			out[i] = math.NaN()
		}
	}
	return out
}

// stretchPlotSeries repeats each day perDay times so a single logged day still
// renders as a visible segment. asciigraph.Width would interpolate across the
// gaps instead, dropping any sample whose neighbours are missing.
func stretchPlotSeries(values []float64, has []bool, perDay int) []float64 {
	series := toPlotSeries(values, has)
	out := make([]float64, 0, len(series)*perDay)
	for _, v := range series {
		for range perDay {
			out = append(out, v)
		}
	}
	return out
}

// trendYLabel keeps both trend plots' Y-axis labels the same width so their
// day axes line up column for column.
func trendYLabel(v float64) string {
	return fmt.Sprintf("%4.1f", v)
}

// weekDayAxis prints one letter per day under a plot, today highlighted.
func weekDayAxis(graph string, numDays, perDay int) string {
	firstLine, _, _ := strings.Cut(graph, "\n")
	margin := 0
	// The axis glyph is ┤ normally, but ┼ when the line touches the axis.
	if i := strings.IndexAny(firstLine, "┤┼"); i >= 0 {
		margin = i + 1
	}
	letters := []string{"M", "T", "W", "T", "F", "S", "S"}
	today := numDays - 7 + todayDayIndex()
	sep := strings.Repeat(" ", perDay-1)

	var b strings.Builder
	b.WriteString(strings.Repeat(" ", margin))
	for i := 0; i < numDays; i++ {
		if i == today {
			b.WriteString(cursorStyle.Bold(true).Render(letters[i%7]))
		} else {
			b.WriteString(dimStyle.Render(letters[i%7]))
		}
		if i < numDays-1 {
			b.WriteString(sep)
		}
	}
	return b.String()
}

func trendPlot(title string, values []float64, has []bool, style lipgloss.Style, perDay int) string {
	var sum float64
	n := 0
	for i, v := range values {
		if has[i] {
			sum += v
			n++
		}
	}
	head := style.Bold(true).Render(title)
	if n == 0 {
		return head + "\n" + dimStyle.Render("no data yet")
	}
	head += dimStyle.Render(fmt.Sprintf("  avg %.1f", sum/float64(n)))

	graph := asciigraph.Plot(
		stretchPlotSeries(values, has, perDay),
		asciigraph.Height(5),
		asciigraph.Precision(1),
		asciigraph.YAxisValueFormatter(trendYLabel),
	)
	return head + "\n" + style.Render(graph) + "\n" + weekDayAxis(graph, len(values), perDay)
}

func (m tuiModel) blockPosSection() string {
	const slots = 5
	byNum := make(map[int]tuiBlockPosStat, len(m.blockPosStats))
	for _, s := range m.blockPosStats {
		byNum[s.num] = s
	}
	var b strings.Builder
	b.WriteString(subHeaderStyle.Render("By block #"))
	b.WriteString("\n")
	for n := 1; n <= slots; n++ {
		s, ok := byNum[n]
		avg, avgStr, st := 0.0, emptyCell, dimStyle
		if ok {
			avg = s.avg
			avgStr = fmt.Sprintf("%.1f", s.avg)
			st = mutedFocus(s.avg)
		}
		fmt.Fprintf(&b, "#%-3d %s %4s  %s\n", n,
			barTrack(avg, 10, 10, st), avgStr, dimStyle.Render(fmt.Sprintf("n=%d", s.count)))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m tuiModel) startTimeSection() string {
	var b strings.Builder
	b.WriteString(subHeaderStyle.Render("By start time"))
	b.WriteString("\n")
	for _, s := range m.startTimeStats {
		avg, avgStr, st := 0.0, emptyCell, dimStyle
		if s.count > 0 {
			avg = s.sum / float64(s.count)
			avgStr = fmt.Sprintf("%.1f", avg)
			st = mutedFocus(avg)
		}
		fmt.Fprintf(&b, "%s %s %4s  %s\n", s.label,
			barTrack(avg, 10, 10, st), avgStr, dimStyle.Render(fmt.Sprintf("n=%d", s.count)))
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m tuiModel) distSection() string {
	var b strings.Builder
	b.WriteString(subHeaderStyle.Render("Distribution"))
	b.WriteString("\n")
	labels := [5]string{"1-2 ", "3-4 ", "5-6 ", "7-8 ", "9-10"}
	mids := [5]float64{1.5, 3.5, 5.5, 7.5, 9.5}
	top := 0
	for _, c := range m.focusHist {
		top = max(top, c)
	}
	for i, c := range m.focusHist {
		fmt.Fprintf(&b, "%s %s %3d\n", labels[i],
			barTrack(float64(c), float64(top), 10, mutedFocus(mids[i])), c)
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m tuiModel) viewMetrics() string {
	c := m.mcache
	day := todayDayIndex()
	if c != nil && c.ok && c.width == m.width && c.day == day {
		return c.out
	}
	out := m.renderMetrics()
	if c != nil {
		c.width, c.day, c.out, c.ok = m.width, day, out, true
	}
	return out
}

func (m tuiModel) renderMetrics() string {
	var b strings.Builder

	// ----- weekly trend -----
	b.WriteString(sectionHeader("Weekly trend"))
	b.WriteString("\n")
	// Each plot is ~8 label columns + 2 columns per day. Side by side if it fits.
	sideBySide := m.width >= 2*(trendDaysToShow*2+8)+4
	perDay := 3
	if sideBySide {
		perDay = 2
	}
	sleepPlot := trendPlot("Sleep (hrs)", m.weeklyTrend.sleepHours, m.weeklyTrend.sleepHas, trendStyle, perDay)
	focusPlot := trendPlot("Focus (avg)", m.weeklyTrend.focusAvg, m.weeklyTrend.focusHas, trendStyle, perDay)
	if sideBySide {
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, sleepPlot, "    ", focusPlot))
	} else {
		b.WriteString(sleepPlot)
		b.WriteString("\n\n")
		b.WriteString(focusPlot)
	}
	b.WriteString("\n\n")

	// ----- blocks by project -----
	b.WriteString(sectionHeader("Blocks by project (this week)"))
	b.WriteString("\n")
	if len(m.metrics) == 0 {
		b.WriteString(dimStyle.Render("No blocks logged this week."))
		b.WriteString("\n")
	} else {
		top := 0
		for _, mt := range m.metrics {
			top = max(top, mt.count)
		}
		for _, mt := range m.metrics {
			ps := projectStyle(mt.project)
			fmt.Fprintf(&b, "  %s %s %s  avg focus %s\n",
				ps.Render(fmt.Sprintf("%-15s", mt.project)),
				barTrack(float64(mt.count), float64(top), 10, ps),
				dimStyle.Render(fmt.Sprintf("%2d", mt.count)),
				mutedFocus(mt.avgFocus).Render(fmt.Sprintf("%.1f", mt.avgFocus)))
		}
	}

	// ----- correlation -----
	b.WriteString("\n")
	b.WriteString(sectionHeader("Correlation (all-time, paired days)"))
	b.WriteString("\n")
	if m.correlation.pairedDays < 3 {
		b.WriteString(dimStyle.Render(fmt.Sprintf("Only %d paired days found. Need at least 3 (ideally 14+).\n", m.correlation.pairedDays)))
	} else {
		c := m.correlation
		gap := "    "
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,
			scatterPlot("sleep_hours", c.hours, c.focus, c.rHours), gap,
			scatterPlot("sleep_quality", c.quality, c.focus, c.rQuality), gap,
			scatterPlot("feel", c.feel, c.focus, c.rFeel),
		))
		b.WriteString("\n")
		b.WriteString(dimStyle.Render(fmt.Sprintf("y: avg focus per day  •  %d paired days", c.pairedDays)))
		b.WriteString("\n")
	}

	// ----- focus stats (three columns) -----
	b.WriteString("\n")
	totalBlocks := 0
	for _, s := range m.typeStats {
		totalBlocks += s.count
	}
	b.WriteString(sectionHeader(fmt.Sprintf("Focus (all-time, %d blocks)", totalBlocks)))
	b.WriteString("\n")
	b.WriteString(m.typeStatsLines())
	b.WriteString("\n")
	if m.focusN == 0 {
		b.WriteString(dimStyle.Render("No focus ratings yet.\n"))
		return b.String()
	}
	col := "      "
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top,
		m.blockPosSection(), col, m.startTimeSection(), col, m.distSection()))
	b.WriteString("\n\n")
	b.WriteString(mutedGoodStyle.Render(fmt.Sprintf("best %s %.1f", m.weekdayBest.day, m.weekdayBest.avg)))
	b.WriteString("  ")
	b.WriteString(mutedBadStyle.Render(fmt.Sprintf("worst %s %.1f", m.weekdayWorst.day, m.weekdayWorst.avg)))
	b.WriteString("\n")
	return b.String()
}

// typeStatsLines renders the all-time deep/shallow totals and focus stats.
func (m tuiModel) typeStatsLines() string {
	var b strings.Builder
	for _, s := range m.typeStats {
		name := fmt.Sprintf("%-7s", s.blockType)
		label := deepTypeStyle.Render(name)
		if s.blockType == "shallow" {
			label = shallowTypeStyle.Render(name)
		}
		focus := "no focus ratings"
		if s.focusN > 0 {
			focus = fmt.Sprintf("focus %.1f mean · %s median", s.focusMean, formatFocus(s.focusMed))
			if s.focusN > 1 {
				focus += fmt.Sprintf(" · σ%.1f", s.focusStd)
			}
		}
		fmt.Fprintf(&b, "%s %s %3d blocks  %9s   %s\n",
			typeGlyph(s.blockType), label, s.count, util.FormatDurationHM(s.total), dimStyle.Render(focus))
	}
	return b.String()
}

// ---- plot correlation using scatter ----
const (
	scatterW = 20
	scatterH = 8
)

func rColor(r float64) lipgloss.Color {
	switch abs := math.Abs(r); {
	case abs > 0.6:
		return colGreen
	case abs >= 0.3:
		return colGold
	default:
		return colMuted
	}
}

func dataBounds(v []float64) (lo, hi float64) {
	lo, hi = v[0], v[0]
	for _, x := range v {
		lo = min(lo, x)
		hi = max(hi, x)
	}
	if hi-lo < 1e-9 {
		lo -= 0.5
		hi += 0.5
	}
	return
}

// scatterPlot draws xs (horizontal) against ys (vertical) on a character grid.
// Cells with one point show •, cells with several show ●.
func scatterPlot(name string, xs, ys []float64, r float64) string {
	minX, maxX := dataBounds(xs)
	minY, maxY := dataBounds(ys)

	grid := make([][]int, scatterH)
	for i := range grid {
		grid[i] = make([]int, scatterW)
	}
	for i := range xs {
		col := int(math.Round((xs[i] - minX) / (maxX - minX) * float64(scatterW-1)))
		row := scatterH - 1 - int(math.Round((ys[i]-minY)/(maxY-minY)*float64(scatterH-1)))
		grid[row][col]++
	}

	pt := lipgloss.NewStyle().Foreground(rColor(r))
	var b strings.Builder
	const scatterIndent = 7
	title := fmt.Sprintf("%s  r=%5.2f", name, r)
	pad := max((scatterW-len(title))/2, 0)
	b.WriteString(strings.Repeat(" ", scatterIndent+pad))
	b.WriteString(pt.Bold(true).Render(title))
	b.WriteString("\n")
	for row := 0; row < scatterH; row++ {
		label := "     "
		switch row {
		case 0:
			label = fmt.Sprintf("%5.1f", maxY)
		case scatterH - 1:
			label = fmt.Sprintf("%5.1f", minY)
		}
		b.WriteString(dimStyle.Render(label + " │"))
		for col := 0; col < scatterW; col++ {
			switch n := grid[row][col]; {
			case n == 1:
				b.WriteString(pt.Render("•"))
			case n > 1:
				b.WriteString(pt.Render("●"))
			default:
				b.WriteString(" ")
			}
		}
		b.WriteString("\n")
	}
	b.WriteString(dimStyle.Render("      └" + strings.Repeat("─", scatterW)))
	b.WriteString("\n")
	lo, hi := fmt.Sprintf("%.1f", minX), fmt.Sprintf("%.1f", maxX)
	gap := max(scatterW-len(lo)-len(hi), 1)
	b.WriteString(dimStyle.Render("       " + lo + strings.Repeat(" ", gap) + hi))
	return b.String()
}
