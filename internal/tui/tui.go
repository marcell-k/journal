package tui

import (
	"database/sql"
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/marcell-k/journal-tui/internal/config"
	"github.com/marcell-k/journal-tui/internal/store"
	"github.com/marcell-k/journal-tui/internal/util"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// mode values used by tuiModel.mode.
const (
	modeBrowse      = "browse"
	modeForm        = "form"
	modeStartProj   = "start_project"
	modeBlockDetail = "block_detail"
	modeSleepDetail = "sleep_detail"
	modeConfirm     = "confirm_delete"
	modeHelp        = "help"
)

// ---------- tabs ----------

const (
	tabBlocks = iota
	tabGoals
	tabSleep
	tabProjects
	tabMetrics
	tabCount
)

const weeksToShow = 3
const trendDaysToShow = weeksToShow * 7

var notesDir = config.DefaultNotesDir
var notesEditor = config.DefaultEditor

const notePreviewLines = 15

var tabNames = [tabCount]string{"Blocks", "Goals", "Wellness", "Projects", "Metrics"}

type notesEditorMsg struct{ err error }

// editorCommand builds the configured editor invocation with args appended.
func editorCommand(args ...string) *exec.Cmd {
	parts := strings.Fields(notesEditor)
	if len(parts) == 0 {
		parts = []string{config.DefaultEditor}
	}
	return exec.Command(parts[0], append(parts[1:], args...)...)
}

func openNoteEditor(projectID int) tea.Cmd {
	if err := os.MkdirAll(notesDir, 0o755); err != nil {
		return func() tea.Msg { return notesEditorMsg{err: err} }
	}
	path := filepath.Join(notesDir, fmt.Sprintf("%d.md", projectID))
	return tea.ExecProcess(editorCommand(path), func(err error) tea.Msg {
		return notesEditorMsg{err: err}
	})
}

// noteFieldEditorMsg carries a note field's contents back from the editor.
type noteFieldEditorMsg struct {
	field int
	text  string
	err   error
}

// editNoteField opens value in the configured editor and returns the edited
// contents through noteFieldEditorMsg. The temp file is created lazily and
// removed once it has been read back.
func editNoteField(field int, value string) tea.Cmd {
	return func() tea.Msg {
		f, err := os.CreateTemp("", "journal-note-*.md")
		if err != nil {
			return noteFieldEditorMsg{field: field, err: err}
		}
		path := f.Name()
		if _, err := f.WriteString(value); err != nil {
			f.Close()
			os.Remove(path)
			return noteFieldEditorMsg{field: field, err: err}
		}
		if err := f.Close(); err != nil {
			os.Remove(path)
			return noteFieldEditorMsg{field: field, err: err}
		}
		return tea.ExecProcess(editorCommand(path), func(err error) tea.Msg {
			return readNoteFieldFile(field, path, err)
		})()
	}
}

// readNoteFieldFile turns the editor run into a message, removing the temp
// file afterwards whether or not the edit succeeded.
func readNoteFieldFile(field int, path string, err error) tea.Msg {
	defer os.Remove(path)
	if err != nil {
		return noteFieldEditorMsg{field: field, err: err}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return noteFieldEditorMsg{field: field, err: err}
	}
	return noteFieldEditorMsg{field: field, text: string(data)}
}

func hasNotes(projectID int) bool {
	path := filepath.Join(notesDir, fmt.Sprintf("%d.md", projectID))
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

// ---------- styles ----------
const (
	// accents
	colGold = lipgloss.Color("#e6c384") // primary: headers, cursor, selection, active tab
	colBlue = lipgloss.Color("#8ba4b0") // secondary: banners, sub-headers, trends, deep blocks

	// text and lines
	colMuted  = lipgloss.Color("#a6a69c") // dim text, inactive tabs
	colBorder = lipgloss.Color("#4a4a45")

	// status (bright)
	colRed   = lipgloss.Color("#e46876") // error, overrun
	colGreen = lipgloss.Color("#87a987") // ok, open

	// soft variants for charts and ratings
	colSoftRed   = lipgloss.Color("#c4746e")
	colSoftGreen = lipgloss.Color("#8a9a7b")
	colSoftGold  = lipgloss.Color("#c4b28a")

	// project-only colors
	colMauve = lipgloss.Color("#a292a3")
	colSky   = lipgloss.Color("#7fb4ca")
)

var (
	activeTabStyle   = lipgloss.NewStyle().Padding(0, 2).Bold(true).Foreground(colGold).Underline(true)
	inactiveTabStyle = lipgloss.NewStyle().Padding(0, 2).Foreground(colMuted)
	headerStyle      = lipgloss.NewStyle().Bold(true).Foreground(colGold)
	tableHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(colGold).Padding(0, 1)
	tableCellStyle   = lipgloss.NewStyle().Padding(0, 1)
	tableBorderStyle = lipgloss.NewStyle().Foreground(colBorder)
	rowSelectedStyle = lipgloss.NewStyle().Padding(0, 1).Bold(true).Foreground(colGold)
	focusHighStyle   = lipgloss.NewStyle().Foreground(colGreen)
	focusMidStyle    = lipgloss.NewStyle().Foreground(colGold)
	focusLowStyle    = lipgloss.NewStyle().Foreground(colRed)

	deepTypeStyle    = lipgloss.NewStyle().Foreground(colBlue)
	shallowTypeStyle = lipgloss.NewStyle().Foreground(colGold)

	bannerStyle = lipgloss.NewStyle().Bold(true).Foreground(colBlue).
			Border(lipgloss.RoundedBorder()).Padding(0, 1).MarginTop(1).MarginBottom(1)
	cursorStyle    = lipgloss.NewStyle().Foreground(colGold)
	dimStyle       = lipgloss.NewStyle().Foreground(colMuted)
	errStyle       = lipgloss.NewStyle().Foreground(colRed)
	okStyle        = lipgloss.NewStyle().Foreground(colGreen)
	helpKeyStyle   = lipgloss.NewStyle().Foreground(colGold)
	helpTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(colGold)
	helpBoxStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colBlue).
			Padding(0, 2)
)
var projectPalette = []lipgloss.Color{
	colSoftRed,
	colSoftGreen,
	colSoftGold,
	colSky,
	colMauve,
}

func projectStyle(name string) lipgloss.Style {
	if name == "" || name == "-" || name == emptyCell {
		return dimStyle
	}
	h := fnv.New32a()
	h.Write([]byte(name))
	return lipgloss.NewStyle().Foreground(projectPalette[h.Sum32()%uint32(len(projectPalette))])
}

// ---------- block-type ----------
func typeGlyph(blockType string) string {
	if blockType == "shallow" {
		return shallowTypeStyle.Render("◐")
	}
	return deepTypeStyle.Render("●")
}

// ---------- open-block header info ----------

type openBlockInfo struct {
	blockNum  int
	outcome   string
	project   string
	blockType string
	startedAt time.Time
}

var blockLenMins = 90

type tickMsg time.Time

func tickEvery() tea.Cmd {
	// Fire on next minute boundary. All visible time output is minute-granular.
	next := util.Now().Truncate(time.Minute).Add(time.Minute)
	return tea.Tick(time.Until(next), func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// ---------- data rows ----------

type tuiBlock struct {
	id, blockNum int
	date, day    string
	project      string
	outcome      string
	blockType    string
	focus        *float64
	length       string
	closed       bool
	startedAt    time.Time
	duration     time.Duration
}

type tuiGoal struct {
	id, num int
	day     string
	goal    string
	done    bool
	order   int
}
type goalsDay struct {
	name  string // Mon..Sun
	date  string // YYYY-MM-DD
	goals []tuiGoal
}

type goalsWeek struct {
	weekStart string // Monday, YYYY-MM-DD
	weekEnd   string // Sunday, YYYY-MM-DD
	num       int    // 1-based, oldest tracked week = #1
	days      [7]goalsDay
}

var dayOrder = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

func todayDayIndex() int {
	wd := util.Now().Weekday()
	if wd == time.Sunday {
		return 6
	}
	return int(wd) - 1
}

type tuiSleep struct {
	date          string
	weekday       string
	hours         float64
	quality, feel float64
	water         float64
	notes         string
	createdAt     string
	hasWater      bool
	missing       bool // placeholder for a day with no check-in (view only)
}

type tuiMetric struct {
	project  string
	count    int
	avgFocus float64
}

type tuiTypeStat struct {
	blockType string
	count     int
	total     time.Duration
	focusN    int
	focusMean float64
	focusMed  float64
	focusStd  float64
}

type tuiProject struct {
	id   int
	name string
	hint string
}

// ---------- delete confirmation ----------

type pendingDelete struct {
	kind    string // "block" | "goal" | "sleep" | "project"
	id      int    // for block / goal / project
	dateKey string // for sleep (daily_checkin is keyed by date, not id)
	label   string // human-readable description shown in the confirm prompt
}

// ---------- block detail (read-only) ----------

type tuiBlockDetail struct {
	id, blockNum int
	date, day    string

	project, outcome, contextReload string

	deliverable, doneNotes, notDoneNotes string
	nextStep, filesLinks, notes, tweak   string
	blockType                            string

	focus *float64

	createdAt string
	closedAt  *string
}

// ---------- model ----------

var tuiDB *sql.DB
var tuiStore *store.Store

// Run starts the TUI using the provided database connection and config.
func Run(db *sql.DB, cfg config.Config) error {
	tuiDB = db
	tuiStore = store.New(db)
	if cfg.NotesDir != "" {
		notesDir = cfg.NotesDir
	}
	if cfg.Editor != "" {
		notesEditor = cfg.Editor
	}
	m, err := newTUIModel()
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}
