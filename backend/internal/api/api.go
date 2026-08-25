package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"crypto-arbitrage-scanner/backend/internal/arbitrage"
	"crypto-arbitrage-scanner/backend/internal/exchange"
	"crypto-arbitrage-scanner/backend/internal/models"
)

// Symbols to scan.
var symbols = []string{"BTC", "ETH", "SOL"}

// HealthHandler responds to GET /health.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// ArbitrageHandler returns a handler for GET /api/v1/arbitrage.
func ArbitrageHandler(exchanges []exchange.Exchange) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Overall timeout for the whole scan.
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()

		assets := make([]models.AssetArbitrage, 0, len(symbols))
		for _, sym := range symbols {
			assets = append(assets, arbitrage.FetchAndAnalyze(ctx, exchanges, sym))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(models.ArbitrageResponse{Assets: assets})
	}
}