// Copyright 2021-2026
// SPDX-License-Identifier: Apache-2.0
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	_ "embed"
	"fmt"
	"math"
	"time"

	"github.com/penny-vault/pvbt/asset"
	"github.com/penny-vault/pvbt/data"
	"github.com/penny-vault/pvbt/engine"
	"github.com/penny-vault/pvbt/portfolio"
	"github.com/penny-vault/pvbt/tradecron"
	"github.com/penny-vault/pvbt/universe"
)

//go:embed README.md
var description string

type GlobalTacticalAssetAllocation struct {
	AssetUniverse universe.Universe `pvbt:"asset-universe" desc:"Asset classes to apply the trend filter to" default:"SPY,EFA,TIP,GSG,VNQ" suggest:"GTAA-5=SPY,EFA,TIP,GSG,VNQ"`
	CashTicker    string            `pvbt:"cash-ticker" desc:"Cash asset when an asset class is below its SMA" default:"BIL" suggest:"GTAA-5=BIL"`
	SMALength     int               `pvbt:"sma-length" desc:"Simple moving average lookback in months" default:"10" suggest:"GTAA-5=10"`
}

func (s *GlobalTacticalAssetAllocation) Name() string {
	return "Global Tactical Asset Allocation"
}

func (s *GlobalTacticalAssetAllocation) Setup(eng *engine.Engine) {
	tc, err := tradecron.New("@monthend", tradecron.MarketHours{Open: 930, Close: 1600})
	if err != nil {
		panic(err)
	}

	eng.Schedule(tc)
	eng.SetBenchmark(eng.Asset("VFINX"))
	eng.RiskFreeAsset(eng.Asset("DGS3MO"))
}

func (s *GlobalTacticalAssetAllocation) Describe() engine.StrategyDescription {
	return engine.StrategyDescription{
		ShortCode:   "gtaa",
		Description: description,
		Source:      "https://papers.ssrn.com/sol3/papers.cfm?abstract_id=962461",
		Version:     "1.0.0",
		VersionDate: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC),
	}
}

func (s *GlobalTacticalAssetAllocation) Compute(ctx context.Context, eng *engine.Engine, strategyPortfolio portfolio.Portfolio) error {
	// 1. Fetch price window covering the SMA lookback period.
	windowMonths := s.SMALength

	priceDF, err := s.AssetUniverse.Window(ctx, portfolio.Months(windowMonths), data.MetricClose)
	if err != nil {
		return fmt.Errorf("failed to fetch asset prices: %w", err)
	}

	// 2. Downsample to monthly frequency.
	monthly := priceDF.Downsample(data.Monthly).Last()

	// Need SMALength+1 rows to compute the SMA (SMALength prices) and compare to current.
	if monthly.Len() < s.SMALength+1 {
		return nil
	}

	// 3. Compute the SMA for each asset.
	sma := monthly.Rolling(s.SMALength).Mean()
	sma = sma.Drop(math.NaN()).Last()
	current := monthly.Last()

	if sma.Len() == 0 || current.Len() == 0 {
		return nil
	}

	// 4. For each asset: if current price > SMA, hold it; otherwise allocate to cash.
	assets := current.AssetList()
	numAssets := len(assets)
	weight := 1.0 / float64(numAssets)

	cashAsset := eng.Asset(s.CashTicker)
	members := make(map[asset.Asset]float64)
	aboveSMA := 0

	ts := eng.CurrentDate().Unix()

	for _, a := range assets {
		currentPrice := current.Value(a, data.MetricClose)
		smaPrice := sma.Value(a, data.MetricClose)

		if math.IsNaN(currentPrice) || math.IsNaN(smaPrice) {
			members[cashAsset] += weight
			continue
		}

		strategyPortfolio.Annotate(ts, fmt.Sprintf("%s-price", a.Ticker), fmt.Sprintf("%.2f", currentPrice))
		strategyPortfolio.Annotate(ts, fmt.Sprintf("%s-sma%d", a.Ticker, s.SMALength), fmt.Sprintf("%.2f", smaPrice))

		if currentPrice > smaPrice {
			members[a] = weight
			aboveSMA++
		} else {
			members[cashAsset] += weight
		}
	}

	justification := fmt.Sprintf("%d/%d above SMA(%d)", aboveSMA, numAssets, s.SMALength)

	strategyPortfolio.Annotate(ts, "justification", justification)

	allocation := portfolio.Allocation{
		Date:          eng.CurrentDate(),
		Members:       members,
		Justification: justification,
	}

	if err := strategyPortfolio.RebalanceTo(ctx, allocation); err != nil {
		return fmt.Errorf("rebalance failed: %w", err)
	}

	return nil
}
