package util

import "time"

const (
	DateLayout      = "2006-01-02"
	TimeLayout      = "15:04"
	DateTimeLayout  = "2006-01-02 15:04"
	TimestampLayout = "2006-01-02 15:04:05"
)

// DisplayLocation is the timezone calendar days are grouped in.
var DisplayLocation = loadDisplayLocation()

func loadDisplayLocation() *time.Location {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		return time.Local
	}
	return loc
}

// SetDisplayLocation overrides the display timezone at runtime (used by config).
func SetDisplayLocation(name string) error {
	loc, err := time.LoadLocation(name)
	if err != nil {
		return err
	}
	DisplayLocation = loc
	return nil
}

// Now returns the current time in the display timezone.
func Now() time.Time { return time.Now().In(DisplayLocation) }

// TodayDate returns today's date in the display timezone as YYYY-MM-DD.
func TodayDate() string { return Now().Format(DateLayout) }

// CurrentWeekStart returns this week's Monday in the display timezone.
func CurrentWeekStart() string { return MondayOf(Now()).Format(DateLayout) }

// DateOnly normalizes stored date values (YYYY-MM-DD or RFC3339 timestamps)
// to the YYYY-MM-DD form used for display and comparisons.
func DateOnly(raw string) string {
	if len(raw) >= 10 {
		return raw[:10]
	}
	return raw
}

// FormatLocalTimestamp parses a stored timestamp and renders it in the display
// timezone. Unparseable values are returned unchanged.
func FormatLocalTimestamp(raw, layout string) string {
	t, err := ParseTimestamp(raw)
	if err != nil {
		return raw
	}
	return t.In(DisplayLocation).Format(layout)
}
