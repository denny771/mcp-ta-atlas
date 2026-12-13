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

// lookup has ABC on NSE only; the US answer is the given code.
type lookup struct {
	us    market.Code
	calls map[string]int
}

func (lookup) Name() string { return "lookup" }

func (l lookup) Bars(_ context.Context, q provider.Query) (market.Series, error) {
	l.calls[q.Symbol]++
	if q.Market == market.US {
		return market.Series{}, market.Errorf(l.us, "nothing")
	}
	bar := market.Bar{Start: time.Date(2026, 12, 9, 9, 15, 0, 0, q.Market.Location()), Open: 1, High: 1, Low: 1, Close: 1, Volume: 1}
	return market.Series{Interval: q.Interval, Bars: []market.Bar{bar}}, nil
}

func (lookup) Search(context.Context, string) ([]market.Instrument, error) { return nil, nil }

func TestResolveRemembersOnlyCertainAnswers(t *testing.T) {
	for code, want := range map[market.Code]int{market.UnknownSymbol: 1, market.NoData: 2} {
		p := lookup{us: code, calls: map[string]int{}}
		svc := New(p, nil)
		for range 2 {
			symbol, m, err := svc.Resolve(context.Background(), "abc", "")
			if err != nil || symbol != "ABC.NS" || m != market.IndiaNSE {
				t.Fatalf("%s: %q %q %v", code, symbol, m, err)
			}
		}
		if p.calls["ABC"] != want {
			t.Errorf("%s: %d US lookups, want %d", code, p.calls["ABC"], want)
		}
	}
}

func TestAsOfBeforeTheCalendar(t *testing.T) {
	day := func(d int) market.Bar {
		return market.Bar{Start: time.Date(2012, 3, d, 9, 15, 0, 0, market.IndiaNSE.Location()), Open: 1, High: 1, Low: 1, Close: 1, Volume: 1}
	}
	svc := New(stub{day(12), day(15), day(16)}, func() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC) })
	for _, c := range []struct {
		iv   market.Interval
		day  int
		bars int
	}{{market.D1, 15, 2}, {market.W1, 16, 1}} {
		req := Request{Symbol: "AAA", Market: market.IndiaNSE, Interval: c.iv, AsOf: time.Date(2012, 3, c.day, 0, 0, 0, 0, time.UTC)}
		v, err := svc.View(context.Background(), req)
		if err != nil || len(v.Bars) != c.bars || !strings.Contains(strings.Join(v.Warnings, "; "), "calendar_unknown") {
			t.Errorf("%s: %d bars, %v, %v", c.iv, len(v.Bars), v.Warnings, err)
		}
	}
}

func TestCacheExpiresAtTheOpen(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 29, 0, 0, market.US.Location())
	svc := New(stub{}, func() time.Time { return now })
	q := provider.Query{Symbol: "AAA", Market: market.US, Interval: market.D1}
	svc.store(q, market.Series{})
	if got := svc.cache[q].expires; !got.Equal(now.Add(time.Minute)) {
		t.Errorf("expires %v", got)
	}
}
