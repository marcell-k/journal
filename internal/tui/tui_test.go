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

func TestFormBackspaceUTF8(t *testing.T) {
	f := newForm("test", []string{"Name"}, []string{"aé😀"})
	for _, want := range []string{"aé", "a", ""} {
		f.handleKey(tea.KeyMsg{Type: tea.KeyBackspace})
		if got := f.values[0]; got != want {
			t.Fatalf("backspace value = %q, want %q", got, want)
		}
	}
}

func TestSleepUpdateRejectsDayChange(t *testing.T) {
	m := tuiModel{
		mode:        modeForm,
		formPurpose: "sleep_update",
		f: newForm("Update sleep checkin", sleepUpdateFieldLabels,
			[]string{"2", "7", "8", "7", "2026-12-18", ""}),
	}
	m.f.ctxLabel = "2026-12-17"

	next, _ := m.submitSleepSave()
	got, ok := next.(tuiModel)
	if !ok {
		t.Fatalf("submitSleepSave returned %T", next)
	}
	if got.mode != modeForm || got.f.errMsg == "" {
		t.Fatalf("day change should keep form open with an error, mode=%v err=%q", got.mode, got.f.errMsg)
	}
}
