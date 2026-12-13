package tools

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denny771/mcp-ta-atlas/internal/analysis"
	"github.com/denny771/mcp-ta-atlas/internal/bars"
	"github.com/denny771/mcp-ta-atlas/internal/calendar"
	"github.com/denny771/mcp-ta-atlas/internal/indicators"
	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/service"
)

// column is one output of one indicator, aligned with the bars.
type column struct {
	values    []float64
	fullBars  int
	needsBars int
}

func compute(v service.View, name string, params map[string]float64, output string) (column, *market.Error) {
	spec, err := indicators.Parse(name, params)
	if err != nil {
		return column{}, err
	}
	if v.VolumeProblem != "" && indicators.UsesVolume(name) {
		return column{}, market.Errorf(market.NoData, "%s needs volume: %s", spec.Label(), v.VolumeProblem)
	}
	r, err := indicators.Compute(spec, v.Bars, v.Interval)
	if err != nil {
		return column{}, err
	}
	return column{r.Values[output], r.FullBars, r.MinBars}, nil
}

func (c column) last() float64 { return c.values[len(c.values)-1] }

func period(n int) map[string]float64 { return map[string]float64{"period": float64(n)} }

// ---- get_ma_analysis ----

type maIn struct {
	Symbol    string     `json:"symbol" jsonschema:"ticker"`
	Market    string     `json:"market,omitempty"`
	Intervals []string   `json:"intervals,omitempty" jsonschema:"default 1d"`
	MAs       []string   `json:"mas,omitempty" jsonschema:"such as ema20, sma200, hma55; default ema20, ema50, sma200"`
	Pairs     [][]string `json:"pairs,omitempty" jsonschema:"fast and slow averages to check for crosses"`
	AsOf      string     `json:"as_of,omitempty" jsonschema:"use only data up to this date, YYYY-MM-DD"`
}

type maValue struct {
	Value       *float64 `json:"value"`
	DistancePct *float64 `json:"distance_pct"`
	DistanceATR *float64 `json:"distance_atr"`
	SlopePct5   *float64 `json:"slope_pct_5_bars"`
	Price       string   `json:"price"` // above, below or at the average
	Warmup      string   `json:"warmup"`
}

type cross struct {
	Pair      string `json:"pair"`
	State     string `json:"state"` // where the first average is now
	LastCross string `json:"last_cross,omitempty"`
	Date      string `json:"date,omitempty"`
	BarsSince *int   `json:"bars_since,omitempty"`
}

type maFrame struct {
	Frame
	ATR14   *float64                 `json:"atr_14,omitempty"`
	MAs     map[string]maValue       `json:"mas,omitempty"`
	Crosses []cross                  `json:"crosses,omitempty"`
	Errors  map[string]*market.Error `json:"errors,omitempty"`
	Error   *market.Error            `json:"error,omitempty"`
}

type maOut struct {
	Head
	Timeframes map[string]*maFrame `json:"timeframes"`
}

var averages = []string{"sma", "ema", "wma", "hma", "vwma", "dema", "tema"}

// parseMA reads names such as "ema20".
func parseMA(s string) (string, int, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, kind := range averages {
		if rest, ok := strings.CutPrefix(s, kind); ok {
			if n, err := strconv.Atoi(rest); err == nil && n >= 2 && n <= 1000 {
				return kind, n, nil
			}
		}
	}
	return "", 0, market.Errorf(market.InvalidArgument, "%q is not a moving average; write it like ema20 or sma200", s)
}

func where(price, ref float64) string {
	switch {
	case price > ref:
		return "above"
	case price < ref:
		return "below"
	}
	return "at"
}

func (h *handlers) maFrame(ctx context.Context, req service.Request, names []string, pairs [][]string) (*maFrame, *service.View) {
	v, err := h.svc.View(ctx, req)
	if err != nil {
		return &maFrame{Error: err}, nil
	}
	out := &maFrame{Frame: frame(v), MAs: map[string]maValue{}, Errors: map[string]*market.Error{}}
	close := v.Bars[len(v.Bars)-1].Close
	atr := math.NaN()
	if c, err := compute(v, "atr", period(14), "value"); err == nil {
		atr = c.last()
	}
	out.ATR14 = num(atr)

	cols := map[string]column{}
	get := func(name string) (column, bool) {
		if c, ok := cols[name]; ok {
			return c, true
		}
		kind, n, _ := parseMA(name)
		c, err := compute(v, kind, period(n), "value")
		if err == nil && math.IsNaN(c.last()) {
			err = market.Errorf(market.InsufficientHistory, "%s needs %d bars", name, c.needsBars)
			err.NeedBars, err.HaveBars = c.needsBars, len(v.Bars)
			if len(v.Bars) >= c.needsBars {
				err = market.Errorf(market.NoData, "%s is undefined here: volume is missing or zero", name)
			}
		}
		if err != nil {
			out.Errors[name] = err
			return column{}, false
		}
		cols[name] = c
		return c, true
	}
	for _, name := range names {
		c, ok := get(name)
		if !ok {
			continue
		}
		value := c.last()
		slope := math.NaN()
		if n := len(c.values); n > 5 {
			slope = (value/c.values[n-6] - 1) * 100
		}
		warm := "full"
		if len(v.Bars) < c.fullBars {
			warm = "partial"
		}
		out.MAs[name] = maValue{
			Value: num(value), DistancePct: num((close/value - 1) * 100), DistanceATR: num((close - value) / atr),
			SlopePct5: num(slope), Price: where(close, value), Warmup: warm,
		}
	}
	for _, p := range pairs {
		fast, ok1 := get(p[0])
		slow, ok2 := get(p[1])
		if !ok1 || !ok2 {
			continue
		}
		c := cross{Pair: p[0] + "/" + p[1], State: where(fast.last(), slow.last())}
		if up, i, ok := analysis.LastCross(fast.values, slow.values); ok {
			since := len(v.Bars) - 1 - i
			c.LastCross, c.Date, c.BarsSince = "cross_down", stamp(v.Bars[i].Start), &since
			if up {
				c.LastCross = "cross_up"
			}
		}
		out.Crosses = append(out.Crosses, c)
	}
	return out, &v
}

func (h *handlers) addMA(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_ma_analysis",
		Description: "Moving averages of one symbol: value, distance, slope and the last cross of each pair with bars since.",
		InputSchema: schema[maIn](func(p map[string]*jsonschema.Schema) {
			p["intervals"].Items.Enum = words(market.Intervals)
		}),
		Annotations: readOnly("Moving averages", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in maIn) (*mcp.CallToolResult, maOut, error) {
		out := maOut{Timeframes: map[string]*maFrame{}}
		ivs, err := parseIntervals(in.Intervals, []market.Interval{market.D1}, 5)
		if err != nil {
			return nil, out, err
		}
		mas, pairs := in.MAs, in.Pairs
		if len(mas) == 0 {
			mas = []string{"ema20", "ema50", "sma200"}
		}
		if pairs == nil && len(in.MAs) == 0 {
			pairs = [][]string{{"ema20", "ema50"}, {"ema50", "sma200"}}
		}
		if len(mas) > 10 || len(pairs) > 10 {
			return nil, out, market.Errorf(market.InvalidArgument, "at most 10 averages and 10 pairs")
		}
		normal := func(name string) (string, error) {
			kind, n, err := parseMA(name)
			return kind + strconv.Itoa(n), err
		}
		var names []string
		for _, m := range mas {
			n, err := normal(m)
			if err != nil {
				return nil, out, err
			}
			names = append(names, n)
		}
		var checked [][]string
		for _, p := range pairs {
			if len(p) != 2 {
				return nil, out, market.Errorf(market.InvalidArgument, "each pair needs exactly two averages")
			}
			a, err1 := normal(p[0])
			b, err2 := normal(p[1])
			if err1 != nil || err2 != nil {
				return nil, out, market.Errorf(market.InvalidArgument, "pair %v has a name like neither ema20 nor sma200", p)
			}
			checked = append(checked, []string{a, b})
		}
		asOf, err := parseAsOf(in.AsOf)
		if err != nil {
			return nil, out, err
		}
		symbol, m, merr := h.svc.Resolve(ctx, in.Symbol, in.Market)
		if merr != nil {
			return nil, out, merr
		}
		out.Head = head(symbol, m, nil)
		var lines []string
		for _, iv := range ivs {
			f, v := h.maFrame(ctx, service.Request{Symbol: symbol, Market: m, Interval: iv, AsOf: asOf}, names, checked)
			out.Timeframes[string(iv)] = f
			if f.Error != nil {
				lines = append(lines, string(iv)+": "+f.Error.Error())
				continue
			}
			out.Head = head(symbol, m, v)
			var parts []string
			for _, n := range names {
				if a, ok := f.MAs[n]; ok {
					parts = append(parts, a.Price+" "+n)
				}
			}
			lines = append(lines, fmt.Sprintf("%s %s: close %g, %s", symbol, iv, *f.Close, strings.Join(parts, ", ")))
		}
		return text(strings.Join(lines, "\n")), out, nil
	})
}

// ---- analyze_mtf ----

var profiles = map[string][]market.Interval{
	"intraday":   {market.D1, market.H1, market.M15},
	"swing":      {market.W1, market.D1, market.H1},
	"positional": {market.MO1, market.W1, market.D1},
	"long_term":  {market.MO1, market.W1},
}

type mtfIn struct {
	Symbol    string   `json:"symbol" jsonschema:"ticker"`
	Market    string   `json:"market,omitempty"`
	Profile   string   `json:"profile,omitempty" jsonschema:"set of timeframes, default swing"`
	Intervals []string `json:"intervals,omitempty" jsonschema:"explicit timeframes instead of a profile"`
	AsOf      string   `json:"as_of,omitempty" jsonschema:"use only data up to this date, YYYY-MM-DD"`
}

type contextOut struct {
	ADX14    *float64 `json:"adx_14"`
	Strength string   `json:"trend_strength,omitempty"` // trending or weak, from ADX
	ATRPct   *float64 `json:"atr_pct"`
	// BollingerPosition is 0 at the lower band and 1 at the upper band.
	BollingerPosition *float64 `json:"bollinger_position"`
	VolumeRatio       *float64 `json:"volume_vs_20_bar_average"`
}

type mtfFrame struct {
	Frame
	analysis.Assessment
	Context *contextOut   `json:"context,omitempty"`
	Partial []string      `json:"partial_warmup,omitempty"`
	Error   *market.Error `json:"error,omitempty"`
}

type mtfOut struct {
	Head
	Alignment  string               `json:"alignment"`
	Counts     map[string]int       `json:"counts"`
	Timeframes map[string]*mtfFrame `json:"timeframes"`
	Note       string               `json:"note"`
}

func (h *handlers) assess(ctx context.Context, req service.Request) (*mtfFrame, *service.View) {
	unavailable := analysis.Assessment{
		Verdict:  analysis.Unavailable,
		Trend:    analysis.Family{State: analysis.Unavailable, Readings: []analysis.Reading{}},
		Momentum: analysis.Family{State: analysis.Unavailable, Readings: []analysis.Reading{}},
	}
	v, err := h.svc.View(ctx, req)
	if err != nil {
		return &mtfFrame{Assessment: unavailable, Error: err}, nil
	}
	f := &mtfFrame{Frame: frame(v)}
	value := func(label, name string, params map[string]float64, output string) float64 {
		c, err := compute(v, name, params, output)
		if err != nil {
			return math.NaN()
		}
		if !math.IsNaN(c.last()) && len(v.Bars) < c.fullBars {
			f.Partial = append(f.Partial, label)
		}
		return c.last()
	}
	last := v.Bars[len(v.Bars)-1]
	f.Assessment = analysis.Assess(analysis.Inputs{
		Close:    last.Close,
		EMA20:    value("ema_20", "ema", period(20), "value"),
		EMA50:    value("ema_50", "ema", period(50), "value"),
		EMA200:   value("ema_200", "ema", period(200), "value"),
		RSI14:    value("rsi_14", "rsi", period(14), "value"),
		MACDHist: value("macd_12_26_9", "macd", nil, "histogram"),
	})
	for _, fam := range []*analysis.Family{&f.Trend, &f.Momentum} {
		for i := range fam.Readings {
			fam.Readings[i].Value = round(fam.Readings[i].Value)
		}
	}

	c := &contextOut{}
	adx := value("adx_14", "adx", period(14), "adx")
	c.ADX14 = num(adx)
	if !math.IsNaN(adx) {
		c.Strength = "weak"
		if adx >= 25 {
			c.Strength = "trending"
		}
	}
	c.ATRPct = num(value("atr_14", "atr", period(14), "pct_of_close"))
	upper := value("bbands_20_2", "bbands", nil, "upper")
	lower := value("bbands_20_2_lower", "bbands", nil, "lower")
	c.BollingerPosition = num((last.Close - lower) / (upper - lower))
	if v.VolumeProblem == "" {
		c.VolumeRatio = num(volumeRatio(v.Bars, v.Interval, req.Market))
	}
	f.Context = c
	return f, &v
}

func (h *handlers) addMTF(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "analyze_mtf",
		Description: "Trend and momentum of one symbol on several timeframes, with a reason for every reading and how the " +
			"timeframes align. No score and no buy or sell advice.",
		InputSchema: schema[mtfIn](func(p map[string]*jsonschema.Schema) {
			p["intervals"].Items.Enum = words(market.Intervals)
			p["profile"].Enum = []any{"intraday", "swing", "positional", "long_term"}
		}),
		Annotations: readOnly("Multi-timeframe analysis", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in mtfIn) (*mcp.CallToolResult, mtfOut, error) {
		out := mtfOut{Timeframes: map[string]*mtfFrame{}, Counts: map[string]int{}, Note: "Thresholds are untested defaults. " + disclaimer}
		if in.Profile != "" && len(in.Intervals) > 0 {
			return nil, out, market.Errorf(market.InvalidArgument, "give a profile or intervals, not both")
		}
		def := profiles["swing"]
		if p, ok := profiles[in.Profile]; ok {
			def = p
		}
		ivs, err := parseIntervals(in.Intervals, def, 5)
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
		out.Head = head(symbol, m, nil)
		var verdicts, parts []string
		for _, iv := range ivs {
			f, v := h.assess(ctx, service.Request{Symbol: symbol, Market: m, Interval: iv, AsOf: asOf})
			if v != nil {
				out.Head = head(symbol, m, v)
			}
			out.Timeframes[string(iv)] = f
			verdicts = append(verdicts, f.Verdict)
			parts = append(parts, string(iv)+" "+f.Verdict)
		}
		out.Alignment, out.Counts = analysis.Align(verdicts)
		return text(fmt.Sprintf("%s: %s (%s)", symbol, out.Alignment, strings.Join(parts, ", "))), out, nil
	})
}

// ---- get_market_status ----

type statusIn struct {
	Market string `json:"market" jsonschema:"which market"`
	Date   string `json:"date,omitempty" jsonschema:"ask about this date, YYYY-MM-DD"`
}

type dayOut struct {
	Date   string `json:"date"`
	Status string `json:"status"` // trading_day, holiday_or_weekend or unknown
	Open   string `json:"open,omitempty"`
	Close  string `json:"close,omitempty"`
	Short  bool   `json:"short_session,omitempty"`
}

type statusOut struct {
	Market       string  `json:"market"`
	Timezone     string  `json:"timezone"`
	Now          string  `json:"now"`
	State        string  `json:"state"` // open, closed or unknown
	Day          dayOut  `json:"day"`
	LastSession  *dayOut `json:"last_closed_session,omitempty"`
	NextSession  *dayOut `json:"next_session,omitempty"`
	CoverageFrom string  `json:"coverage_from"`
	CoverageTo   string  `json:"coverage_to"`
}

func describe(date time.Time, d calendar.Day) dayOut {
	o := dayOut{Date: date.Format(time.DateOnly), Status: "unknown", Short: d.Short}
	switch d.Status {
	case calendar.Closed:
		o.Status = "holiday_or_weekend"
	case calendar.Open:
		o.Status = "trading_day"
		if !d.Open.IsZero() {
			o.Open, o.Close = stamp(d.Open), stamp(d.Close)
		}
	}
	return o
}

func (h *handlers) addStatus(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_market_status",
		Description: "Whether a market is open, its last and next sessions, and what the calendar covers. Works offline.",
		InputSchema: schema[statusIn](nil),
		Annotations: readOnly("Market status", false),
	}, func(_ context.Context, _ *mcp.CallToolRequest, in statusIn) (*mcp.CallToolResult, statusOut, error) {
		out := statusOut{}
		m := market.Market(in.Market)
		if !m.Valid() {
			return nil, out, market.Errorf(market.InvalidArgument, "market must be US, IN_NSE or IN_BSE")
		}
		now := h.svc.Now().In(m.Location())
		from, to := calendar.Coverage(m)
		out.Market, out.Timezone, out.Now = in.Market, m.Location().String(), stamp(now)
		out.CoverageFrom, out.CoverageTo = from.Format(time.DateOnly), to.Format(time.DateOnly)

		today := calendar.Lookup(m, now)
		out.State = "unknown"
		switch {
		case today.Status == calendar.Closed:
			out.State = "closed"
		case today.Status == calendar.Open && !today.Open.IsZero():
			out.State = "closed"
			if !now.Before(today.Open) && now.Before(today.Close) {
				out.State = "open"
			}
		}

		asked := now
		if in.Date != "" {
			d, err := time.ParseInLocation(time.DateOnly, in.Date, m.Location())
			if err != nil {
				return nil, out, market.Errorf(market.InvalidArgument, "date must look like 2026-12-11")
			}
			asked = d.Add(12 * time.Hour)
		}
		out.Day = describe(asked, calendar.Lookup(m, asked))

		ended := today.Status == calendar.Open && !today.Close.IsZero() && !now.Before(today.Close)
		if ended {
			o := describe(now, today)
			out.LastSession = &o
		} else if d, day, ok := calendar.Previous(m, now); ok {
			o := describe(d, day)
			out.LastSession = &o
		}
		if today.Status == calendar.Open && !today.Open.IsZero() && now.Before(today.Open) {
			o := describe(now, today)
			out.NextSession = &o
		} else if d, day, ok := calendar.Next(m, now); ok {
			o := describe(d, day)
			out.NextSession = &o
		}
		return text(fmt.Sprintf("%s is %s now; %s: %s", in.Market, out.State, out.Day.Date, strings.ReplaceAll(out.Day.Status, "_", " "))), out, nil
	})
}

// volumeRatio compares the last bar's volume with the average of 20 earlier bars
// like it: a bar cut short by the close only with short bars of the same time.
func volumeRatio(all []market.Bar, iv market.Interval, m market.Market) float64 {
	last := all[len(all)-1]
	short := bars.Short(last, iv, m)
	sum, count := 0.0, 0
	for i := len(all) - 2; i >= 0 && count < 20; i-- {
		b := all[i]
		if bars.Short(b, iv, m) != short || short && (b.Start.Hour() != last.Start.Hour() || b.Start.Minute() != last.Start.Minute()) {
			continue
		}
		sum += b.Volume
		count++
	}
	if count < 20 {
		return math.NaN()
	}
	return last.Volume / (sum / 20)
}
