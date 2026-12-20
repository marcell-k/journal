package tui

import (
	"fmt"
	"strconv"

	"github.com/marcell-k/journal-tui/internal/store"
	"github.com/marcell-k/journal-tui/internal/util"

	tea "github.com/charmbracelet/bubbletea"
)

const noProjectsMsg = "No projects yet — switch to the Projects tab and press n to add one."

// recentOutcomeLimit caps how many past outcomes the Outcome field cycles.
const recentOutcomeLimit = 5

// ---------- blocks tab: key actions ----------

func (m tuiModel) blocksNew() (tea.Model, tea.Cmd) {
	if m.reloadAfter() != nil {
		return m, nil
	}
	if len(m.projects) == 0 {
		m.status = noProjectsMsg
		return m, nil
	}
	m.mode = modeStartProj
	m.formPurpose = "block_start"
	m.projectCur = 0
	return m, nil
}

func (m tuiModel) blocksLogShallow() (tea.Model, tea.Cmd) {
	if m.tab != tabBlocks {
		return m, nil
	}
	if m.reloadAfter() != nil {
		return m, nil
	}
	if len(m.projects) == 0 {
		m.status = noProjectsMsg
		return m, nil
	}
	m.mode = modeStartProj
	m.formPurpose = "block_log"
	m.projectCur = 0
	return m, nil
}

func (m tuiModel) blocksUpdate() (tea.Model, tea.Cmd) {
	if len(m.blocks) == 0 {
		return m, nil
	}
	b := m.blocks[m.blockCur]
	d, err := loadBlockDetail(b.id)
	if err != nil {
		m.err = err
		return m, nil
	}
	hoursStr := blockHoursString(d)
	m.mode = modeForm
	if d.blockType == "shallow" {
		m.formPurpose = "block_update_shallow"
		m.f = newForm(fmt.Sprintf("Updating shallow block #%d", b.blockNum), shallowUpdateFieldLabels, []string{
			valOrEmpty(d.outcome), valOrEmpty(d.doneNotes), hoursStr,
		})
	} else {
		m.formPurpose = "block_update"
		m.f = newForm(fmt.Sprintf("Updating block #%d", b.blockNum), blockUpdateFieldLabels, []string{
			valOrEmpty(d.outcome), valOrEmpty(d.contextReload),
			valOrEmpty(d.deliverable), valOrEmpty(d.doneNotes), valOrEmpty(d.notDoneNotes),
			valOrEmpty(d.filesLinks), hoursStr, valOrEmpty(d.notes),
		})
		m.f.field = 2
	}
	m.f.ctxID = b.id
	m.f.ctxClosed = d.closedAt != nil
	m.f.ctxHours = hoursStr
	return m, nil
}

func (m tuiModel) blocksFilter() (tea.Model, tea.Cmd) {
	if m.tab != tabBlocks {
		return m, nil
	}
	m.blockFilter = nextProjectFilter(m.blockFilter, m.projects)
	if m.reloadAfter() != nil {
		return m, nil
	}
	m.blockCur = 0
	if m.blockFilter == "" {
		m.status = "Filter: all projects"
	} else {
		m.status = "Filter: " + m.blockFilter
	}
	return m, nil
}

func (m tuiModel) blocksAppendNote() (tea.Model, tea.Cmd) {
	if m.tab != tabBlocks || len(m.blocks) == 0 {
		return m, nil
	}
	b := m.blocks[m.blockCur]
	m.mode = modeForm
	m.formPurpose = "block_append_note"
	m.f = newForm(fmt.Sprintf("Append note — block #%d", b.blockNum), appendNoteFieldLabels, nil)
	m.f.ctxID = b.id
	return m, nil
}

func (m tuiModel) blocksDelete() (tea.Model, tea.Cmd) {
	if len(m.blocks) == 0 {
		return m, nil
	}
	b := m.blocks[m.blockCur]
	m.mode = modeConfirm
	m.pendingDelete = pendingDelete{kind: "block", id: b.id, label: fmt.Sprintf("block #%d (%s)", b.blockNum, b.outcome)}
	return m, nil
}

func (m tuiModel) blocksClose() (tea.Model, tea.Cmd) {
	if m.tab != tabBlocks || len(m.blocks) == 0 {
		return m, nil
	}
	b := m.blocks[m.blockCur]
	m.mode = modeForm
	m.formPurpose = "block_close"
	m.f = newForm(fmt.Sprintf("Closing block #%d — %s", b.blockNum, b.outcome), closeFieldLabels, nil)
	m.f.ctxID = b.id
	return m, nil
}

func (m tuiModel) blocksEnter() (tea.Model, tea.Cmd) {
	if len(m.blocks) == 0 {
		return m, nil
	}
	blk := m.blocks[m.blockCur]
	detail, err := loadBlockDetail(blk.id)
	if err != nil {
		m.err = err
		return m, nil
	}
	m.err = nil
	m.blockDetail = detail
	m.mode = modeBlockDetail
	return m, nil
}

// ---------- block mode handlers ----------

func (m tuiModel) updateStartProject(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeBrowse
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "up", "k":
		m.projectCur = wrapIndex(m.projectCur, len(m.projects), -1)
		return m, nil
	case "down", "j":
		m.projectCur = wrapIndex(m.projectCur, len(m.projects), 1)
		return m, nil
	case "enter":
		if len(m.projects) == 0 {
			m.mode = modeBrowse
			return m, nil
		}
		p := m.projects[m.projectCur]
		m.mode = modeForm
		if m.formPurpose == "block_log" {
			m.f = newForm(fmt.Sprintf("Log shallow work — %s", p.name), blockLogFieldLabels, nil)
		} else {
			m.formPurpose = "block_start"
			m.f = newForm(fmt.Sprintf("New block — %s", p.name), blockStartFieldLabels, nil)
			m.f.hints = make([]string, len(blockStartFieldLabels))
			m.f.hints[0] = previousBlockHint(p.id)
		}
		m.f.ctxID = p.id
		if outcomes, err := tuiStore.RecentOutcomes(int64(p.id), recentOutcomeLimit); err != nil {
			m.err = err
		} else {
			m.f.suggestions = outcomes
		}
		return m, nil
	}
	return m, nil
}

func (m tuiModel) updateBlockDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "enter", "q":
		m.mode = modeBrowse
		return m, nil
	}
	return m, nil
}

// ---------- block form submit handlers ----------

func (m tuiModel) submitBlockStart() (tea.Model, tea.Cmd) {
	outcome := m.formValue(0)
	contextReload := m.formValue(1)
	if outcome == "" {
		return m.rejectForm("Fields are required.")
	}
	if m.openBlock != nil {
		return m.rejectForm("A block is already open — close it first.")
	}

	_, nextNum, err := tuiStore.StartBlock(int64(m.f.ctxID), outcome, contextReload, util.Now())
	if err != nil {
		return m.failForm(err)
	}

	m.mode = modeBrowse
	m.status = fmt.Sprintf("Block #%d started.", nextNum)
	if m.reloadAfter() == nil {
		m.blockCur = 0
	}
	return m, nil
}

func (m tuiModel) submitBlockUpdateShallow() (tea.Model, tea.Cmd) {
	outcome := m.formValue(0)
	description := m.formValue(1)
	hoursRaw := m.formValue(2)
	if outcome == "" {
		return m.rejectForm("Outcome can't be blank.")
	}

	hours, hoursChanged, err := parseBlockHours(hoursRaw, m.f.ctxHours, m.f.ctxClosed)
	if err != nil {
		return m.rejectForm(err.Error())
	}

	var hoursPtr *float64
	if hoursChanged {
		hoursPtr = &hours
	}
	if err := tuiStore.UpdateShallowBlock(int64(m.f.ctxID), outcome, description, hoursPtr); err != nil {
		return m.failForm(err)
	}
	return m.finishForm("Shallow block updated.")
}

func (m tuiModel) submitBlockLog() (tea.Model, tea.Cmd) {
	outcome := m.formValue(0)
	description := m.formValue(1)
	hoursRaw := m.formValue(2)

	if outcome == "" {
		return m.rejectForm("Outcome can't be blank.")
	}
	hours, err := strconv.ParseFloat(hoursRaw, 64)
	if err != nil || hours <= 0 || hours > 24 {
		return m.rejectForm("Hours must be a number 0-24.")
	}

	_, nextNum, err := tuiStore.LogShallowBlock(int64(m.f.ctxID), outcome, description, hours, util.Now())
	if err != nil {
		return m.failForm(err)
	}

	m.mode = modeBrowse
	m.status = fmt.Sprintf("Shallow block #%d logged (%.1fh).", nextNum, hours)
	if m.reloadAfter() == nil {
		m.blockCur = 0
	}
	return m, nil
}

func (m tuiModel) submitBlockUpdate() (tea.Model, tea.Cmd) {
	outcome := m.formValue(0)
	contextReload := m.formValue(1)
	deliverable := m.formValue(2)
	doneNotes := m.formValue(3)
	notDoneNotes := m.formValue(4)
	filesLinks := m.formValue(5)
	hoursRaw := m.formValue(6)
	note := m.formValue(7)

	if outcome == "" {
		return m.rejectForm("Outcome can't be blank.")
	}

	hours, hoursChanged, err := parseBlockHours(hoursRaw, m.f.ctxHours, m.f.ctxClosed)
	if err != nil {
		return m.rejectForm(err.Error())
	}

	id := int64(m.f.ctxID)
	err = tuiStore.UpdateBlockFields(id, store.BlockUpdate{
		Outcome:       &outcome,
		ContextReload: &contextReload,
		Deliverable:   &deliverable,
		DoneNotes:     &doneNotes,
		NotDoneNotes:  &notDoneNotes,
		FilesLinks:    &filesLinks,
		Notes:         &note,
	})
	if err == nil && hoursChanged {
		err = tuiStore.SetBlockHours(id, hours)
	}
	if err != nil {
		return m.failForm(err)
	}
	return m.finishForm("Block updated.")
}

func (m tuiModel) submitBlockClose() (tea.Model, tea.Cmd) {
	done := m.formValue(0)
	notDone := m.formValue(1)
	nextStep := m.formValue(2)
	filesLinks := m.formValue(3)
	focusRaw := m.formValue(4)
	tweak := m.formValue(5)

	focus, err := strconv.ParseFloat(focusRaw, 64)
	if err != nil || focus < 1 || focus > 10 {
		return m.rejectForm("Focus quality must be a number 1-10.")
	}

	err = tuiStore.CloseBlock(int64(m.f.ctxID), store.CloseBlockInput{
		DoneNotes:    done,
		NotDoneNotes: notDone,
		NextStep:     nextStep,
		FilesLinks:   filesLinks,
		Focus:        focus,
		Tweak:        tweak,
	})
	if err != nil {
		return m.failForm(err)
	}
	return m.finishForm("Block closed.")
}

func (m tuiModel) submitBlockAppendNote() (tea.Model, tea.Cmd) {
	note := m.formValue(0)
	if note == "" {
		return m.rejectForm("Note can't be blank.")
	}
	err := tuiStore.AppendBlockFields(int64(m.f.ctxID), store.BlockAppend{Notes: note})
	if err != nil {
		return m.failForm(err)
	}
	return m.finishForm("Note appended.")
}
