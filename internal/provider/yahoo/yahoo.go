// Package yahoo reads Yahoo Finance's unofficial chart and search endpoints with a
// plain HTTP client. It does not imitate a browser. Yahoo data is for personal use.
package yahoo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"golang.org/x/time/rate"

	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/provider"
)

// DefaultUserAgent is sent with every request. Yahoo refuses Go's own default.
const DefaultUserAgent = "ta-mcp-client/0.1"

const maxBody = 32 << 20

// Client is a Yahoo provider. The zero value is not usable; call New.
type Client struct {
	base      string
	userAgent string
	http      *http.Client
	limit     *rate.Limiter
	slots     chan struct{}
	now       func() time.Time
}

// Option changes a Client.
type Option func(*Client)

// WithBaseURL points the client at another server, for tests.
func WithBaseURL(u string) Option { return func(c *Client) { c.base = u } }

// WithUserAgent overrides DefaultUserAgent.
func WithUserAgent(ua string) Option {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua
		}
	}
}

// WithClock sets the time source, for tests.
func WithClock(now func() time.Time) Option { return func(c *Client) { c.now = now } }

// New builds a Client limited to 4 requests in flight and 4 per second.
func New(opts ...Option) *Client {
	c := &Client{
		base:      "https://query1.finance.yahoo.com",
		userAgent: DefaultUserAgent,
		http:      &http.Client{Timeout: 20 * time.Second},
		limit:     rate.NewLimiter(rate.Limit(4), 4),
		slots:     make(chan struct{}, 4),
		now:       time.Now,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Name implements provider.Provider.
func (c *Client) Name() string { return "yahoo" }

func (c *Client) get(ctx context.Context, path string, q url.Values, into any) error {
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return market.Errorf(market.ProviderUnavailable, "request cancelled: %v", ctx.Err())
	}
	if err := c.limit.Wait(ctx); err != nil {
		return market.Errorf(market.ProviderUnavailable, "request cancelled: %v", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path+"?"+q.Encode(), nil)
	if err != nil {
		return market.Errorf(market.InvalidArgument, "cannot build request: %v", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	res, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // drop the URL from the message
		}
		return market.Errorf(market.ProviderUnavailable, "Yahoo could not be reached, try again later: %v", err)
	}
	defer res.Body.Close()

	switch {
	case res.StatusCode == http.StatusNotFound:
		return market.Errorf(market.UnknownSymbol, "Yahoo has no such symbol; check it with resolve_symbol")
	case res.StatusCode == http.StatusTooManyRequests:
		e := market.Errorf(market.RateLimited, "Yahoo refused the request for rate; wait before retrying")
		e.RetryAfterS = 60
		if s, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && s > 0 {
			e.RetryAfterS = s
		}
		return e
	case res.StatusCode == http.StatusUnprocessableEntity:
		return market.Errorf(market.NoData, "Yahoo has no data for this interval and range")
	case res.StatusCode != http.StatusOK:
		return market.Errorf(market.ProviderUnavailable, "Yahoo answered HTTP %d, try again later", res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(into); err != nil {
		return market.Errorf(market.ProviderUnavailable, "Yahoo's response could not be read; its format may have changed")
	}
	return nil
}

type period struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"`
}

type chartResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				Currency             string `json:"currency"`
				Symbol               string `json:"symbol"`
				FullExchangeName     string `json:"fullExchangeName"`
				InstrumentType       string `json:"instrumentType"`
				LongName             string `json:"longName"`
				ShortName            string `json:"shortName"`
				DataGranularity      string `json:"dataGranularity"`
				CurrentTradingPeriod struct {
					Regular period `json:"regular"`
				} `json:"currentTradingPeriod"`
			} `json:"meta"`
			Timestamp  []int64 `json:"timestamp"`
			Indicators struct {
				Quote []struct {
					Open   []*float64 `json:"open"`
					High   []*float64 `json:"high"`
					Low    []*float64 `json:"low"`
					Close  []*float64 `json:"close"`
					Volume []*float64 `json:"volume"`
				} `json:"quote"`
				AdjClose []struct {
					AdjClose []*float64 `json:"adjclose"`
				} `json:"adjclose"`
			} `json:"indicators"`
		} `json:"result"`
	} `json:"chart"`
}

func at(s []*float64, i int) (float64, bool) {
	if i >= len(s) || s[i] == nil || math.IsNaN(*s[i]) || math.IsInf(*s[i], 0) {
		return 0, false
	}
	return *s[i], true
}

// Bars implements provider.Provider.
func (c *Client) Bars(ctx context.Context, q provider.Query) (market.Series, error) {
	now := c.now()
	from := time.Unix(0, 0)
	if h := provider.History(q.Interval); h > 0 {
		from = now.Add(-h)
	}
	to := now.Add(24 * time.Hour)
	// range=max is never used: with interval=1d it silently returns monthly bars.
	params := url.Values{
		"interval": {string(q.Interval)},
		"period1":  {strconv.FormatInt(from.Unix(), 10)},
		"period2":  {strconv.FormatInt(to.Unix(), 10)},
		"events":   {"div,split"},
	}
	var body chartResponse
	if err := c.get(ctx, "/v8/finance/chart/"+url.PathEscape(q.Symbol), params, &body); err != nil {
		return market.Series{}, err
	}
	if len(body.Chart.Result) == 0 || len(body.Chart.Result[0].Indicators.Quote) == 0 {
		return market.Series{}, market.Errorf(market.NoData, "Yahoo returned nothing for %s", q.Symbol)
	}
	r := body.Chart.Result[0]
	if g := r.Meta.DataGranularity; g != "" && g != string(q.Interval) {
		return market.Series{}, market.Errorf(market.ProviderUnavailable, "asked Yahoo for %s bars and got %s bars", q.Interval, g)
	}

	loc := q.Market.Location()
	open, _ := q.Market.Hours()
	quote := r.Indicators.Quote[0]
	var adj []*float64
	if len(r.Indicators.AdjClose) > 0 {
		adj = r.Indicators.AdjClose[0].AdjClose
	}

	s := market.Series{
		Instrument: market.Instrument{
			Symbol: r.Meta.Symbol, Name: r.Meta.LongName, Exchange: r.Meta.FullExchangeName,
			Currency: r.Meta.Currency, Type: r.Meta.InstrumentType,
		},
		Interval: q.Interval, Adjustment: market.NoDividend, Source: c.Name(), FetchedAt: now,
	}
	if s.Instrument.Name == "" {
		s.Instrument.Name = r.Meta.ShortName
	}
	if !q.Interval.Intraday() {
		s.Adjustment = market.SplitDividend
	}
	if p := r.Meta.CurrentTradingPeriod.Regular; p.Start > 0 && p.End > p.Start {
		s.Session = &market.Session{Start: time.Unix(p.Start, 0).In(loc), End: time.Unix(p.End, 0).In(loc)}
	}

	dropped, unadjusted, silent := 0, 0, 0
	for i, ts := range r.Timestamp {
		t := time.Unix(ts, 0)
		if t.Before(from) || t.After(to) {
			continue // Yahoo sometimes appends a bar outside the requested range
		}
		o, ok1 := at(quote.Open, i)
		h, ok2 := at(quote.High, i)
		l, ok3 := at(quote.Low, i)
		cl, ok4 := at(quote.Close, i)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			dropped++
			continue
		}
		vol, known := at(quote.Volume, i)
		if !known {
			vol = math.NaN() // unknown, which is not the same as nothing traded
			silent++
		}
		start := t.In(loc)
		if !q.Interval.Intraday() {
			y, m, d := start.Date()
			start = time.Date(y, m, d, int(open/time.Hour), int(open/time.Minute)%60, 0, 0, loc)
			a, ok := at(adj, i)
			switch {
			case ok && a > 0 && cl > 0:
				f := a / cl
				o, h, l, cl = o*f, h*f, l*f, a
			default:
				unadjusted++
			}
		}
		s.Bars = append(s.Bars, market.Bar{Start: start, Open: o, High: h, Low: l, Close: cl, Volume: vol})
	}
	// Without a single adjusted close the prices carry no dividend adjustment.
	if unadjusted > 0 && unadjusted == len(s.Bars) {
		s.Adjustment = market.NoDividend
	}
	s.Bars = tidy(s.Bars, q.Interval, open)
	if len(s.Bars) == 0 {
		return market.Series{}, market.Errorf(market.NoData, "Yahoo returned no usable bars for %s", q.Symbol)
	}
	if dropped > 0 {
		s.Warnings = append(s.Warnings, strconv.Itoa(dropped)+" rows with missing prices were dropped")
	}
	if silent > 0 {
		s.Warnings = append(s.Warnings, strconv.Itoa(silent)+" rows have no volume figure")
	}
	if unadjusted > 0 {
		s.Warnings = append(s.Warnings, strconv.Itoa(unadjusted)+" bars have no adjusted close and carry no dividend adjustment")
	}
	return s, nil
}

// tidy sorts the bars, keeps the last row of any repeated time and removes a live
// quote appended off the bar grid.
func tidy(bars []market.Bar, iv market.Interval, open time.Duration) []market.Bar {
	slices.SortStableFunc(bars, func(a, b market.Bar) int { return a.Start.Compare(b.Start) })
	out := bars[:0]
	for _, b := range bars {
		if n := len(out); n > 0 && out[n-1].Start.Equal(b.Start) {
			out[n-1] = b
			continue
		}
		out = append(out, b)
	}
	if d := iv.Duration(); d > 0 && len(out) > 0 {
		t := out[len(out)-1].Start
		since := time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second - open
		if since%d != 0 {
			out = out[:len(out)-1]
		}
	}
	return out
}

// Search implements provider.Provider.
func (c *Client) Search(ctx context.Context, query string) ([]market.Instrument, error) {
	var body struct {
		Quotes []struct {
			Symbol    string `json:"symbol"`
			ShortName string `json:"shortname"`
			LongName  string `json:"longname"`
			ExchDisp  string `json:"exchDisp"`
			QuoteType string `json:"quoteType"`
		} `json:"quotes"`
	}
	params := url.Values{"q": {query}, "quotesCount": {"10"}, "newsCount": {"0"}}
	if err := c.get(ctx, "/v1/finance/search", params, &body); err != nil {
		return nil, err
	}
	var out []market.Instrument
	for _, q := range body.Quotes {
		if q.Symbol == "" {
			continue
		}
		name := q.LongName
		if name == "" {
			name = q.ShortName
		}
		out = append(out, market.Instrument{Symbol: q.Symbol, Name: name, Exchange: q.ExchDisp, Type: q.QuoteType})
	}
	return out, nil
}
