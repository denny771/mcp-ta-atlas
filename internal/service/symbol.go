package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/provider"
)

var validSymbol = regexp.MustCompile(`^\^?[A-Z0-9&][A-Z0-9&.\-]{0,24}$`)

var indices = map[string]market.Market{
	"^GSPC": market.US, "^DJI": market.US, "^IXIC": market.US, "^NDX": market.US, "^RUT": market.US, "^VIX": market.US,
	"^NSEI": market.IndiaNSE, "^NSEBANK": market.IndiaNSE, "^INDIAVIX": market.IndiaNSE, "^BSESN": market.IndiaBSE,
}

var prefixes = map[string]market.Market{
	"NSE": market.IndiaNSE, "BSE": market.IndiaBSE,
	"NASDAQ": market.US, "NYSE": market.US, "AMEX": market.US, "NYSEARCA": market.US,
}

func invalid(field, format string, args ...any) *market.Error {
	e := market.Errorf(market.InvalidArgument, format, args...)
	e.Field = field
	return e
}

// Normalize converts a ticker to Yahoo's form and names its market. A bare ticker
// with no market given returns an empty market.
func Normalize(raw, hint string) (string, market.Market, *market.Error) {
	s := strings.ToUpper(strings.TrimSpace(raw))
	want := market.Market(strings.ToUpper(strings.TrimSpace(hint)))
	if want != "" && !want.Valid() {
		return "", "", invalid("market", "market must be US, IN_NSE or IN_BSE")
	}
	var got market.Market
	if p, rest, ok := strings.Cut(s, ":"); ok {
		m, known := prefixes[p]
		if !known {
			return "", "", invalid("symbol", "exchange %q is not supported; use NSE:, BSE: or a US exchange", p)
		}
		s, got = rest, m
	}
	if !validSymbol.MatchString(s) {
		return "", "", invalid("symbol", "%q is not a ticker; use resolve_symbol to search by name", raw)
	}
	switch {
	case strings.HasPrefix(s, "^"):
		m, known := indices[s]
		if !known {
			return "", "", invalid("symbol", "index %s is not supported yet", s)
		}
		got = m
	case strings.HasSuffix(s, ".NS"):
		if got == "" || got == market.IndiaNSE {
			got = market.IndiaNSE
		} else {
			return "", "", invalid("symbol", "%q mixes two exchanges", raw)
		}
	case strings.HasSuffix(s, ".BO"):
		if got == "" || got == market.IndiaBSE {
			got = market.IndiaBSE
		} else {
			return "", "", invalid("symbol", "%q mixes two exchanges", raw)
		}
	case strings.Contains(s, "."):
		// US share classes: BRK.B is BRK-B on Yahoo.
		i := strings.LastIndex(s, ".")
		if suffix := s[i+1:]; suffix != "A" && suffix != "B" {
			return "", "", invalid("symbol", "exchange suffix .%s is not supported yet", suffix)
		}
		if got != "" && got != market.US {
			return "", "", invalid("symbol", "%q mixes an Indian exchange with a US share class", raw)
		}
		s = s[:i] + "-" + s[i+1:]
		got = market.US
	}
	if got == "" {
		got = want
	}
	if want != "" && got != want {
		return "", "", invalid("market", "%s is on %s, not %s", s, got, want)
	}
	// Add the exchange suffix where the market came from a prefix or the hint.
	if !strings.HasPrefix(s, "^") {
		switch {
		case got == market.IndiaNSE && !strings.HasSuffix(s, ".NS"):
			s += ".NS"
		case got == market.IndiaBSE && !strings.HasSuffix(s, ".BO"):
			s += ".BO"
		}
	}
	return s, got, nil
}

// Resolve is Normalize plus a lookup for bare tickers: if the name trades in both
// the US and India it is ambiguous, so a wrong company is never picked silently.
func (s *Service) Resolve(ctx context.Context, raw, hint string) (string, market.Market, *market.Error) {
	sym, m, err := Normalize(raw, hint)
	if err != nil || m != "" {
		return sym, m, err
	}
	s.mu.Lock()
	known, ok := s.found[sym]
	s.mu.Unlock()
	if ok {
		return sym, known, nil
	}

	exists := func(symbol string, m market.Market) (bool, *market.Error) {
		_, err := s.series(ctx, provider.Query{Symbol: symbol, Market: m, Interval: market.D1})
		switch {
		case err == nil:
			return true, nil
		case err.Code == market.UnknownSymbol || err.Code == market.NoData:
			return false, nil
		}
		return false, err
	}
	us, err := exists(sym, market.US)
	if err != nil {
		return "", "", err
	}
	in, err := exists(sym+".NS", market.IndiaNSE)
	if err != nil {
		return "", "", err
	}
	switch {
	case us && in:
		e := market.Errorf(market.AmbiguousSymbol, "%s trades in both the US and India; pass market or use one of the choices", sym)
		e.Choices = []string{sym + " (market US)", sym + ".NS"}
		return "", "", e
	case us:
		m = market.US
	case in:
		sym, m = sym+".NS", market.IndiaNSE
	default:
		return "", "", market.Errorf(market.UnknownSymbol, "no US or NSE symbol %s; search with resolve_symbol", sym)
	}
	if m == market.US {
		s.mu.Lock()
		s.found[sym] = m
		s.mu.Unlock()
	}
	return sym, m, nil
}
