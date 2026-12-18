package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// ---------- projects tab: key actions ----------

func (m tuiModel) projectsNew() (tea.Model, tea.Cmd) {
	m.mode = modeForm
	m.formPurpose = "project_add"
	m.f = newForm("New project", projectAddFieldLabels, nil)
	return m, nil
}

func (m tuiModel) projectsUpdate() (tea.Model, tea.Cmd) {
	if len(m.projects) == 0 {
		return m, nil
	}
	p := m.projects[m.projectCur]
	m.mode = modeForm
	m.formPurpose = "project_rename"
	m.f = newForm(fmt.Sprintf("Renaming project %q", p.name), projectRenameFieldLabels, []string{p.name})
	m.f.ctxID = p.id
	m.f.ctxLabel = p.name
	return m, nil
}

func (m tuiModel) projectsDelete() (tea.Model, tea.Cmd) {
	if len(m.projects) == 0 {
		return m, nil
	}
	p := m.projects[m.projectCur]
	count, err := tuiStore.ProjectBlockCount(int64(p.id))
	if err != nil {
		m.err = err
		return m, nil
	}
	if count > 0 {
		m.status = fmt.Sprintf("Project %q has %d block(s) logged against it — rename it instead, or reassign those blocks first.", p.name, count)
		return m, nil
	}
	m.mode = modeConfirm
	m.pendingDelete = pendingDelete{kind: "project", id: p.id, label: fmt.Sprintf("project %q", p.name)}
	return m, nil
}

func (m tuiModel) projectsEnter() (tea.Model, tea.Cmd) {
	if len(m.projects) == 0 {
		return m, nil
	}
	p := m.projects[m.projectCur]
	return m, openNoteEditor(p.id)
}

// ---------- project form submit handlers ----------

func (m tuiModel) submitProjectAdd() (tea.Model, tea.Cmd) {
	name := m.formValue(0)
	if name == "" {
		return m.rejectForm("Project name can't be blank.")
	}

	added, err := tuiStore.AddProject(name)
	if err != nil {
		return m.failForm(err)
	}

	status := fmt.Sprintf("Project %q added.", name)
	if !added {
		status = fmt.Sprintf("Project %q already exists.", name)
	}
	return m.finishForm(status)
}

func (m tuiModel) submitProjectRename() (tea.Model, tea.Cmd) {
	newName := m.formValue(0)
	if newName == "" {
		return m.rejectForm("Project name can't be blank.")
	}

	if err := tuiStore.RenameProject(int64(m.f.ctxID), newName); err != nil {
		return m.rejectForm(fmt.Sprintf("rename failed (name %q may already exist)", newName))
	}
	return m.finishForm(fmt.Sprintf("Renamed project %q to %q.", m.f.ctxLabel, newName))
}
