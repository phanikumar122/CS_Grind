package calendar

import (
	"errors"
	"testing"
	"time"
)

func TestDateOfDayNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		day  int
		want string
	}{
		{day: 1, want: "2027-01-01"},
		{day: 2, want: "2027-01-02"},
		{day: 31, want: "2027-01-31"},
		{day: 32, want: "2027-02-01"},
		{day: 60, want: "2027-03-01"}, // 2027 is not a leap year
		{day: 365, want: "2027-12-31"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			got, err := DateOfDayNumber(tt.day)
			if err != nil {
				t.Fatalf("DateOfDayNumber(%d) error = %v", tt.day, err)
			}
			if got.Format(time.DateOnly) != tt.want {
				t.Fatalf("DateOfDayNumber(%d) = %s, want %s", tt.day, got.Format(time.DateOnly), tt.want)
			}
			if got.Location() != time.UTC || got.Hour() != 0 || got.Minute() != 0 || got.Second() != 0 {
				t.Fatalf("DateOfDayNumber(%d) must be a UTC midnight civil date, got %v", tt.day, got)
			}
		})
	}

	for _, bad := range []int{-1, 0, 366, 1000} {
		if _, err := DateOfDayNumber(bad); !errors.Is(err, ErrDayNumberOutOfRange) {
			t.Errorf("DateOfDayNumber(%d) error = %v, want ErrDayNumberOutOfRange", bad, err)
		}
	}
}

func TestDayNumberForDate(t *testing.T) {
	t.Parallel()

	for day := 1; day <= TotalDays; day++ {
		date, err := DateOfDayNumber(day)
		if err != nil {
			t.Fatalf("DateOfDayNumber(%d): %v", day, err)
		}
		got, err := DayNumberForDate(date)
		if err != nil {
			t.Fatalf("DayNumberForDate(%s): %v", date.Format(time.DateOnly), err)
		}
		if got != day {
			t.Fatalf("DayNumberForDate(%s) = %d, want %d", date.Format(time.DateOnly), got, day)
		}
	}

	for _, bad := range []time.Time{
		CivilDate(0, time.January, 1),
		CivilDate(10000, time.January, 1),
	} {
		if _, err := DayNumberForDate(bad); !errors.Is(err, ErrDateOutOfProgram) {
			t.Errorf("DayNumberForDate(%s) error = %v, want ErrDateOutOfProgram", bad.Format(time.DateOnly), err)
		}
	}
}

func TestTodayISTBoundaries(t *testing.T) {
	t.Parallel()

	ist := time.FixedZone("IST", 5*60*60+30*60)

	tests := []struct {
		name     string
		now      time.Time
		wantDate string
		phase    Phase
		day      int
		validDay bool
	}{
		{
			name:     "just before 2027 in IST",
			now:      time.Date(2026, time.December, 31, 23, 59, 59, 0, ist),
			wantDate: "2026-12-31",
			phase:    PhaseActive,
			day:      365,
			validDay: true,
		},
		{
			name:     "UTC is still 2026 but IST is day 1",
			now:      time.Date(2026, time.December, 31, 18, 30, 0, 0, time.UTC),
			wantDate: "2027-01-01",
			phase:    PhaseActive,
			day:      1,
			validDay: true,
		},
		{
			name:     "UTC is 2027 but IST is still 2026",
			now:      time.Date(2026, time.December, 31, 18, 29, 59, 0, time.UTC),
			wantDate: "2026-12-31",
			phase:    PhaseActive,
			day:      365,
			validDay: true,
		},
		{
			name:     "evening UTC rolls to next IST day",
			now:      time.Date(2027, time.March, 14, 20, 0, 0, 0, time.UTC),
			wantDate: "2027-03-15",
			phase:    PhaseActive,
			day:      74,
			validDay: true,
		},
		{
			name:     "last moment of program in IST",
			now:      time.Date(2027, time.December, 31, 23, 59, 59, 0, ist),
			wantDate: "2027-12-31",
			phase:    PhaseActive,
			day:      365,
			validDay: true,
		},
		{
			name:     "UTC is still Dec 31 but IST is 2028",
			now:      time.Date(2027, time.December, 31, 18, 30, 0, 0, time.UTC),
			wantDate: "2028-01-01",
			phase:    PhaseActive,
			day:      1,
			validDay: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gotDate := TodayIST(tt.now)
			if gotDate.Format(time.DateOnly) != tt.wantDate {
				t.Fatalf("TodayIST = %s, want %s", gotDate.Format(time.DateOnly), tt.wantDate)
			}
			if gotPhase := PhaseForIST(tt.now); gotPhase != tt.phase {
				t.Fatalf("PhaseForIST = %s, want %s", gotPhase, tt.phase)
			}
			day, ok := DayNumberForIST(tt.now)
			if ok != tt.validDay {
				t.Fatalf("DayNumberForIST ok = %v, want %v", ok, tt.validDay)
			}
			if ok && day != tt.day {
				t.Fatalf("DayNumberForIST = %d, want %d", day, tt.day)
			}
		})
	}
}

func TestAnnualCalendarRoundTrips(t *testing.T) {
	for _, year := range []int{2026, 2027, 2028, 2029, 2100, 2400} {
		want := 365
		if year == 2028 || year == 2400 {
			want = 366
		}
		if DaysInYear(year) != want {
			t.Fatalf("days in %d = %d", year, DaysInYear(year))
		}
		for day := 1; day <= want; day++ {
			date, err := DateInYear(year, day)
			if err != nil {
				t.Fatal(err)
			}
			got, err := DayNumberForDate(date)
			if err != nil || got != day || date.Year() != year {
				t.Fatalf("roundtrip %d/%d", year, day)
			}
			template := CurriculumDay(date)
			if template < 1 || template > 365 {
				t.Fatalf("template day %d", template)
			}
		}
	}
}
