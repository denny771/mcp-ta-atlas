// Package market holds the types shared by every layer of the server.
package market

import (
	"fmt"
	"time"
	_ "time/tzdata" // Windows has no system time zone database.
)

// Market is a supported group of exchanges.
type Market string

const (
	US       Market = "US"
	IndiaNSE Market = "IN_NSE"
	IndiaBSE Market = "IN_BSE"
)

var (
	newYork = mustLoad("America/New_York")
	kolkata = mustLoad("Asia/Kolkata")
)

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Valid reports whether m is supported.
func (m Market) Valid() bool { return m == US || m == IndiaNSE || m == IndiaBSE }

// India reports whether m is one of the Indian exchanges.
func (m Market) India() bool { return m == IndiaNSE || m == IndiaBSE }

// Location is the exchange time zone.
func (m Market) Location() *time.Location {
	if m.India() {
		return kolkata
	}
	return newYork
}

// Hours returns the regular session as offsets from midnight, exchange time.
func (m Market) Hours() (open, close time.Duration) {
	if m.India() {
		return 9*time.Hour + 15*time.Minute, 15*time.Hour + 30*time.Minute
	}
	return 9*time.Hour + 30*time.Minute, 16 * time.Hour
}

// Interval is a bar size.
type Interval string

const (
	M1  Interval = "1m"
	M5  Interval = "5m"
	M15 Interval = "15m"
	M30 Interval = "30m"
	H1  Interval = "1h"
	H4  Interval = "4h"
	D1  Interval = "1d"
	W1  Interval = "1wk"
	MO1 Interval = "1mo"
)

// Intervals lists every supported interval, shortest first.
var Intervals = []Interval{M1, M5, M15, M30, H1, H4, D1, W1, MO1}

// Valid reports whether i is supported.
func (i Interval) Valid() bool {
	for _, x := range Intervals {
		if i == x {
			return true
		}
	}
	return false
}

// Intraday reports whether the bar is shorter than a day.
func (i Interval) Intraday() bool { return i.Duration() > 0 }

// Duration is the length of an intraday bar, and zero for daily and longer.
func (i Interval) Duration() time.Duration {
	switch i {
	case M1:
		return time.Minute
	case M5:
		return 5 * time.Minute
	case M15:
		return 15 * time.Minute
	case M30:
		return 30 * time.Minute
	case H1:
		return time.Hour
	case H4:
		return 4 * time.Hour
	}
	return 0
}

// Base is the interval fetched from the provider to build i.
func (i Interval) Base() Interval {
	switch i {
	case H4:
		return H1
	case W1, MO1:
		return D1
	}
	return i
}

// Bar is one period of prices. Start is in the exchange time zone.
type Bar struct {
	Start                  time.Time
	Open, High, Low, Close float64
	Volume                 float64
}

// Adjustment says how prices were adjusted.
type Adjustment string

const (
	// SplitDividend prices are adjusted for splits and dividends.
	SplitDividend Adjustment = "split_dividend"
	// NoDividend prices carry no dividend adjustment (intraday).
	NoDividend Adjustment = "no_dividend_adjustment"
)

// Instrument describes what a series is about.
type Instrument struct {
	Symbol   string `json:"symbol"`
	Name     string `json:"name,omitempty"`
	Exchange string `json:"exchange,omitempty"`
	Currency string `json:"currency,omitempty"`
	Type     string `json:"type,omitempty"`
}

// Session is a trading session as reported by the provider.
type Session struct {
	Start, End time.Time
}

// Series is a run of bars from one provider, oldest first with unique times.
type Series struct {
	Instrument Instrument
	Interval   Interval
	Bars       []Bar
	Adjustment Adjustment
	Source     string
	FetchedAt  time.Time
	Session    *Session
	Warnings   []string
	// Rows the provider could not give in full, by time, so as_of can leave later ones out.
	Dropped, Unadjusted []time.Time
}

// Code is a machine readable error code.
type Code string

const (
	InvalidArgument     Code = "invalid_argument"
	UnknownSymbol       Code = "unknown_symbol"
	AmbiguousSymbol     Code = "ambiguous_symbol"
	UnsupportedInterval Code = "unsupported_interval"
	InsufficientHistory Code = "insufficient_history"
	NoData              Code = "no_data"
	RateLimited         Code = "rate_limited"
	ProviderUnavailable Code = "provider_unavailable"
	DataQualityBlocked  Code = "data_quality_blocked"
)

// Error is a failure the caller can act on.
type Error struct {
	Code        Code     `json:"code"`
	Message     string   `json:"message"`
	Field       string   `json:"field,omitempty"`
	Choices     []string `json:"choices,omitempty"`
	Problems    []string `json:"problems,omitempty"`
	NeedBars    int      `json:"need_bars,omitempty"`
	HaveBars    int      `json:"have_bars,omitempty"`
	RetryAfterS int      `json:"retry_after_s,omitempty"`
}

func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// Errorf builds an Error with a formatted message.
func Errorf(code Code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// AsError returns err as an *Error, wrapping unknown errors as provider failures.
func AsError(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e
	}
	return Errorf(ProviderUnavailable, "%v", err)
}
