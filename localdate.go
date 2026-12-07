package localdate

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// LocalDate stores a date in local (e.g. UK) timezone without the time.
type LocalDate struct {
	t time.Time
}

// NewLocalDate returns a LocalDate for the given year, month, day
func NewLocalDate(year int, month time.Month, day int) LocalDate {
	time := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	return LocalDate{t: time}
}

// NewLocalDateFromTime returns a LocalDate for the given year, month, day
func NewLocalDateFromTime(t time.Time) LocalDate {
	timeJustDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	return LocalDate{t: timeJustDate}
}

// NewLocalDateFromISO returns a LocalDate from e.g. "2023-09-15"
func NewLocalDateFromISO(isodate string) (LocalDate, error) {

	match, err := regexp.MatchString(`^\d{4}-\d{2}-\d{2}$`, isodate)
	if err != nil {
		return LocalDate{}, err
	} else if !match {
		return LocalDate{}, fmt.Errorf("invalid isodate `%s`, expected YYYY-MM-DD", isodate)
	}

	t, err := time.Parse("2006-01-02", isodate)
	if err != nil {
		return LocalDate{}, err
	}

	return NewLocalDateFromTime(t), nil
}

// UnmarshalJSON parses the JSON date (e.g. `"2019-06-21"` - note the extra " pair)
func (ld *LocalDate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		ld.t = time.Time{}
		return nil
	}
	// parse and set the ld.Time variable

	t, err := time.Parse(isoDateFormat, strings.Trim(string(data), "\""))
	if err != nil {
		return err
	}
	ld.t = t
	return nil
}

// Format passes through to time.Format
func (ld LocalDate) Format(theFormat string) string {
	return ld.t.Format(theFormat)
}

// MarshalJSON converts the LocalDate into a JSON representation
func (ld LocalDate) MarshalJSON() ([]byte, error) {
	if ld.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(ld.t.Format(isoDateFormat))
}

// String returns e.g. "2019-06-25" or "LocalDate(nil)"
func (ld LocalDate) String() string {
	if ld.IsZero() {
		return "LocalDate(nil)"
	}

	return ld.ISO()
}

// ISO returns the ISO date e.g. "2024-05-08".
// You must check IsZero() before calling this.
func (ld LocalDate) ISO() string {
	if ld.IsZero() {
		return ""
	}
	return ld.t.Format(isoDateFormat)
}

// Scan implements sql.Scanner, to convert a column to a LocalDate. It accepts
// time.Time (e.g. Postgres DATE) or an ISO date string e.g. "2024-05-08"
// (e.g. SQLite TEXT).
func (ld *LocalDate) Scan(src interface{}) error {
	if src == nil {
		ld.t = time.Time{}
		return nil
	}

	switch src := src.(type) {
	case time.Time:
		ld.t = src
		return nil

	case string:
		parsed, err := NewLocalDateFromISO(src)
		if err != nil {
			return err
		}
		*ld = parsed
		return nil

	case []byte:
		return ld.Scan(string(src))

	default:
		return fmt.Errorf("can't scan that type: `%v`", src)
	}
}

// Value converts a LocalDate into a driver-supported type that can be used as an input to an
// SQL statement.
// In this case it's either nil (for SQL NULL) or a string e.g. "2024-05-07"
func (ld LocalDate) Value() (driver.Value, error) {
	if ld.IsZero() {
		// Store as NULL in the database.
		return nil, nil
	}
	return driver.Value(ld.t.Format(isoDateFormat)), nil
}

// Pretty formats the date e.g. 'Thursday 28th September 2019'
// You must check IsZero() before calling this.
func (ld LocalDate) Pretty() string {
	if ld.IsZero() {
		return ""
	}

	return ld.t.Format(prettyDateFormat)
}

// PrettyMonthYear formats the date e.g. 'September '19'
// You must check IsZero() before calling this.
func (ld LocalDate) PrettyMonthYear() string {
	if ld.IsZero() {
		return ""
	}

	return ld.t.Format(prettyMontyYearFormat)
}

// Before returns the duration between this date and `other`
// You must check IsZero() before calling this.
func (ld LocalDate) Before(other LocalDate) bool {
	if ld.IsZero() {
		return false
	}

	return ld.Sub(other) < 0
}

// Sub returns the duration between this date and `other`
// You must check IsZero() before calling this.
func (ld LocalDate) Sub(other LocalDate) (days int64) {
	if ld.IsZero() {
		return 0
	}

	return int64(ld.t.Sub(other.t) / (time.Hour * 24))
}

// Equal returns true if ld and other are the same date
func (ld LocalDate) Equal(other LocalDate) bool {
	return ld.t.Equal(other.t)
}

// Add returns the date that is `days` after this date.
// You must check IsZero() before calling this.
func (ld LocalDate) Add(days int) LocalDate {
	if ld.IsZero() {
		return ld
	}

	t := ld.t.Add(time.Duration(days) * 24 * time.Hour)
	return NewLocalDateFromTime(t)
}

// IsPast returns true if ld is in the past relative to `now`
// You must check IsZero() before calling this.
func (ld LocalDate) IsPast(now time.Time) bool {
	if ld.IsZero() {
		return false
	}

	today := NewLocalDateFromTime(now)
	return ld.Sub(today) < 0
}

// Year returns the time.Year of the date
// You must check IsZero() before calling this.
func (ld LocalDate) Year() int {
	if ld.IsZero() {
		return 0
	}
	return ld.t.Year()
}

// Month returns the time.Month of the date
// You must check IsZero() before calling this.
func (ld LocalDate) Month() time.Month {
	if ld.IsZero() {
		return 0
	}
	return ld.t.Month()
}

// Day returns the time.Day of the date
// You must check IsZero() before calling this.
func (ld LocalDate) Day() int {
	if ld.IsZero() {
		return 0
	}
	return ld.t.Day()
}

// IsWeekend returns true if ld is a Saturday or Sunday.
// You must check IsZero() before calling this.
func (ld LocalDate) IsWeekend() bool {
	if ld.IsZero() {
		return false
	}
	weekday := ld.t.Weekday()
	return weekday == time.Saturday || weekday == time.Sunday
}

// IsZero reports whether date represents the zero date instant,
// January 1, year 1 (UTC).
func (ld LocalDate) IsZero() bool {
	return ld.t.Year() == 1 && ld.t.Month() == 1 && ld.t.Day() == 1
}

// IsNotZero returns true if the LocalDate has been set.
func (ld LocalDate) IsNotZero() bool {
	return !ld.IsZero()
}

const prettyDateFormat = "Monday 02 January 2006"
const prettyMontyYearFormat = "January ‘06"
const isoDateFormat = "2006-01-02" // yyyy-mm-dd
