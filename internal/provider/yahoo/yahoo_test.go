package yahoo

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/denny771/mcp-ta-atlas/internal/market"
	"github.com/denny771/mcp-ta-atlas/internal/provider"
)

func unix(s string) int64 {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, market.IndiaNSE.Location())
	if err != nil {
		panic(err)
	}
	return t.Unix()
}

// All numbers are made up. The rows are out of order, one has a missing price, one
// time repeats and one lies outside the requested range.
func fakeChart(granularity string) string {
	ts := []int64{unix("2026-12-10 09:15"), unix("2026-12-09 09:15"), unix("2026-12-11 09:15"), unix("2026-12-11 09:15"), unix("2030-01-01 09:15")}
	var s []string
	for _, v := range ts {
		s = append(s, itoa(v))
	}
	return `{"chart":{"result":[{"meta":{"currency":"INR","symbol":"M&M.NS","longName":"Example","dataGranularity":"` + granularity + `",
	"currentTradingPeriod":{"regular":{"start":` + itoa(unix("2026-12-11 09:15")) + `,"end":` + itoa(unix("2026-12-11 15:30")) + `}}},
	"timestamp":[` + strings.Join(s, ",") + `],
	"indicators":{"quote":[{"open":[100,null,200,210,1],"high":[110,11,220,230,1],"low":[90,9,190,190,1],"close":[100,10,200,220,1],"volume":[5,5,5,7,1]}],
	"adjclose":[{"adjclose":[50,10,200,220,1]}]}}]}}`
}

func itoa(v int64) string {
	var b []byte
	for ; v > 0; v /= 10 {
		b = append([]byte{byte('0' + v%10)}, b...)
	}
	return string(b)
}

func client(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return New(WithBaseURL(srv.URL), WithClock(func() time.Time { return time.Unix(unix("2026-12-12 12:00"), 0) }))
}

var query = provider.Query{Symbol: "M&M.NS", Market: market.IndiaNSE, Interval: market.D1}

func TestBars(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v8/finance/chart/M&M.NS" {
			t.Errorf("symbol was mangled: %s", r.URL.EscapedPath())
		}
		q := r.URL.Query()
		if q.Get("range") != "" || q.Get("period1") != "0" || q.Get("interval") != "1d" {
			t.Errorf("query: %s", r.URL.RawQuery)
		}
		if ua := r.Header.Get("User-Agent"); ua != DefaultUserAgent {
			t.Errorf("user agent %q", ua)
		}
		_, _ = w.Write([]byte(fakeChart("1d")))
	})
	s, err := c.Bars(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Bars) != 2 {
		t.Fatalf("want 2 bars, got %+v", s.Bars)
	}
	// Adjusted by adjclose/close = 0.5, open high low and close alike.
	first := s.Bars[0]
	if first.Open != 50 || first.High != 55 || first.Low != 45 || first.Close != 50 || first.Volume != 5 {
		t.Errorf("adjustment: %+v", first)
	}
	if last := s.Bars[1]; last.Close != 220 || last.Volume != 7 {
		t.Errorf("repeated time should keep the last row: %+v", last)
	}
	if s.Adjustment != market.SplitDividend || s.Session == nil || len(s.Warnings) != 1 {
		t.Errorf("series: %v %v %v", s.Adjustment, s.Session, s.Warnings)
	}
}

func TestFailures(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   market.Code
	}{
		{"unknown", 404, `{}`, market.UnknownSymbol},
		{"throttled", 429, `Edge: Too Many Requests`, market.RateLimited},
		{"no range", 422, `{}`, market.NoData},
		{"server error", 500, ``, market.ProviderUnavailable},
		{"not json", 200, `<html>`, market.ProviderUnavailable},
		{"empty", 200, `{"chart":{"result":[]}}`, market.NoData},
		{"wrong bar size", 200, fakeChart("1mo"), market.ProviderUnavailable},
	}
	for _, tc := range cases {
		c := client(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		})
		_, err := c.Bars(context.Background(), query)
		if err == nil || market.AsError(err).Code != tc.want {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

func TestSearch(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "m&m" {
			t.Errorf("query was mangled: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"quotes":[{"symbol":"M&M.NS","shortname":"Example","exchDisp":"NSE","quoteType":"EQUITY"},{}]}`))
	})
	got, err := c.Search(context.Background(), "m&m")
	if err != nil || len(got) != 1 || got[0].Name != "Example" {
		t.Errorf("%v %v", got, err)
	}
}

func TestNoAdjustedClose(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, _ *http.Request) {
		body := strings.Replace(fakeChart("1d"), `"adjclose":[{"adjclose":[50,10,200,220,1]}]`, `"adjclose":[]`, 1)
		_, _ = w.Write([]byte(body))
	})
	s, err := c.Bars(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if s.Adjustment != market.NoDividend || s.Bars[0].Close != 100 ||
		!strings.Contains(strings.Join(s.Warnings, "; "), "no dividend adjustment") {
		t.Errorf("%v %+v %v", s.Adjustment, s.Bars[0], s.Warnings)
	}
}

func TestMissingVolumeIsNotZero(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Replace(fakeChart("1d"), `"volume":[5,5,5,7,1]`, `"volume":[null,5,5,7,1]`, 1)))
	})
	s, err := c.Bars(context.Background(), query)
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(s.Bars[0].Volume) || s.Bars[1].Volume != 7 || !strings.Contains(strings.Join(s.Warnings, "; "), "no volume figure") {
		t.Errorf("%+v %v", s.Bars, s.Warnings)
	}
}
