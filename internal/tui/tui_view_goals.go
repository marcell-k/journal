package tui

import (
	"fmt"
	"strings"
)

func (m tuiModel) viewGoals() string {
	var b strings.Builder

	if len(m.goalWeeks) == 0 {
		b.WriteString(dimStyle.Render("No goals yet — press n to add one."))
		return b.String()
	}

	todayIdx := todayDayIndex()

	for wi, w := range m.goalWeeks {
		arrow := "▸"
		if wi == m.goalWeekExpanded {
			arrow = "▾"
		}
		marker := "  "
		if wi == m.goalCurWeek && m.goalCurDay == -1 {
			marker = cursorStyle.Render("> ")
		}
		done, total := weekGoalStats(w)
		weekTitle := subHeaderStyle.Render(fmt.Sprintf("Week %s – %s  #%d", w.weekStart, w.weekEnd, w.num))
		fmt.Fprintf(&b, "%s%s %s   %s\n", marker, arrow, weekTitle, completionBar(done, total))

		if wi != m.goalWeekExpanded {
			continue
		}

		start := 0
		if wi == 0 {
			start = m.goalRevealFrom
		}
		for di := start; di < 7; di++ {
			day := w.days[di]
			dayMarker := "    "
			if wi == m.goalCurWeek && m.goalCurDay == di && m.goalCurGoal == -1 {
				dayMarker = cursorStyle.Render("  > ")
			}
			label := day.name
			if wi == 0 && di == todayIdx {
				label = okStyle.Render(day.name + " (today)")
			}
			b.WriteString(dayMarker)
			b.WriteString(label)
			b.WriteString("\n")

			if len(day.goals) == 0 {
				b.WriteString("        ")
				b.WriteString(dimStyle.Render("(no goals)"))
				b.WriteString("\n")
				continue
			}
			for gi, g := range day.goals {
				mark := " "
				if g.done {
					mark = "x"
				}
				goalMarker := "      "
				if wi == m.goalCurWeek && m.goalCurDay == di && m.goalCurGoal == gi {
					goalMarker = cursorStyle.Render("    > ")
				}
				fmt.Fprintf(&b, "%s[%s] %s\n", goalMarker, mark, g.goal)
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// weekGoalStats returns done/total goal counts for a week.
func weekGoalStats(w goalsWeek) (done, total int) {
	for _, d := range w.days {
		for _, g := range d.goals {
			total++
			if g.done {
				done++
			}
		}
	}
	return
}

const completionBarWidth = 5

func completionBar(done, total int) string {
	st := dimStyle
	if total > 0 {
		st = mutedMidStyle
		if done >= total {
			st = mutedGoodStyle
		}
	}
	bar := barTrack(float64(done), float64(total), completionBarWidth, st)
	return fmt.Sprintf("%s %d/%d done", bar, done, total)
}
