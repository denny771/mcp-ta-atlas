package indicators

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

type golden struct {
	Open, High, Low, Close, Volume []float64
	Out                            map[string][][]*float64
}

func load(t *testing.T) (golden, []market.Bar) {
	t.Helper()
	raw, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2020, 1, 1, 9, 30, 0, 0, market.US.Location())
	var bars []market.Bar
	for i := range g.Close {
		bars = append(bars, market.Bar{Start: start.AddDate(0, 0, i), Open: g.Open[i], High: g.High[i],
			Low: g.Low[i], Close: g.Close[i], Volume: g.Volume[i]})
	}
	return g, bars
}

var requests = []struct {
	name   string
	params map[string]float64
}{
	{"sma", nil}, {"ema", nil}, {"wma", nil}, {"hma", nil}, {"vwma", nil}, {"dema", nil}, {"tema", nil},
	{"rsi", nil}, {"atr", nil}, {"adx", nil}, {"macd", nil}, {"bbands", nil}, {"stoch", nil}, {"obv", nil}, {"supertrend", nil},
}

func compute(t *testing.T, name string, params map[string]float64, bars []market.Bar) Result {
	t.Helper()
	spec, merr := Parse(name, params)
	if merr != nil {
		t.Fatal(merr)
	}
	r, merr := Compute(spec, bars, market.D1)
	if merr != nil {
		t.Fatal(merr)
	}
	return r
}

// Values must match Python TA-Lib, bar for bar, including where they start.
func TestGolden(t *testing.T) {
	g, bars := load(t)
	for _, q := range requests {
		r := compute(t, q.name, q.params, bars)
		want, ok := g.Out[r.Label]
		if !ok {
			t.Fatalf("no golden values for %s", r.Label)
		}
		for k, series := range want {
			got := r.Values[r.Outputs[k]]
			for i, w := range series {
				switch {
				case w == nil && !math.IsNaN(got[i]):
					t.Errorf("%s %s bar %d: got %v, want none", r.Label, r.Outputs[k], i, got[i])
				case w != nil && !(math.Abs(got[i]-*w) <= 1e-9*math.Max(math.Abs(*w), 1)):
					t.Errorf("%s %s bar %d: got %v, want %v", r.Label, r.Outputs[k], i, got[i], *w)
				default:
					continue
				}
				break
			}
		}
	}
}

// A value must not change when later bars are added.
func TestPrefixInvariance(t *testing.T) {
	_, bars := load(t)
	const cut = 420
	for _, q := range requests {
		full, part := compute(t, q.name, q.params, bars), compute(t, q.name, q.params, bars[:cut])
		for _, out := range part.Outputs {
			for i, v := range part.Values[out] {
				w := full.Values[out][i]
				if math.IsNaN(v) != math.IsNaN(w) || math.Abs(v-w) > 1e-9*math.Max(math.Abs(w), 1) {
					t.Errorf("%s %s bar %d changed: %v then %v", part.Label, out, i, v, w)
					break
				}
			}
		}
	}
}

// With FullBars of history the latest value agrees with a much longer history.
func TestWarmup(t *testing.T) {
	_, bars := load(t)
	for _, name := range []string{"ema", "rsi", "atr", "adx", "macd"} {
		full := compute(t, name, nil, bars)
		if full.FullBars <= full.MinBars || full.FullBars > len(bars) {
			t.Fatalf("%s: min %d full %d", full.Label, full.MinBars, full.FullBars)
		}
		short := compute(t, name, nil, bars[len(bars)-full.FullBars:])
		for _, out := range full.Outputs {
			a, b := short.Values[out][full.FullBars-1], full.Values[out][len(bars)-1]
			if math.Abs(a-b) > 1e-3*math.Max(math.Abs(b), 1) {
				t.Errorf("%s %s: %v from %d bars, %v from all", full.Label, out, a, full.FullBars, b)
			}
		}
	}
}

func TestVWAPRestartsEachDay(t *testing.T) {
	day := time.Date(2026, 12, 10, 9, 30, 0, 0, market.US.Location())
	bar := func(at time.Time, price float64) market.Bar {
		return market.Bar{Start: at, Open: price, High: price, Low: price, Close: price, Volume: 100}
	}
	bars := []market.Bar{bar(day, 10), bar(day.Add(time.Hour), 20), bar(day.AddDate(0, 0, 1), 30)}
	spec, _ := Parse("vwap", nil)
	r, err := Compute(spec, bars, market.H1)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []float64{10, 15, 30} {
		if got := r.Values["value"][i]; got != want {
			t.Errorf("bar %d: got %v want %v", i, got, want)
		}
	}
	bars[2].Volume = 0
	if r, err = Compute(spec, bars, market.H1); err != nil || !math.IsNaN(r.Values["value"][2]) {
		t.Errorf("no volume yet that day must give no value, got %v %v", r.Values["value"][2], err)
	}
	if _, err := Compute(spec, bars, market.D1); err == nil || err.Code != market.UnsupportedInterval {
		t.Errorf("daily vwap: %v", err)
	}
}

func TestParseRejects(t *testing.T) {
	bad := []struct {
		name   string
		params map[string]float64
	}{
		{"nope", nil}, {"sma", map[string]float64{"length": 3}}, {"sma", map[string]float64{"period": 1}},
		{"sma", map[string]float64{"period": 2.5}}, {"macd", map[string]float64{"fast": 30}},
	}
	for _, c := range bad {
		if _, err := Parse(c.name, c.params); err == nil {
			t.Errorf("%s %v was accepted", c.name, c.params)
		}
	}
}

func TestShortHistory(t *testing.T) {
	_, bars := load(t)
	for _, q := range requests {
		for _, n := range []int{1, 2, 15} {
			compute(t, q.name, q.params, bars[:n]) // must not panic or fail
		}
	}
}

func TestUnknownVolume(t *testing.T) {
	_, bars := load(t)
	bars = bars[:60]
	bars[30].Volume = math.NaN()
	obv := compute(t, "obv", nil, bars).Values["value"]
	if !math.IsNaN(obv[30]) || math.Abs(obv[31]-bars[31].Volume) > 1e-6 || math.IsNaN(obv[59]) {
		t.Errorf("obv: %v %v %v", obv[30], obv[31], obv[59])
	}
	v := compute(t, "vwma", map[string]float64{"period": 5}, bars).Values["value"]
	for i, missing := range map[int]bool{29: false, 30: true, 34: true, 35: false, 59: false} {
		if math.IsNaN(v[i]) != missing {
			t.Errorf("vwma bar %d: %v", i, v[i])
		}
	}
}
