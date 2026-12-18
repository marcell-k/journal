package tui

import (
	"fmt"
	"strconv"
	"time"

	"github.com/marcell-k/journal-tui/internal/store"
	"github.com/marcell-k/journal-tui/internal/util"

	tea "github.com/charmbracelet/bubbletea"
)

// ---------- wellness tab: key actions ----------

func (m tuiModel) sleepNew() (tea.Model, tea.Cmd) {
	m.mode = modeForm
	m.formPurpose = "sleep_save"
	m.f = newForm("Add sleep checkin", sleepFieldLabels, nil)
	return m, nil
}

func (m tuiModel) sleepUpdate() (tea.Model, tea.Cmd) {
	if len(m.sleep) == 0 {
		m.status = "No sleep checkins this week yet — press n to add one."
		return m, nil
	}
	s := m.sleep[m.sleepCur]
	m.mode = modeForm
	m.formPurpose = "sleep_update"
	waterStr := ""
	if s.hasWater {
		waterStr = strconv.FormatFloat(s.water, 'f', -1, 64)
	}
	m.f = newForm("Update sleep checkin", sleepUpdateFieldLabels, []string{
		waterStr,
		strconv.FormatFloat(s.hours, 'f', -1, 64),
		strconv.FormatFloat(s.quality, 'f', -1, 64),
		strconv.FormatFloat(s.feel, 'f', -1, 64),
		s.date,
		s.notes,
	})
	m.f.ctxLabel = s.date
	return m, nil
}

func (m tuiModel) sleepDelete() (tea.Model, tea.Cmd) {
	if len(m.sleep) == 0 {
		return m, nil
	}
	s := m.sleep[m.sleepCur]
	m.mode = modeConfirm
	m.pendingDelete = pendingDelete{kind: "sleep", dateKey: s.date, label: fmt.Sprintf("sleep checkin for %s", s.date)}
	return m, nil
}

// ---------- sleep form submit handler ----------

func (m tuiModel) submitSleepSave() (tea.Model, tea.Cmd) {
	hi, qi, fi, wi, di, ni := 0, 1, 2, 3, 4, 5
	if m.formPurpose == "sleep_update" {
		wi, hi, qi, fi, di, ni = 0, 1, 2, 3, 4, 5
	}
	hoursRaw := m.formValue(hi)
	qualityRaw := m.formValue(qi)
	feelRaw := m.formValue(fi)
	waterRaw := m.formValue(wi)
	dayRaw := m.formValue(di)
	notes := m.formValue(ni)

	day := util.TodayDate()
	if m.formPurpose == "sleep_update" {
		day = m.f.ctxLabel
	}
	if dayRaw != "" {
		if _, err := time.Parse("2006-01-02", dayRaw); err != nil {
			return m.rejectForm("Day must be YYYY-MM-DD.")
		}
		if m.formPurpose == "sleep_update" && dayRaw != day {
			return m.rejectForm("Day can't be changed here — delete and re-add the checkin.")
		}
		day = dayRaw
	}

	hours, err := strconv.ParseFloat(hoursRaw, 64)
	if err != nil || hours < 0 || hours > 24 {
		return m.rejectForm("Hours must be a number 0-24.")
	}
	quality, err := strconv.ParseFloat(qualityRaw, 64)
	if err != nil || quality < 1 || quality > 10 {
		return m.rejectForm("Quality must be a number 1-10.")
	}
	feel, err := strconv.ParseFloat(feelRaw, 64)
	if err != nil || feel < 1 || feel > 10 {
		return m.rejectForm("Feel must be a number 1-10.")
	}
	var waterPtr *float64
	if waterRaw != "" {
		w, err := strconv.ParseFloat(waterRaw, 64)
		if err != nil || w < 0 || w > 10 {
			return m.rejectForm("Water must be a number 0-10 (liters).")
		}
		waterPtr = &w
	}

	err = tuiStore.SaveCheckin(store.CheckinInput{
		Date:         day,
		SleepHours:   hours,
		SleepQuality: quality,
		Feel:         feel,
		Water:        waterPtr,
		Notes:        notes,
	})
	if err != nil {
		return m.failForm(err)
	}
	return m.finishForm(fmt.Sprintf("Checkin saved for %s.", day))
}
