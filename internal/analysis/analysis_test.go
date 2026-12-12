package analysis

import (
	"math"
	"testing"
)

func TestAlign(t *testing.T) {
	cases := []struct {
		verdicts []string
		want     string
	}{
		{[]string{Bullish, Bullish}, "fully_bullish"},
		{[]string{Bearish}, "fully_bearish"},
		// A server in the report called this "fully aligned bullish".
		{[]string{Bullish, Mixed, Mixed, Mixed, Mixed}, "leaning_bullish"},
		{[]string{Bullish, Bullish, Unavailable}, "leaning_bullish"},
		{[]string{Bullish, Neutral}, "leaning_bullish"},
		{[]string{Bearish, Unavailable}, "leaning_bearish"},
		{[]string{Bullish, Bearish, Bullish}, "conflicting"},
		{[]string{Mixed, Neutral, Unavailable}, "no_direction"},
		{nil, "no_direction"},
	}
	for _, c := range cases {
		if got, _ := Align(c.verdicts); got != c.want {
			t.Errorf("%v: got %s want %s", c.verdicts, got, c.want)
		}
	}
}

func TestAssess(t *testing.T) {
	nan := math.NaN()
	up := Inputs{Close: 110, EMA20: 108, EMA50: 105, EMA200: 100, RSI14: 60, MACDHist: 1}
	cases := []struct {
		name  string
		edit  func(*Inputs)
		trend string
		mom   string
		want  string
	}{
		{"all up", func(*Inputs) {}, Bullish, Bullish, Bullish},
		{"all down", func(i *Inputs) { *i = Inputs{90, 92, 95, 100, 40, -1} }, Bearish, Bearish, Bearish},
		{"no EMA200 is enough", func(i *Inputs) { i.EMA200 = nan }, Bullish, Bullish, Bullish},
		{"one trend input", func(i *Inputs) { i.EMA20, i.EMA200 = nan, nan }, Unavailable, Bullish, Unavailable},
		{"no RSI is not neutral", func(i *Inputs) { i.RSI14 = nan }, Bullish, Unavailable, Unavailable},
		{"middling RSI, rising MACD", func(i *Inputs) { i.RSI14 = 50 }, Bullish, Bullish, Bullish},
		{"momentum disagrees with itself", func(i *Inputs) { i.MACDHist = -1 }, Bullish, Mixed, Mixed},
		{"flat momentum", func(i *Inputs) { i.RSI14, i.MACDHist = 50, 0 }, Bullish, Neutral, Mixed},
		{"mixed trend", func(i *Inputs) { i.Close = 101 }, Mixed, Bullish, Mixed},
	}
	for _, c := range cases {
		in := up
		c.edit(&in)
		got := Assess(in)
		if got.Trend.State != c.trend || got.Momentum.State != c.mom || got.Verdict != c.want {
			t.Errorf("%s: trend %s momentum %s verdict %s", c.name, got.Trend.State, got.Momentum.State, got.Verdict)
		}
	}
}

func TestLastCross(t *testing.T) {
	slow := []float64{5, 5, 5, 5, 5}
	if _, _, ok := LastCross([]float64{6, 7, 8, 9, 9}, slow); ok {
		t.Error("a state was reported as a cross")
	}
	up, i, ok := LastCross([]float64{6, 4, 5, 6, 7}, slow)
	if !ok || !up || i != 3 {
		t.Errorf("got up=%v i=%d ok=%v", up, i, ok)
	}
	up, i, ok = LastCross([]float64{math.NaN(), 6, 5, 6, 4}, slow)
	if !ok || up || i != 4 {
		t.Errorf("touching is not crossing: up=%v i=%d ok=%v", up, i, ok)
	}
}
