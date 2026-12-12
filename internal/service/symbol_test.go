package service

import (
	"testing"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		raw, hint, want string
		m               market.Market
		ok              bool
	}{
		{"aapl", "", "AAPL", "", true},
		{"AAPL", "US", "AAPL", market.US, true},
		{"NASDAQ:AAPL", "", "AAPL", market.US, true},
		{"reliance.ns", "", "RELIANCE.NS", market.IndiaNSE, true},
		{"NSE:M&M", "", "M&M.NS", market.IndiaNSE, true},
		{"RELIANCE", "IN_BSE", "RELIANCE.BO", market.IndiaBSE, true},
		{"BRK.B", "", "BRK-B", market.US, true},
		{"^NSEI", "", "^NSEI", market.IndiaNSE, true},
		{"^N225", "", "", "", false},
		{"RELIANCE.NS", "US", "", "", false},
		{"BSE:RELIANCE.NS", "", "", "", false},
		{"VOD.L", "", "", "", false},
		{"LSE:VOD", "", "", "", false},
		{"NSE:ABC.B", "", "", "", false},
		{"BSE:ABC.A", "", "", "", false},
		{"NYSE:BRK.B", "", "BRK-B", market.US, true},
		{"two words", "", "", "", false},
		{"../etc", "", "", "", false},
		{"AAPL", "UK", "", "", false},
	}
	for _, c := range cases {
		got, m, err := Normalize(c.raw, c.hint)
		if (err == nil) != c.ok || c.ok && (got != c.want || m != c.m) {
			t.Errorf("%q %q: got %q %q %v", c.raw, c.hint, got, m, err)
		}
	}
}
