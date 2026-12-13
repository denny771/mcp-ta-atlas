package levels

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

// series builds bars whose high and low are given; open and close sit between them.
func series(highs, lows []float64) []market.Bar {
	start := time.Date(2026, 1, 5, 9, 30, 0, 0, market.US.Location())
	out := make([]market.Bar, len(highs))
	for i := range highs {
		mid := (highs[i] + lows[i]) / 2
		out[i] = market.Bar{Start: start.AddDate(0, 0, i), Open: mid, High: highs[i], Low: lows[i], Close: mid}
	}
	return out
}

func TestSwingWaitsForConfirmation(t *testing.T) {
	highs := []float64{10, 11, 12, 15, 12, 11}
	lows := []float64{9, 10, 11, 14, 11, 10}
	// The peak at bar 3 has only two bars after it: with strength 3 it is not a swing yet.
	if got := Swings(series(highs, lows), 3); len(got) != 0 {
		t.Errorf("unconfirmed swing reported: %+v", got)
	}
	highs, lows = append(highs, 10), append(lows, 9)
	got := Swings(series(highs, lows), 3)
	want := []Swing{{Index: 3, Confirmed: 6, High: true, Price: 15}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestFlatTopCountsOnce(t *testing.T) {
	highs := []float64{10, 12, 14, 14, 12, 10, 9}
	lows := []float64{9, 11, 13, 13, 11, 9, 8}
	got := Swings(series(highs, lows), 2)
	if len(got) != 1 || got[0].Index != 2 || !got[0].High {
		t.Errorf("a flat top must give one swing, at its first bar: %+v", got)
	}
}

// TestNoLookahead checks that a prefix of the bars gives exactly the swings of the
// whole series that were confirmed inside that prefix: later bars change nothing.
func TestNoLookahead(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	var highs, lows []float64
	p := 100.0
	for range 400 {
		p += r.NormFloat64()
		spread := 0.5 + r.Float64()
		highs, lows = append(highs, math.Round((p+spread)*4)/4), append(lows, math.Round((p-spread)*4)/4)
	}
	bars := series(highs, lows)
	for _, strength := range []int{1, 2, 5} {
		all := Swings(bars, strength)
		if len(all) < 10 {
			t.Fatalf("strength %d: only %d swings in the test data", strength, len(all))
		}
		for k := 0; k <= len(bars); k++ {
			var want []Swing
			for _, s := range all {
				if s.Confirmed < k {
					want = append(want, s)
				}
			}
			got := Swings(bars[:k], strength)
			if !slices.Equal(got, want) {
				t.Fatalf("strength %d, first %d bars: got %v, want %v", strength, k, got, want)
			}
			for _, s := range got {
				if s.Confirmed != s.Index+strength || s.Confirmed >= k {
					t.Fatalf("strength %d, first %d bars: %+v is confirmed by a bar that is not there", strength, k, s)
				}
			}
		}
	}
}

func TestClassic(t *testing.T) {
	got := Classic(market.Bar{High: 110, Low: 100, Close: 105})
	want := Pivots{PP: 105, R1: 110, S1: 100, R2: 115, S2: 95, R3: 120, S3: 90}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
