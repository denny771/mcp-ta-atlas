# Go checks: versions, security and behaviour

> Date: 2026-12-12. Windows 11 x64, one machine. Synthetic data only, except a few requests to Yahoo. The check programs are
> not committed. Covers section 10 of the [spec](../../docs/spec/server-spec.md).

## Versions chosen

| Component | Version | Why |
|---|---|---|
| Go | 1.27.5 (2026-12-08) | Has the [8 December security fixes](https://go.dev/doc/devel/release). 1.26.12 has its own, but the 1.26 line stops being supported when 1.28 is released |
| MCP Go SDK | v1.9.1 (2026-12-07) | Newer than every [published advisory](https://github.com/modelcontextprotocol/go-sdk/security/advisories): three high ones fixed by 1.4.1, a fourth by 1.4.0, one low by 1.9.0 |
| TA-Lib Go | `ta-lib.github.io/go` v0.8.4 | The only final tag. No advisories published on the repository |
| `golang.org/x/sys` | at least v0.44.0 | The SDK asks for v0.41.0, which has [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024) (Windows) |

`govulncheck` v1.11.0 over a program using both libraries: first run found no vulnerability in code that is called, and the one
`x/sys` entry above in a required module. After raising it: "No vulnerabilities found". `go mod verify` passed. A scan only
finds published vulnerabilities, and it is not a code review of either library. Both releases were days old.

## Yahoo from Go

Plain `net/http`, no browser imitation, HTTP/2:
- with `User-Agent: mcp-ta-atlas-check/0.1`: HTTP 200 for AAPL, `RELIANCE.NS`, `M&M.NS`, `^NSEI` on `query1`, AAPL on `query2`;
- with Go's default header: HTTP 429.

So D9's plain client works today. Yahoo can change this at any time.

## TA-Lib Go against Python TA-Lib 0.8.4

1,500 synthetic bars with a flat run, zero volume and a split-like drop. SMA, EMA, WMA, HMA, VWMA, DEMA, TEMA, RSI, MACD,
Bollinger, ATR, ADX, +DI, -DI, Stochastic, OBV, VWAP, Supertrend and its direction: **every compared value was identical**
(relative difference 0), and each started at the same bar.

- **Where volume is zero for a whole window, VWMA is `NaN`**, and Go's `encoding/json` fails on `NaN`. The server must turn
  `NaN` and infinity into `null` with a reason before encoding.

**Warm-up.** Latest value from a short slice against the full history, worst of 101 end dates. The difference is divided by
the value, or by 1 if the value is smaller.

| Indicator | Minimum lookback: bars, difference | With `UnstableAutoPrec4`: bars, difference |
|---|---|---|
| EMA20 | 20, 0.015 | 120, 8e-7 |
| EMA200 | 200, 0.023 | 1,200, 9e-6 |
| RSI14 | 15, 0.44 | 155, 2e-5 |
| ATR14 | 15, 0.075 | 150, 3e-6 |
| ADX14 | 28, 1.4 | 252, 3e-7 |
| MACD 12/26/9 | 34, 0.19 | 209, 3e-7 |

The automatic setting does what the spec needs. A value from only the minimum lookback can be badly wrong.

## MCP Go SDK

With an in-memory client and server:
- enum values added to the inferred schema are listed to the client and enforced;
- unknown arguments, a wrong-case key, a missing required field and a wrong type are all rejected with `isError`;
- the rejection text is the SDK's own and does not start with one of our error codes;
- a handler error becomes `isError` with its text;
- an error field inside the output stays a successful result, so per-item errors work;
- when the handler sets its own text, the JSON is not repeated in it;
- the output schema is published and also sets `additionalProperties: false`.
