package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Exchange defines the contract for a crypto exchange price provider.
type Exchange interface {
	Name() string
	GetPrice(ctx context.Context, symbol string) (float64, error)
}

// httpClient is a shared, reusable HTTP client with a reasonable timeout.
var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// doJSON performs a GET request and decodes the JSON body into dst.
func doJSON(ctx context.Context, url string, dst interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "CryptoArbitrageScanner/1.0")

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Binance
// ---------------------------------------------------------------------------

type Binance struct{}

func NewBinance() *Binance { return &Binance{} }
func (b *Binance) Name() string { return "binance" }

func (b *Binance) GetPrice(ctx context.Context, symbol string) (float64, error) {
	url := fmt.Sprintf("https://api.binance.com/api/v3/ticker/price?symbol=%sUSDT", symbol)

	var resp struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	if err := doJSON(ctx, url, &resp); err != nil {
		return 0, err
	}
	return strconv.ParseFloat(resp.Price, 64)
}

// ---------------------------------------------------------------------------
// Coinbase
// ---------------------------------------------------------------------------

type Coinbase struct{}

func NewCoinbase() *Coinbase { return &Coinbase{} }
func (c *Coinbase) Name() string { return "coinbase" }

func (c *Coinbase) GetPrice(ctx context.Context, symbol string) (float64, error) {
	url := fmt.Sprintf("https://api.coinbase.com/v2/prices/%s-USD/spot", symbol)

	var resp struct {
		Data struct {
			Amount string `json:"amount"`
		} `json:"data"`
	}
	if err := doJSON(ctx, url, &resp); err != nil {
		return 0, err
	}
	return strconv.ParseFloat(resp.Data.Amount, 64)
}

// ---------------------------------------------------------------------------
// Kraken
// ---------------------------------------------------------------------------

type Kraken struct{}

func NewKraken() *Kraken { return &Kraken{} }
func (k *Kraken) Name() string { return "kraken" }

func (k *Kraken) GetPrice(ctx context.Context, symbol string) (float64, error) {
	// Kraken uses XBT for BTC in pair names.
	pair := symbol + "USD"
	if symbol == "BTC" {
		pair = "XBTUSD"
	}
	url := fmt.Sprintf("https://api.kraken.com/0/public/Ticker?pair=%s", pair)

	var resp struct {
		Error  []string                            `json:"error"`
		Result map[string]map[string][]string `json:"result"`
	}
	if err := doJSON(ctx, url, &resp); err != nil {
		return 0, err
	}
	if len(resp.Error) > 0 {
		return 0, fmt.Errorf("kraken error: %v", resp.Error)
	}

	// The result map key is the normalized pair name (e.g. "XXBTZUSD").
	// We take the first (and only) entry.
	for _, ticker := range resp.Result {
		// "c" = last trade closed: [price, lot-volume]
		if c, ok := ticker["c"]; ok && len(c) > 0 {
			return strconv.ParseFloat(c[0], 64)
		}
	}
	return 0, fmt.Errorf("kraken: no price data in response")
}

// ---------------------------------------------------------------------------
// Bybit
// ---------------------------------------------------------------------------

type Bybit struct{}

func NewBybit() *Bybit { return &Bybit{} }
func (by *Bybit) Name() string { return "bybit" }

func (by *Bybit) GetPrice(ctx context.Context, symbol string) (float64, error) {
	url := fmt.Sprintf("https://api.bybit.com/v5/market/tickers?category=spot&symbol=%sUSDT", symbol)

	var resp struct {
		RetCode int `json:"retCode"`
		RetMsg  string `json:"retMsg"`
		Result  struct {
			List []struct {
				Symbol    string `json:"symbol"`
				LastPrice string `json:"lastPrice"`
			} `json:"list"`
		} `json:"result"`
	}
	if err := doJSON(ctx, url, &resp); err != nil {
		return 0, err
	}
	if resp.RetCode != 0 {
		return 0, fmt.Errorf("bybit error: %s", resp.RetMsg)
	}
	if len(resp.Result.List) == 0 {
		return 0, fmt.Errorf("bybit: no price data in response")
	}
	return strconv.ParseFloat(resp.Result.List[0].LastPrice, 64)
}