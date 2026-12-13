package bars

import (
	"strings"
	"testing"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

var nse = market.IndiaNSE

func at(m market.Market, s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, m.Location())
	if err != nil {
		panic(err)
	}
	return t
}

func bar(m market.Market, s string, price float64) market.Bar {
	return market.Bar{Start: at(m, s), Open: price, High: price + 1, Low: price - 1, Close: price, Volume: 10}
}

func TestComplete(t *testing.T) {
	cases := []struct {
		name     string
		iv       market.Interval
		bar, now string
		want     bool
	}{
		{"yesterday", market.D1, "2026-12-10 09:15", "2026-12-11 10:00", true},
		{"today, open", market.D1, "2026-12-11 09:15", "2026-12-11 15:00", false},
		{"today, inside delay", market.D1, "2026-12-11 09:15", "2026-12-11 15:40", false},
		{"today, after delay", market.D1, "2026-12-11 09:15", "2026-12-11 15:45", true},
		{"hour bar running", market.H1, "2026-12-11 10:15", "2026-12-11 11:00", false},
		{"hour bar done", market.H1, "2026-12-11 10:15", "2026-12-11 11:30", true},
		{"short last hour", market.H1, "2026-12-11 15:15", "2026-12-11 15:45", true},
		{"week running", market.W1, "2026-12-07 09:15", "2026-12-10 18:00", false},
		{"week over on Friday", market.W1, "2026-12-07 09:15", "2026-12-11 16:00", true},
		{"last week", market.W1, "2026-11-30 09:15", "2026-12-07 10:00", true},
		{"month running", market.MO1, "2026-12-01 09:15", "2026-12-11 16:00", false},
		{"last month", market.MO1, "2026-11-02 09:15", "2026-12-01 10:00", true},
		{"week before a Sunday session", market.W1, "2026-01-27 09:15", "2026-01-30 16:00", false},
		{"past the calendar, today", market.D1, "2027-01-04 09:15", "2027-01-04 20:00", false},
		{"past the calendar, yesterday", market.D1, "2027-01-04 09:15", "2027-01-05 08:00", true},
	}
	for _, c := range cases {
		b := market.Bar{Start: at(nse, c.bar)}
		if got := Complete(b, c.iv, nse, at(nse, c.now), nil); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
	// Outside the calendar, the provider's session decides about today.
	b := market.Bar{Start: at(nse, "2027-01-04 09:15")}
	session := &market.Session{Start: b.Start, End: at(nse, "2027-01-04 15:30")}
	if !Complete(b, market.D1, nse, at(nse, "2027-01-04 16:00"), session) {
		t.Error("provider session was ignored")
	}
}

func TestResample(t *testing.T) {
	daily := []market.Bar{
		bar(nse, "2026-12-04 09:15", 10), bar(nse, "2026-12-07 09:15", 20), bar(nse, "2026-12-08 09:15", 30),
	}
	weeks := Resample(daily, market.W1, nse)
	if len(weeks) != 2 || weeks[1].Open != 20 || weeks[1].Close != 30 || weeks[1].High != 31 || weeks[1].Low != 19 ||
		weeks[1].Volume != 20 {
		t.Errorf("weeks: %+v", weeks)
	}
	var hourly []market.Bar
	for _, h := range []string{"09:15", "10:15", "11:15", "12:15", "13:15", "14:15", "15:15"} {
		hourly = append(hourly, bar(nse, "2026-12-11 "+h, 10))
	}
	four := Resample(hourly, market.H4, nse)
	if len(four) != 2 || four[0].Start.Format("15:04") != "09:15" || four[1].Start.Format("15:04") != "13:15" ||
		four[0].Volume != 40 || four[1].Volume != 30 {
		t.Errorf("4h: %+v", four)
	}
}

func series(bs ...market.Bar) market.Series {
	return market.Series{Instrument: market.Instrument{Symbol: "X.NS"}, Interval: market.D1, Bars: bs}
}

func TestCheck(t *testing.T) {
	now := at(nse, "2026-01-19 10:00")
	holiday := market.Bar{Start: at(nse, "2026-01-15 09:15"), Open: 5, High: 5, Low: 5, Close: 5}
	good, warnings, err := Check(series(bar(nse, "2026-01-14 09:15", 10), holiday, bar(nse, "2026-01-16 09:15", 11)), nse, now)
	if err != nil || len(good) != 2 || len(warnings) != 0 {
		t.Fatalf("placeholder: %d bars, %v, %v", len(good), warnings, err)
	}

	broken := bar(nse, "2026-01-16 09:15", 10)
	broken.Low = 50
	if _, _, err := Check(series(bar(nse, "2026-01-14 09:15", 10), broken), nse, now); err == nil ||
		err.Code != market.DataQualityBlocked || len(err.Problems) != 1 {
		t.Errorf("broken recent bar: %v", err)
	}

	_, warnings, err = Check(series(bar(nse, "2026-01-09 09:15", 10), bar(nse, "2026-01-16 09:15", 20)), nse, now)
	all := strings.Join(warnings, "; ")
	if err != nil || !strings.Contains(all, "trading days without a bar: 3") || !strings.Contains(all, "more than 40%") {
		t.Errorf("gap and jump: %v %v", warnings, err)
	}

	_, warnings, _ = Check(series(bar(nse, "2026-01-12 09:15", 10)), nse, now)
	if !strings.Contains(strings.Join(warnings, "; "), "although the market has traded since") {
		t.Errorf("stale: %v", warnings)
	}
}

func TestIntradayStubAndVolume(t *testing.T) {
	now := at(nse, "2026-12-11 16:00")
	s := series(bar(nse, "2026-12-11 14:15", 10), bar(nse, "2026-12-11 15:15", 10), bar(nse, "2026-12-11 15:30", 10))
	s.Interval = market.H1
	got, _, err := Check(s, nse, now)
	if err != nil || len(got) != 2 {
		t.Fatalf("a quote at the close is not a bar: %d %v", len(got), err)
	}

	open, later := bar(nse, "2026-12-11 09:15", 10), bar(nse, "2026-12-11 10:15", 10)
	open.Volume = 0
	if VolumeProblem([]market.Bar{open, later}, market.H1, nse) == "" {
		t.Error("missing opening volume was not noticed")
	}
	if why := VolumeProblem([]market.Bar{open, later}, market.D1, nse); why != "" {
		t.Errorf("daily: %s", why)
	}
	later.Volume = 0
	if VolumeProblem([]market.Bar{open, later}, market.D1, nse) == "" {
		t.Error("no volume at all was not noticed")
	}
}

func TestOneBadRowDoesNotBlock(t *testing.T) {
	now := at(nse, "2026-12-11 16:00")
	bad := bar(nse, "2026-12-09 09:15", 10)
	bad.Low = 50
	good, warnings, err := Check(series(bar(nse, "2026-12-08 09:15", 10), bad, bar(nse, "2026-12-10 09:15", 10),
		bar(nse, "2026-12-11 09:15", 10)), nse, now)
	if err != nil || len(good) != 3 || !strings.Contains(strings.Join(warnings, " "), "broken rows were dropped: 2026-12-09") {
		t.Errorf("one bad row: %d bars, %v, %v", len(good), warnings, err)
	}
	rows := []market.Bar{bad, bad, bad, bar(nse, "2026-12-11 09:15", 10)}
	if _, _, err := Check(series(rows...), nse, now); err == nil || err.Code != market.DataQualityBlocked {
		t.Errorf("three bad rows: %v", err)
	}
}

func TestBrokenLatestRow(t *testing.T) {
	bad := bar(nse, "2026-12-11 09:15", 10)
	bad.Low = 50
	good := bar(nse, "2026-12-10 09:15", 10)
	rows, warnings, err := Check(series(good, bad), nse, at(nse, "2026-12-11 11:00"))
	if err != nil || len(rows) != 1 || !strings.Contains(strings.Join(warnings, " "), "unfinished") {
		t.Errorf("forming: %d bars, %v, %v", len(rows), warnings, err)
	}
	bad.Start = at(nse, "2026-12-11 15:25")
	s := series(good, bad, bar(nse, "2026-12-11 15:30", 10))
	s.Interval = market.M5
	if _, _, err := Check(s, nse, at(nse, "2026-12-11 16:00")); err == nil || err.Code != market.DataQualityBlocked {
		t.Errorf("broken bar before a close quote: %v", err)
	}
}
