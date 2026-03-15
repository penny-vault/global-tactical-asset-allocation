# Global Tactical Asset Allocation

The **Global Tactical Asset Allocation** strategy was developed by [Meb Faber](https://mebfaber.com/). It is based on his paper: [A Quantitative Approach to Tactical Asset Allocation](https://papers.ssrn.com/sol3/papers.cfm?abstract_id=962461). The strategy uses a simple 10-month simple moving average (SMA) trend filter applied independently to each of 5 global asset classes. When an asset is above its 10-month SMA it is held; when below, that allocation moves to cash.

## Rules

The strategy has 5 asset classes, each receiving 20% of the portfolio:

**GTAA-5:**
- **US Stocks**: SPY
- **Foreign Stocks**: EFA
- **Bonds**: TIP
- **Commodities**: GSG
- **Real Estate**: VNQ

1. On the last trading day of the month, compute the 10-month simple moving average (SMA) for each asset.
2. For each asset independently:
   - If the asset's closing price is above its 10-month SMA, allocate 20% of the portfolio to it.
   - If the asset's closing price is at or below its 10-month SMA, allocate that 20% to cash (BIL).
3. Hold all positions until the close of the following month.

The 10-month SMA is equivalent to roughly the 200-day moving average. Each asset class is treated independently -- the strategy can be anywhere from 0% to 100% invested depending on how many of the 5 assets are above their trend.

## Assets Typically Held

| Ticker | Name                                                | Sector                              |
| ------ | --------------------------------------------------- | ----------------------------------- |
| SPY    | SPDR S&P 500 ETF                                    | Equity, U.S., Large Cap             |
| EFA    | iShares MSCI EAFE ETF                               | Equity, Developed International     |
| TIP    | iShares TIPS Bond ETF                               | Bond, U.S., Inflation-Protected     |
| GSG    | iShares S&P GSCI Commodity ETF                      | Commodity, Diversified              |
| VNQ    | Vanguard Real Estate Index Fund ETF                 | Real Estate, U.S.                   |
| BIL    | SPDR Bloomberg 1-3 Month T-Bill ETF                 | Bond, U.S., Short-Term (cash)       |
