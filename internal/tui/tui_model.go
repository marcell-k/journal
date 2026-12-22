package tui

import (
	"database/sql"
	"strings"
	"time"

	"github.com/marcell-k/journal-tui/internal/util"
)

type tuiModel struct {
	tab int

	blocks      []tuiBlock
	blockCur    int
	blockFilter string

	goalWeeks        []goalsWeek
	goalWeekExpanded int
	goalRevealFrom   int
	goalCurWeek      int
	goalCurDay       int
	goalCurGoal      int

	sleep       []tuiSleep
	sleepCur    int
	sleepDetail tuiSleep

	metrics                   []tuiMetric
	correlation               tuiCorrelation
	weeklyTrend               tuiWeeklyTrend
	blockPosStats             []tuiBlockPosStat
	weekdayBest, weekdayWorst tuiWeekdayStat
	focusHist                 [5]int
	startTimeStats            []tuiStartTimeStat
	focusMedian               float64
	focusMean                 float64
	focusN                    int
	typeStats                 []tuiTypeStat

	projects   []tuiProject
	projectCur int

	mcache *metricsCache
	ncache *notesCache

	openBlock *openBlockInfo

	// mode is one of the mode* constants (browse, form, start_project, ...).
	mode        string
	formPurpose string
	f           form

	pendingDelete pendingDelete
	blockDetail   tuiBlockDetail

	status string
	err    error

	width, height int
}

func newTUIModel() (tuiModel, error) {
	m := tuiModel{mode: modeBrowse, mcache: &metricsCache{}, ncache: newNotesCache()}
	m.goalWeekExpanded = 0 // 0
	m.goalRevealFrom = todayDayIndex()
	m.goalCurWeek = 0
	m.goalCurDay = m.goalRevealFrom
	m.goalCurGoal = -1
	if err := m.reload(); err != nil {
		return tuiModel{}, err
	}
	return m, nil
}

func (m *tuiModel) reload() error {
	if m.mcache != nil {
		m.mcache.ok = false
	}
	if m.ncache != nil {
		m.ncache.clear()
	}
	weekStart := util.CurrentWeekStart()
	rangeStart := util.MondayOf(util.Now()).AddDate(0, 0, -7*(weeksToShow-1)).Format(util.DateLayout)

	blocks, err := loadTUIBlocks(rangeStart, m.blockFilter)
	if err != nil {
		return err
	}
	m.blocks = blocks
	if m.blockCur >= len(m.blocks) {
		m.blockCur = len(m.blocks) - 1
	}
	if m.blockCur < 0 {
		m.blockCur = 0
	}

	loadCount := len(m.goalWeeks)
	if loadCount == 0 {
		loadCount = 4
	}
	goalWeeks, err := loadGoalWeeks(weekStart, loadCount)
	if err != nil {
		return err
	}
	m.goalWeeks = goalWeeks
	if m.goalWeekExpanded >= len(m.goalWeeks) {
		m.goalWeekExpanded = 0
	}
	if m.goalCurWeek >= len(m.goalWeeks) {
		m.goalCurWeek = 0
		m.goalCurDay = m.goalRevealFrom
		m.goalCurGoal = -1
	} else if m.goalCurDay >= 0 {
		w := m.goalWeeks[m.goalCurWeek]
		if m.goalCurDay > 6 {
			m.goalCurDay = 6
		}
		if m.goalCurGoal >= len(w.days[m.goalCurDay].goals) {
			m.goalCurGoal = len(w.days[m.goalCurDay].goals) - 1
		}
	}

	sleep, err := loadTUISleep(rangeStart)
	if err != nil {
		return err
	}
	m.sleep = sleep
	if m.sleepCur >= len(m.sleep) {
		m.sleepCur = len(m.sleep) - 1
	}
	if m.sleepCur < 0 {
		m.sleepCur = 0
	}

	metrics, err := loadTUIMetrics(weekStart)
	if err != nil {
		return err
	}
	m.metrics = metrics

	correlation, err := loadTUICorrelation()
	if err != nil {
		return err
	}
	m.correlation = correlation

	weeklyTrend, err := loadWeeklyTrend(rangeStart)
	if err != nil {
		return err
	}
	m.weeklyTrend = weeklyTrend

	blockPosStats, err := loadBlockPosStats()
	if err != nil {
		return err
	}
	m.blockPosStats = blockPosStats

	best, worst, err := loadWeekdayExtremes()
	if err != nil {
		return err
	}
	m.weekdayBest, m.weekdayWorst = best, worst
	startTimeStats, err := loadStartTimeStats()
	if err != nil {
		return err
	}
	m.startTimeStats = startTimeStats

	hist, median, mean, n, err := loadFocusDistribution()
	if err != nil {
		return err
	}
	m.focusHist, m.focusMedian, m.focusMean, m.focusN = hist, median, mean, n

	typeStats, err := loadTypeStats()
	if err != nil {
		return err
	}
	m.typeStats = typeStats

	projects, err := loadTUIProjects()
	if err != nil {
		return err
	}
	m.projects = projects
	if m.projectCur >= len(m.projects) {
		m.projectCur = len(m.projects) - 1
	}
	if m.projectCur < 0 {
		m.projectCur = 0
	}
	openBlock, err := loadOpenBlock()
	if err != nil {
		return err
	}
	m.openBlock = openBlock

	return nil
}

// previousBlockHint returns a short grey hint describing what happened in the
// most recently closed block of the given project: its outcome plus done notes,
// falling back to its next step when those are empty. Returns "" when the
// project has no closed blocks yet.
func previousBlockHint(projectID int) string {
	var outcome, done, next sql.NullString
	err := tuiDB.QueryRow(`
		SELECT outcome, done_notes, next_step FROM blocks
		WHERE project_id = ? AND closed_at IS NOT NULL
		ORDER BY closed_at DESC, id DESC LIMIT 1`, projectID,
	).Scan(&outcome, &done, &next)
	if err != nil {
		return ""
	}

	var parts []string
	if s := oneLine(outcome.String); s != "" {
		parts = append(parts, s)
	}
	if s := oneLine(done.String); s != "" {
		parts = append(parts, "done: "+s)
	}
	if len(parts) > 0 {
		return "↳ prev: " + strings.Join(parts, " · ")
	}
	if s := oneLine(next.String); s != "" {
		return "↳ next step: " + s
	}
	return ""
}

func loadOpenBlock() (*openBlockInfo, error) {
	open, err := tuiStore.OpenBlock()
	if err != nil || open == nil {
		return nil, err
	}
	ob := openBlockInfo{
		blockNum:  open.BlockNum,
		outcome:   open.Outcome,
		project:   open.Project,
		blockType: open.BlockType,
	}
	t, perr := time.ParseInLocation(util.TimestampLayout, open.CreatedAt, time.UTC)
	if perr != nil {
		if t2, perr2 := time.Parse(time.RFC3339, open.CreatedAt); perr2 == nil {
			t = t2
		} else {
			t = util.Now().UTC()
		}
	}
	ob.startedAt = t.In(util.DisplayLocation)
	return &ob, nil
}

func loadTUIBlocks(weekStart, project string) ([]tuiBlock, error) {
	rows, err := tuiDB.Query(`
		SELECT b.id, b.date, b.block_num, b.day, p.name, b.outcome, b.block_type, b.focus_quality, b.created_at, b.closed_at
		FROM blocks b LEFT JOIN projects p ON p.id = b.project_id
		WHERE b.date >= ? AND (? = '' OR p.name = ?)
		ORDER BY b.date DESC, b.block_num DESC`, weekStart, project, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []tuiBlock
	for rows.Next() {
		var b tuiBlock
		var project *string
		var focus *float64
		var createdAt string
		var closedAt *string
		if err := rows.Scan(&b.id, &b.date, &b.blockNum, &b.day, &project, &b.outcome, &b.blockType, &focus, &createdAt, &closedAt); err != nil {
			return nil, err
		}
		if project != nil {
			b.project = *project
		} else {
			b.project = "-"
		}
		b.focus = focus
		b.closed = closedAt != nil
		b.length = "-"
		if ct, err := util.ParseTimestamp(createdAt); err == nil {
			b.startedAt = ct.In(util.DisplayLocation)
			if closedAt != nil {
				if ct2, err2 := util.ParseTimestamp(*closedAt); err2 == nil {
					b.duration = ct2.Sub(ct)
					b.length = util.FormatDurationHM(b.duration)
				}
			}
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func weekDates(weekStart string) [7]string {
	var out [7]string
	t, _ := time.Parse("2006-01-02", weekStart)
	for i := range 7 {
		out[i] = t.AddDate(0, 0, i).Format("2006-01-02")
	}
	return out
}

func rangeDates(start string, numDays int) []string {
	out := make([]string, numDays)
	t, _ := time.Parse("2006-01-02", start)
	for i := range numDays {
		out[i] = t.AddDate(0, 0, i).Format("2006-01-02")
	}
	return out
}

func firstWeekStart() (string, error) {
	return tuiStore.FirstGoalWeekStart()
}

func weekNumFor(weekStart, firstStart string) int {
	if firstStart == "" {
		return 1
	}
	t1, _ := time.Parse("2006-01-02", firstStart)
	t2, _ := time.Parse("2006-01-02", weekStart)
	days := t2.Sub(t1).Hours() / 24
	return int(days/7) + 1
}

func loadGoalWeek(weekStart string, num int) (goalsWeek, error) {
	dates := weekDates(weekStart)
	w := goalsWeek{weekStart: weekStart, weekEnd: dates[6], num: num}
	for i, name := range dayOrder {
		w.days[i] = goalsDay{name: name, date: dates[i]}
	}

	goals, err := tuiStore.GoalsForWeek(weekStart)
	if err != nil {
		return w, err
	}
	for i, sg := range goals {
		g := tuiGoal{
			id:    int(sg.ID),
			num:   i + 1,
			day:   sg.Day,
			goal:  sg.Goal,
			done:  sg.Done,
			order: int(sg.SortOrder),
		}
		for j, name := range dayOrder {
			if name == g.day {
				w.days[j].goals = append(w.days[j].goals, g)
				break
			}
		}
	}
	return w, nil
}

func loadTUISleep(weekStart string) ([]tuiSleep, error) {
	checkins, err := tuiStore.CheckinsSince(weekStart)
	if err != nil {
		return nil, err
	}
	var out []tuiSleep
	for _, c := range checkins {
		s := tuiSleep{
			date:      util.DateOnly(c.Date),
			hours:     c.SleepHours,
			quality:   c.SleepQuality,
			feel:      c.Feel,
			notes:     c.Notes,
			createdAt: c.CreatedAt,
		}
		if c.Water != nil {
			s.water = *c.Water
			s.hasWater = true
		}
		if t, err := time.Parse(util.DateLayout, s.date); err == nil {
			s.weekday = t.Format("Mon")
		}
		out = append(out, s)
	}
	return out, nil
}

func loadTUIMetrics(weekStart string) ([]tuiMetric, error) {
	rows, err := tuiDB.Query(`
		SELECT p.name, COUNT(*), AVG(b.focus_quality)
		FROM blocks b JOIN projects p ON p.id = b.project_id
		WHERE b.date >= ?
		GROUP BY p.name ORDER BY COUNT(*) DESC`, weekStart)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []tuiMetric
	for rows.Next() {
		var mt tuiMetric
		var avg *float64
		if err := rows.Scan(&mt.project, &mt.count, &avg); err != nil {
			return nil, err
		}
		if avg != nil {
			mt.avgFocus = *avg
		}
		out = append(out, mt)
	}
	return out, rows.Err()
}

func loadTUIProjects() ([]tuiProject, error) {
	projects, err := tuiStore.ListProjects()
	if err != nil {
		return nil, err
	}
	out := make([]tuiProject, 0, len(projects))
	for _, p := range projects {
		out = append(out, tuiProject{id: int(p.ID), name: p.Name, hint: p.Hint})
	}
	return out, nil
}

func loadBlockDetail(id int) (tuiBlockDetail, error) {
	bd, err := tuiStore.BlockDetail(int64(id))
	if err != nil {
		return tuiBlockDetail{}, err
	}
	d := tuiBlockDetail{
		id:            int(bd.ID),
		blockNum:      bd.BlockNum,
		date:          bd.Date,
		day:           bd.Day,
		project:       bd.Project,
		outcome:       util.NullOr(bd.Outcome),
		contextReload: util.NullOr(bd.ContextReload),
		deliverable:   util.NullOr(bd.Deliverable),
		doneNotes:     util.NullOr(bd.DoneNotes),
		notDoneNotes:  util.NullOr(bd.NotDoneNotes),
		nextStep:      util.NullOr(bd.NextStep),
		filesLinks:    util.NullOr(bd.FilesLinks),
		notes:         util.NullOr(bd.Notes),
		tweak:         util.NullOr(bd.Tweak),
		blockType:     bd.BlockType,
		createdAt:     bd.CreatedAt,
	}
	if bd.FocusQuality.Valid {
		f := bd.FocusQuality.Float64
		d.focus = &f
	}
	if bd.ClosedAt.Valid {
		c := bd.ClosedAt.String
		d.closedAt = &c
	}
	return d, nil
}
