package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (m tuiModel) viewProjects() string {
	if len(m.projects) == 0 {
		return sectionHeader("Projects") + "\n" + dimStyle.Render("No projects yet — press n to add one.")
	}

	var b strings.Builder
	b.WriteString(sectionHeader("Projects"))
	b.WriteString("\n")

	for i, p := range m.projects {
		marker := "○"
		if m.ncache.hasNotes(p.id) {
			marker = "●"
		}
		line := fmt.Sprintf("%s %2d) %s", marker, p.id, p.name)
		if i == m.projectCur {
			b.WriteString(cursorStyle.Render("> " + line))
		} else {
			b.WriteString("  ")
			b.WriteString(line)
		}
		b.WriteString("\n")
	}
	sel := m.projects[m.projectCur]
	b.WriteString("\n")
	b.WriteString(sectionHeader(fmt.Sprintf("Notes: %s", sel.name)))
	b.WriteString("\n")
	if notes, ok := m.ncache.readPreview(sel.id); ok {
		b.WriteString(notes)
	} else {
		b.WriteString(dimStyle.Render("No notes yet — press enter to write some."))
	}
	b.WriteString("\n")
	return b.String()
}

func readNotes(projectID, maxLines int) (string, bool) {
	path := filepath.Join(notesDir, fmt.Sprintf("%d.md", projectID))
	data, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(data)) == "" {
		return "", false
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > maxLines {
		lines = append(lines[:maxLines], "…")
	}
	return strings.Join(lines, "\n"), true
}
