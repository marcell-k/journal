package tui

import (
	"fmt"
	"strings"

	"github.com/marcell-k/journal-tui/internal/util"

	tea "github.com/charmbracelet/bubbletea"
)

// ---------- goals tab: key actions ----------

func (m tuiModel) goalsNew() (tea.Model, tea.Cmd) {
	w := m.currentGoalWeek()
	if w == nil {
		return m, nil
	}
	dayPrefill := ""
	if m.goalCurDay >= 0 {
		dayPrefill = w.days[m.goalCurDay].name
	}
	m.mode = modeForm
	m.formPurpose = "goal_add"
	m.f = newForm("New goal", goalAddFieldLabels, []string{"", dayPrefill})
	m.f.ctxLabel = w.weekStart
	return m, nil
}

func (m tuiModel) goalsUpdate() (tea.Model, tea.Cmd) {
	w := m.currentGoalWeek()
	if w == nil || m.goalCurDay < 0 || m.goalCurGoal < 0 {
		return m, nil
	}
	g := w.days[m.goalCurDay].goals[m.goalCurGoal]
	m.mode = modeForm
	m.formPurpose = "goal_edit"
	m.f = newForm(fmt.Sprintf("Editing goal #%d", g.num), goalEditFieldLabels, []string{g.goal})
	m.f.ctxID = g.id
	return m, nil
}

func (m tuiModel) goalsDelete() (tea.Model, tea.Cmd) {
	w := m.currentGoalWeek()
	if w == nil || m.goalCurDay < 0 || m.goalCurGoal < 0 {
		return m, nil
	}
	g := w.days[m.goalCurDay].goals[m.goalCurGoal]
	m.mode = modeConfirm
	m.pendingDelete = pendingDelete{kind: "goal", id: g.id, label: fmt.Sprintf("goal #%d (%s)", g.num, g.goal)}
	return m, nil
}

func (m tuiModel) goalsEnter(isEnter bool) (tea.Model, tea.Cmd) {
	if m.goalCurDay == -1 {
		if isEnter {
			if m.goalWeekExpanded == m.goalCurWeek {
				m.goalWeekExpanded = -1
			} else {
				m.goalWeekExpanded = m.goalCurWeek
			}
		}
		return m, nil
	}
	w := m.currentGoalWeek()
	if w == nil || m.goalCurGoal < 0 {
		return m, nil
	}
	g := &w.days[m.goalCurDay].goals[m.goalCurGoal]
	newDone := !g.done
	if err := tuiStore.SetGoalDone(int64(g.id), newDone); err != nil {
		m.err = err
	} else {
		g.done = newDone
		m.err = nil
	}
	return m, nil
}

func (m *tuiModel) moveGoal(delta int) {
	w := m.currentGoalWeek()
	if w == nil || m.goalCurDay < 0 || m.goalCurGoal < 0 {
		return
	}
	goals := w.days[m.goalCurDay].goals
	i, j := m.goalCurGoal, m.goalCurGoal+delta
	if j < 0 || j >= len(goals) {
		return
	}
	g1, g2 := goals[i], goals[j]

	if err := tuiStore.SwapGoalOrder(int64(g1.id), int64(g1.order), int64(g2.id), int64(g2.order)); err != nil {
		m.err = err
		return
	}
	if m.reloadAfter() != nil {
		return
	}
	m.goalCurGoal = j
}

// ---------- goal form submit handlers ----------

func (m tuiModel) submitGoalAdd() (tea.Model, tea.Cmd) {
	text := m.formValue(0)
	dayRaw := m.formValue(1)

	if text == "" {
		return m.rejectForm("Goal text can't be blank.")
	}

	weekStart := m.f.ctxLabel
	if weekStart == "" {
		weekStart = util.CurrentWeekStart()
	}

	day := "Mon"
	if weekStart == util.CurrentWeekStart() {
		day = util.Now().Format("Mon")
	}
	if dayRaw != "" {
		canonical, ok := util.ValidDays[strings.ToLower(dayRaw)]
		if !ok {
			return m.rejectForm("Day must be one of: mon tue wed thu fri sat sun.")
		}
		day = canonical
	}

	if _, err := tuiStore.AddGoal(weekStart, day, text); err != nil {
		return m.failForm(err)
	}
	return m.finishForm(fmt.Sprintf("Goal added for %s.", day))
}

func (m tuiModel) submitGoalEdit() (tea.Model, tea.Cmd) {
	text := m.formValue(0)
	if text == "" {
		return m.rejectForm("Goal text can't be blank.")
	}

	if err := tuiStore.EditGoal(int64(m.f.ctxID), text); err != nil {
		return m.failForm(err)
	}
	return m.finishForm("Goal updated.")
}
