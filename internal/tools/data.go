package tools

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denny771/mcp-ta-atlas/internal/indicators"
	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/service"
)

const (
	defaultRows = 100
	maxRows     = 500
)

func rows(limit, def int) (int, error) {
	switch {
	case limit == 0:
		return def, nil
	case limit < 1 || limit > maxRows:
		e := market.Errorf(market.InvalidArgument, "limit must be between 1 and %d", maxRows)
		e.Field = "limit"
		return 0, e
	}
	return limit, nil
}

// ---- get_ohlcv ----

type ohlcvIn struct {
	Symbol         string `json:"symbol" jsonschema:"ticker, such as AAPL or RELIANCE.NS"`
	Market         string `json:"market,omitempty" jsonschema:"needed only for a bare ticker listed in two markets"`
	Interval       string `json:"interval" jsonschema:"bar size"`
	Limit          int    `json:"limit,omitempty" jsonschema:"latest bars to return, default 100, at most 500"`
	IncludeForming bool   `json:"include_forming,omitempty" jsonschema:"also return the unfinished last bar"`
	AsOf           string `json:"as_of,omitempty" jsonschema:"use only data up to this date, YYYY-MM-DD"`
}

type barOut struct {
	Time     string   `json:"time"`
	Session  string   `json:"session_date,omitempty"` // daily and longer bars
	Open     float64  `json:"open"`
	High     float64  `json:"high"`
	Low      float64  `json:"low"`
	Close    float64  `json:"close"`
	Volume   *float64 `json:"volume"` // null when the provider gave none
	Complete bool     `json:"complete"`
}

type ohlcvOut struct {
	Head
	Interval   string   `json:"interval"`
	Adjustment string   `json:"adjustment"`
	FetchedAt  string   `json:"fetched_at"`
	Bars       []barOut `json:"bars"`
	Truncated  bool     `json:"truncated"`
	Warnings   []string `json:"warnings,omitempty"`
}

func round(v float64) float64 { return math.Round(v*1e4) / 1e4 }

func (h *handlers) addOHLCV(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_ohlcv",
		Description: "Price bars of one symbol, oldest first. Only complete bars unless include_forming is set.",
		InputSchema: schema[ohlcvIn](func(p map[string]*jsonschema.Schema) {
			p["interval"].Enum = words(market.Intervals)
		}),
		Annotations: readOnly("Price bars", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in ohlcvIn) (*mcp.CallToolResult, ohlcvOut, error) {
		out := ohlcvOut{Bars: []barOut{}}
		limit, err := rows(in.Limit, defaultRows)
		if err != nil {
			return nil, out, err
		}
		asOf, err := parseAsOf(in.AsOf)
		if err != nil {
			return nil, out, err
		}
		symbol, m, merr := h.svc.Resolve(ctx, in.Symbol, in.Market)
		if merr != nil {
			return nil, out, merr
		}
		v, merr := h.svc.View(ctx, service.Request{
			Symbol: symbol, Market: m, Interval: market.Interval(in.Interval), AsOf: asOf, IncludeForming: in.IncludeForming,
		})
		if merr != nil {
			return nil, out, merr
		}
		from := max(0, len(v.Bars)-limit)
		for i := from; i < len(v.Bars); i++ {
			b := v.Bars[i]
			out.Bars = append(out.Bars, barOut{
				Time: stamp(b.Start), Open: round(b.Open), High: round(b.High), Low: round(b.Low), Close: round(b.Close),
				Volume: num(b.Volume), Complete: i < len(v.Bars)-v.Forming,
			})
		}
		out.Head = head(symbol, m, &v)
		out.Interval, out.Adjustment, out.FetchedAt = in.Interval, string(v.Adjustment), stamp(v.FetchedAt)
		out.Truncated, out.Warnings = from > 0, v.Warnings
		if !v.Interval.Intraday() {
			for i := range out.Bars {
				out.Bars[i].Session = v.Bars[from+i].Start.Format(time.DateOnly)
			}
		}
		last := out.Bars[len(out.Bars)-1]
		return text(fmt.Sprintf("%s %s: %d bars, last %s close %g", symbol, in.Interval, len(out.Bars), last.Time, last.Close)), out, nil
	})
}

// ---- get_indicators ----

type indicatorIn struct {
	Name   string             `json:"name" jsonschema:"indicator name"`
	Params map[string]float64 `json:"params,omitempty" jsonschema:"such as period; defaults apply when left out"`
}

type indicatorsIn struct {
	Symbols        []string      `json:"symbols" jsonschema:"1 to 10 tickers"`
	Market         string        `json:"market,omitempty" jsonschema:"needed only for bare tickers listed in two markets"`
	Intervals      []string      `json:"intervals" jsonschema:"1 to 5 bar sizes"`
	Indicators     []indicatorIn `json:"indicators" jsonschema:"1 to 15 indicators"`
	Detail         string        `json:"detail,omitempty" jsonschema:"latest (default), summary or series"`
	Limit          int           `json:"limit,omitempty" jsonschema:"rows for series detail, default 30, at most 500"`
	IncludeForming bool          `json:"include_forming,omitempty"`
	AsOf           string        `json:"as_of,omitempty" jsonschema:"use only data up to this date, YYYY-MM-DD"`
}

type timeframe struct {
	Frame
	// Warmup is "full", or "partial" when a smoothed value has too little history.
	Warmup   string           `json:"warmup,omitempty"`
	Partial  []string         `json:"partial,omitempty"`
	Values   map[string]any   `json:"values,omitempty"`
	Previous map[string]any   `json:"previous,omitempty"`
	Series   []map[string]any `json:"series,omitempty"`
	// Truncated says that series holds only the latest rows.
	Truncated bool                     `json:"truncated,omitempty"`
	Errors    map[string]*market.Error `json:"errors,omitempty"`
	Error     *market.Error            `json:"error,omitempty"`
}

type symbolResult struct {
	Head
	Error      *market.Error         `json:"error,omitempty"`
	Timeframes map[string]*timeframe `json:"timeframes,omitempty"`
}

type indicatorsOut struct {
	Results     []*symbolResult   `json:"results"`
	Conventions map[string]string `json:"conventions"`
}

var conventions = map[string]string{
	"rsi": "wilder", "atr": "wilder", "adx": "wilder", "ema_seed": "sma",
	"obv": "accumulates from the first bar used", "vwap": "restarts each session",
}

// point is the value of every output at bar i: a number for single-output
// indicators, an object otherwise.
func point(r indicators.Result, i int) any {
	if len(r.Outputs) == 1 {
		return num(r.Values[r.Outputs[0]][i])
	}
	m := map[string]any{}
	for _, name := range r.Outputs {
		m[name] = num(r.Values[name][i])
	}
	return m
}

func (h *handlers) analyse(ctx context.Context, req service.Request, specs []indicators.Spec, detail string, limit int) (*timeframe, *service.View) {
	v, err := h.svc.View(ctx, req)
	if err != nil {
		return &timeframe{Error: err}, nil
	}
	tf := &timeframe{Frame: frame(v), Warmup: "full", Values: map[string]any{}, Errors: map[string]*market.Error{}}
	last := len(v.Bars) - 1
	from := max(0, len(v.Bars)-limit)
	if detail == "series" {
		tf.Truncated = from > 0
		for i := from; i <= last; i++ {
			tf.Series = append(tf.Series, map[string]any{"time": stamp(v.Bars[i].Start), "close": num(v.Bars[i].Close)})
		}
	}
	for _, spec := range specs {
		if v.VolumeProblem != "" && indicators.UsesVolume(spec.Name) {
			tf.Errors[spec.Label()] = market.Errorf(market.NoData, "%s needs volume: %s", spec.Label(), v.VolumeProblem)
			continue
		}
		r, err := indicators.Compute(spec, v.Bars, req.Interval)
		if err != nil {
			tf.Errors[spec.Label()] = err
			continue
		}
		if math.IsNaN(r.Values[r.Outputs[0]][last]) {
			e := market.Errorf(market.InsufficientHistory, "%s needs %d bars", r.Label, r.MinBars)
			e.NeedBars, e.HaveBars = r.MinBars, len(v.Bars)
			if len(v.Bars) >= r.MinBars {
				e = market.Errorf(market.NoData, "%s is undefined here, for example because volume is missing or zero", r.Label)
			}
			tf.Errors[r.Label] = e
			continue
		}
		tf.Values[r.Label] = point(r, last)
		if r.Note != "" {
			tf.Warnings = append(slices.Clip(tf.Warnings), r.Note)
		}
		if len(v.Bars) < r.FullBars {
			tf.Warmup, tf.Partial = "partial", append(tf.Partial, r.Label)
		}
		if detail == "summary" && last > 0 {
			if tf.Previous == nil {
				tf.Previous = map[string]any{}
			}
			tf.Previous[r.Label] = point(r, last-1)
		}
		for i := range tf.Series {
			tf.Series[i][r.Label] = point(r, from+i)
		}
	}
	return tf, &v
}

func (h *handlers) addIndicators(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_indicators",
		Description: "Technical indicators for up to 10 symbols over up to 5 bar sizes, computed locally from complete bars.",
		InputSchema: schema[indicatorsIn](func(p map[string]*jsonschema.Schema) {
			p["intervals"].Items.Enum = words(market.Intervals)
			p["indicators"].Items.Properties["name"].Enum = labels()
			p["detail"].Enum = details
		}),
		Annotations: readOnly("Indicators", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in indicatorsIn) (*mcp.CallToolResult, indicatorsOut, error) {
		out := indicatorsOut{Results: []*symbolResult{}, Conventions: conventions}
		if n := len(in.Symbols); n < 1 || n > 10 {
			return nil, out, market.Errorf(market.InvalidArgument, "give 1 to 10 symbols")
		}
		if n := len(in.Indicators); n < 1 || n > 15 {
			return nil, out, market.Errorf(market.InvalidArgument, "give 1 to 15 indicators")
		}
		if len(in.Intervals) == 0 {
			return nil, out, market.Errorf(market.InvalidArgument, "give 1 to 5 intervals")
		}
		ivs, err := parseIntervals(in.Intervals, nil, 5)
		if err != nil {
			return nil, out, err
		}
		var specs []indicators.Spec
		for _, i := range in.Indicators {
			spec, merr := indicators.Parse(i.Name, i.Params)
			if merr != nil {
				return nil, out, merr
			}
			specs = append(specs, spec)
		}
		limit, err := rows(in.Limit, 30)
		if err != nil {
			return nil, out, err
		}
		// A series for many symbols would not fit in a reply.
		if in.Detail == "series" && len(in.Symbols)*len(ivs)*limit > 2*maxRows {
			return nil, out, market.Errorf(market.InvalidArgument, "series output is limited to %d rows in total; ask for fewer symbols, intervals or rows", 2*maxRows)
		}
		asOf, err := parseAsOf(in.AsOf)
		if err != nil {
			return nil, out, err
		}

		out.Results = make([]*symbolResult, len(in.Symbols))
		var wg sync.WaitGroup
		for i, raw := range in.Symbols {
			wg.Add(1)
			go func() {
				defer wg.Done()
				symbol, m, merr := h.svc.Resolve(ctx, raw, in.Market)
				if merr != nil {
					out.Results[i] = &symbolResult{Head: Head{Symbol: raw}, Error: merr}
					return
				}
				res := &symbolResult{Head: head(symbol, m, nil), Timeframes: map[string]*timeframe{}}
				for _, iv := range ivs {
					req := service.Request{Symbol: symbol, Market: m, Interval: iv, AsOf: asOf, IncludeForming: in.IncludeForming}
					// The view comes back with the result: asking again would repeat a failed fetch.
					tf, v := h.analyse(ctx, req, specs, in.Detail, limit)
					res.Timeframes[string(iv)] = tf
					if v != nil {
						res.Head = head(symbol, m, v)
					}
				}
				out.Results[i] = res
			}()
		}
		wg.Wait()

		var lines []string
		for _, r := range out.Results {
			if r.Error != nil {
				lines = append(lines, r.Symbol+": "+r.Error.Error())
				continue
			}
			var parts []string
			for _, iv := range ivs {
				tf := r.Timeframes[string(iv)]
				if tf.Error != nil {
					parts = append(parts, string(iv)+" "+string(tf.Error.Code))
					continue
				}
				when := tf.BarTime
				if t, err := time.Parse(time.RFC3339, when); err == nil && !iv.Intraday() {
					when = t.Format(time.DateOnly)
				}
				parts = append(parts, fmt.Sprintf("%s %s: %d values", iv, when, len(tf.Values)))
			}
			lines = append(lines, r.Symbol+" "+strings.Join(parts, ", "))
		}
		return text(strings.Join(lines, "\n")), out, nil
	})
}
