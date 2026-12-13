// Package service turns provider data into the checked, completed and resampled
// views the tools work on.
package service

import (
	"context"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/denny771/mcp-ta-atlas/internal/bars"
	"github.com/denny771/mcp-ta-atlas/internal/calendar"
	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/provider"
)

const (
	fetchTimeout = 30 * time.Second
	cacheSize    = 200
)

type entry struct {
	series  market.Series
	expires time.Time
}

// Service caches provider series and builds views from them.
type Service struct {
	provider provider.Provider
	now      func() time.Time

	flight singleflight.Group
	mu     sync.Mutex
	cache  map[provider.Query]entry
	found  map[string]placed // bare names already placed on a market
}

// New builds a Service. A nil clock means time.Now.
func New(p provider.Provider, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{provider: p, now: now, cache: map[provider.Query]entry{}, found: map[string]placed{}}
}

// Now is the service's current time.
func (s *Service) Now() time.Time { return s.now() }

// Search asks the provider for matching instruments.
func (s *Service) Search(ctx context.Context, query string) ([]market.Instrument, error) {
	return s.provider.Search(ctx, query)
}

func (s *Service) series(ctx context.Context, q provider.Query) (market.Series, *market.Error) {
	s.mu.Lock()
	e, ok := s.cache[q]
	s.mu.Unlock()
	if ok && s.now().Before(e.expires) {
		return e.series, nil
	}

	// Identical requests share one fetch, which does not stop if one caller leaves.
	ch := s.flight.DoChan(string(q.Market)+"|"+q.Symbol+"|"+string(q.Interval), func() (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		series, err := s.provider.Bars(ctx, q)
		if err != nil {
			return market.Series{}, err
		}
		s.store(q, series)
		return series, nil
	})
	select {
	case r := <-ch:
		if r.Err != nil {
			return market.Series{}, market.AsError(r.Err)
		}
		return r.Val.(market.Series), nil
	case <-ctx.Done():
		return market.Series{}, market.Errorf(market.ProviderUnavailable, "request cancelled")
	}
}

func (s *Service) store(q provider.Query, series market.Series) {
	now := s.now()
	ttl := 15 * time.Minute
	if n := len(series.Bars); n > 0 && !bars.Complete(series.Bars[n-1], q.Interval, q.Market, now, series.Session) {
		ttl = time.Minute
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cache) >= cacheSize {
		var oldest provider.Query
		var when time.Time
		for k, v := range s.cache {
			if when.IsZero() || v.expires.Before(when) {
				oldest, when = k, v.expires
			}
		}
		delete(s.cache, oldest)
	}
	expires := now.Add(ttl)
	// Never serve data from before the open, or an old forming bar, during a session.
	if day := calendar.Lookup(q.Market, now); !day.Open.IsZero() {
		switch {
		case now.Before(day.Open) && day.Open.Before(expires):
			expires = day.Open
		case !now.Before(day.Open) && now.Before(day.Close.Add(bars.Delay)):
			expires = now.Add(time.Minute)
		}
	}
	s.cache[q] = entry{series, expires}
}

// Request asks for one symbol at one interval. Symbol must be canonical.
type Request struct {
	Symbol         string
	Market         market.Market
	Interval       market.Interval
	AsOf           time.Time // a date at 00:00 UTC, or zero for now
	IncludeForming bool
}

// View is a series ready for analysis.
type View struct {
	Instrument market.Instrument
	Interval   market.Interval
	Bars       []market.Bar
	// LastComplete is false only when forming bars were asked for and there are some.
	LastComplete bool
	// Forming is how many of the last bars are unfinished.
	Forming int
	// VolumeProblem, when set, says why volume readings must not be given.
	VolumeProblem string
	Adjustment    market.Adjustment
	Source        string
	FetchedAt     time.Time
	Warnings      []string
}

// View fetches, checks, cuts, resamples and completes a series.
func (s *Service) View(ctx context.Context, req Request) (View, *market.Error) {
	series, err := s.series(ctx, provider.Query{Symbol: req.Symbol, Market: req.Market, Interval: req.Interval.Base()})
	if err != nil {
		return View{}, err
	}
	switch kind := series.Instrument.Type; kind {
	case "CRYPTOCURRENCY", "CURRENCY", "FUTURE", "OPTION":
		// These trade other hours, so the calendar would cut and group them wrongly.
		e := market.Errorf(market.InvalidArgument, "%s is a %s; only stocks, ETFs and indices are supported", req.Symbol, kind)
		e.Field = "symbol"
		return View{}, e
	}
	now, session := s.now(), series.Session
	// Cut to as_of before anything reads the data, so later rows can neither warn
	// about nor block an answer about an earlier date.
	cut := false
	if !req.AsOf.IsZero() {
		y, m, d := req.AsOf.Date()
		end := time.Date(y, m, d+1, 0, 0, 0, 0, req.Market.Location())
		n := len(series.Bars)
		for n > 0 && !series.Bars[n-1].Start.Before(end) {
			n--
		}
		if n == 0 {
			return View{}, market.Errorf(market.NoData, "no %s bars on or before %s", req.Interval, req.AsOf.Format(time.DateOnly))
		}
		series.Bars, cut = series.Bars[:n], true
		later := func(t time.Time) bool { return !t.Before(end) }
		series.Dropped = slices.DeleteFunc(slices.Clone(series.Dropped), later)
		series.Unadjusted = slices.DeleteFunc(slices.Clone(series.Unadjusted), later)
		if end.Before(now) {
			now, session = end, nil // the as_of day is over, whatever the calendar knows
		}
	}
	base, warnings, err := bars.Check(series, req.Market, now)
	if err != nil {
		return View{}, err
	}
	warnings = append(append([]string{}, series.Warnings...), warnings...)
	if cut {
		warnings = append(warnings, "as_of_adjustment: prices use today's split and dividend adjustment factors")
	}
	volume := bars.VolumeProblem(base, req.Interval.Base(), req.Market)
	if volume != "" {
		warnings = append(warnings, "volume is not usable: "+volume)
	}

	out := bars.Resample(base, req.Interval, req.Market)
	// Several trailing bars can be unfinished, since each waits out the delay.
	done := len(out)
	for done > 0 && !bars.Complete(out[done-1], req.Interval, req.Market, now, session) {
		done--
	}
	forming := len(out) - done
	if !req.IncludeForming {
		out, forming = out[:done], 0
	}
	if len(out) == 0 {
		return View{}, market.Errorf(market.NoData, "no complete %s bar yet; try include_forming", req.Interval)
	}
	return View{
		Instrument: series.Instrument, Interval: req.Interval, Bars: out, LastComplete: forming == 0, Forming: forming, VolumeProblem: volume,
		Adjustment: series.Adjustment, Source: series.Source, FetchedAt: series.FetchedAt, Warnings: warnings,
	}, nil
}
