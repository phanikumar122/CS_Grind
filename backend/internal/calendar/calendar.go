// Package calendar holds the program calendar rules. All program days are
// Asia/Kolkata calendar days, with a fresh plan for every calendar year.
package calendar

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata" // embed the timezone database for minimal containers
)

// TotalDays and CurriculumYear describe the original, reusable curriculum template.
// Runtime calendars must use DaysInYear and DateInYear instead.
const TotalDays = 365
const CurriculumYear = 2027

// Phase is the program phase for a given IST date.
type Phase string

const (
	PhaseBeforeStart Phase = "BEFORE_START"
	PhaseActive      Phase = "ACTIVE"
	PhaseAfterEnd    Phase = "AFTER_END"
)

var (
	// IST is the program timezone. Loaded once at startup; failure would mean
	// the embedded timezone data is corrupt, so panicking is appropriate.
	IST = mustLoadLocation("Asia/Kolkata")

	// ProgramStart and ProgramEnd are civil dates represented at 00:00 UTC.
	// Civil dates are used for PostgreSQL `date` values and day arithmetic;
	// they do not represent instants.
	ProgramStart = CivilDate(CurriculumYear, time.January, 1)
	ProgramEnd   = ProgramStart.AddDate(0, 0, TotalDays-1)
)

var (
	ErrDayNumberOutOfRange = errors.New("day number is outside the selected calendar")
	ErrDateOutOfProgram    = errors.New("date is outside supported calendar years")
)

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("load timezone %q: %v", name, err))
	}
	return loc
}

// CivilDate returns a date-only value at 00:00 UTC for the given calendar day.
func CivilDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// TodayIST converts an instant to the civil date currently in effect in IST.
func TodayIST(now time.Time) time.Time {
	t := now.In(IST)
	return CivilDate(t.Year(), t.Month(), t.Day())
}

// DateOfDayNumber returns the civil date for a program day (1..365).
func DateOfDayNumber(dayNumber int) (time.Time, error) {
	if dayNumber < 1 || dayNumber > TotalDays {
		return time.Time{}, fmt.Errorf("%w: got %d", ErrDayNumberOutOfRange, dayNumber)
	}
	return ProgramStart.AddDate(0, 0, dayNumber-1), nil
}

// YearStart and YearEnd return UTC civil dates bounding a calendar year.
func YearStart(year int) time.Time { return CivilDate(year, time.January, 1) }
func YearEnd(year int) time.Time   { return CivilDate(year, time.December, 31) }

// DaysInYear accounts for Gregorian leap-year and century rules.
func DaysInYear(year int) int { return YearEnd(year).YearDay() }

// DateInYear returns an annual day, including day 366 in leap years.
func DateInYear(year, dayNumber int) (time.Time, error) {
	if year < 1 || year > 9999 {
		return time.Time{}, ErrDateOutOfProgram
	}
	if dayNumber < 1 || dayNumber > DaysInYear(year) {
		return time.Time{}, fmt.Errorf("%w: got %d for year %d", ErrDayNumberOutOfRange, dayNumber, year)
	}
	return YearStart(year).AddDate(0, 0, dayNumber-1), nil
}

// CurriculumDay maps month/day to the reusable 365-day curriculum. February 29
// is an extra revision day based on February 28; March onward keeps its topics.
func CurriculumDay(date time.Time) int {
	day := date.YearDay()
	if DaysInYear(date.Year()) == 366 && (date.Month() > time.February || (date.Month() == time.February && date.Day() == 29)) {
		day--
	}
	return day
}

func IsLeapDay(date time.Time) bool { return date.Month() == time.February && date.Day() == 29 }

// DayNumberForDate returns the day within the date's own calendar year.
func DayNumberForDate(date time.Time) (int, error) {
	if date.Year() < 1 || date.Year() > 9999 {
		return 0, ErrDateOutOfProgram
	}
	return date.YearDay(), nil
}

func DayNumberForIST(now time.Time) (int, bool) {
	day, err := DayNumberForDate(TodayIST(now))
	return day, err == nil
}

// Each year has its own active annual program; there is no fixed final year.
func PhaseForDate(date time.Time) Phase { return PhaseActive }
func PhaseForIST(now time.Time) Phase   { return PhaseForDate(TodayIST(now)) }
