package store_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/marcell-k/journal-tui/internal/db"
	"github.com/marcell-k/journal-tui/internal/store"
	"github.com/marcell-k/journal-tui/internal/util"
)

func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return store.New(conn)
}

func strPtr(v string) *string { return &v }

func TestBlockLifecycle(t *testing.T) {
	st := newTestStore(t)

	project, err := st.ProjectByName("work")
	if err != nil {
		t.Fatalf("default project missing: %v", err)
	}

	start := time.Date(2026, 12, 18, 9, 30, 0, 0, util.DisplayLocation)
	id, num, err := st.StartBlock(project.ID, "Ship store", "read schema", start)
	if err != nil {
		t.Fatalf("start block: %v", err)
	}
	if num != 1 {
		t.Fatalf("block num = %d, want 1", num)
	}

	if _, _, err := st.StartBlock(project.ID, "Second", "reload", start); err == nil {
		t.Fatal("starting while a block is open should fail")
	} else {
		var stillOpen *store.BlockStillOpenError
		if !errors.As(err, &stillOpen) || stillOpen.ID != id {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	open, err := st.OpenBlock()
	if err != nil || open == nil {
		t.Fatalf("open block: %v, %+v", err, open)
	}
	if open.ID != id || open.Outcome != "Ship store" || open.Project != "work" {
		t.Fatalf("unexpected open block: %+v", open)
	}

	if err := st.AppendBlockFields(id, store.BlockAppend{DoneNotes: "first", Deliverable: "schema"}); err != nil {
		t.Fatalf("append fields: %v", err)
	}
	if err := st.AppendBlockFields(id, store.BlockAppend{DoneNotes: "second"}); err != nil {
		t.Fatalf("append done notes: %v", err)
	}
	if err := st.AppendBlockFields(id, store.BlockAppend{Notes: "first note"}); err != nil {
		t.Fatalf("append note: %v", err)
	}
	if err := st.AppendBlockFields(id, store.BlockAppend{Notes: "second note"}); err != nil {
		t.Fatalf("append second note: %v", err)
	}
	snapshot, err := st.BlockDetail(id)
	if err != nil {
		t.Fatalf("detail before update: %v", err)
	}
	if snapshot.Notes.String != "first note | second note" {
		t.Fatalf("appended notes = %q, want %q", snapshot.Notes.String, "first note | second note")
	}
	if snapshot.DoneNotes.String != "first | second" {
		t.Fatalf("done notes changed by notes append: %q", snapshot.DoneNotes.String)
	}

	if err := st.UpdateBlockFields(id, store.BlockUpdate{
		Outcome:    strPtr("Ship shared store"),
		NextStep:   strPtr("write tests"),
		FilesLinks: strPtr("internal/store"),
		Notes:      strPtr("edited note"),
	}); err != nil {
		t.Fatalf("update fields: %v", err)
	}

	if err := st.CloseBlock(id, store.CloseBlockInput{
		DoneNotes:    "first | second",
		NotDoneNotes: "nothing",
		NextStep:     "write tests",
		FilesLinks:   "internal/store",
		Focus:        8,
		Tweak:        "earlier",
	}); err != nil {
		t.Fatalf("close block: %v", err)
	}

	if open, err := st.OpenBlock(); err != nil || open != nil {
		t.Fatalf("expected no open block, got %+v, err=%v", open, err)
	}

	d, err := st.BlockDetail(id)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if d.Outcome.String != "Ship shared store" || d.FocusQuality.Float64 != 8 {
		t.Fatalf("unexpected detail: %+v", d)
	}
	if !d.FilesLinks.Valid || d.FilesLinks.String != "internal/store | internal/store" {
		t.Fatalf("files links = %+v", d.FilesLinks)
	}
	if !d.Notes.Valid || d.Notes.String != "edited note" {
		t.Fatalf("notes = %+v", d.Notes)
	}
	if !d.DoneNotes.Valid || d.DoneNotes.String != "first | second" {
		t.Fatalf("done notes = %+v", d.DoneNotes)
	}
	if !d.ClosedAt.Valid {
		t.Fatal("closed_at should be set")
	}
	if got := util.DateOnly(d.Date); got != "2026-12-18" {
		t.Fatalf("date = %q, want 2026-12-18", got)
	}
	if want := start.UTC().Format(util.TimestampLayout); d.CreatedAt != want {
		t.Fatalf("created_at = %q, want %q", d.CreatedAt, want)
	}
}

func TestOneOpenBlockIndex(t *testing.T) {
	st := newTestStore(t)
	_, err := st.DB.Exec(`INSERT INTO blocks (date, block_num, day) VALUES ('2026-12-18', 1, 'Fri')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.DB.Exec(`INSERT INTO blocks (date, block_num, day) VALUES ('2026-12-18', 2, 'Fri')`)
	if err == nil {
		t.Fatal("second open block should violate unique index")
	}

	if _, err := st.DB.Exec(`UPDATE blocks SET closed_at = CURRENT_TIMESTAMP WHERE block_num = 1`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.DB.Exec(`INSERT INTO blocks (date, block_num, day) VALUES ('2026-12-18', 2, 'Fri')`); err != nil {
		t.Fatalf("open block after closing previous: %v", err)
	}
}

func TestLogShallowBlock(t *testing.T) {
	st := newTestStore(t)
	project, _ := st.ProjectByName("work")

	end := time.Date(2026, 12, 18, 0, 30, 0, 0, util.DisplayLocation)
	id, num, err := st.LogShallowBlock(project.ID, "Email", "inbox zero", 2, end)
	if err != nil {
		t.Fatalf("log shallow: %v", err)
	}
	if num != 1 {
		t.Fatalf("num = %d, want 1", num)
	}

	d, err := st.BlockDetail(id)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	// The block started at 22:30 the previous day, so it belongs to Dec 17.
	if got := util.DateOnly(d.Date); got != "2026-12-17" {
		t.Fatalf("date = %q, want 2026-12-17", got)
	}
	if d.Day != "Thu" {
		t.Fatalf("day = %q, want Thu", d.Day)
	}
	if d.BlockType != "shallow" {
		t.Fatalf("type = %q, want shallow", d.BlockType)
	}

	if _, _, err := st.LogShallowBlock(project.ID, "Bad", "bad hours", 0, end); err == nil {
		t.Fatal("expected error for zero hours")
	}

	if err := st.UpdateShallowBlock(id, "Email updated", "desc updated", func() *float64 { h := 1.5; return &h }()); err != nil {
		t.Fatalf("update shallow: %v", err)
	}
	d, _ = st.BlockDetail(id)
	if d.Outcome.String != "Email updated" || d.DoneNotes.String != "desc updated" {
		t.Fatalf("shallow fields not updated: %+v", d)
	}
	created, _ := util.ParseTimestamp(d.CreatedAt)
	closed, _ := util.ParseTimestamp(d.ClosedAt.String)
	if got := closed.Sub(created); got != 90*time.Minute {
		t.Fatalf("duration = %v, want 1h30m", got)
	}

	// Numbering continues within the same day.
	_, num, err = st.LogShallowBlock(project.ID, "Another", "same day", 1, time.Date(2026, 12, 17, 14, 0, 0, 0, util.DisplayLocation))
	if err != nil {
		t.Fatalf("second shallow: %v", err)
	}
	if num != 2 {
		t.Fatalf("second num = %d, want 2", num)
	}
}

func TestRecentOutcomes(t *testing.T) {
	st := newTestStore(t)
	work, _ := st.ProjectByName("work")
	if _, err := st.AddProject("other"); err != nil {
		t.Fatalf("add project: %v", err)
	}
	other, _ := st.ProjectByName("other")

	log := func(projectID int64, outcome string, day int) {
		t.Helper()
		end := time.Date(2026, 12, day, 12, 0, 0, 0, util.DisplayLocation)
		if _, _, err := st.LogShallowBlock(projectID, outcome, "", 1, end); err != nil {
			t.Fatalf("log %q: %v", outcome, err)
		}
	}
	log(work.ID, "Alpha", 1)
	log(work.ID, "Beta", 2)
	log(work.ID, "Gamma", 3)
	log(work.ID, "Delta", 4)
	log(work.ID, "Epsilon", 5)
	log(work.ID, "Zeta", 6)
	log(work.ID, "   ", 7)  // blank outcome, ignored
	log(work.ID, "zeta", 8) // case-insensitive duplicate of Zeta
	log(other.ID, "Other project", 9)

	got, err := st.RecentOutcomes(work.ID, 5)
	if err != nil {
		t.Fatalf("recent outcomes: %v", err)
	}
	want := []string{"zeta", "Epsilon", "Delta", "Gamma", "Beta"}
	if len(got) != len(want) {
		t.Fatalf("recent outcomes = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("recent outcomes = %q, want %q", got, want)
		}
	}

	if got, err := st.RecentOutcomes(work.ID, 0); err != nil || len(got) != 0 {
		t.Fatalf("limit 0 = %q, %v; want empty", got, err)
	}
}

func TestGoalsAndOrdering(t *testing.T) {
	st := newTestStore(t)
	ws := "2026-12-14"

	id1, err := st.AddGoal(ws, "Mon", "First")
	if err != nil {
		t.Fatalf("add goal 1: %v", err)
	}
	id2, _ := st.AddGoal(ws, "Tue", "Second")
	if _, err := st.AddGoal("2026-12-21", "Mon", "Next week"); err != nil {
		t.Fatalf("add next week goal: %v", err)
	}

	goals, err := st.GoalsForWeek(ws)
	if err != nil || len(goals) != 2 {
		t.Fatalf("goals = %+v, err=%v", goals, err)
	}
	if goals[0].Goal != "First" || goals[1].Goal != "Second" {
		t.Fatalf("unexpected goal order: %+v", goals)
	}

	if err := st.SwapGoalOrder(id1, goals[0].SortOrder, id2, goals[1].SortOrder); err != nil {
		t.Fatalf("swap order: %v", err)
	}
	goals, _ = st.GoalsForWeek(ws)
	if goals[0].Goal != "Second" || goals[1].Goal != "First" {
		t.Fatalf("swap did not reorder: %+v", goals)
	}

	if err := st.SetGoalDone(id1, true); err != nil {
		t.Fatalf("set done: %v", err)
	}
	if err := st.EditGoal(id2, "Second edited"); err != nil {
		t.Fatalf("edit: %v", err)
	}
	goals, _ = st.GoalsForWeek(ws)
	if !goals[1].Done || goals[0].Goal != "Second edited" {
		t.Fatalf("goal updates missing: %+v", goals)
	}

	gotID, err := st.GoalByNumber(ws, 2)
	if err != nil || gotID != id1 {
		t.Fatalf("GoalByNumber(2) = %d, %v; want %d", gotID, err, id1)
	}
	if _, err := st.GoalByNumber(ws, 3); err == nil {
		t.Fatal("expected error for out-of-range goal number")
	}

	first, err := st.FirstGoalWeekStart()
	if err != nil || first != ws {
		t.Fatalf("first week = %q, %v; want %q", first, err, ws)
	}

	if err := st.DeleteGoal(id1); err != nil {
		t.Fatalf("delete: %v", err)
	}
	goals, _ = st.GoalsForWeek(ws)
	if len(goals) != 1 {
		t.Fatalf("expected 1 goal after delete, got %d", len(goals))
	}
}

func TestProjects(t *testing.T) {
	st := newTestStore(t)
	work, _ := st.ProjectByName("work")

	added, err := st.AddProject("side")
	if err != nil || !added {
		t.Fatalf("add project: %v added=%v", err, added)
	}
	added, err = st.AddProject("side")
	if err != nil || added {
		t.Fatalf("duplicate add should be ignored: %v added=%v", err, added)
	}

	projects, err := st.ListProjects()
	if err != nil || len(projects) != 2 {
		t.Fatalf("projects = %+v, err=%v", projects, err)
	}

	if _, _, err := st.StartBlock(work.ID, "Uses work", "ctx", time.Now()); err != nil {
		t.Fatalf("start block: %v", err)
	}
	err = st.DeleteProject(work.ID)
	var inUse *store.ProjectInUseError
	if !errors.As(err, &inUse) || inUse.Count != 1 {
		t.Fatalf("delete in-use project error = %v", err)
	}
	if err := st.DeleteProject(work.ID); err == nil {
		t.Fatal("expected project-in-use error")
	}

	side, _ := st.ProjectByName("side")
	if err := st.RenameProject(side.ID, "side2"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if _, err := st.ProjectByName("side2"); err != nil {
		t.Fatalf("renamed project not found: %v", err)
	}
	if err := st.RenameProject(side.ID, "work"); err == nil {
		t.Fatal("expected rename conflict error")
	}

	projects, _ = st.ListProjects()
	count, err := st.ProjectBlockCount(work.ID)
	if err != nil || count != 1 {
		t.Fatalf("block count = %d, %v", count, err)
	}
	if len(projects) != 2 || projects[0].Hint != "Uses work" {
		t.Fatalf("unexpected projects with hint: %+v", projects)
	}

	if err := st.DeleteProject(side.ID); err != nil {
		t.Fatalf("delete unused project: %v", err)
	}
}

func TestCheckins(t *testing.T) {
	st := newTestStore(t)

	water := 2.0
	err := st.SaveCheckin(store.CheckinInput{
		Date:             "2026-12-17",
		SleepHours:       7.5,
		SleepQuality:     8,
		Feel:             7,
		Water:            &water,
		Notes:            "good",
		KeepNotesOnEmpty: true,
	})
	if err != nil {
		t.Fatalf("save checkin: %v", err)
	}

	// Empty notes preserve existing notes when asked.
	err = st.SaveCheckin(store.CheckinInput{
		Date:             "2026-12-17",
		SleepHours:       6.5,
		SleepQuality:     7,
		Feel:             6,
		Water:            &water,
		Notes:            "",
		KeepNotesOnEmpty: true,
	})
	if err != nil {
		t.Fatalf("update checkin: %v", err)
	}
	checkins, err := st.CheckinsSince("2026-12-16")
	if err != nil || len(checkins) != 1 {
		t.Fatalf("checkins = %+v, err=%v", checkins, err)
	}
	if checkins[0].SleepHours != 6.5 || checkins[0].Notes != "good" || checkins[0].Water == nil || *checkins[0].Water != 2 {
		t.Fatalf("unexpected checkin after preserving notes: %+v", checkins[0])
	}

	// Without KeepNotesOnEmpty, notes are overwritten.
	err = st.SaveCheckin(store.CheckinInput{
		Date:         "2026-12-18",
		SleepHours:   8,
		SleepQuality: 9,
		Feel:         8,
		Notes:        "new",
	})
	if err != nil {
		t.Fatalf("save second checkin: %v", err)
	}
	err = st.SaveCheckin(store.CheckinInput{
		Date:         "2026-12-18",
		SleepHours:   8,
		SleepQuality: 9,
		Feel:         8,
		Notes:        "",
	})
	if err != nil {
		t.Fatalf("overwrite notes: %v", err)
	}
	checkins, _ = st.CheckinsSince("2026-12-16")
	if len(checkins) != 2 || checkins[0].Date != "2026-12-18" || checkins[0].Notes != "" {
		t.Fatalf("unexpected checkins: %+v", checkins)
	}

	if err := st.DeleteCheckin("2026-12-18"); err != nil {
		t.Fatalf("delete checkin: %v", err)
	}
	checkins, _ = st.CheckinsSince("2026-12-16")
	if len(checkins) != 1 {
		t.Fatalf("expected 1 checkin after delete, got %d", len(checkins))
	}
}
