package tools

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/denny771/mcp-ta-atlas/internal/levels"
	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/service"
)

// ---- get_levels ----

type levelsIn struct {
	Symbol   string `json:"symbol" jsonschema:"ticker"`
	Market   string `json:"market,omitempty"`
	Interval string `json:"interval,omitempty" jsonschema:"bar size, default 1d"`
	Method   string `json:"method,omitempty" jsonschema:"swings (default): support and resistance from confirmed swing lows and highs; classic: floor pivots from the last complete bar"`
	Strength int    `json:"strength,omitempty" jsonschema:"swings only: bars on each side a swing must stand out from, default 5, at most 50"`
	Lookback int    `json:"lookback,omitempty" jsonschema:"swings only: latest bars to search for the bar of a swing, default 250, at most 2000, at least strength + 1"`
	Count    int    `json:"count,omitempty" jsonschema:"swings only: levels on each side, nearest first, default 5, at most 20"`
	AsOf     string `json:"as_of,omitempty" jsonschema:"use only data up to this date, YYYY-MM-DD"`
}

type level struct {
	Price       *float64 `json:"price"`
	Kind        string   `json:"kind"`         // swing_high or swing_low
	Time        string   `json:"time"`         // the bar of the high or low
	ConfirmedAt string   `json:"confirmed_at"` // the bar that confirmed it
	BarsSince   int      `json:"bars_since"`   // from the bar of the high or low to the last bar used
	DistancePct *float64 `json:"distance_pct"` // from the last close
}

type pivotsOut struct {
	BasedOn string   `json:"based_on"` // the bar they are computed from; they apply to the bar after it
	PP      *float64 `json:"pp"`
	R1      *float64 `json:"r1"`
	R2      *float64 `json:"r2"`
	R3      *float64 `json:"r3"`
	S1      *float64 `json:"s1"`
	S2      *float64 `json:"s2"`
	S3      *float64 `json:"s3"`
}

type levelsOut struct {
	Head
	Frame
	Interval          string     `json:"interval"`
	Method            string     `json:"method"`
	MethodDescription string     `json:"method_description"`
	Strength          int        `json:"strength,omitempty"`
	Lookback          int        `json:"lookback,omitempty"` // bars searched
	Resistance        []level    `json:"resistance,omitempty"`
	Support           []level    `json:"support,omitempty"`
	Pivots            *pivotsOut `json:"pivots,omitempty"`
	Notes             []string   `json:"notes,omitempty"`
}

const classicDescription = "classic floor pivots from the last complete bar: PP = (high + low + close) / 3, " +
	"R1 = 2PP - low, S1 = 2PP - high, R2 = PP + (high - low), S2 = PP - (high - low), R3 = high + 2(PP - low), " +
	"S3 = low - 2(high - PP); they apply to the bar after it"

func swingsDescription(n int) string {
	return fmt.Sprintf("confirmed swings: a swing high is a bar whose high is above the highs of the %d bars before it "+
		"and not below the highs of the %d bars after it, and a swing low mirrors this; a swing counts only once those "+
		"%d later bars are complete. Swing highs at or above the last close are resistance, swing lows at or below it "+
		"are support, nearest first", n, n, n)
}

// nearestFirst orders levels by their distance from the last close, whichever side they are on,
// nearest first; at equal distance the more recent swing comes first. A level with no distance
// (the close was zero) comes last.
func nearestFirst(a, b level) int {
	far := math.Inf(1)
	da, db := far, far
	if a.DistancePct != nil {
		da = math.Abs(*a.DistancePct)
	}
	if b.DistancePct != nil {
		db = math.Abs(*b.DistancePct)
	}
	if c := cmp.Compare(da, db); c != 0 {
		return c
	}
	return cmp.Compare(a.BarsSince, b.BarsSince)
}

// option checks an optional whole-number argument and gives its default when left out.
func option(name string, v, def, lo, hi int) (int, error) {
	if v == 0 {
		return def, nil
	}
	if v < lo || v > hi {
		e := market.Errorf(market.InvalidArgument, "%s must be between %d and %d", name, lo, hi)
		e.Field = name
		return 0, e
	}
	return v, nil
}

func (h *handlers) addLevels(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "get_levels",
		Description: "Support and resistance of one symbol from confirmed swing highs and lows, or classic floor pivots. " +
			"Uses complete bars only and names the method.",
		InputSchema: schema[levelsIn](func(p map[string]*jsonschema.Schema) {
			p["interval"].Enum = words(market.Intervals)
			p["method"].Enum = []any{"swings", "classic"}
		}),
		Annotations: readOnly("Price levels", true),
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in levelsIn) (*mcp.CallToolResult, levelsOut, error) {
		out := levelsOut{Method: in.Method}
		if out.Method == "" {
			out.Method = "swings"
		}
		if out.Method == "classic" && (in.Strength != 0 || in.Lookback != 0 || in.Count != 0) {
			return nil, out, market.Errorf(market.InvalidArgument, "strength, lookback and count apply to the swings method only")
		}
		strength, err := option("strength", in.Strength, 5, 1, 50)
		if err != nil {
			return nil, out, err
		}
		lookback, err := option("lookback", in.Lookback, 250, 1, 2000)
		if err != nil {
			return nil, out, err
		}
		// The bar of a swing must be among the bars searched, and so must the strength bars that confirm it.
		if lookback < strength+1 {
			e := market.Errorf(market.InvalidArgument, "lookback must be at least strength + 1 (%d): the bar of a swing and the %d bars that confirm it must all be searched", strength+1, strength)
			e.Field = "lookback"
			return nil, out, e
		}
		count, err := option("count", in.Count, 5, 1, 20)
		if err != nil {
			return nil, out, err
		}
		iv := market.D1
		if in.Interval != "" {
			iv = market.Interval(in.Interval)
		}
		asOf, err := parseAsOf(in.AsOf)
		if err != nil {
			return nil, out, err
		}
		symbol, m, merr := h.svc.Resolve(ctx, in.Symbol, in.Market)
		if merr != nil {
			return nil, out, merr
		}
		// Complete bars only: a forming bar would move both pivots and swings.
		v, merr := h.svc.View(ctx, service.Request{Symbol: symbol, Market: m, Interval: iv, AsOf: asOf})
		if merr != nil {
			return nil, out, merr
		}
		out.Head, out.Frame, out.Interval = head(symbol, m, &v), frame(v), string(iv)
		last := v.Bars[len(v.Bars)-1]

		if out.Method == "classic" {
			p := levels.Classic(last)
			out.MethodDescription = classicDescription
			out.Pivots = &pivotsOut{BasedOn: stamp(last.Start), PP: num(p.PP),
				R1: num(p.R1), R2: num(p.R2), R3: num(p.R3), S1: num(p.S1), S2: num(p.S2), S3: num(p.S3)}
			return text(fmt.Sprintf("%s %s classic pivots from the bar of %s: S1 %g, PP %g, R1 %g",
				symbol, iv, out.Pivots.BasedOn, *out.Pivots.S1, *out.Pivots.PP, *out.Pivots.R1)), out, nil
		}

		out.MethodDescription, out.Strength = swingsDescription(strength), strength
		if need := 2*strength + 1; len(v.Bars) < need {
			e := market.Errorf(market.InsufficientHistory, "a swing with strength %d needs %d bars; ask for a lower strength or a shorter interval", strength, need)
			e.NeedBars, e.HaveBars = need, len(v.Bars)
			return nil, out, e
		}
		from := max(0, len(v.Bars)-lookback)
		out.Lookback = len(v.Bars) - from
		for _, sw := range levels.Swings(v.Bars, strength) {
			if sw.Index < from {
				continue
			}
			l := level{
				Price: num(sw.Price), Kind: "swing_low", Time: stamp(v.Bars[sw.Index].Start),
				ConfirmedAt: stamp(v.Bars[sw.Confirmed].Start), BarsSince: len(v.Bars) - 1 - sw.Index,
				DistancePct: num((sw.Price/last.Close - 1) * 100),
			}
			switch {
			case sw.High && sw.Price >= last.Close:
				l.Kind = "swing_high"
				out.Resistance = append(out.Resistance, l)
			case !sw.High && sw.Price <= last.Close:
				out.Support = append(out.Support, l)
			}
		}
		slices.SortStableFunc(out.Resistance, nearestFirst)
		slices.SortStableFunc(out.Support, nearestFirst)
		out.Resistance, out.Support = out.Resistance[:min(count, len(out.Resistance))], out.Support[:min(count, len(out.Support))]

		describe := func(side string, ls []level) string {
			if len(ls) == 0 {
				what := map[string]string{"support": "swing low at or below", "resistance": "swing high at or above"}[side]
				out.Notes = append(out.Notes, fmt.Sprintf("no %s: no confirmed %s the last close in the %d bars searched", side, what, out.Lookback))
				return side + " none"
			}
			var prices []string
			for _, l := range ls {
				prices = append(prices, fmt.Sprint(*l.Price))
			}
			return side + " " + strings.Join(prices, ", ")
		}
		support, resistance := describe("support", out.Support), describe("resistance", out.Resistance)
		return text(fmt.Sprintf("%s %s swings, close %g: %s; %s", symbol, iv, *out.Close, support, resistance)), out, nil
	})
}
