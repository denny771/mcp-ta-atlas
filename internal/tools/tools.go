// Package tools exposes the server's seven MCP tools.
package tools

import (
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denny771/mcp-ta-atlas/internal/indicators"
	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/service"
)

const disclaimer = "Information only, not financial advice. Yahoo data is unofficial and for personal use."

const instructions = "Technical analysis of US and Indian stocks and ETFs from closed bars. " +
	"Use NSE symbols like RELIANCE.NS and US symbols like AAPL; call resolve_symbol when unsure. " +
	"Missing values are reported with a reason and are never zero. " + disclaimer

// New builds the MCP server.
func New(svc *service.Service, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "mcp-ta-atlas", Version: version},
		&mcp.ServerOptions{Instructions: instructions})
	h := &handlers{svc: svc}
	h.addResolve(s)
	h.addOHLCV(s)
	h.addIndicators(s)
	h.addMA(s)
	h.addMTF(s)
	h.addLevels(s)
	h.addStatus(s)
	return s
}

type handlers struct{ svc *service.Service }

func readOnly(title string, openWorld bool) *mcp.ToolAnnotations {
	no := false
	return &mcp.ToolAnnotations{
		Title: title, ReadOnlyHint: true, IdempotentHint: true,
		DestructiveHint: &no, OpenWorldHint: &openWorld,
	}
}

func words[T ~string](values []T) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = string(v)
	}
	return out
}

var (
	markets = []any{"US", "IN_NSE", "IN_BSE"}
	details = []any{"latest", "summary", "series"}
)

// schema infers the input schema of T and patches in what Go types cannot say.
func schema[T any](patch func(p map[string]*jsonschema.Schema)) *jsonschema.Schema {
	s, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}
	if m, ok := s.Properties["market"]; ok {
		m.Enum = markets
	}
	if patch != nil {
		patch(s.Properties)
	}
	return s
}

func text(summary string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: summary}}}
}

// num prepares a value for JSON: NaN and infinity become null, and noise beyond
// four decimals is dropped.
func num(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	v = math.Round(v*1e4) / 1e4
	return &v
}

func stamp(t time.Time) string { return t.Format(time.RFC3339) }

func parseAsOf(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		e := market.Errorf(market.InvalidArgument, "as_of must be a date like 2026-12-11")
		e.Field = "as_of"
		return time.Time{}, e
	}
	return t, nil
}

func parseIntervals(in []string, def []market.Interval, max int) ([]market.Interval, error) {
	if len(in) == 0 {
		return def, nil
	}
	var out []market.Interval
	for _, s := range in {
		iv := market.Interval(s)
		if !iv.Valid() {
			return nil, market.Errorf(market.UnsupportedInterval, "%q is not an interval", s)
		}
		if !slices.Contains(out, iv) {
			out = append(out, iv)
		}
	}
	if len(out) > max {
		return nil, market.Errorf(market.InvalidArgument, "at most %d intervals", max)
	}
	return out, nil
}

// Head is the part every single-symbol response shares.
type Head struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name,omitempty"`
	Currency string `json:"currency,omitempty"`
	Timezone string `json:"timezone"`
	Source   string `json:"source,omitempty"`
}

func head(symbol string, m market.Market, v *service.View) Head {
	h := Head{Symbol: symbol, Timezone: m.Location().String()}
	if v != nil {
		h.Name, h.Currency, h.Source = v.Instrument.Name, v.Instrument.Currency, v.Source
	}
	return h
}

// Frame describes the last bar a reading is based on.
type Frame struct {
	BarTime     string   `json:"bar_time,omitempty"`
	SessionDate string   `json:"session_date,omitempty"`
	Complete    bool     `json:"complete"`
	Adjustment  string   `json:"adjustment,omitempty"`
	FetchedAt   string   `json:"fetched_at,omitempty"`
	BarsUsed    int      `json:"bars_used,omitempty"`
	Close       *float64 `json:"close,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
}

func frame(v service.View) Frame {
	last := v.Bars[len(v.Bars)-1]
	f := Frame{
		BarTime: stamp(last.Start), Complete: v.LastComplete, Adjustment: string(v.Adjustment),
		BarsUsed: len(v.Bars), Close: num(last.Close), Warnings: v.Warnings, FetchedAt: stamp(v.FetchedAt),
	}
	if !v.Interval.Intraday() {
		f.SessionDate = last.Start.Format(time.DateOnly)
	}
	return f
}

// ---- resolve_symbol ----

type resolveIn struct {
	Query  string `json:"query" jsonschema:"company name or ticker"`
	Market string `json:"market,omitempty" jsonschema:"limit matches to one market"`
}

type match struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name,omitempty"`
	Exchange string `json:"exchange,omitempty"`
	Type     string `json:"type,omitempty"`
	Market   string `json:"market"`
}

type resolveOut struct {
	Matches []match `json:"matches"`
	Note    string  `json:"note,omitempty"`
}

var usExchanges = []string{"NASDAQ", "NYSE", "NYSEArca", "AMEX", "NYSE American", "BATS", "Cboe US"}

func supported(i market.Instrument) (market.Market, bool) {
	switch i.Type {
	case "EQUITY", "ETF", "INDEX":
	default:
		return "", false
	}
	switch {
	case strings.HasSuffix(i.Symbol, ".NS"):
		return market.IndiaNSE, true
	case strings.HasSuffix(i.Symbol, ".BO"):
		return market.IndiaBSE, true
	case strings.HasPrefix(i.Symbol, "^"):
		_, m, err := service.Normalize(i.Symbol, "")
		return m, err == nil
	case !strings.ContainsAny(i.Symbol, ".=") && slices.Contains(usExchanges, i.Exchange):
		return market.US, true
	}
	return "", false
}

func (h *handlers) addResolve(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "resolve_symbol",
		Description: "Find the symbol of a US or Indian stock, ETF or index by name or ticker.",
		InputSchema: schema[resolveIn](nil),
		Annotations: readOnly("Resolve symbol", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in resolveIn) (*mcp.CallToolResult, resolveOut, error) {
		out := resolveOut{Matches: []match{}}
		query := strings.TrimSpace(in.Query)
		if query == "" || len(query) > 80 {
			return nil, out, market.Errorf(market.InvalidArgument, "query must be 1 to 80 characters")
		}
		found, err := h.svc.Search(ctx, query)
		if err != nil {
			return nil, out, err
		}
		for _, i := range found {
			m, ok := supported(i)
			if !ok || in.Market != "" && string(m) != in.Market {
				continue
			}
			out.Matches = append(out.Matches, match{i.Symbol, i.Name, i.Exchange, i.Type, string(m)})
		}
		summary := "no US or Indian match for " + query
		if len(out.Matches) > 0 {
			var names []string
			for _, m := range out.Matches[:min(5, len(out.Matches))] {
				names = append(names, m.Symbol)
			}
			summary = "matches: " + strings.Join(names, ", ")
		} else {
			out.Note = "no match on a supported market; try the company name or another spelling"
		}
		return text(summary), out, nil
	})
}

func labels() []any { return words(indicators.Names()) }
