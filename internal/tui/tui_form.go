package tui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/marcell-k/journal-tui/internal/util"

	tea "github.com/charmbracelet/bubbletea"
)

// ---------- generic form ----------
type form struct {
	title  string
	labels []string
	values []string
	hints  []string // optional grey hint rendered under the matching field
	field  int
	errMsg string

	waterField int            // index of the Water (L) field; -1 when the form has none
	noteFields map[int]bool   // indices of multi-line note fields
	noteLabels map[int]string // label for each multi-line note field

	suggestions  []string // values cycled with ↑/↓ on suggestField, e.g. recent outcomes
	suggestField int      // index of the field that cycles suggestions; -1 when none
	suggestIdx   int      // current suggestion, -1 when none selected

	ctxID     int    // e.g. block id, goal id, project id being edited
	ctxLabel  string // e.g. the project's old name, for a friendly status message
	ctxClosed bool   // block is already closed, so hours can be edited
	ctxHours  string // pre-filled hours value, to detect a real change
}

func newForm(title string, labels []string, values []string) form {
	if values == nil {
		values = make([]string, len(labels))
	}
	f := form{
		title:        title,
		labels:       labels,
		values:       values,
		waterField:   -1,
		noteFields:   make(map[int]bool),
		noteLabels:   make(map[int]string),
		suggestField: -1,
		suggestIdx:   -1,
	}
	for i, label := range labels {
		switch label {
		case "Outcome":
			f.suggestField = i
		case "Water (L)":
			f.waterField = i
		}
		if isNoteFieldLabel(label) {
			f.noteFields[i] = true
			f.noteLabels[i] = label
		}
	}
	return f
}

// isNoteFieldLabel reports whether label is a free-form note rendered as a
// multi-line box, matching the wellness Notes field.
func isNoteFieldLabel(label string) bool {
	switch strings.ToLower(strings.TrimSpace(label)) {
	case "note", "notes", "next step", "tweak", "description":
		return true
	}
	return strings.Contains(strings.ToLower(label), "note")
}

func (f form) isNoteField(i int) bool {
	return f.noteFields[i]
}

// cycleSuggestion moves the focused field through its suggestions and reports
// whether the key was consumed. The first press picks the newest suggestion;
// later presses step from there, wrapping at both ends.
func (f *form) cycleSuggestion(delta int) bool {
	if f.suggestField < 0 || f.field != f.suggestField || len(f.suggestions) == 0 {
		return false
	}
	if f.suggestIdx < 0 {
		f.suggestIdx = 0
	} else {
		f.suggestIdx = wrapIndex(f.suggestIdx, len(f.suggestions), delta)
	}
	f.values[f.field] = f.suggestions[f.suggestIdx]
	return true
}

func (f *form) handleKey(msg tea.KeyMsg) (submitted bool) {
	key := msg.String()
	// Any key other than the suggestion arrows ends the current cycle, so the
	// next arrow press starts again from the newest suggestion.
	if key != "up" && key != "down" {
		f.suggestIdx = -1
	}

	// ↑/↓ cycle suggestions on the matching field (e.g. recent outcomes) and
	// move between fields everywhere else.
	if key == "up" || key == "down" {
		delta := -1
		if key == "down" {
			delta = 1
		}
		if f.cycleSuggestion(delta) {
			return false
		}
	}

	// Note fields are multi-line boxes: enter adds a line, ctrl+s saves.
	if f.isNoteField(f.field) {
		switch msg.String() {
		case "enter":
			f.values[f.field] += "\n"
			return false
		case "ctrl+s":
			return true
		}
	}

	// h/l step the water value while leaving normal typing untouched.
	if f.field == f.waterField && f.waterField >= 0 {
		switch msg.String() {
		case "h":
			f.values[f.field] = stepWater(f.values[f.field], -0.5)
			return false
		case "l":
			f.values[f.field] = stepWater(f.values[f.field], 0.5)
			return false
		}
	}

	switch msg.String() {
	case "backspace":
		if s := f.values[f.field]; len(s) > 0 {
			f.values[f.field] = s[:len(s)-1]
		}
	case "ctrl+n", "down":
		f.field = (f.field + 1) % len(f.labels)
	case "alt+backspace":
		f.values[f.field] = deleteLastWord(f.values[f.field])
	case "ctrl+b", "up":
		f.field = (f.field - 1 + len(f.labels)) % len(f.labels)
	case "ctrl+j":
		f.values[f.field] += "\n"
	case "enter":
		return true
	default:
		if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
			f.values[f.field] += string(msg.Runes)
		}
	}
	return false
}

func deleteLastWord(s string) string {
	s = strings.TrimRight(s, " ")
	if i := strings.LastIndexByte(s, ' '); i >= 0 {
		return s[:i+1]
	}
	return ""
}

// normalizeNoteText cleans text returned by the external editor: CRLF becomes
// LF and trailing newlines are dropped so edits don't accumulate blank lines.
func normalizeNoteText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimRight(s, "\n")
}

var (
	closeFieldLabels       = []string{"Done", "Not done", "Next step", "Files/links", "Focus (1-10)", "Tweak"}
	appendNoteFieldLabels  = []string{"Note"}
	blockUpdateFieldLabels = []string{
		"Outcome", "Context reload",
		"Deliverable", "Done", "Not done",
		"Files/links", "Hours", "Note",
	}
	blockStartFieldLabels    = []string{"Outcome", "Context reload"}
	blockLogFieldLabels      = []string{"Outcome", "Description", "Hours"}
	shallowUpdateFieldLabels = []string{"Outcome", "Description", "Hours"}
	sleepFieldLabels         = []string{"Hours", "Quality (1-10)", "Feel (1-10)", "Water (L)", "Day", "Notes"}
	sleepUpdateFieldLabels   = []string{"Water (L)", "Hours", "Quality (1-10)", "Feel (1-10)", "Day", "Notes"}
	goalAddFieldLabels       = []string{"Goal", "Day"}
	goalEditFieldLabels      = []string{"Goal"}
	projectAddFieldLabels    = []string{"Name"}
	projectRenameFieldLabels = []string{"New name"}
)

// formValue returns the trimmed value of form field i.
func (m tuiModel) formValue(i int) string {
	if i < 0 || i >= len(m.f.values) {
		return ""
	}
	return strings.TrimSpace(m.f.values[i])
}

// rejectForm keeps the form open and shows a field validation message.
func (m tuiModel) rejectForm(msg string) (tea.Model, tea.Cmd) {
	m.f.errMsg = msg
	return m, nil
}

// failForm leaves form mode and records a store error in the footer.
func (m tuiModel) failForm(err error) (tea.Model, tea.Cmd) {
	m.err = err
	m.mode = modeBrowse
	return m, nil
}

// finishForm leaves form mode, reports the outcome, and reloads all data.
func (m tuiModel) finishForm(status string) (tea.Model, tea.Cmd) {
	m.mode = modeBrowse
	m.status = status
	m.reloadAfter()
	return m, nil
}

func valOrEmpty(s string) string {
	if s == "-" || s == emptyCell {
		return ""
	}
	return s
}

// stepWater adjusts the typed water value by delta liters, keeping the result
// within 0-10 and rounded to one decimal place. Empty or unparseable input is
// treated as zero so a single h/l press still produces a sensible value.
func stepWater(raw string, delta float64) string {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		v = 0
	}
	v = math.Round((v+delta)*10) / 10
	v = min(max(v, 0), 10)
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// blockHoursString renders a closed block's length in hours, rounded to one
// decimal, so it can be shown in and overwritten from the update form.
func blockHoursString(d tuiBlockDetail) string {
	if d.closedAt == nil {
		return ""
	}
	created, err := util.ParseTimestamp(d.createdAt)
	if err != nil {
		return ""
	}
	closed, err := util.ParseTimestamp(*d.closedAt)
	if err != nil {
		return ""
	}
	h := closed.Sub(created).Hours()
	return strconv.FormatFloat(float64(int(h*10+0.5))/10, 'f', -1, 64)
}

// parseBlockHours validates the optional hours field and reports whether it
// differs from the value the form was pre-filled with.
func parseBlockHours(raw, current string, closed bool) (float64, bool, error) {
	if raw == "" {
		return 0, false, nil
	}
	if !closed {
		return 0, false, fmt.Errorf("Hours can only be set on a closed block.")
	}
	hours, err := strconv.ParseFloat(raw, 64)
	if err != nil || hours <= 0 || hours > 24 {
		return 0, false, fmt.Errorf("Hours must be a number 0-24.")
	}
	return hours, raw != current, nil
}

func (m tuiModel) updateFormMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeBrowse
		return m, nil
	case "ctrl+c":
		return m, tea.Quit
	case "ctrl+e":
		if m.f.isNoteField(m.f.field) {
			return m, editNoteField(m.f.field, m.f.values[m.f.field])
		}
		return m, nil
	}

	if m.f.handleKey(msg) {
		return m.submitForm()
	}
	return m, nil
}

func (m tuiModel) submitForm() (tea.Model, tea.Cmd) {
	switch m.formPurpose {
	case "block_start":
		return m.submitBlockStart()
	case "block_update":
		return m.submitBlockUpdate()
	case "block_update_shallow":
		return m.submitBlockUpdateShallow()
	case "block_log":
		return m.submitBlockLog()
	case "block_append_note":
		return m.submitBlockAppendNote()
	case "block_close":
		return m.submitBlockClose()
	case "goal_add":
		return m.submitGoalAdd()
	case "goal_edit":
		return m.submitGoalEdit()
	case "sleep_save", "sleep_update":
		return m.submitSleepSave()
	case "project_add":
		return m.submitProjectAdd()
	case "project_rename":
		return m.submitProjectRename()
	}
	m.mode = modeBrowse
	return m, nil
}

func (m tuiModel) updateConfirmDelete(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "enter":
		return m.executeDelete()
	case "n", "esc", "ctrl+c":
		m.mode = modeBrowse
		m.status = "Delete cancelled."
		return m, nil
	}
	return m, nil
}

func (m tuiModel) executeDelete() (tea.Model, tea.Cmd) {
	pd := m.pendingDelete
	var err error
	switch pd.kind {
	case "block":
		err = tuiStore.DeleteBlock(int64(pd.id))
	case "goal":
		err = tuiStore.DeleteGoal(int64(pd.id))
	case "sleep":
		err = tuiStore.DeleteCheckin(pd.dateKey)
	case "project":
		err = tuiStore.DeleteProject(int64(pd.id))
	}

	m.mode = modeBrowse
	if err != nil {
		m.err = err
		return m, nil
	}

	m.status = "Deleted " + pd.label + "."
	m.reloadAfter()
	return m, nil
}
