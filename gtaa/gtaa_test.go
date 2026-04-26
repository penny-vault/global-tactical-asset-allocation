package gtaa_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/penny-vault/global-tactical-asset-allocation/gtaa"
	"github.com/penny-vault/pvbt/asset"
	"github.com/penny-vault/pvbt/data"
	"github.com/penny-vault/pvbt/engine"
	"github.com/penny-vault/pvbt/portfolio"
)

var _ = Describe("GlobalTacticalAssetAllocation", func() {
	var (
		ctx       context.Context
		snap      *data.SnapshotProvider
		nyc       *time.Location
		startDate time.Time
		endDate   time.Time
	)

	BeforeEach(func() {
		ctx = context.Background()

		var err error
		nyc, err = time.LoadLocation("America/New_York")
		Expect(err).NotTo(HaveOccurred())

		snap, err = data.NewSnapshotProvider("testdata/snapshot.db")
		Expect(err).NotTo(HaveOccurred())

		startDate = time.Date(2024, 6, 1, 0, 0, 0, 0, nyc)
		endDate = time.Date(2026, 3, 1, 0, 0, 0, 0, nyc)
	})

	AfterEach(func() {
		if snap != nil {
			snap.Close()
		}
	})

	runBacktest := func() portfolio.Portfolio {
		strategy := &gtaa.GlobalTacticalAssetAllocation{}
		acct := portfolio.New(
			portfolio.WithCash(100000, startDate),
			portfolio.WithAllMetrics(),
		)

		eng := engine.New(strategy,
			engine.WithDataProvider(snap),
			engine.WithAssetProvider(snap),
			engine.WithAccount(acct),
		)

		result, err := eng.Backtest(ctx, startDate, endDate)
		Expect(err).NotTo(HaveOccurred())
		return result
	}

	It("produces expected returns and risk metrics", func() {
		result := runBacktest()

		summary, err := result.Summary()
		Expect(err).NotTo(HaveOccurred())
		Expect(summary.TWRR).To(BeNumerically("~", 0.2015, 0.01))
		Expect(summary.MaxDrawdown).To(BeNumerically(">", -0.10), "max drawdown should be better than -10%")

		Expect(result.Value()).To(BeNumerically("~", 120149, 500))
	})

	It("trades all five asset classes and cash", func() {
		result := runBacktest()
		txns := result.Transactions()

		tickers := map[string]bool{}
		for _, t := range txns {
			if t.Type == asset.BuyTransaction || t.Type == asset.SellTransaction {
				tickers[t.Asset.Ticker] = true
			}
		}

		Expect(tickers).To(HaveKey("SPY"))
		Expect(tickers).To(HaveKey("EFA"))
		Expect(tickers).To(HaveKey("TIP"))
		Expect(tickers).To(HaveKey("GSG"))
		Expect(tickers).To(HaveKey("VNQ"))
		Expect(tickers).To(HaveKey("BIL"))
	})

	It("produces the expected trade sequence", func() {
		result := runBacktest()
		txns := result.Transactions()

		type trade struct {
			txType asset.TransactionType
			ticker string
		}

		// Group trades by date, comparing as sets since intra-date order is non-deterministic.
		actual := map[string][]trade{}
		for _, t := range txns {
			if t.Type == asset.BuyTransaction || t.Type == asset.SellTransaction {
				d := t.Date.In(nyc).Format("2006-01-02")
				actual[d] = append(actual[d], trade{t.Type, t.Asset.Ticker})
			}
		}

		expected := map[string][]trade{
			"2024-06-28": {
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "VNQ"},
				{asset.BuyTransaction, "SPY"},
				{asset.BuyTransaction, "EFA"},
			},
			"2024-07-31": {
				{asset.SellTransaction, "VNQ"},
				{asset.BuyTransaction, "SPY"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
			},
			"2024-08-30": {
				{asset.SellTransaction, "GSG"},
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "VNQ"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "BIL"},
			},
			"2024-09-30": {
				{asset.SellTransaction, "VNQ"},
				{asset.BuyTransaction, "EFA"},
				{asset.BuyTransaction, "BIL"},
			},
			"2024-10-31": {
				{asset.SellTransaction, "BIL"},
				{asset.BuyTransaction, "VNQ"},
				{asset.BuyTransaction, "EFA"},
			},
			"2024-11-29": {
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "VNQ"},
				{asset.SellTransaction, "SPY"},
				{asset.BuyTransaction, "BIL"},
				{asset.BuyTransaction, "TIP"},
			},
			"2024-12-31": {
				{asset.SellTransaction, "TIP"},
				{asset.SellTransaction, "BIL"},
				{asset.BuyTransaction, "BIL"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "VNQ"},
			},
			"2025-01-31": {
				{asset.SellTransaction, "BIL"},
				{asset.SellTransaction, "SPY"},
				{asset.SellTransaction, "GSG"},
				{asset.BuyTransaction, "EFA"},
				{asset.BuyTransaction, "TIP"},
			},
			"2025-02-28": {
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "TIP"},
				{asset.SellTransaction, "VNQ"},
				{asset.BuyTransaction, "GSG"},
			},
			"2025-03-31": {
				{asset.SellTransaction, "VNQ"},
				{asset.SellTransaction, "SPY"},
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "TIP"},
				{asset.SellTransaction, "GSG"},
				{asset.BuyTransaction, "BIL"},
			},
			"2025-04-30": {
				{asset.SellTransaction, "GSG"},
				{asset.SellTransaction, "TIP"},
				{asset.SellTransaction, "EFA"},
				{asset.BuyTransaction, "BIL"},
			},
			"2025-05-30": {
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "BIL"},
				{asset.BuyTransaction, "SPY"},
				{asset.BuyTransaction, "TIP"},
			},
			"2025-06-30": {
				{asset.SellTransaction, "BIL"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "EFA"},
				{asset.BuyTransaction, "TIP"},
			},
			"2025-07-31": {
				{asset.SellTransaction, "GSG"},
				{asset.BuyTransaction, "EFA"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "BIL"},
			},
			"2025-08-29": {
				{asset.SellTransaction, "BIL"},
				{asset.SellTransaction, "EFA"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "VNQ"},
				{asset.BuyTransaction, "TIP"},
			},
			"2025-09-30": {
				{asset.SellTransaction, "SPY"},
				{asset.SellTransaction, "EFA"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "VNQ"},
			},
			"2025-10-31": {
				{asset.SellTransaction, "GSG"},
				{asset.SellTransaction, "SPY"},
				{asset.SellTransaction, "EFA"},
				{asset.BuyTransaction, "VNQ"},
			},
			"2025-11-28": {
				{asset.SellTransaction, "VNQ"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
			},
			"2025-12-31": {
				{asset.SellTransaction, "EFA"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
				{asset.BuyTransaction, "VNQ"},
			},
			"2026-01-30": {
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "GSG"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "VNQ"},
			},
			"2026-02-27": {
				{asset.SellTransaction, "EFA"},
				{asset.SellTransaction, "VNQ"},
				{asset.BuyTransaction, "SPY"},
				{asset.BuyTransaction, "TIP"},
				{asset.BuyTransaction, "GSG"},
			},
		}

		Expect(actual).To(HaveLen(len(expected)))
		for date, expTrades := range expected {
			Expect(actual).To(HaveKey(date))
			Expect(actual[date]).To(ConsistOf(expTrades), "trades on %s", date)
		}
	})
})
