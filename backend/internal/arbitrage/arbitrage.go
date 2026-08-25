package arbitrage

import (
	"context"
	"sync"

	"crypto-arbitrage-scanner/backend/internal/exchange"
	"crypto-arbitrage-scanner/backend/internal/models"
)

// OpportunityThreshold is the minimum spread % to flag an opportunity.
const OpportunityThreshold = 0.5

// priceResult is the outcome of a single exchange fetch.
type priceResult struct {
	exchange string
	price    float64
	err      error
}

// FetchAndAnalyze concurrently fetches prices for the given symbol from all
// exchanges and returns the arbitrage analysis. Exchange failures are ignored
// gracefully — only successful responses are included.
func FetchAndAnalyze(ctx context.Context, exchanges []exchange.Exchange, symbol string) models.AssetArbitrage {
	results := make(chan priceResult, len(exchanges))

	var wg sync.WaitGroup
	for _, ex := range exchanges {
		wg.Add(1)
		go func(e exchange.Exchange) {
			defer wg.Done()
			price, err := e.GetPrice(ctx, symbol)
			results <- priceResult{exchange: e.Name(), price: price, err: err}
		}(ex)
	}

	// Close channel once all goroutines complete.
	go func() {
		wg.Wait()
		close(results)
	}()

	var prices []models.ExchangePrice
	for r := range results {
		if r.err == nil {
			prices = append(prices, models.ExchangePrice{
				Exchange: r.exchange,
				Price:    r.price,
			})
		}
	}

	return Calculate(symbol, prices)
}

// Calculate computes the arbitrage metrics for a given symbol and price list.
// It is pure and has no side effects, making it easy to unit-test.
func Calculate(symbol string, prices []models.ExchangePrice) models.AssetArbitrage {
	result := models.AssetArbitrage{
		Symbol: symbol,
		Prices: prices,
	}

	if len(prices) == 0 {
		return result
	}

	lowest := prices[0]
	highest := prices[0]
	for _, p := range prices[1:] {
		if p.Price < lowest.Price {
			lowest = p
		}
		if p.Price > highest.Price {
			highest = p
		}
	}

	result.LowestPrice = lowest.Price
	result.HighestPrice = highest.Price
	result.BuyExchange = lowest.Exchange
	result.BuyPrice = lowest.Price
	result.SellExchange = highest.Exchange
	result.SellPrice = highest.Price

	if lowest.Price > 0 {
		result.SpreadPercent = ((highest.Price - lowest.Price) / lowest.Price) * 100
	}
	result.OpportunityDetected = result.SpreadPercent >= OpportunityThreshold

	return result
}