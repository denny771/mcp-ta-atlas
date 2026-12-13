package tools

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denny771/mcp-ta-atlas/internal/calendar"
	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/provider"
	"github.com/denny771/mcp-ta-atlas/internal/service"
)

// The clock: Friday 11 December 2026, 11:00 in New York, the market open.
var now = time.Date(2026, 12, 11, 11, 0, 0, 0, market.US.Location())

// fake serves a steadily rising made-up series for every symbol it knows.
type fake struct{ known map[string]bool }

func (fake) Name() string { return "fake" }

func (f fake) Search(context.Context, string) ([]market.Instrument, error) {
	return []market.Instrument{
		{Symbol: "AAA", Name: "Alpha", Exchange: "NASDAQ", Type: "EQUITY"},
		{Symbol: "AAA.NS", Name: "Alpha India", Exchange: "NSE", Type: "EQUITY"},
		{Symbol: "AAA.L", Name: "Alpha London", Exchange: "London", Type: "EQUITY"},
		{Symbol: "AAA-USD", Name: "Alpha coin", Exchange: "CCC", Type: "CRYPTOCURRENCY"},
	}, nil
}

func (f fake) Bars(_ context.Context, q provider.Query) (market.Series, error) {
	if !f.known[q.Symbol] {
		return market.Series{}, market.Errorf(market.UnknownSymbol, "no such symbol")
	}
	var out []market.Bar
	day := time.Date(2023, 1, 2, 9, 30, 0, 0, q.Market.Location())
	add := func(at time.Time) {
		i := float64(len(out))
		p := 100 + i*0.5 + 3*math.Sin(i/5)
		out = append(out, market.Bar{Start: at, Open: p, High: p + 1, Low: p - 1, Close: p, Volume: 1000 + i})
	}
	for ; !day.After(now); day = day.AddDate(0, 0, 1) {
		if calendar.Lookup(q.Market, day).Status != calendar.Open {
			continue
		}
		if q.Interval == market.D1 {
			add(day)
			continue
		}
		if now.Sub(day) > 60*24*time.Hour {
			continue
		}
		for t := day; t.Before(day.Add(6*time.Hour + 30*time.Minute)); t = t.Add(q.Interval.Duration()) {
			if !t.After(now) {
				add(t)
			}
		}
	}
	if q.Symbol == "GAP" {
		out[len(out)-2].Volume = math.NaN()
	}
	return market.Series{
		Instrument: market.Instrument{Symbol: q.Symbol, Name: "Fake", Currency: "USD"},
		Interval:   q.Interval, Bars: out, Adjustment: market.SplitDividend, Source: "fake", FetchedAt: now,
	}, nil
}

func session(t *testing.T) *mcp.ClientSession {
	t.Helper()
	p := fake{known: map[string]bool{"AAA": true, "BBB": true, "BBB.NS": true, "GAP": true}}
	server := New(service.New(p, func() time.Time { return now }), "test")
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	s, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// call runs a tool and decodes its structured output into out.
func call(t *testing.T, s *mcp.ClientSession, name string, args map[string]any, out any) (string, bool) {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	said := ""
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			said += tc.Text
		}
	}
	if !res.IsError && out != nil {
		b, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatal(err)
		}
	}
	return said, res.IsError
}

type args = map[string]any

func TestSixReadOnlyTools(t *testing.T) {
	res, err := session(t).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not marked read-only", tool.Name)
		}
	}
	want := "analyze_mtf get_indicators get_ma_analysis get_market_status get_ohlcv resolve_symbol"
	if got := strings.Join(names, " "); got != want {
		t.Errorf("tools: %s", got)
	}
}

func TestBadArguments(t *testing.T) {
	s := session(t)
	cases := []struct {
		tool string
		args args
		says string
	}{
		{"get_ohlcv", args{"symbol": "AAA", "interval": "1M"}, "enum"},
		{"get_ohlcv", args{"symbol": "AAA", "interval": "1d", "nope": 1}, "nope"},
		{"get_ohlcv", args{"symbol": "AAA", "interval": "1d", "limit": 501}, "limit"},
		{"get_ohlcv", args{"symbol": "AAA", "interval": "1d", "as_of": "12/11/2026"}, "as_of"},
		{"get_ohlcv", args{"symbol": "ZZZ", "interval": "1d"}, "unknown_symbol"},
		{"get_ohlcv", args{"symbol": "BBB", "interval": "1d"}, "ambiguous_symbol"},
		{"get_ohlcv", args{"symbol": "ALPHA LTD", "interval": "1d"}, "invalid_argument"},
		{"analyze_mtf", args{"symbol": "AAA", "profile": "swing", "intervals": []string{"1d"}}, "not both"},
		{"get_ma_analysis", args{"symbol": "AAA", "mas": []string{"foo9"}}, "moving average"},
		{"get_indicators", args{"symbols": []string{"AAA"}, "intervals": []string{"1d"},
			"indicators": []args{{"name": "sma", "params": args{"len": 3}}}}, "parameters"},
	}
	for _, c := range cases {
		said, isError := call(t, s, c.tool, c.args, nil)
		if !isError || !strings.Contains(said, c.says) {
			t.Errorf("%s %v: error=%v %q", c.tool, c.args, isError, said)
		}
	}
}

func TestOHLCVLeavesOutFormingAndRespectsAsOf(t *testing.T) {
	s := session(t)
	var out ohlcvOut
	call(t, s, "get_ohlcv", args{"symbol": "AAA", "interval": "1d", "limit": 3}, &out)
	if n := len(out.Bars); n != 3 || !strings.HasPrefix(out.Bars[n-1].Time, "2026-12-10") || !out.Bars[n-1].Complete || !out.Truncated {
		t.Errorf("closed bars: %+v", out.Bars)
	}
	call(t, s, "get_ohlcv", args{"symbol": "AAA", "interval": "1d", "limit": 2, "include_forming": true}, &out)
	if last := out.Bars[len(out.Bars)-1]; !strings.HasPrefix(last.Time, "2026-12-11") || last.Complete {
		t.Errorf("forming bar: %+v", last)
	}
	for iv, want := range map[string]string{"1d": "2026-12-04", "1wk": "2026-11-30", "1mo": "2026-11-02", "1h": "2026-12-04"} {
		call(t, s, "get_ohlcv", args{"symbol": "AAA", "interval": iv, "limit": 1, "as_of": "2026-12-04"}, &out)
		if got := out.Bars[0].Time; !strings.HasPrefix(got, want) {
			t.Errorf("as_of %s: last bar %s, want %s", iv, got, want)
		}
	}
}

func TestIndicators(t *testing.T) {
	var out indicatorsOut
	said, isError := call(t, session(t), "get_indicators", args{
		"symbols": []string{"AAA", "ZZZ"}, "intervals": []string{"1d", "1mo"}, "detail": "summary",
		"indicators": []args{{"name": "sma", "params": args{"period": 200}}, {"name": "rsi"}, {"name": "macd"}},
	}, &out)
	if isError {
		t.Fatal(said)
	}
	if out.Results[1].Error == nil || out.Results[1].Error.Code != market.UnknownSymbol {
		t.Errorf("one bad symbol must not fail the call: %+v", out.Results[1])
	}
	daily, monthly := out.Results[0].Timeframes["1d"], out.Results[0].Timeframes["1mo"]
	if daily.Values["sma_200"] == nil || daily.Previous["rsi_14"] == nil || daily.Warmup != "full" || daily.Close == nil {
		t.Errorf("daily: %+v", daily)
	}
	e := monthly.Errors["sma_200"]
	if e == nil || e.Code != market.InsufficientHistory || e.NeedBars != 200 || e.HaveBars >= 200 {
		t.Errorf("monthly sma_200: %+v", monthly.Errors)
	}
	if _, present := monthly.Values["sma_200"]; present {
		t.Error("a missing value was given a number")
	}
	if monthly.Warmup != "partial" {
		t.Errorf("47 monthly bars are too few for a settled RSI: %+v", monthly)
	}
}

func TestSeriesAndMA(t *testing.T) {
	s := session(t)
	var out indicatorsOut
	call(t, s, "get_indicators", args{"symbols": []string{"AAA"}, "intervals": []string{"4h"}, "detail": "series", "limit": 5,
		"indicators": []args{{"name": "ema"}, {"name": "vwap"}}}, &out)
	if got := out.Results[0].Timeframes["4h"].Series; len(got) != 5 || got[4]["ema_20"] == nil || got[4]["vwap"] == nil {
		t.Errorf("series: %+v", out.Results[0].Timeframes["4h"])
	}
	var ma maOut
	said, isError := call(t, s, "get_ma_analysis", args{"symbol": "AAA", "intervals": []string{"1d", "1wk"}}, &ma)
	if isError {
		t.Fatal(said)
	}
	d := ma.Timeframes["1d"]
	if d.MAs["ema20"].Price != "above" || d.MAs["sma200"].DistanceATR == nil || len(d.Crosses) != 2 || d.Crosses[1].State != "above" {
		t.Errorf("daily: %+v %+v", d.MAs, d.Crosses)
	}
}

func TestMTF(t *testing.T) {
	var out mtfOut
	said, isError := call(t, session(t), "analyze_mtf", args{"symbol": "AAA"}, &out)
	if isError {
		t.Fatal(said)
	}
	if len(out.Timeframes) != 3 || out.Counts["bullish"]+out.Counts["mixed"]+out.Counts["unavailable"]+out.Counts["bearish"]+out.Counts["neutral"] != 3 {
		t.Errorf("%s %+v", out.Alignment, out.Counts)
	}
	d := out.Timeframes["1d"]
	if d.Trend.State != "bullish" || len(d.Trend.Readings) != 3 || d.Trend.Readings[0].Reason == "" || d.Context.ADX14 == nil {
		t.Errorf("daily: %+v %+v", d.Trend, d.Context)
	}
}

func TestResolveAndStatus(t *testing.T) {
	s := session(t)
	var r resolveOut
	call(t, s, "resolve_symbol", args{"query": "alpha"}, &r)
	if len(r.Matches) != 2 || r.Matches[0].Market != "US" || r.Matches[1].Market != "IN_NSE" {
		t.Errorf("matches: %+v", r.Matches)
	}
	var st statusOut
	call(t, s, "get_market_status", args{"market": "US", "date": "2026-12-25"}, &st)
	if st.State != "open" || st.Day.Status != "holiday_or_weekend" || st.NextSession.Date != "2026-12-14" ||
		st.LastSession.Date != "2026-12-10" {
		t.Errorf("status: %+v last %+v next %+v", st, st.LastSession, st.NextSession)
	}
}

func TestEveryFormingBarIsMarked(t *testing.T) {
	var out ohlcvOut
	call(t, session(t), "get_ohlcv", args{"symbol": "AAA", "interval": "1m", "limit": 30, "include_forming": true}, &out)
	forming := 0
	for _, b := range out.Bars {
		if !b.Complete {
			forming++
		}
	}
	// At 11:00 the bars from 10:45 on have not waited out the 15 minute delay.
	if forming != 16 || out.Bars[len(out.Bars)-1].Complete || !out.Bars[0].Complete {
		t.Errorf("forming bars: %d", forming)
	}
}

func TestMissingVolumeIsNull(t *testing.T) {
	s := session(t)
	var out ohlcvOut
	said, isError := call(t, s, "get_ohlcv", args{"symbol": "GAP", "market": "US", "interval": "1d", "limit": 2}, &out)
	if isError || out.Bars[1].Volume != nil || out.Bars[0].Volume == nil {
		t.Errorf("%v %q %+v", isError, said, out.Bars)
	}
	if said, isError := call(t, s, "analyze_mtf", args{"symbol": "GAP", "market": "US"}, nil); isError {
		t.Error(said)
	}
}
