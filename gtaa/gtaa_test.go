package gtaa_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/penny-vault/global-tactical-asset-allocation/gtaa"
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
			if t.Type == portfolio.BuyTransaction || t.Type == portfolio.SellTransaction {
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
			txType portfolio.TransactionType
			ticker string
		}

		// Group trades by date, comparing as sets since intra-date order is non-deterministic.
		actual := map[string][]trade{}
		for _, t := range txns {
			if t.Type == portfolio.BuyTransaction || t.Type == portfolio.SellTransaction {
				d := t.Date.In(nyc).Format("2006-01-02")
				actual[d] = append(actual[d], trade{t.Type, t.Asset.Ticker})
			}
		}

		expected := map[string][]trade{
			"2024-06-28": {
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "VNQ"},
				{portfolio.BuyTransaction, "SPY"},
				{portfolio.BuyTransaction, "EFA"},
			},
			"2024-07-31": {
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.BuyTransaction, "SPY"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
			},
			"2024-08-30": {
				{portfolio.SellTransaction, "GSG"},
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "BIL"},
			},
			"2024-09-30": {
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.BuyTransaction, "EFA"},
				{portfolio.BuyTransaction, "BIL"},
			},
			"2024-10-31": {
				{portfolio.SellTransaction, "BIL"},
				{portfolio.BuyTransaction, "VNQ"},
				{portfolio.BuyTransaction, "EFA"},
			},
			"2024-11-29": {
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.SellTransaction, "SPY"},
				{portfolio.BuyTransaction, "BIL"},
				{portfolio.BuyTransaction, "TIP"},
			},
			"2024-12-31": {
				{portfolio.SellTransaction, "TIP"},
				{portfolio.SellTransaction, "BIL"},
				{portfolio.BuyTransaction, "BIL"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "VNQ"},
			},
			"2025-01-31": {
				{portfolio.SellTransaction, "BIL"},
				{portfolio.SellTransaction, "SPY"},
				{portfolio.SellTransaction, "GSG"},
				{portfolio.BuyTransaction, "EFA"},
				{portfolio.BuyTransaction, "TIP"},
			},
			"2025-02-28": {
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "TIP"},
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.BuyTransaction, "GSG"},
			},
			"2025-03-31": {
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.SellTransaction, "SPY"},
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "TIP"},
				{portfolio.SellTransaction, "GSG"},
				{portfolio.BuyTransaction, "BIL"},
			},
			"2025-04-30": {
				{portfolio.SellTransaction, "GSG"},
				{portfolio.SellTransaction, "TIP"},
				{portfolio.SellTransaction, "EFA"},
				{portfolio.BuyTransaction, "BIL"},
			},
			"2025-05-30": {
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "BIL"},
				{portfolio.BuyTransaction, "SPY"},
				{portfolio.BuyTransaction, "TIP"},
			},
			"2025-06-30": {
				{portfolio.SellTransaction, "BIL"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "EFA"},
				{portfolio.BuyTransaction, "TIP"},
			},
			"2025-07-31": {
				{portfolio.SellTransaction, "GSG"},
				{portfolio.BuyTransaction, "EFA"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "BIL"},
			},
			"2025-08-29": {
				{portfolio.SellTransaction, "BIL"},
				{portfolio.SellTransaction, "EFA"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "VNQ"},
				{portfolio.BuyTransaction, "TIP"},
			},
			"2025-09-30": {
				{portfolio.SellTransaction, "SPY"},
				{portfolio.SellTransaction, "EFA"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "VNQ"},
			},
			"2025-10-31": {
				{portfolio.SellTransaction, "GSG"},
				{portfolio.SellTransaction, "SPY"},
				{portfolio.SellTransaction, "EFA"},
				{portfolio.BuyTransaction, "VNQ"},
			},
			"2025-11-28": {
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
			},
			"2025-12-31": {
				{portfolio.SellTransaction, "EFA"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
				{portfolio.BuyTransaction, "VNQ"},
			},
			"2026-01-30": {
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "GSG"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "VNQ"},
			},
			"2026-02-27": {
				{portfolio.SellTransaction, "EFA"},
				{portfolio.SellTransaction, "VNQ"},
				{portfolio.BuyTransaction, "SPY"},
				{portfolio.BuyTransaction, "TIP"},
				{portfolio.BuyTransaction, "GSG"},
			},
		}

		Expect(actual).To(HaveLen(len(expected)))
		for date, expTrades := range expected {
			Expect(actual).To(HaveKey(date))
			Expect(actual[date]).To(ConsistOf(expTrades), "trades on %s", date)
		}
	})
})
