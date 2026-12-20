package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestHelpOverlayToggle(t *testing.T) {
	m := tuiModel{mode: modeBrowse}

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})
	got, ok := next.(tuiModel)
	if !ok {
		t.Fatalf("Update returned %T, want tuiModel", next)
	}
	if got.mode != modeHelp {
		t.Fatalf("mode after ? = %q, want %q", got.mode, modeHelp)
	}
	if help := got.viewHelp(); !strings.Contains(help, "Keyboard shortcuts") || !strings.Contains(help, "Blocks") {
		t.Fatalf("help overlay missing expected content:\n%s", help)
	}

	next, _ = got.Update(tea.KeyMsg{Type: tea.KeyEsc})
	got, ok = next.(tuiModel)
	if !ok {
		t.Fatalf("Update returned %T, want tuiModel", next)
	}
	if got.mode != modeBrowse {
		t.Fatalf("mode after esc = %q, want %q", got.mode, modeBrowse)
	}
}

func TestFormSuggestionCycling(t *testing.T) {
	f := newForm("New block", blockStartFieldLabels, nil)
	f.suggestions = []string{"newest", "older", "oldest"}

	// ↓ starts at the newest suggestion.
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if f.values[0] != "newest" {
		t.Fatalf("first down = %q, want newest", f.values[0])
	}
	// ↓ steps older, then wraps back to newest.
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if f.values[0] != "older" {
		t.Fatalf("second down = %q, want older", f.values[0])
	}
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if f.values[0] != "newest" {
		t.Fatalf("down wrap = %q, want newest", f.values[0])
	}
	// ↑ from the newest wraps to the oldest.
	f.handleKey(tea.KeyMsg{Type: tea.KeyUp})
	if f.values[0] != "oldest" {
		t.Fatalf("up wrap = %q, want oldest", f.values[0])
	}
	// Typing resets the cycle, so the next ↓ starts at the newest again.
	f.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if f.values[0] != "oldestx" {
		t.Fatalf("after typing = %q, want oldestx", f.values[0])
	}
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if f.values[0] != "newest" {
		t.Fatalf("down after typing = %q, want newest", f.values[0])
	}

	// ctrl+n still moves between fields on the suggestion field.
	f.handleKey(tea.KeyMsg{Type: tea.KeyCtrlN})
	if f.field != 1 {
		t.Fatalf("ctrl+n: field = %d, want 1", f.field)
	}
	// ↑/↓ move between fields when not on the suggestion field.
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if f.field != 0 {
		t.Fatalf("down off suggestion field: field = %d, want 0", f.field)
	}
	// Without suggestions, ↑/↓ fall back to moving fields.
	f.suggestions = nil
	f.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if f.field != 1 {
		t.Fatalf("down without suggestions: field = %d, want 1", f.field)
	}
}

func TestNoteFieldsRecognisedAcrossForms(t *testing.T) {
	for _, labels := range [][]string{
		appendNoteFieldLabels,
		blockUpdateFieldLabels,
		closeFieldLabels,
		blockLogFieldLabels,
		sleepFieldLabels,
	} {
		f := newForm("test", labels, nil)
		if len(f.noteFields) == 0 {
			t.Fatalf("labels %q have no note fields", labels)
		}
	}
	if !newForm("Append note", appendNoteFieldLabels, nil).isNoteField(0) {
		t.Fatal("Append note's Note field should be multi-line")
	}
	f := newForm("Update block", blockUpdateFieldLabels, nil)
	for _, label := range []string{"Done", "Not done"} {
		for i, l := range blockUpdateFieldLabels {
			if l == label && f.isNoteField(i) {
				t.Fatalf("%q should stay a single-line field", label)
			}
		}
	}
	noteIdx := len(blockUpdateFieldLabels) - 1
	if !f.isNoteField(noteIdx) {
		t.Fatalf("block update field %d (%q) should be a note field", noteIdx, blockUpdateFieldLabels[noteIdx])
	}
	f.field = noteIdx
	f.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	f.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
	f.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'b'}})
	if f.values[noteIdx] != "a\nb" {
		t.Fatalf("note value = %q, want %q", f.values[noteIdx], "a\nb")
	}
	if !f.handleKey(tea.KeyMsg{Type: tea.KeyCtrlS}) {
		t.Fatal("ctrl+s should submit from a note field")
	}
}

func TestWrapIndex(t *testing.T) {
	cases := []struct {
		i, n, delta, want int
	}{
		{0, 0, 1, 0},
		{0, 3, -1, 2},
		{2, 3, 1, 0},
		{1, 3, 1, 2},
		{1, 3, -1, 0},
	}
	for _, tc := range cases {
		if got := wrapIndex(tc.i, tc.n, tc.delta); got != tc.want {
			t.Errorf("wrapIndex(%d, %d, %d) = %d, want %d", tc.i, tc.n, tc.delta, got, tc.want)
		}
	}
}
