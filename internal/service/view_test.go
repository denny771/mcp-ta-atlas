package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/provider"
)

type stub []market.Bar

func (stub) Name() string { return "stub" }

func (s stub) Bars(context.Context, provider.Query) (market.Series, error) {
	return market.Series{Instrument: market.Instrument{Symbol: "AAA"}, Interval: market.D1, Bars: s}, nil
}

func (stub) Search(context.Context, string) ([]market.Instrument, error) { return nil, nil }

func TestAsOfIgnoresLaterRows(t *testing.T) {
	bar := func(day int, price float64) market.Bar {
		return market.Bar{Start: time.Date(2026, 12, day, 9, 30, 0, 0, market.US.Location()),
			Open: price, High: price + 1, Low: price - 1, Close: price, Volume: 10}
	}
	broken := bar(7, 20)
	broken.Low = 90
	now := func() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, market.US.Location()) }
	svc := New(stub{bar(1, 10), bar(2, 10), bar(3, 10), bar(4, 20), broken}, now)

	req := Request{Symbol: "AAA", Market: market.US, Interval: market.D1}
	if _, err := svc.View(context.Background(), req); err == nil || err.Code != market.DataQualityBlocked {
		t.Fatalf("the broken latest row should block today: %v", err)
	}
	req.AsOf = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	v, err := svc.View(context.Background(), req)
	if err != nil || len(v.Bars) != 2 {
		t.Fatalf("as_of: %d bars, %v", len(v.Bars), err)
	}
	all := strings.Join(v.Warnings, "; ")
	for _, later := range []string{"2026-12-04", "2026-12-07", "40%", "traded since"} {
		if strings.Contains(all, later) {
			t.Errorf("a later row leaked into the warnings: %s", all)
		}
	}
}
