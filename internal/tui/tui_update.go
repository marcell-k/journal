package tui

import (
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

// ---------- tea.Model ----------

func (m tuiModel) Init() tea.Cmd { return tickEvery() }

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Reserve the outer frame padding so the layout still fits on screen.
		m.width = max(0, msg.Width-2*padX)
		m.height = max(0, msg.Height-2*padY)
		return m, nil
	case notesEditorMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.err = nil
			m.status = "Notes saved."
		}
		m.ncache.clear()
		return m, nil
	case noteFieldEditorMsg:
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		if msg.field >= 0 && msg.field < len(m.f.values) {
			m.f.values[msg.field] = normalizeNoteText(msg.text)
		}
		return m, nil
	case tickMsg:
		// No-op besides re-scheduling: View() reads util.Now() directly,
		// so simply causing a re-render every minute keeps the header live.
		return m, tickEvery()

	case tea.KeyMsg:
		m.status = ""
		switch m.mode {
		case modeForm:
			return m.updateFormMode(msg)
		case modeStartProj:
			return m.updateStartProject(msg)
		case modeBlockDetail, modeSleepDetail:
			return m.updateDetailMode(msg)
		case modeConfirm:
			return m.updateConfirmDelete(msg)
		case modeHelp:
			return m.updateHelpMode(msg)
		}
		return m.updateBrowse(msg)
	}
	return m, nil
}

// reloadAfter refreshes all data and records any error in the footer.
func (m *tuiModel) reloadAfter() error {
	if err := m.reload(); err != nil {
		m.err = err
		return err
	}
	m.err = nil
	return nil
}

func (m tuiModel) updateBrowse(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit

	case "?":
		m.mode = modeHelp
		return m, nil

	case "ctrl+n":
		m.tab = (m.tab + 1) % tabCount
		return m, nil
	case "ctrl+b":
		m.tab = (m.tab - 1 + tabCount) % tabCount
		return m, nil
	case "ctrl+j":
		if m.tab == tabGoals {
			m.moveGoal(1)
		}
		return m, nil
	case "ctrl+k":
		if m.tab == tabGoals {
			m.moveGoal(-1)
		}
		return m, nil
	case "1", "2", "3", "4", "5":
		n, _ := strconv.Atoi(msg.String())
		m.tab = n - 1
		return m, nil

	case "r":
		if m.reloadAfter() == nil {
			m.status = "Reloaded."
		}
		return m, nil

	case "up", "k":
		m.moveSelection(-1)
		return m, nil
	case "down", "j":
		m.moveSelection(1)
		return m, nil

	// n: create — same key, same meaning, on every tab.
	case "n":
		switch m.tab {
		case tabBlocks:
			return m.blocksNew()
		case tabGoals:
			return m.goalsNew()
		case tabSleep:
			return m.sleepNew()
		case tabProjects:
			return m.projectsNew()
		}
		return m, nil

	// s: log shallow work — retroactive, already-closed block. Blocks tab only.
	case "s":
		return m.blocksLogShallow()

	// u: update — same key, same meaning, on every tab.
	case "u":
		switch m.tab {
		case tabBlocks:
			return m.blocksUpdate()
		case tabGoals:
			return m.goalsUpdate()
		case tabSleep:
			return m.sleepUpdate()
		case tabProjects:
			return m.projectsUpdate()
		}
		return m, nil

	case "f":
		return m.blocksFilter()

	case "a":
		return m.blocksAppendNote()

	// d: delete — same key, same meaning, on every tab. Always confirms first.
	case "d":
		switch m.tab {
		case tabBlocks:
			return m.blocksDelete()
		case tabGoals:
			return m.goalsDelete()
		case tabSleep:
			return m.sleepDelete()
		case tabProjects:
			return m.projectsDelete()
		}
		return m, nil

	// c: close — distinct from "update"; only applies to an open block.
	case "c":
		return m.blocksClose()

	case "enter", " ":
		switch m.tab {
		case tabGoals:
			return m.goalsEnter(msg.String() == "enter")
		case tabBlocks:
			if msg.String() == "enter" {
				return m.blocksEnter()
			}
		case tabSleep:
			if msg.String() == "enter" {
				return m.sleepEnter()
			}
		case tabProjects:
			if msg.String() == "enter" {
				return m.projectsEnter()
			}
		}
	}
	return m, nil
}

// updateDetailMode handles keys shared by the read-only detail views.
func (m tuiModel) updateDetailMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "enter", "q":
		m.mode = modeBrowse
		return m, nil
	}
	return m, nil
}

func (m tuiModel) updateHelpMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	m.mode = modeBrowse
	return m, nil
}

// moveSelection moves the cursor in the active tab, wrapping at the ends.
func (m *tuiModel) moveSelection(delta int) {
	switch m.tab {
	case tabBlocks:
		m.blockCur = wrapIndex(m.blockCur, len(m.blocks), delta)
	case tabGoals:
		if delta < 0 {
			m.goalUp()
		} else {
			m.goalDown()
		}
	case tabSleep:
		m.sleepCur = wrapIndex(m.sleepCur, len(m.sleep), delta)
	case tabProjects:
		m.projectCur = wrapIndex(m.projectCur, len(m.projects), delta)
	}
}

func wrapIndex(i, n, delta int) int {
	if n <= 0 {
		return 0
	}
	i += delta
	if i < 0 {
		return n - 1
	}
	if i >= n {
		return 0
	}
	return i
}

func nextProjectFilter(cur string, projects []tuiProject) string {
	if cur == "" {
		if len(projects) == 0 {
			return ""
		}
		return projects[0].name
	}
	for i, p := range projects {
		if p.name == cur {
			if i+1 < len(projects) {
				return projects[i+1].name
			}
			return ""
		}
	}
	return ""
}
