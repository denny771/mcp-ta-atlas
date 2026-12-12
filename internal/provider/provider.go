// Package provider defines where price data comes from.
package provider

import (
	"context"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
)

// Query asks for bars of one symbol at an interval the provider serves natively.
type Query struct {
	Symbol   string
	Market   market.Market
	Interval market.Interval
}

// Provider is a source of bars. A fallback replaces a whole series; bars from two
// providers are never joined.
type Provider interface {
	Name() string
	// Bars returns the longest history the provider offers for the interval, oldest
	// first, with unique times and no placeholder rows for missing prices.
	Bars(ctx context.Context, q Query) (market.Series, error)
	// Search finds instruments by name or ticker.
	Search(ctx context.Context, query string) ([]market.Instrument, error)
}

// History is how far back each natively served interval goes. Zero means everything.
func History(i market.Interval) time.Duration {
	const day = 24 * time.Hour
	switch i {
	case market.M1:
		return 7 * day
	case market.M5, market.M15, market.M30:
		return 59 * day
	case market.H1:
		return 729 * day
	}
	return 0
}
