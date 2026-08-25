

https://github.com/user-attachments/assets/36a2abb4-ac03-4bd9-b04a-300d5a4ecedb

Here is the complete, professional, and portfolio-ready `README.md` for your project. You can copy and paste this directly into the `README.md` file at the root of your project.

***

#  Crypto Arbitrage Scanner

A real-time, full-stack web application that detects theoretical cryptocurrency arbitrage opportunities across major exchanges. Built with Go for high-performance concurrent data fetching and React for a responsive, modern dashboard.

![Dashboard Screenshot](https://via.placeholder.com/800x400/0f172a/ffffff?text=Crypto+Arbitrage+Scanner+Dashboard) *(Replace with your actual screenshot)*

## ✨ Features

### Backend (Go)
- **High-Performance Concurrency:** Fetches prices from multiple exchanges simultaneously using Go goroutines.
- **Graceful Degradation:** If an exchange API is down or rate-limited, the scanner seamlessly ignores it and calculates opportunities from the remaining successful responses.
- **Zero Dependencies:** Built entirely using the Go standard library (`net/http`, `sync`, `context`).
- **Strict Timeouts:** Cascading context timeouts prevent hanging requests.

### Frontend (React + Vite)
- **Real-time Updates:** Automatically refreshes data every 10 seconds.
- **Visual Price Comparison:** Intuitive horizontal bar charts showing price differences between exchanges.
- **Smart State Management:** Prevents overlapping API requests using `AbortController` and handles loading/error states gracefully.
- **Dynamic Rendering:** No hardcoded exchange names; the UI adapts to whatever exchanges successfully respond.

## ️ Tech Stack

- **Backend:** Go 1.21+ (Standard Library)
- **Frontend:** React 18, Vite 5, Vanilla CSS
- **Data Sources:** Public REST APIs (Binance, Coinbase, Kraken, Bybit)

## 🏗️ Architecture & Go Concurrency

The backend leverages Go's concurrency primitives to ensure non-blocking, fast I/O operations:

1. **Goroutines:** Each exchange API call is spun up in its own lightweight goroutine.
2. **`sync.WaitGroup`:** Ensures the main thread waits for all exchange requests to finish (or fail) before proceeding.
3. **Buffered Channels:** Results are collected in a buffered channel (`make(chan priceResult, len(exchanges))`), preventing goroutine leaks even if an exchange hangs.
4. **`context.Context`:** Enforces a strict 15-second overall timeout for the entire scan, cascading down to a 10-second HTTP client timeout per request.

## 📡 API Endpoints

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Health check. Returns `{"status": "ok"}`. |
| `GET` | `/api/v1/arbitrage` | Returns current prices and arbitrage analysis for BTC, ETH, and SOL. |

### Example API Response

```json
{
  "assets": [
    {
      "symbol": "BTC",
      "prices": [
        { "exchange": "binance", "price": 64250.50 },
        { "exchange": "coinbase", "price": 64310.00 }
      ],
      "lowest_price": 64250.50,
      "highest_price": 64310.00,
      "spread_percent": 0.092,
      "opportunity_detected": false,
      "buy_exchange": "binance",
      "buy_price": 64250.50,
      "sell_exchange": "coinbase",
      "sell_price": 64310.00
    }
  ]
}
```

##  Getting Started

### Prerequisites
- Go 1.21 or higher
- Node.js 18+ and npm

### 1. Start the Backend
Open your first terminal:

```bash
cd backend
go run cmd/server/main.go
```
*The server will start on `http://localhost:8080`*

### 2. Start the Frontend
Open a **second** terminal:

```bash
cd frontend
npm install
npm run dev
```
*The UI will be available at `http://localhost:5173`*

> **Note on CORS:** The frontend uses Vite's built-in development proxy to forward `/api` requests to the Go backend. This avoids CORS issues without requiring backend modifications.

##  Project Structure

```text
crypto-arbitrage-scanner/
├── backend/
│   ├── cmd/server/          # Application entrypoint
│   ├── internal/
│   │   ├── api/             # HTTP handlers and routing
│   │   ├── arbitrage/       # Core calculation logic & tests
│   │   ├── exchange/        # Exchange API clients (Binance, Coinbase, etc.)
│   │   └── models/          # Shared data structures
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── components/      # Reusable UI components (ArbitrageCard)
│   │   ├── App.jsx          # Main application logic & state
│   │   └── App.css          # Global styles
│   ├── vite.config.js       # Vite config & API proxy
│   └── package.json
└── README.md
```

## ️ Important Disclaimer

**This tool is for educational and portfolio purposes only.** 

The arbitrage opportunities detected are **purely theoretical**. This scanner does **not** account for:
- Trading fees (maker/taker fees)
- Withdrawal/Deposit fees
- Network slippage or price volatility during execution
- Liquidity depth (order book size)
- Transfer delays between exchanges

**Do not use this tool to make actual financial decisions or execute real trades.**
