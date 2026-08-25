package main

import (
	"fmt"
	"log"
	"net/http"

	"crypto-arbitrage-scanner/backend/internal/api"
	"crypto-arbitrage-scanner/backend/internal/exchange"
)

func main() {
	exchanges := []exchange.Exchange{
		exchange.NewBinance(),
		exchange.NewCoinbase(),
		exchange.NewKraken(),
		exchange.NewBybit(),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", api.HealthHandler)
	mux.HandleFunc("/api/v1/arbitrage", api.ArbitrageHandler(exchanges))

	addr := ":8080"
	fmt.Printf("Crypto Arbitrage Scanner backend listening on http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}