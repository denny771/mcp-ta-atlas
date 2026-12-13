// Package bars checks, completes and resamples series of bars.
package bars

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/calendar"
	"github.com/denny771/mcp-ta-atlas/internal/market"
)

// Delay is added to a bar's end before it counts as complete, to allow for the
// provider's data delay.
const Delay = 15 * time.Minute

// The series is blocked when its latest row is broken, or when maxBroken or more
// of the latest Recent rows are. Other broken rows are dropped with a warning.
const (
	Recent    = 250
	maxBroken = 3
)

func dateOf(t time.Time, m market.Market) time.Time {
	y, mon, d := t.In(m.Location()).Date()
	return time.Date(y, mon, d, 0, 0, 0, 0, time.UTC)
}

func broken(b market.Bar) string {
	switch {
	case b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0:
		return "price not above zero"
	case b.High < b.Low*(1-1e-9):
		return "high below low"
	case b.Open > b.High*1.01 || b.Close > b.High*1.01 || b.Open < b.Low*0.99 || b.Close < b.Low*0.99:
		return "open or close far outside high-low"
	}
	return ""
}

// Check drops placeholder rows and applies the data quality gate. It returns the
// bars to use, the warnings, and an error if the series must not be used.
func Check(s market.Series, m market.Market, now time.Time) ([]market.Bar, []string, *market.Error) {
	var out []market.Bar
	var warnings, blocked []string
	index := strings.HasPrefix(s.Instrument.Symbol, "^")
	dropped, outside, unfinished, latest := 0, 0, 0, false

	for i, b := range s.Bars {
		flat := !(b.Volume > 0) && b.Open == b.High && b.High == b.Low && b.Low == b.Close
		if flat && !index && calendar.Lookup(m, b.Start).Status == calendar.Closed {
			continue // a holiday placeholder
		}
		if s.Interval.Intraday() {
			if day := calendar.Lookup(m, b.Start); !day.Close.IsZero() && !b.Start.Before(day.Close) {
				continue // a quote stamped at or after the close, not a bar
			}
		}
		why := broken(b)
		if why != "" && !Complete(b, s.Interval, m, now, s.Session) {
			unfinished++ // it may still be corrected, and analysis would leave it out
			continue
		}
		latest = why != "" // of the rows that are bars, not the last raw one
		if why != "" {
			if i >= len(s.Bars)-Recent {
				blocked = append(blocked, b.Start.Format(time.DateOnly)+": "+why)
			} else {
				dropped++
			}
			continue
		}
		if b.Open > b.High*(1+1e-6) || b.Close > b.High*(1+1e-6) || b.Open < b.Low*(1-1e-6) || b.Close < b.Low*(1-1e-6) {
			outside++
		}
		out = append(out, b)
	}
	if latest || len(blocked) >= maxBroken {
		if len(blocked) > 5 {
			blocked = blocked[len(blocked)-5:]
		}
		e := market.Errorf(market.DataQualityBlocked, "the recent data for %s is broken; try another interval or try later", s.Instrument.Symbol)
		e.Problems = blocked
		return nil, nil, e
	}
	if len(out) == 0 {
		return nil, nil, market.Errorf(market.NoData, "no usable bars for %s", s.Instrument.Symbol)
	}
	if n := len(s.Dropped); n > 0 {
		warnings = append(warnings, fmt.Sprintf("%d rows with missing prices were dropped", n))
	}
	if n := len(s.Unadjusted); n > 0 {
		warnings = append(warnings, fmt.Sprintf("%d bars have no adjusted close and carry no dividend adjustment", n))
	}
	silent := 0
	for _, b := range out {
		if math.IsNaN(b.Volume) {
			silent++
		}
	}
	if silent > 0 {
		warnings = append(warnings, fmt.Sprintf("%d rows have no volume figure", silent))
	}
	if unfinished > 0 {
		warnings = append(warnings, fmt.Sprintf("%d broken unfinished rows were dropped", unfinished))
	}
	if dropped > 0 {
		warnings = append(warnings, fmt.Sprintf("%d broken older rows were dropped", dropped))
	}
	if len(blocked) > 0 {
		warnings = append(warnings, "broken rows were dropped: "+strings.Join(blocked, "; "))
	}
	if outside > 0 {
		warnings = append(warnings, fmt.Sprintf("%d bars have open or close slightly outside high-low", outside))
	}

	recent := out[max(0, len(out)-Recent):]
	zero, jumps := 0, []string{}
	for i, b := range recent {
		if b.Volume == 0 && !index {
			zero++
		}
		if i > 0 && !s.Interval.Intraday() && math.Abs(b.Close/recent[i-1].Close-1) > 0.4 {
			jumps = append(jumps, b.Start.Format(time.DateOnly))
		}
	}
	if zero > 0 {
		warnings = append(warnings, fmt.Sprintf("%d recent bars have zero volume", zero))
	}
	if len(jumps) > 0 {
		warnings = append(warnings, "close moved more than 40% on "+strings.Join(jumps, ", "))
	}

	last := dateOf(out[len(out)-1].Start, m)
	if prev, _, ok := calendar.Previous(m, now); ok && last.Before(dateOf(prev, m)) {
		warnings = append(warnings, "latest bar is "+last.Format(time.DateOnly)+" although the market has traded since")
	}
	if s.Interval == market.D1 {
		if w := missing(recent, m); w != "" {
			warnings = append(warnings, w)
		}
	}
	from, to := calendar.Coverage(m)
	if dateOf(now.Add(-time.Second), m).After(to) {
		warnings = append(warnings, "calendar_unknown: the "+string(m)+" calendar ends on "+to.Format(time.DateOnly))
	}
	if last.Before(from) {
		warnings = append(warnings, "calendar_unknown: the "+string(m)+" calendar starts on "+from.Format(time.DateOnly))
	}
	return out, warnings, nil
}

// missing reports full trading days that have no daily bar.
func missing(recent []market.Bar, m market.Market) string {
	have := map[time.Time]bool{}
	for _, b := range recent {
		have[dateOf(b.Start, m)] = true
	}
	first, last := dateOf(recent[0].Start, m), dateOf(recent[len(recent)-1].Start, m)
	var gaps []string
	for d := first; d.Before(last); d = d.AddDate(0, 0, 1) {
		day := calendar.Lookup(m, time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, m.Location()))
		if day.Status == calendar.Open && !day.Short && !have[d] {
			gaps = append(gaps, d.Format(time.DateOnly))
		}
	}
	if len(gaps) == 0 {
		return ""
	}
	return fmt.Sprintf("trading days without a bar: %d (latest %s)", len(gaps), gaps[len(gaps)-1])
}

// VolumeProblem says why volume in bars of the provider's interval cannot be used,
// or returns an empty string. Yahoo leaves the opening bar of NSE's 1m, 5m and 1h
// data without volume, which would quietly distort every volume reading.
func VolumeProblem(base []market.Bar, iv market.Interval, m market.Market) string {
	recent := base[max(0, len(base)-2*Recent):]
	open, _ := m.Hours()
	traded, opening, silent := 0, 0, 0
	for _, b := range recent {
		if b.Volume > 0 {
			traded++
		}
		if time.Duration(b.Start.Hour())*time.Hour+time.Duration(b.Start.Minute())*time.Minute == open {
			opening++
			if !(b.Volume > 0) {
				silent++
			}
		}
	}
	switch {
	case traded == 0:
		return "the data has no volume"
	case iv.Intraday() && opening > 0 && 2*silent > opening:
		return "the provider reports no volume for the opening bar at " + string(iv)
	}
	return ""
}

// Complete reports whether the bar can no longer change. When it cannot tell,
// it answers false.
func Complete(b market.Bar, iv market.Interval, m market.Market, now time.Time, session *market.Session) bool {
	bar, today := dateOf(b.Start, m), dateOf(now, m)
	switch iv {
	case market.W1, market.MO1:
		return periodComplete(bar, today, iv, m, now)
	}
	if bar.Before(today) {
		return true
	}
	if bar.After(today) {
		return false
	}
	var end time.Time
	day := calendar.Lookup(m, b.Start)
	switch {
	case day.Status == calendar.Open && !day.Close.IsZero():
		end = day.Close
	case session != nil && dateOf(session.End, m).Equal(bar):
		end = session.End
	}
	if d := iv.Duration(); d > 0 {
		if barEnd := b.Start.Add(d); end.IsZero() || barEnd.Before(end) {
			end = barEnd
		}
	}
	return !end.IsZero() && !now.Before(end.Add(Delay))
}

func samePeriod(a, b time.Time, iv market.Interval) bool {
	if iv == market.MO1 {
		return a.Year() == b.Year() && a.Month() == b.Month()
	}
	ay, aw := a.ISOWeek()
	by, bw := b.ISOWeek()
	return ay == by && aw == bw
}

// periodComplete reports whether a week or month is over: either the date has moved
// into a later one, or the calendar shows that no session is left in it.
func periodComplete(bar, today time.Time, iv market.Interval, m market.Market, now time.Time) bool {
	if !samePeriod(bar, today, iv) {
		return bar.Before(today)
	}
	for d := today; samePeriod(d, today, iv); d = d.AddDate(0, 0, 1) {
		day := calendar.Lookup(m, time.Date(d.Year(), d.Month(), d.Day(), 12, 0, 0, 0, m.Location()))
		switch day.Status {
		case calendar.Unknown:
			// Before the calendar starts, a weekend is safely taken as closed.
			from, _ := calendar.Coverage(m)
			if d.Before(from) && (d.Weekday() == time.Saturday || d.Weekday() == time.Sunday) {
				continue
			}
			return false
		case calendar.Open:
			if d.After(today) || day.Close.IsZero() || now.Before(day.Close.Add(Delay)) {
				return false
			}
		}
	}
	return true
}

func merge(into *market.Bar, b market.Bar) {
	into.High = math.Max(into.High, b.High)
	into.Low = math.Min(into.Low, b.Low)
	into.Close = b.Close
	into.Volume += b.Volume
}

func group(bars []market.Bar, key func(market.Bar) string, start func(market.Bar) time.Time) []market.Bar {
	var out []market.Bar
	prev := ""
	for _, b := range bars {
		if k := key(b); k != prev {
			prev = k
			b.Start = start(b)
			out = append(out, b)
			continue
		}
		merge(&out[len(out)-1], b)
	}
	return out
}

// Resample builds iv from bars of iv.Base(), oldest first. Other intervals are
// returned unchanged.
func Resample(base []market.Bar, iv market.Interval, m market.Market) []market.Bar {
	own := func(b market.Bar) time.Time { return b.Start }
	switch iv {
	case market.W1:
		return group(base, func(b market.Bar) string {
			y, w := b.Start.ISOWeek()
			return fmt.Sprint(y, "-", w)
		}, own)
	case market.MO1:
		return group(base, func(b market.Bar) string { return b.Start.Format("2006-01") }, own)
	case market.H4:
		// Buckets are anchored to the session open, so the last one of a day is short.
		open, _ := m.Hours()
		bucket := func(b market.Bar) time.Time {
			y, mon, d := b.Start.Date()
			first := time.Date(y, mon, d, int(open/time.Hour), int(open/time.Minute)%60, 0, 0, b.Start.Location())
			n := b.Start.Sub(first) / (4 * time.Hour)
			if b.Start.Before(first) {
				n = 0
			}
			return first.Add(n * 4 * time.Hour)
		}
		return group(base, func(b market.Bar) string { return bucket(b).Format(time.RFC3339) }, bucket)
	}
	return base
}

// Short reports whether an intraday bar is cut off by the end of its session.
func Short(b market.Bar, iv market.Interval, m market.Market) bool {
	day := calendar.Lookup(m, b.Start)
	return iv.Intraday() && !day.Close.IsZero() && b.Start.Add(iv.Duration()).After(day.Close)
}
