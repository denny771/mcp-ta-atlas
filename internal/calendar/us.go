package calendar

import "time"

// NYSE and Nasdaq holidays, computed from the exchange's published rules
// (https://www.nyse.com/markets/hours-calendars), plus one-off closures.

var usOneOff = map[string]bool{
	"2001-09-11": true, "2001-09-12": true, "2001-09-13": true, "2001-09-14": true,
	"2004-06-11": true, "2007-01-02": true, "2012-10-29": true, "2012-10-30": true,
	"2018-12-05": true, "2025-01-09": true,
}

// nth returns the n-th given weekday of a month.
func nth(y int, m time.Month, wd time.Weekday, n int) time.Time {
	d := date(y, m, 1)
	offset := (int(wd) - int(d.Weekday()) + 7) % 7
	return d.AddDate(0, 0, offset+7*(n-1))
}

func last(y int, m time.Month, wd time.Weekday) time.Time {
	d := date(y, m+1, 1).AddDate(0, 0, -1)
	return d.AddDate(0, 0, -((int(d.Weekday()) - int(wd) + 7) % 7))
}

// easter is Easter Sunday (anonymous Gregorian computus).
func easter(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return date(y, time.Month(n/31), n%31+1)
}

// observed moves a fixed holiday that falls on a weekend.
func observed(d time.Time) time.Time {
	switch d.Weekday() {
	case time.Saturday:
		return d.AddDate(0, 0, -1)
	case time.Sunday:
		return d.AddDate(0, 0, 1)
	}
	return d
}

func usHoliday(d time.Time) bool {
	if usOneOff[d.Format(time.DateOnly)] {
		return true
	}
	y := d.Year()
	// New Year's Day on a Saturday is not observed on the Friday before.
	newYear := date(y, time.January, 1)
	if newYear.Weekday() == time.Sunday {
		newYear = newYear.AddDate(0, 0, 1)
	}
	days := []time.Time{
		newYear,
		nth(y, time.January, time.Monday, 3),    // Martin Luther King Jr. Day
		nth(y, time.February, time.Monday, 3),   // Washington's Birthday
		easter(y).AddDate(0, 0, -2),             // Good Friday
		last(y, time.May, time.Monday),          // Memorial Day
		observed(date(y, time.July, 4)),         // Independence Day
		nth(y, time.September, time.Monday, 1),  // Labor Day
		nth(y, time.November, time.Thursday, 4), // Thanksgiving
		observed(date(y, time.December, 25)),    // Christmas
	}
	if y >= 2022 {
		days = append(days, observed(date(y, time.June, 19))) // Juneteenth
	}
	for _, h := range days {
		if h.Equal(d) {
			return true
		}
	}
	return false
}

// usEarlyClose reports the usual 13:00 closes. It is only asked about trading days.
func usEarlyClose(d time.Time) bool {
	y := d.Year()
	switch {
	case d.Equal(nth(y, time.November, time.Thursday, 4).AddDate(0, 0, 1)):
		return true
	case d.Month() == time.December && d.Day() == 24:
		return true
	case d.Month() == time.July && d.Day() == 3:
		return true
	}
	return false
}
