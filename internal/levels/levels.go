// Package levels finds price levels: confirmed swing highs and lows, and classic
// floor pivots. Nothing here reads a bar after the one that confirms a level.
package levels

import "github.com/denny771/mcp-ta-atlas/internal/market"

// Swing is a high or low that stands out from the bars around it.
type Swing struct {
	Index     int  // bar of the extreme
	Confirmed int  // bar that confirms it: Index + strength
	High      bool // a swing high, else a swing low
	Price     float64
}

// Swings finds the swings that the given bars confirm. A swing high is a bar whose
// high is above the highs of the strength bars before it and not below the highs of
// the strength bars after it, so a flat top counts once, at its first bar. A swing
// low mirrors this. A swing is known only once its strength later bars exist, so a
// prefix of the bars gives exactly the swings confirmed inside it. Oldest first.
func Swings(bars []market.Bar, strength int) []Swing {
	var out []Swing
	if strength < 1 {
		return out
	}
	for i := strength; i+strength < len(bars); i++ {
		high, low := true, true
		for j := i - strength; j <= i+strength && (high || low); j++ {
			switch {
			case j < i:
				high = high && bars[i].High > bars[j].High
				low = low && bars[i].Low < bars[j].Low
			case j > i:
				high = high && bars[i].High >= bars[j].High
				low = low && bars[i].Low <= bars[j].Low
			}
		}
		if high {
			out = append(out, Swing{Index: i, Confirmed: i + strength, High: true, Price: bars[i].High})
		}
		if low {
			out = append(out, Swing{Index: i, Confirmed: i + strength, Price: bars[i].Low})
		}
	}
	return out
}

// Pivots are classic floor pivots.
type Pivots struct {
	PP, R1, R2, R3, S1, S2, S3 float64
}

// Classic gives the floor pivots of the bar after b.
func Classic(b market.Bar) Pivots {
	pp := (b.High + b.Low + b.Close) / 3
	rng := b.High - b.Low
	return Pivots{
		PP: pp,
		R1: 2*pp - b.Low, S1: 2*pp - b.High,
		R2: pp + rng, S2: pp - rng,
		R3: b.High + 2*(pp-b.Low), S3: b.Low - 2*(b.High-pp),
	}
}
