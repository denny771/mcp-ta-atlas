package calendar

import (
	"testing"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

func day(m market.Market, s string) time.Time {
	t, err := time.ParseInLocation(time.DateOnly, s, m.Location())
	if err != nil {
		panic(err)
	}
	return t.Add(12 * time.Hour)
}

func TestUSHolidays2026(t *testing.T) {
	// https://www.nyse.com/markets/hours-calendars
	closed := []string{"2026-01-01", "2026-01-19", "2026-02-16", "2026-04-03", "2026-05-25",
		"2026-06-19", "2026-07-03", "2026-09-07", "2026-11-26", "2026-12-25", "2025-01-09"}
	for _, d := range closed {
		if got := Lookup(market.US, day(market.US, d)).Status; got != Closed {
			t.Errorf("%s: status %v", d, got)
		}
	}
	for _, d := range []string{"2026-01-02", "2021-12-31", "2026-12-11"} {
		if got := Lookup(market.US, day(market.US, d)).Status; got != Open {
			t.Errorf("%s: status %v", d, got)
		}
	}
	early := Lookup(market.US, day(market.US, "2026-11-27"))
	if !early.Short || early.Close.Hour() != 13 {
		t.Errorf("day after Thanksgiving: %+v", early)
	}
}

func TestIndia(t *testing.T) {
	cases := map[string]Status{
		"2026-01-15": Closed, // municipal elections
		"2026-01-26": Closed,
		"2026-02-01": Open, // Sunday Budget session
		"2024-05-18": Open, // Saturday split session
		"2026-12-11": Open,
		"2026-12-12": Closed,
		"2027-01-04": Unknown, // past the data
	}
	for d, want := range cases {
		for _, m := range []market.Market{market.IndiaNSE, market.IndiaBSE} {
			if got := Lookup(m, day(m, d)).Status; got != want {
				t.Errorf("%s %s: got %v want %v", m, d, got, want)
			}
		}
	}
	regular := Lookup(market.IndiaNSE, day(market.IndiaNSE, "2026-12-11"))
	if regular.Open.Format("15:04") != "09:15" || regular.Close.Format("15:04") != "15:30" {
		t.Errorf("hours: %v %v", regular.Open, regular.Close)
	}
	muhurat := Lookup(market.IndiaNSE, day(market.IndiaNSE, "2025-10-21"))
	if muhurat.Status != Open || !muhurat.Short || !muhurat.Close.IsZero() {
		t.Errorf("muhurat: %+v", muhurat)
	}
}

func TestNeighbours(t *testing.T) {
	d, _, ok := Previous(market.US, day(market.US, "2026-12-14"))
	if !ok || d.Format(time.DateOnly) != "2026-12-11" {
		t.Errorf("previous: %v %v", d, ok)
	}
	d, _, ok = Next(market.US, day(market.US, "2026-12-24"))
	if !ok || d.Format(time.DateOnly) != "2026-12-28" {
		t.Errorf("next: %v %v", d, ok)
	}
	if _, _, ok := Next(market.IndiaNSE, day(market.IndiaNSE, "2026-12-31")); ok {
		t.Error("next session past coverage should be unknown")
	}
}
