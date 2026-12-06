# Library facts behind REPORT.md section 8 (checked 2026-12-05)

Source for each PyPI row: https://pypi.org/pypi/<name>/json (page https://pypi.org/project/<name>/).
Source for each npm row: https://registry.npmjs.org/<name>. "Released" is the date of the latest version.
"License" is what the registry metadata declares.

| Package | Registry | Latest | Released | License | Notes |
|---|---|---|---|---|---|
| TA-Lib | PyPI | 0.8.4 | 2026-12-05 | not declared in registry (see LICENSE below) | 8 win_amd64 wheels; Python >=3.9 |
| pandas-ta | PyPI | 0.4.71b0 | 2025-09-14 | none declared | only 2 releases listed; Python >=3.12 |
| pandas-ta-classic | PyPI | 0.9.0 | 2026-10-28 | MIT | Python >=3.11 |
| ta | PyPI | 0.11.0 | 2023-11-02 | MIT | source distribution only |
| tulipy | PyPI | 0.4.0 | 2019-04-11 | LGPL-3.0 | |
| talipp | PyPI | 2.7.0 | 2025-09-09 | MIT | |
| mcp | PyPI | 2.3.0 | 2026-10-02 | MIT | |
| fastmcp | PyPI | 4.2.7 | 2026-12-04 | Apache-2.0 | |
| yfinance | PyPI | 1.8.0 | 2026-11-03 | Apache-2.0 | |
| exchange-calendars | PyPI | 4.13.4 | 2026-11-29 | Apache-2.0 | |
| pandas-market-calendars | PyPI | 5.7.0 | 2026-11-26 | MIT | |
| @modelcontextprotocol/sdk | npm | 1.32.2 | 2026-10-23 | MIT | |
| technicalindicators | npm | 3.1.0 | 2020-03-16 | MIT | |
| trading-signals | npm | 8.4.1 | 2026-11-22 | MIT | |
| indicatorts | npm | 2.6.2 | 2026-12-01 | MIT | |
| yahoo-finance2 | npm | 4.0.6 | 2026-11-08 | MIT | |
| ta-lib | npm | 0.8.4 | 2026-12-04 | BSD-3-Clause | package name registered 2015-08-26; not tested |
| talib | npm | 2.0.6 | 2026-10-06 | LGPL-3.0-or-later | |
| tulind | npm | 0.8.20 | 2021-08-08 | LGPL-3.0 | |

## Other checks
- TA-Lib Python wrapper license, "BSD 2-Clause": https://raw.githubusercontent.com/TA-Lib/ta-lib-python/master/LICENSE
- TA-Lib C library license, BSD-style, copyright Mario Fortier: https://raw.githubusercontent.com/TA-Lib/ta-lib/main/LICENSE
- TA-Lib changelog: https://raw.githubusercontent.com/TA-Lib/ta-lib/main/CHANGELOG.md
  - 0.8.1 (2026-09-12) added HMA (#139), SUPERTREND (#272), VWAP (#237), VWMA (#131)
  - 0.8.3 (2026-10-25) added ICHIMOKU (#490)
  - 0.8.4 (2026-12-04) added CPR and announced the TypeScript `ta-lib` npm package
- Function availability and signatures: `talib.get_functions()` and `talib.abstract.Function(name).info` on the installed
  0.8.4 (250 functions). VWAP takes high, low, close, volume and no timestamps.
- pandas-ta: PyPI lists its repository as https://github.com/twopirllc/pandas-ta, which returned HTTP 404.
