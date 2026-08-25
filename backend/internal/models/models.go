package models

// ExchangePrice represents a single price quote from one exchange.
type ExchangePrice struct {
	Exchange string  `json:"exchange"`
	Price    float64 `json:"price"`
}

// AssetArbitrage contains the arbitrage analysis for a single asset.
type AssetArbitrage struct {
	Symbol              string          `json:"symbol"`
	Prices              []ExchangePrice `json:"prices"`
	LowestPrice         float64         `json:"lowest_price"`
	HighestPrice        float64         `json:"highest_price"`
	SpreadPercent       float64         `json:"spread_percent"`
	OpportunityDetected bool            `json:"opportunity_detected"`
	BuyExchange         string          `json:"buy_exchange"`
	BuyPrice            float64         `json:"buy_price"`
	SellExchange        string          `json:"sell_exchange"`
	SellPrice           float64         `json:"sell_price"`
}

// ArbitrageResponse is the top-level response for /api/v1/arbitrage.
type ArbitrageResponse struct {
	Assets []AssetArbitrage `json:"assets"`
}