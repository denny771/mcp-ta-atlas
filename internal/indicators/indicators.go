// Package indicators computes technical indicators with TA-Lib.
package indicators

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	talib "ta-lib.github.io/go"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

// The two Cores are configured once and only read afterwards, which makes them
// safe to share. auto adds the warm-up that smoothed indicators need to agree
// with a much longer history.
var base, auto = talib.NewCore(), newAuto()

func newAuto() *talib.Core {
	c := talib.NewCore()
	if err := c.SetUnstablePeriod(talib.FuncUnstIdALL, talib.UnstableAutoPrec4); err != nil {
		panic(err)
	}
	return c
}

type param struct {
	name     string
	def      float64
	min, max float64
	integer  bool
}

func period(name string, def float64) param { return param{name, def, 2, 1000, true} }

type definition struct {
	params  []param
	outputs []string
	// lookback is the number of bars before the first value.
	lookback func(c *talib.Core, p []float64) (int, error)
	run      func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error)
}

type input struct{ open, high, low, close, volume []float64 }

func average(lookback func(*talib.Core, int) (int, error),
	run func(*talib.Core, int, int, []float64, int, []float64) (talib.OutRange, error)) definition {
	return definition{
		params:  []param{period("period", 20)},
		outputs: []string{"value"},
		lookback: func(c *talib.Core, p []float64) (int, error) {
			return lookback(c, int(p[0]))
		},
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return run(c, 0, len(in.close)-1, in.close, int(p[0]), out[0])
		},
	}
}

var definitions = map[string]definition{
	"sma":  average((*talib.Core).SMALookback, (*talib.Core).SMA),
	"ema":  average((*talib.Core).EMALookback, (*talib.Core).EMA),
	"wma":  average((*talib.Core).WMALookback, (*talib.Core).WMA),
	"hma":  average((*talib.Core).HMALookback, (*talib.Core).HMA),
	"dema": average((*talib.Core).DEMALookback, (*talib.Core).DEMA),
	"tema": average((*talib.Core).TEMALookback, (*talib.Core).TEMA),
	"vwma": {
		params:  []param{period("period", 20)},
		outputs: []string{"value"},
		lookback: func(c *talib.Core, p []float64) (int, error) {
			return c.VWMALookback(int(p[0]))
		},
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.VWMA(0, len(in.close)-1, in.close, in.volume, int(p[0]), out[0])
		},
	},
	"rsi": {
		params:   []param{period("period", 14)},
		outputs:  []string{"value"},
		lookback: func(c *talib.Core, p []float64) (int, error) { return c.RSILookback(int(p[0])) },
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.RSI(0, len(in.close)-1, in.close, int(p[0]), out[0])
		},
	},
	"macd": {
		params:  []param{period("fast", 12), period("slow", 26), {"signal", 9, 1, 1000, true}},
		outputs: []string{"macd", "signal", "histogram"},
		lookback: func(c *talib.Core, p []float64) (int, error) {
			return c.MACDLookback(int(p[0]), int(p[1]), int(p[2]))
		},
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.MACD(0, len(in.close)-1, in.close, int(p[0]), int(p[1]), int(p[2]), out[0], out[1], out[2])
		},
	},
	"bbands": {
		params:  []param{period("period", 20), {"stddev", 2, 0.1, 10, false}},
		outputs: []string{"upper", "middle", "lower"},
		lookback: func(c *talib.Core, p []float64) (int, error) {
			return c.BBANDSLookback(int(p[0]), p[1], p[1], talib.MATypeSMA)
		},
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.BBANDS(0, len(in.close)-1, in.close, int(p[0]), p[1], p[1], talib.MATypeSMA, out[0], out[1], out[2])
		},
	},
	"atr": {
		params:   []param{period("period", 14)},
		outputs:  []string{"value"},
		lookback: func(c *talib.Core, p []float64) (int, error) { return c.ATRLookback(int(p[0])) },
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.ATR(0, len(in.close)-1, in.high, in.low, in.close, int(p[0]), out[0])
		},
	},
	"adx": {
		params:   []param{period("period", 14)},
		outputs:  []string{"adx", "plus_di", "minus_di"},
		lookback: func(c *talib.Core, p []float64) (int, error) { return c.ADXLookback(int(p[0])) },
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			e, n := len(in.close)-1, int(p[0])
			r, err := c.ADX(0, e, in.high, in.low, in.close, n, out[0])
			if err != nil {
				return r, err
			}
			// +DI and -DI start earlier than ADX; shift them to ADX's first bar.
			for k, f := range []func(*talib.Core, int, int, []float64, []float64, []float64, int, []float64) (talib.OutRange, error){
				(*talib.Core).PLUS_DI, (*talib.Core).MINUS_DI,
			} {
				tmp := make([]float64, len(in.close))
				rd, err := f(c, 0, e, in.high, in.low, in.close, n, tmp)
				if err != nil {
					return r, err
				}
				if r.NBElement > 0 {
					copy(out[k+1], tmp[r.BegIdx-rd.BegIdx:rd.NBElement])
				}
			}
			return r, nil
		},
	},
	"stoch": {
		params:  []param{{"k", 14, 1, 1000, true}, {"smooth_k", 3, 1, 1000, true}, {"d", 3, 1, 1000, true}},
		outputs: []string{"k", "d"},
		lookback: func(c *talib.Core, p []float64) (int, error) {
			return c.STOCHLookback(int(p[0]), int(p[1]), talib.MATypeSMA, int(p[2]), talib.MATypeSMA)
		},
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.STOCH(0, len(in.close)-1, in.high, in.low, in.close,
				int(p[0]), int(p[1]), talib.MATypeSMA, int(p[2]), talib.MATypeSMA, out[0], out[1])
		},
	},
	"obv": {
		outputs:  []string{"value"},
		lookback: func(c *talib.Core, _ []float64) (int, error) { return c.OBVLookback() },
		run: func(c *talib.Core, _ []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.OBV(0, len(in.close)-1, in.close, in.volume, out[0])
		},
	},
	"vwap": {
		outputs:  []string{"value"},
		lookback: func(c *talib.Core, _ []float64) (int, error) { return c.VWAPLookback() },
		run: func(c *talib.Core, _ []float64, in input, out [][]float64) (talib.OutRange, error) {
			return c.VWAP(0, len(in.close)-1, in.high, in.low, in.close, in.volume, out[0])
		},
	},
	"supertrend": {
		params:  []param{period("period", 10), {"multiplier", 3, 0.1, 20, false}},
		outputs: []string{"value", "direction"},
		lookback: func(c *talib.Core, p []float64) (int, error) {
			return c.SUPERTRENDLookback(int(p[0]), p[1])
		},
		run: func(c *talib.Core, p []float64, in input, out [][]float64) (talib.OutRange, error) {
			dir := make([]int32, len(in.close))
			r, err := c.SUPERTREND(0, len(in.close)-1, in.high, in.low, in.close, int(p[0]), p[1], out[0], dir)
			for i := range r.NBElement {
				out[1][i] = float64(dir[i])
			}
			return r, err
		},
	},
}

// Names lists the supported indicators.
func Names() []string {
	var out []string
	for n := range definitions {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// UsesVolume reports whether an indicator is computed from volume.
func UsesVolume(name string) bool { return name == "obv" || name == "vwap" || name == "vwma" }

// Spec is a validated indicator request.
type Spec struct {
	Name   string
	values []float64
}

// Parse validates a name and its parameters, filling in defaults.
func Parse(name string, params map[string]float64) (Spec, *market.Error) {
	def, ok := definitions[name]
	if !ok {
		e := market.Errorf(market.InvalidArgument, "unknown indicator %q; use one of %s", name, strings.Join(Names(), ", "))
		e.Field = "indicators"
		return Spec{}, e
	}
	fail := func(format string, args ...any) (Spec, *market.Error) {
		e := market.Errorf(market.InvalidArgument, format, args...)
		e.Field = "indicators"
		return Spec{}, e
	}
	s := Spec{Name: name}
	used := 0
	for _, p := range def.params {
		v, given := params[p.name]
		if given {
			used++
		} else {
			v = p.def
		}
		if math.IsNaN(v) || v < p.min || v > p.max || p.integer && v != math.Trunc(v) {
			return fail("%s %s must be between %g and %g", name, p.name, p.min, p.max)
		}
		s.values = append(s.values, v)
	}
	if used != len(params) {
		var known []string
		for _, p := range def.params {
			known = append(known, p.name)
		}
		return fail("%s takes only these parameters: [%s]", name, strings.Join(known, ", "))
	}
	if name == "macd" && s.values[0] >= s.values[1] {
		return fail("macd fast must be smaller than slow")
	}
	return s, nil
}

// Label is the name used for the values in a response, such as "macd_12_26_9".
func (s Spec) Label() string {
	parts := []string{s.Name}
	for _, v := range s.values {
		parts = append(parts, strconv.FormatFloat(v, 'f', -1, 64))
	}
	return strings.Join(parts, "_")
}

// Result holds every output aligned with the bars: NaN where there is no value.
type Result struct {
	Label   string
	Outputs []string
	Values  map[string][]float64
	// MinBars is needed for any value, FullBars for a fully warmed-up one.
	MinBars, FullBars int
	// Note, when set, tells the reader something about these values.
	Note string
}

// Compute runs the indicator over bars, oldest first. VWAP restarts every day.
func Compute(s Spec, bars []market.Bar, iv market.Interval) (Result, *market.Error) {
	def := definitions[s.Name]
	if s.Name == "vwap" && !iv.Intraday() {
		return Result{}, market.Errorf(market.UnsupportedInterval, "vwap needs an intraday interval")
	}
	minBack, err1 := def.lookback(base, s.values)
	fullBack, err2 := def.lookback(auto, s.values)
	if err1 != nil || err2 != nil {
		return Result{}, market.Errorf(market.InvalidArgument, "%s has parameters TA-Lib rejects", s.Label())
	}
	r := Result{Label: s.Label(), Outputs: def.outputs, Values: map[string][]float64{}, MinBars: minBack + 1, FullBars: fullBack + 1}
	for _, name := range def.outputs {
		full := make([]float64, len(bars))
		for i := range full {
			full[i] = math.NaN()
		}
		r.Values[name] = full
	}

	from := 0
	for from < len(bars) {
		to := len(bars)
		if s.Name == "vwap" {
			day := bars[from].Start.YearDay()*10000 + bars[from].Start.Year()
			for to = from + 1; to < len(bars) && bars[to].Start.YearDay()*10000+bars[to].Start.Year() == day; to++ {
			}
		}
		if err := run(def, s.values, bars[from:to], r, from); err != nil {
			return Result{}, market.Errorf(market.InvalidArgument, "%s failed: %v", s.Label(), err)
		}
		from = to
	}
	if s.Name == "obv" || s.Name == "vwma" {
		r.Note = maskUnknownVolume(s, bars, r.Values["value"])
	}
	if s.Name == "vwap" {
		// With nothing traded yet that day there is no average price, not zero.
		traded, day := 0.0, ""
		for i, b := range bars {
			if d := b.Start.Format(time.DateOnly); d != day {
				traded, day = 0, d
			}
			if traded += b.Volume; !(traded > 0) {
				r.Values["value"][i] = math.NaN()
			}
		}
	}
	if atr, ok := r.Values["value"]; ok && s.Name == "atr" {
		pct := make([]float64, len(bars))
		for i := range pct {
			pct[i] = atr[i] / bars[i].Close * 100
		}
		r.Outputs = []string{"value", "pct_of_close"}
		r.Values["pct_of_close"] = pct
	}
	return r, nil
}

func run(def definition, params []float64, bars []market.Bar, r Result, offset int) error {
	n := len(bars)
	var in input
	for _, b := range bars {
		in.open = append(in.open, b.Open)
		in.high = append(in.high, b.High)
		in.low = append(in.low, b.Low)
		in.close = append(in.close, b.Close)
		v := b.Volume
		if math.IsNaN(v) {
			v = 0 // the results that depend on it are removed afterwards
		}
		in.volume = append(in.volume, v)
	}
	out := make([][]float64, len(def.outputs))
	for i := range out {
		out[i] = make([]float64, n)
	}
	rng, err := def.run(base, params, in, out)
	if err != nil {
		return err
	}
	for k, name := range def.outputs {
		if rng.NBElement > 0 {
			copy(r.Values[name][offset+rng.BegIdx:], out[k][:rng.NBElement])
		}
	}
	return nil
}

// maskUnknownVolume removes values that depend on a bar whose volume is unknown.
// OBV accumulates from the first bar used, so it starts again after the last one.
func maskUnknownVolume(s Spec, bars []market.Bar, values []float64) string {
	last := -1
	for i, b := range bars {
		if math.IsNaN(b.Volume) {
			last = i
		}
		if s.Name == "vwma" && last >= 0 && i-last < int(s.values[0]) {
			values[i] = math.NaN()
		}
	}
	if s.Name != "obv" || last < 0 {
		return ""
	}
	for i := range last + 1 {
		values[i] = math.NaN()
	}
	if start := last + 1; start < len(bars) {
		shift := values[start] - bars[start].Volume
		for i := start; i < len(values); i++ {
			values[i] -= shift
		}
	}
	return "obv restarts after " + bars[last].Start.Format(time.DateOnly) + ", where volume is unknown"
}
