package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
)

func (m tuiModel) viewForm() string {
	var b strings.Builder
	b.WriteString(bannerStyle.Render(m.f.title))
	b.WriteString("\n")

	labelWidth := 0
	for _, l := range m.f.labels {
		if len(l) > labelWidth {
			labelWidth = len(l)
		}
	}

	for i, label := range m.f.labels {
		marker := "  "
		if i == m.f.field {
			marker = cursorStyle.Render("> ")
		}
		if m.f.isNoteField(i) {
			// Note fields get a multi-line box instead of an inline field.
			fmt.Fprintf(&b, "%s%-*s\n", marker, labelWidth+1, label+":")
			areaWidth := 60
			if m.width > 0 {
				areaWidth = m.width - 2
			}
			areaWidth = max(24, min(areaWidth, 120))
			b.WriteString(lipgloss.NewStyle().PaddingLeft(2).Render(
				renderNotesArea(m.f.values[i], areaWidth, notesAreaLines, i == m.f.field, notePlaceholder(label))))
			b.WriteString("\n")
			continue
		}
		val := strings.ReplaceAll(m.f.values[i], "\n", dimStyle.Render("")+"\n"+strings.Repeat(" ", labelWidth+3))
		fmt.Fprintf(&b, "%s%-*s %s\n", marker, labelWidth+1, label+":", val)
		if hint := m.formHint(i); hint != "" {
			budget := 100
			if m.width > 0 {
				if w := m.width - (labelWidth + 5); w < budget {
					budget = w
				}
			}
			if budget < 20 {
				budget = 20
			}
			fmt.Fprintf(&b, "%s%s\n", strings.Repeat(" ", labelWidth+4),
				dimStyle.Render(truncate(oneLine(hint), budget)))
		}
	}
	if m.f.errMsg != "" {
		b.WriteString("\n")
		b.WriteString(errStyle.Render(m.f.errMsg))
		b.WriteString("\n")
	}
	return b.String()
}

// formHint returns the grey hint shown under field i: its static hint plus,
// for the suggestion field, the current position in the cycle.
func (m tuiModel) formHint(i int) string {
	hint := ""
	if i < len(m.f.hints) {
		hint = m.f.hints[i]
	}
	if i != m.f.suggestField || len(m.f.suggestions) == 0 {
		return hint
	}
	extra := "↕ ↑/↓ recent outcomes"
	if m.f.suggestIdx >= 0 {
		extra = fmt.Sprintf("↕ %d/%d recent", m.f.suggestIdx+1, len(m.f.suggestions))
	}
	if hint != "" {
		return hint + " · " + extra
	}
	return extra
}

// notesAreaLines is the height of the multi-line Notes box in forms.
const notesAreaLines = 5

func notePlaceholder(label string) string {
	if strings.EqualFold(strings.TrimSpace(label), "Notes") {
		return "Write how the day went…"
	}
	return "Write a note…"
}

// renderNotesArea draws a fixed-size box with wrapped, tail-scrolled notes and
// a cursor at the end of the text while the field is focused.
func renderNotesArea(value string, width, height int, focused bool, placeholder string) string {
	if width < 16 {
		width = 16
	}
	if height < 3 {
		height = 3
	}

	borderStyle := tableBorderStyle
	if focused {
		borderStyle = cursorStyle
	}

	inner := width - 4 // borders plus one cell of padding on each side
	textWidth := inner
	if focused {
		textWidth-- // reserve the last cell for the cursor
	}
	if textWidth < 1 {
		textWidth = 1
	}

	var lines []string
	if value == "" {
		lines = []string{dimStyle.Render(truncate(placeholder, textWidth))}
	} else {
		lines = wrapText(value, textWidth)
	}
	if focused {
		if len(lines) == 0 {
			lines = []string{""}
		}
		lines[len(lines)-1] += cursorStyle.Render("▏")
	}
	if len(lines) > height {
		lines = lines[len(lines)-height:] // keep the tail visible near the cursor
	}
	for len(lines) < height {
		lines = append(lines, "")
	}

	top := borderStyle.Render("╭" + strings.Repeat("─", width-2) + "╮")
	bottom := borderStyle.Render("╰" + strings.Repeat("─", width-2) + "╯")

	var b strings.Builder
	b.WriteString(top)
	b.WriteString("\n")
	for _, line := range lines {
		pad := inner - lipgloss.Width(line)
		if pad < 0 {
			pad = 0
		}
		b.WriteString(borderStyle.Render("│"))
		b.WriteString(" ")
		b.WriteString(line)
		b.WriteString(strings.Repeat(" ", pad))
		b.WriteString(" ")
		b.WriteString(borderStyle.Render("│"))
		b.WriteString("\n")
	}
	b.WriteString(bottom)
	return b.String()
}

// wrapText word-wraps s to width cells, honouring explicit newlines and
// hard-breaking words that are longer than a full line.
func wrapText(s string, width int) []string {
	if width < 1 {
		width = 1
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Split(para, " ") {
			for lipgloss.Width(word) > width {
				head, rest := splitAtWidth(word, width)
				if line != "" {
					out = append(out, line)
					line = ""
				}
				out = append(out, head)
				word = rest
			}
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			if line != "" && lipgloss.Width(candidate) > width {
				out = append(out, line)
				line = word
			} else {
				line = candidate
			}
		}
		out = append(out, line)
	}
	return out
}

// splitAtWidth cuts s into a head of at most width cells and the remainder.
func splitAtWidth(s string, width int) (head, tail string) {
	cells := 0
	for i, r := range s {
		w := lipgloss.Width(string(r))
		if cells+w > width {
			if i == 0 {
				// A single wide glyph doesn't fit: emit it anyway to make progress.
				_, size := utf8.DecodeRuneInString(s)
				return s[:size], s[size:]
			}
			return s[:i], s[i:]
		}
		cells += w
	}
	return s, ""
}

func (m tuiModel) viewStartProject() string {
	var b strings.Builder
	b.WriteString(sectionHeader("New block: pick a project"))
	b.WriteString("\n")

	maxNameLen := 0
	for _, p := range m.projects {
		if len(p.name) > maxNameLen {
			maxNameLen = len(p.name)
		}
	}

	for i, p := range m.projects {
		namePadded := fmt.Sprintf("%-*s", maxNameLen, p.name)
		var hint string
		if p.hint != "" {
			hint = " " + dimStyle.Render("("+p.hint+")")
		}
		if i == m.projectCur {
			b.WriteString(cursorStyle.Render("> " + namePadded))
			b.WriteString(hint)
		} else {
			b.WriteString("  ")
			b.WriteString(namePadded)
			b.WriteString(hint)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m tuiModel) viewConfirmDelete() string {
	var b strings.Builder
	b.WriteString(bannerStyle.Render("Confirm delete"))
	b.WriteString("\n")
	b.WriteString(errStyle.Render(fmt.Sprintf("Delete %s? This cannot be undone.", m.pendingDelete.label)))
	b.WriteString("\n")
	return b.String()
}

type helpEntry struct {
	key  string
	desc string
}

func (m tuiModel) viewHelp() string {
	sections := []struct {
		title string
		rows  []helpEntry
	}{
		{"Global", []helpEntry{
			{"ctrl+n / ctrl+b", "next / previous tab (also 1-5)"},
			{"r", "reload data"},
			{"?", "open / close this help"},
			{"q / ctrl+c", "quit"},
		}},
		{"Blocks", []helpEntry{
			{"↑/↓ or k/j", "move cursor"},
			{"enter", "view block detail"},
			{"n / s", "start deep block / log shallow work"},
			{"u / c / a", "update / close / append note"},
			{"d", "delete selected block"},
			{"f", "filter by next project"},
		}},
		{"Goals", []helpEntry{
			{"↑/↓ or k/j", "move cursor"},
			{"ctrl+j / ctrl+k", "move goal down / up"},
			{"enter / space", "toggle done (enter on a week expands it)"},
			{"n / u / d", "add / edit / delete goal"},
		}},
		{"Wellness", []helpEntry{
			{"↑/↓ or k/j", "move cursor"},
			{"n / u / d", "add / update / delete checkin"},
		}},
		{"Projects", []helpEntry{
			{"↑/↓ or k/j", "move cursor"},
			{"enter", "open project notes in editor"},
			{"n / u / d", "add / rename / delete project"},
		}},
		{"Forms & prompts", []helpEntry{
			{"ctrl+n / ctrl+b", "next / previous field"},
			{"↑ / ↓", "cycle last 5 outcomes on Outcome, else move field"},
			{"enter", "save on last field (newline in note fields)"},
			{"ctrl+s", "save from a note field"},
			{"h / l", "adjust water in Water (L) field"},
			{"y / n", "confirm / cancel delete prompt"},
			{"esc", "cancel form or prompt"},
		}},
	}

	keyWidth := 0
	for _, sec := range sections {
		for _, r := range sec.rows {
			if len(r.key) > keyWidth {
				keyWidth = len(r.key)
			}
		}
	}

	var b strings.Builder
	b.WriteString(helpTitleStyle.Render("Keyboard shortcuts"))
	b.WriteString("\n\n")
	for si, sec := range sections {
		if si > 0 {
			b.WriteString("\n")
		}
		b.WriteString(subHeaderStyle.Render(sec.title))
		b.WriteString("\n")
		for _, r := range sec.rows {
			key := helpKeyStyle.Render(fmt.Sprintf("%-*s", keyWidth, r.key))
			fmt.Fprintf(&b, "  %s  %s\n", key, dimStyle.Render(r.desc))
		}
	}
	return helpBoxStyle.Render(strings.TrimRight(b.String(), "\n"))
}
