package arbitrage

import (
	"math"
	"testing"

	"crypto-arbitrage-scanner/backend/internal/models"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestCalculate_EmptyPrices(t *testing.T) {
	r := Calculate("BTC", nil)
	if r.Symbol != "BTC" {
		t.Errorf("symbol = %q, want %q", r.Symbol, "BTC")
	}
	if len(r.Prices) != 0 {
		t.Errorf("prices length = %d, want 0", len(r.Prices))
	}
	if r.OpportunityDetected {
		t.Error("expected opportunity_detected = false for empty prices")
	}
}

func TestCalculate_SinglePrice(t *testing.T) {
	prices := []models.ExchangePrice{
		{Exchange: "binance", Price: 50000},
	}
	r := Calculate("BTC", prices)
	if r.SpreadPercent != 0 {
		t.Errorf("spread = %f, want 0", r.SpreadPercent)
	}
	if r.OpportunityDetected {
		t.Error("single price cannot produce an opportunity")
	}
	if r.BuyExchange != "binance" || r.SellExchange != "binance" {
		t.Errorf("buy/sell exchanges = %s/%s, want binance/binance", r.BuyExchange, r.SellExchange)
	}
}

func TestCalculate_OpportunityAboveThreshold(t *testing.T) {
	// 50500 vs 50000 => spread = 1.0%
	prices := []models.ExchangePrice{
		{Exchange: "binance", Price: 50000},
		{Exchange: "coinbase", Price: 50500},
	}
	r := Calculate("BTC", prices)

	if !almostEqual(r.SpreadPercent, 1.0, 1e-9) {
		t.Errorf("spread = %f, want 1.0", r.SpreadPercent)
	}
	if !r.OpportunityDetected {
		t.Error("expected opportunity_detected = true")
	}
	if r.BuyExchange != "binance" || r.BuyPrice != 50000 {
		t.Errorf("buy = %s @ %f, want binance @ 50000", r.BuyExchange, r.BuyPrice)
	}
	if r.SellExchange != "coinbase" || r.SellPrice != 50500 {
		t.Errorf("sell = %s @ %f, want coinbase @ 50500", r.SellExchange, r.SellPrice)
	}
	if r.LowestPrice != 50000 || r.HighestPrice != 50500 {
		t.Errorf("lowest/highest = %f/%f, want 50000/50500", r.LowestPrice, r.HighestPrice)
	}
}

func TestCalculate_OpportunityBelowThreshold(t *testing.T) {
	// 50100 vs 50000 => spread = 0.2%
	prices := []models.ExchangePrice{
		{Exchange: "binance", Price: 50000},
		{Exchange: "kraken", Price: 50100},
	}
	r := Calculate("ETH", prices)

	if !almostEqual(r.SpreadPercent, 0.2, 1e-9) {
		t.Errorf("spread = %f, want 0.2", r.SpreadPercent)
	}
	if r.OpportunityDetected {
		t.Error("expected opportunity_detected = false (below 0.5%)")
	}
}

func TestCalculate_ExactlyAtThreshold(t *testing.T) {
	// 50250 vs 50000 => spread = 0.5% exactly
	prices := []models.ExchangePrice{
		{Exchange: "binance", Price: 50000},
		{Exchange: "bybit", Price: 50250},
	}
	r := Calculate("SOL", prices)

	if !almostEqual(r.SpreadPercent, 0.5, 1e-9) {
		t.Errorf("spread = %f, want 0.5", r.SpreadPercent)
	}
	if !r.OpportunityDetected {
		t.Error("expected opportunity_detected = true at exactly 0.5%")
	}
}

func TestCalculate_MultipleExchanges(t *testing.T) {
	prices := []models.ExchangePrice{
		{Exchange: "binance", Price: 50000},
		{Exchange: "coinbase", Price: 50800},
		{Exchange: "kraken", Price: 50300},
		{Exchange: "bybit", Price: 50100},
	}
	r := Calculate("BTC", prices)

	// Spread = (50800 - 50000) / 50000 * 100 = 1.6%
	if !almostEqual(r.SpreadPercent, 1.6, 1e-9) {
		t.Errorf("spread = %f, want 1.6", r.SpreadPercent)
	}
	if r.BuyExchange != "binance" || r.SellExchange != "coinbase" {
		t.Errorf("buy/sell = %s/%s, want binance/coinbase", r.BuyExchange, r.SellExchange)
	}
}