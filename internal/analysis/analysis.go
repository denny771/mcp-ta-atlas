// Package analysis holds the rules that read indicator values: crosses and the
// multi-timeframe verdict. The thresholds are a starting choice; nothing has
// tested whether they predict anything.
package analysis

import (
	"fmt"
	"math"
)

// LastCross finds the latest change of sign of fast minus slow. A state such as
// "above" is not a cross. Equal values keep the previous side.
func LastCross(fast, slow []float64) (up bool, index int, ok bool) {
	side := 0
	n := min(len(fast), len(slow))
	for i := range n {
		d := fast[i] - slow[i]
		if math.IsNaN(d) || d == 0 {
			continue
		}
		now := 1
		if d < 0 {
			now = -1
		}
		if side != 0 && now != side {
			up, index, ok = now > 0, i, true
		}
		side = now
	}
	return up, index, ok
}

// States of a family or a timeframe.
const (
	Bullish     = "bullish"
	Bearish     = "bearish"
	Neutral     = "neutral"
	Mixed       = "mixed"
	Unavailable = "unavailable"
)

// Reading is one input to a verdict, with the reason for its signal.
type Reading struct {
	Indicator string  `json:"indicator"`
	Value     float64 `json:"value"`
	Signal    int     `json:"signal"`
	Reason    string  `json:"reason"`
}

// Family is a group of readings that look at the same thing.
type Family struct {
	State    string    `json:"state"`
	Readings []Reading `json:"readings"`
}

// Inputs are the latest values of one timeframe. NaN means unavailable.
type Inputs struct {
	Close, EMA20, EMA50, EMA200, RSI14, MACDHist float64
}

// Assessment is the direction of one timeframe.
type Assessment struct {
	Verdict  string `json:"verdict"`
	Trend    Family `json:"trend"`
	Momentum Family `json:"momentum"`
}

func sign(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func relation(a string, x float64, b string, y float64) string {
	word := "equals"
	if x > y {
		word = "above"
	} else if x < y {
		word = "below"
	}
	return fmt.Sprintf("%s %.2f is %s %s %.2f", a, x, word, b, y)
}

func trend(in Inputs) Family {
	f := Family{Readings: []Reading{}}
	add := func(name, a string, x float64, b string, y float64) {
		if math.IsNaN(x) || math.IsNaN(y) {
			return
		}
		f.Readings = append(f.Readings, Reading{name, x - y, sign(x - y), relation(a, x, b, y)})
	}
	add("close_vs_ema50", "close", in.Close, "EMA50", in.EMA50)
	add("ema20_vs_ema50", "EMA20", in.EMA20, "EMA50", in.EMA50)
	add("ema50_vs_ema200", "EMA50", in.EMA50, "EMA200", in.EMA200)
	if len(f.Readings) < 2 {
		f.State = Unavailable
		return f
	}
	up, down := 0, 0
	for _, r := range f.Readings {
		if r.Signal > 0 {
			up++
		}
		if r.Signal < 0 {
			down++
		}
	}
	switch len(f.Readings) {
	case up:
		f.State = Bullish
	case down:
		f.State = Bearish
	default:
		f.State = Mixed
	}
	return f
}

func momentum(in Inputs) Family {
	f := Family{Readings: []Reading{}}
	if !math.IsNaN(in.RSI14) {
		s, why := 0, "RSI %.1f is between 45 and 55"
		if in.RSI14 > 55 {
			s, why = 1, "RSI %.1f is above 55"
		} else if in.RSI14 < 45 {
			s, why = -1, "RSI %.1f is below 45"
		}
		f.Readings = append(f.Readings, Reading{"rsi_14", in.RSI14, s, fmt.Sprintf(why, in.RSI14)})
	}
	if !math.IsNaN(in.MACDHist) {
		word := []string{"negative", "zero", "positive"}[sign(in.MACDHist)+1]
		f.Readings = append(f.Readings, Reading{"macd_histogram", in.MACDHist, sign(in.MACDHist), "MACD histogram is " + word})
	}
	if len(f.Readings) < 2 {
		f.State = Unavailable
		return f
	}
	a, b := f.Readings[0].Signal, f.Readings[1].Signal
	switch {
	case a+b > 0 && a >= 0 && b >= 0:
		f.State = Bullish
	case a+b < 0 && a <= 0 && b <= 0:
		f.State = Bearish
	case a == 0 && b == 0:
		f.State = Neutral
	default:
		f.State = Mixed
	}
	return f
}

// Assess gives the verdict of one timeframe.
func Assess(in Inputs) Assessment {
	a := Assessment{Trend: trend(in), Momentum: momentum(in)}
	switch {
	case a.Trend.State == Unavailable || a.Momentum.State == Unavailable:
		a.Verdict = Unavailable
	case a.Trend.State == a.Momentum.State:
		a.Verdict = a.Trend.State
	default:
		a.Verdict = Mixed
	}
	return a
}

// Align combines timeframe verdicts. "Fully" needs every timeframe to agree, so a
// neutral, mixed or unavailable one is never dropped.
func Align(verdicts []string) (string, map[string]int) {
	counts := map[string]int{Bullish: 0, Bearish: 0, Neutral: 0, Mixed: 0, Unavailable: 0}
	for _, v := range verdicts {
		counts[v]++
	}
	up, down, n := counts[Bullish], counts[Bearish], len(verdicts)
	switch {
	case n > 0 && up == n:
		return "fully_bullish", counts
	case n > 0 && down == n:
		return "fully_bearish", counts
	case up > 0 && down > 0:
		return "conflicting", counts
	case up > 0:
		return "leaning_bullish", counts
	case down > 0:
		return "leaning_bearish", counts
	}
	return "no_direction", counts
}
