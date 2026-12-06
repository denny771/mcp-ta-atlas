# Free data providers — notes with sources (checked 2026-12-05)

Legend: E = empirically tested here; W = web sources (vendor docs / third-party, may be stale).

| Provider | Access | US | India | Other top-10 | Daily depth | Intraday (free) | Free limits | Native indicators | ToS risk | Evidence |
|---|---|---|---|---|---|---|---|---|---|---|
| Yahoo Finance (yfinance / yahoo-finance2) | Unofficial JSON endpoints (cookie+crumb) | ✅ | ✅ .NS; ⚠️ .BO daily broken for several large caps | ✅ .SS .SZ .T .PA .AS .HK .TW .KS .TO | decades | 1m ≈ 8 days, 1h ≈ 730 days | Unpublished; IP throttling/429 (YFRateLimitError) | ❌ OHLCV only | High: personal-use only per yfinance README; Yahoo API terms bar commercial use | E (probe_yahoo.py), W |
| Alpha Vantage | Official REST | ✅ | ✅ (.BSE suffix; NSE coverage limited) | partial | 20+ yrs (outputsize=full may be premium) | premium for most intraday | 25 req/day, 5/min | ✅ 50+ indicator endpoints | Low | W: alphavantage.co/support, /premium |
| Twelve Data | Official REST/WS | ✅ | NSE/BSE listed, likely not on free Basic | many | long | yes | 8 credits/min, 800/day (Basic) | ✅ 100+ indicator endpoints | Low | W: twelvedata.com/pricing, support articles |
| Massive (ex-Polygon) | Official REST | ✅ | ❌ | ❌ | 2 yrs (free) | ❌ free = EOD | 5 calls/min | ✅ SMA/EMA/RSI/MACD endpoints | Low | W: massive.com/stocks |
| Finnhub | Official REST | ✅ quotes | limited | limited | — | — | 60/min; stock candles reported premium-only | some (TA signals premium) | Low | W: GitHub issue finnhubio/Finnhub-API#546, docs |
| Tiingo | Official REST | ✅ EOD + IEX intraday | ❌ | ❌ | decades (EOD) | IEX slice only | 50/hr, 1,000/day, 1 GB/mo; personal use | ❌ | Low | W: api.tiingo.com/products/iex-api |
| Alpaca Market Data | Official REST (free account) | ✅ IEX feed | ❌ | ❌ | since 2016 | ✅ 1m+ (IEX; not latest 15 min SIP) | 200 calls/min | ❌ | Low | W: docs.alpaca.markets market-data |
| EODHD | Official REST | ✅ | ✅ (.NSE/.BSE) | ✅ 70+ exchanges | 1 yr on free | 5 calls per intraday request | 20 calls/day | ✅ technical endpoint (paid) | Low | W: eodhd.com/financial-apis/api-limits |
| Financial Modeling Prep | Official REST | ✅ | partial | partial | free depth unclear | ❌ | 250/day | some | Low | W: site.financialmodelingprep.com/faqs |
| Stooq | Website CSV | — | — | — | — | — | Now behind JS bot check | ❌ | n/a — not usable | E (curl) |
| NSE India static archives | Official website files (bhavcopy, index closes) | ❌ | ✅ EOD NSE incl. ETFs | ❌ | many years (daily files) | ❌ | none published | ❌ | Medium: website ToU, no explicit automation clause found | E (curl 200), W: NSE ToU |
| NSE India JSON API (nseindia.com/api/...) | Unofficial (cookies, bot protection) | ❌ | ✅ live + historical | ❌ | ~years | limited | aggressive bot blocking | ❌ | High | W, repo code (stock-nse-india) |
| Indian broker APIs (Upstox, Angel One SmartAPI, Fyers, Zerodha Kite, Dhan, ICICI Breeze) | Official, need trading account + daily login/token | ❌ | ✅ NSE/BSE incl. intraday 1m | ❌ | Upstox v3: monthly from 2000; minute data has per-request windows | ✅ | per-broker rate limits | ❌ | Low (personal, own account) | W: upstox.com v3 docs; broker comparisons (Kite historical is paid add-on per comparisons) |
| J-Quants (JPX) | Official | ❌ | ❌ | Japan | 2 yrs, 12-week delay on free | ❌ | 5 calls/min | ❌ | Low; redistribution prohibited | W: jpx-jquants.com |
| AKShare / baostock / tushare | Open-source scrapers / free APIs | partial | partial | China A/HK | long | partial | varies | ❌ | Medium–High (scraping) | W, Tier B repos |

Sources:
- https://www.alphavantage.co/support/ ; https://www.alphavantage.co/premium
- https://twelvedata.com/pricing ; https://support.twelvedata.com/en/articles/5768291-indian-exchanges-overview
- https://massive.com/stocks ; https://massive.com/pricing
- https://github.com/finnhubio/Finnhub-API/issues/546 ; https://www.finnhub.io/docs/api
- https://api.tiingo.com/products/iex-api ; https://massive.com/compare/massive-vs-tiingo
- https://docs.alpaca.markets/docs/market-data
- https://eodhd.com/financial-apis/api-limits
- https://site.financialmodelingprep.com/faqs
- https://www.nseindia.com/static/nse-terms-of-use ; https://nsearchives.nseindia.com/web/sites/default/files/inline-files/NSE_Data_Sharing%26Usage_Policy.pdf
- https://upstox.com/developer/api-documentation/v3/get-historical-candle-data
- https://jpx-jquants.com/en
- https://github.com/ranaroussi/yfinance (README: personal use) ; https://legal.yahoo.com/us/en/yahoo/terms/product-atos/apiforydn/index.html
