package services

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ifeoluwa/defi-circuit-breaker/internal/config"
	"github.com/ifeoluwa/defi-circuit-breaker/pkg/logger"
)

func TestPricerService_GetUSDCPrice_CoinGecko(t *testing.T) {
	// Mock CoinGecko Server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"usd-coin": {"usd": 1.00}}`))
	}))
	defer ts.Close()

	// Config
	cfg := &config.Config{
		CoinGeckoURL:    ts.URL, // Point to mock server
		CacheTTLSeconds: 1,
	}

	// Logger
	log := logger.InitLogger("debug")
	log.SetOutput(new(NullWriter)) // Silence output during tests

	// Service
	svc := NewPricerService(cfg, log)

	// Test
	price, cached, err := svc.GetUSDCPrice()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if price.Price != 1.00 {
		t.Errorf("Expected price 1.00, got %f", price.Price)
	}
	if price.Source != "coingecko" {
		t.Errorf("Expected source 'coingecko', got %s", price.Source)
	}
	if cached {
		t.Error("Expected first call to be uncached")
	}

	// Test Cache
	price2, cached2, _ := svc.GetUSDCPrice()
	if !cached2 {
		t.Error("Expected second call to be cached")
	}
	if price2.Price != 1.00 {
		t.Errorf("Expected cached price 1.00, got %f", price2.Price)
	}
}

func TestPricerService_GetUSDCPrice_FallbackToBinance(t *testing.T) {
	// Mock CoinGecko (Fail)
	cg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer cg.Close()

	// Mock Binance (Success)
	bn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"price": "0.99"}`))
	}))
	defer bn.Close()

	cfg := &config.Config{
		CoinGeckoURL:    cg.URL,
		BinanceURL:      bn.URL,
		CacheTTLSeconds: 1,
	}

	log := logger.InitLogger("debug")
	log.SetOutput(new(NullWriter))

	svc := NewPricerService(cfg, log)

	price, _, err := svc.GetUSDCPrice()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if price.Price != 0.99 {
		t.Errorf("Expected price 0.99, got %f", price.Price)
	}
	if price.Source != "binance" {
		t.Errorf("Expected source 'binance', got %s", price.Source)
	}
}

// NullWriter to swallow logs
type NullWriter struct{}

func (nw *NullWriter) Write(p []byte) (n int, err error) {
	return len(p), nil
}
