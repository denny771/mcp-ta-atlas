// Package calendar knows which days each market trades.
//
// US holidays are computed from the exchange's published rules. Indian holidays are
// embedded data (see NOTICE) plus our own additions.
package calendar

import (
	"bufio"
	_ "embed"
	"strings"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

// Status says whether a market trades on a date.
type Status int

const (
	Unknown Status = iota // the date is outside the calendar's coverage
	Closed
	Open
)

// Day describes one date on one market.
type Day struct {
	Status Status
	// Open and Close are zero when the hours of a short session are not known.
	Open, Close time.Time
	Short       bool
}

//go:embed india_holidays.txt
var indiaHolidays string

//go:embed india_overrides.txt
var indiaOverrides string

type special struct {
	open, close string // "HH:MM", empty if not known
}

var (
	indiaClosed  = parseDates(indiaHolidays)
	indiaSpecial = parseOverrides(indiaOverrides)
)

func lines(s string) [][]string {
	var out [][]string
	sc := bufio.NewScanner(strings.NewReader(s))
	for sc.Scan() {
		line, _, _ := strings.Cut(sc.Text(), "#")
		if f := strings.Fields(line); len(f) > 0 {
			out = append(out, f)
		}
	}
	return out
}

func parseDates(s string) map[string]bool {
	out := map[string]bool{}
	for _, f := range lines(s) {
		out[f[0]] = true
	}
	return out
}

func parseOverrides(s string) map[string]special {
	out := map[string]special{}
	for _, f := range lines(s) {
		var sp special
		if len(f) == 3 {
			sp = special{f[1], f[2]}
		}
		out[f[0]] = sp
	}
	return out
}

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Coverage returns the first and last dates the calendar can answer for.
func Coverage(m market.Market) (from, to time.Time) {
	if m.India() {
		return date(2015, 1, 1), date(2026, 12, 31)
	}
	return date(2000, 1, 1), date(2027, 12, 31)
}

// Lookup describes the calendar date of t, read in the exchange time zone.
func Lookup(m market.Market, t time.Time) Day {
	loc := m.Location()
	y, mon, d := t.In(loc).Date()
	day := date(y, mon, d)
	from, to := Coverage(m)
	if day.Before(from) || day.After(to) {
		return Day{Status: Unknown}
	}
	at := func(offset time.Duration) time.Time {
		return time.Date(y, mon, d, int(offset/time.Hour), int(offset/time.Minute)%60, 0, 0, loc)
	}
	open, close := m.Hours()
	regular := Day{Status: Open, Open: at(open), Close: at(close)}
	weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
	key := day.Format(time.DateOnly)

	if m.India() {
		if sp, ok := indiaSpecial[key]; ok {
			if sp.open == "" {
				return Day{Status: Open, Short: true}
			}
			clock := func(s string) time.Time {
				c, err := time.Parse("15:04", s)
				if err != nil {
					panic(err)
				}
				return at(time.Duration(c.Hour())*time.Hour + time.Duration(c.Minute())*time.Minute)
			}
			return Day{Status: Open, Open: clock(sp.open), Close: clock(sp.close)}
		}
		if weekend || indiaClosed[key] {
			return Day{Status: Closed}
		}
		return regular
	}

	if weekend || usHoliday(day) {
		return Day{Status: Closed}
	}
	if usEarlyClose(day) {
		regular.Close, regular.Short = at(13*time.Hour), true
	}
	return regular
}

// Previous returns the last known open day strictly before the date of t.
func Previous(m market.Market, t time.Time) (time.Time, Day, bool) {
	return step(m, t, -1)
}

// Next returns the first known open day strictly after the date of t.
func Next(m market.Market, t time.Time) (time.Time, Day, bool) {
	return step(m, t, 1)
}

func step(m market.Market, t time.Time, dir int) (time.Time, Day, bool) {
	d := t.In(m.Location())
	y, mon, dd := d.Date()
	d = time.Date(y, mon, dd, 12, 0, 0, 0, m.Location())
	for range 30 {
		d = d.AddDate(0, 0, dir)
		day := Lookup(m, d)
		switch day.Status {
		case Open:
			return d, day, true
		case Unknown:
			return time.Time{}, day, false
		}
	}
	return time.Time{}, Day{}, false
}
