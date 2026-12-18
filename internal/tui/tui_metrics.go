package tui

import (
	"database/sql"
	"math"
	"sort"
	"time"

	"github.com/marcell-k/journal-tui/internal/stats"
	"github.com/marcell-k/journal-tui/internal/util"
)

// ---------- metrics data loading ----------

type tuiCorrelation struct {
	pairedDays              int
	rHours, rQuality, rFeel float64
	hours, quality, feel    []float64
	focus                   []float64
}

func loadTUICorrelation() (tuiCorrelation, error) {
	rows, err := tuiDB.Query(`
		SELECT c.sleep_hours, c.sleep_quality, c.feel, AVG(b.focus_quality)
		FROM daily_checkin c
		JOIN blocks b ON b.date = c.date AND b.focus_quality IS NOT NULL
		GROUP BY c.date
		ORDER BY c.date`)
	if err != nil {
		return tuiCorrelation{}, err
	}
	defer rows.Close()

	var hours, quality, feel, focus []float64
	for rows.Next() {
		var h, avgFocus float64
		var q, f float64
		if err := rows.Scan(&h, &q, &f, &avgFocus); err != nil {
			return tuiCorrelation{}, err
		}
		hours = append(hours, h)
		quality = append(quality, q)
		feel = append(feel, f)
		focus = append(focus, avgFocus)
	}
	if err := rows.Err(); err != nil {
		return tuiCorrelation{}, err
	}

	c := tuiCorrelation{
		pairedDays: len(hours),
		hours:      hours, quality: quality, feel: feel, focus: focus,
	}
	if len(hours) >= 3 {
		c.rHours = stats.Pearson(hours, focus)
		c.rQuality = stats.Pearson(quality, focus)
		c.rFeel = stats.Pearson(feel, focus)
	}
	return c, nil
}

type tuiWeeklyTrend struct {
	sleepHours []float64
	sleepHas   []bool
	focusAvg   []float64
	focusHas   []bool
}

func loadWeeklyTrend(rangeStart string) (tuiWeeklyTrend, error) {
	t := tuiWeeklyTrend{
		sleepHours: make([]float64, trendDaysToShow),
		sleepHas:   make([]bool, trendDaysToShow),
		focusAvg:   make([]float64, trendDaysToShow),
		focusHas:   make([]bool, trendDaysToShow),
	}
	dates := rangeDates(rangeStart, trendDaysToShow)
	idx := make(map[string]int, 7)
	for i, d := range dates {
		idx[d] = i
	}

	sleepRows, err := tuiDB.Query(
		`SELECT date, sleep_hours, sleep_quality, feel, water_intake FROM daily_checkin WHERE date >= ? AND date <= ? ORDER BY date`,
		dates[0], dates[len(dates)-1],
	)
	if err != nil {
		return t, err
	}
	for sleepRows.Next() {
		var rawDate string
		var hours float64
		var quality, feel float64
		var water sql.NullFloat64
		if err := sleepRows.Scan(&rawDate, &hours, &quality, &feel, &water); err != nil {
			sleepRows.Close()
			return t, err
		}
		d := normalizeDate(rawDate)
		if i, ok := idx[d]; ok {
			t.sleepHours[i] = hours
			t.sleepHas[i] = true
		}
	}
	if err := sleepRows.Err(); err != nil {
		sleepRows.Close()
		return t, err
	}
	sleepRows.Close()

	focusRows, err := tuiDB.Query(
		`SELECT date, AVG(focus_quality) FROM blocks
		 WHERE date >= ? AND date <= ? AND focus_quality IS NOT NULL
		 GROUP BY date`,
		dates[0], dates[len(dates)-1],
	)
	if err != nil {
		return t, err
	}
	defer focusRows.Close()
	for focusRows.Next() {
		var date string
		var avg float64
		if err := focusRows.Scan(&date, &avg); err != nil {
			return t, err
		}
		if i, ok := idx[normalizeDate(date)]; ok {
			t.focusAvg[i] = avg
			t.focusHas[i] = true
		}
	}
	return t, focusRows.Err()
}

func normalizeDate(raw string) string {
	return util.DateOnly(raw)
}

type tuiBlockPosStat struct {
	num   int
	avg   float64
	count int
}

func loadBlockPosStats() ([]tuiBlockPosStat, error) {
	rows, err := tuiDB.Query(`
		SELECT block_num, AVG(focus_quality), COUNT(*)
		FROM blocks WHERE focus_quality IS NOT NULL
		GROUP BY block_num ORDER BY block_num`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []tuiBlockPosStat
	for rows.Next() {
		var s tuiBlockPosStat
		if err := rows.Scan(&s.num, &s.avg, &s.count); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

type tuiWeekdayStat struct {
	day string
	avg float64
}

func loadWeekdayExtremes() (best, worst tuiWeekdayStat, err error) {
	rows, err := tuiDB.Query(`
		SELECT day, AVG(focus_quality)
		FROM blocks WHERE focus_quality IS NOT NULL
		GROUP BY day`)
	if err != nil {
		return best, worst, err
	}
	defer rows.Close()

	first := true
	for rows.Next() {
		var s tuiWeekdayStat
		if err := rows.Scan(&s.day, &s.avg); err != nil {
			return best, worst, err
		}
		if first || s.avg > best.avg {
			best = s
		}
		if first || s.avg < worst.avg {
			worst = s
		}
		first = false
	}
	return best, worst, rows.Err()
}

// loadFocusDistribution buckets all logged focus_quality values into
// [1-2,3-4,5-6,7-8,9-10] and returns median/mean alongside.
func loadFocusDistribution() (hist [5]int, median, mean float64, n int, err error) {
	rows, err := tuiDB.Query(`SELECT focus_quality FROM blocks WHERE focus_quality IS NOT NULL ORDER BY focus_quality`)
	if err != nil {
		return hist, 0, 0, 0, err
	}
	defer rows.Close()

	var vals []float64
	for rows.Next() {
		var v float64
		if err := rows.Scan(&v); err != nil {
			return hist, 0, 0, 0, err
		}
		vals = append(vals, v)
	}
	if err := rows.Err(); err != nil {
		return hist, 0, 0, 0, err
	}

	n = len(vals)
	if n == 0 {
		return hist, 0, 0, 0, nil
	}

	sum := 0.0
	for _, v := range vals {
		bucket := int(math.Floor((v - 1) / 2))
		bucket = min(max(bucket, 0), 4)
		hist[bucket]++ // 1-2->0, 3-4->1, 5-6->2, 7-8->3, 9-10->4
		sum += v
	}
	mean = sum / float64(n)

	sort.Float64s(vals)
	if n%2 == 1 {
		median = vals[n/2]
	} else {
		median = (vals[n/2-1] + vals[n/2]) / 2
	}
	return hist, median, mean, n, nil
}

// loadTypeStats summarises deep vs shallow blocks: count, total time, and
// focus mean/median/sample standard deviation.
func loadTypeStats() ([]tuiTypeStat, error) {
	rows, err := tuiDB.Query(`
		SELECT block_type, focus_quality,
		       (julianday(closed_at) - julianday(created_at)) * 24 * 60
		FROM blocks
		WHERE closed_at IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byType := make(map[string]*tuiTypeStat)
	focusVals := make(map[string][]float64)
	for rows.Next() {
		var blockType string
		var focus sql.NullFloat64
		var mins sql.NullFloat64
		if err := rows.Scan(&blockType, &focus, &mins); err != nil {
			return nil, err
		}
		s := byType[blockType]
		if s == nil {
			s = &tuiTypeStat{blockType: blockType}
			byType[blockType] = s
		}
		s.count++
		if mins.Valid && mins.Float64 > 0 {
			s.total += time.Duration(mins.Float64 * float64(time.Minute))
		}
		if focus.Valid {
			focusVals[blockType] = append(focusVals[blockType], focus.Float64)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]tuiTypeStat, 0, 2)
	for _, blockType := range []string{"deep", "shallow"} {
		s := byType[blockType]
		if s == nil {
			s = &tuiTypeStat{blockType: blockType}
		}
		vals := focusVals[blockType]
		s.focusN = len(vals)
		if len(vals) > 0 {
			sum := 0.0
			for _, v := range vals {
				sum += v
			}
			s.focusMean = sum / float64(len(vals))

			sort.Float64s(vals)
			n := len(vals)
			if n%2 == 1 {
				s.focusMed = vals[n/2]
			} else {
				s.focusMed = (vals[n/2-1] + vals[n/2]) / 2
			}
			if n > 1 {
				var ss float64
				for _, v := range vals {
					d := v - s.focusMean
					ss += d * d
				}
				s.focusStd = math.Sqrt(ss / float64(n-1)) // sample std
			}
		}
		out = append(out, *s)
	}
	return out, nil
}

type tuiStartTimeStat struct {
	label string
	sum   float64
	count int
}

var startTimeBuckets = []struct {
	label      string
	start, end int
}{
	{"4-8  ", 4, 8},
	{"8-12 ", 8, 12},
	{"12-16", 12, 16},
	{"16-20", 16, 20},
	{"20-24", 20, 24},
}

func loadStartTimeStats() ([]tuiStartTimeStat, error) {
	rows, err := tuiDB.Query(`SELECT created_at, focus_quality FROM blocks WHERE focus_quality IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sums := make([]float64, len(startTimeBuckets))
	counts := make([]int, len(startTimeBuckets))

	for rows.Next() {
		var createdAt string
		var focus float64
		if err := rows.Scan(&createdAt, &focus); err != nil {
			return nil, err
		}
		t, perr := util.ParseTimestamp(createdAt)
		if perr != nil {
			continue
		}
		hour := t.In(util.DisplayLocation).Hour()
		for i, bucket := range startTimeBuckets {
			if hour >= bucket.start && hour < bucket.end {
				sums[i] += focus
				counts[i]++
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]tuiStartTimeStat, len(startTimeBuckets))
	for i, bucket := range startTimeBuckets {
		out[i] = tuiStartTimeStat{label: bucket.label, sum: sums[i], count: counts[i]}
	}
	return out, nil
}
