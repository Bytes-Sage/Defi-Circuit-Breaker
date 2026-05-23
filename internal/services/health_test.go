package services

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ifeoluwa/defi-circuit-breaker/internal/config"
	"github.com/ifeoluwa/defi-circuit-breaker/internal/models"
	"github.com/ifeoluwa/defi-circuit-breaker/pkg/logger"
)

func TestHealthService_CheckHealth_Healthy(t *testing.T) {
	// Mock Pricer backend (Healthy Price)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"usd-coin": {"usd": 1.00}}`))
	}))
	defer ts.Close()

	cfg := &config.Config{
		CoinGeckoURL:    ts.URL,
		CacheTTLSeconds: 1,
	}
	log := logger.InitLogger("error")
	log.SetOutput(new(NullWriter))

	pricer := NewPricerService(cfg, log)
	sim := NewSimulatorService(log)
	metrics := NewMetricsService()
	health := NewHealthService(pricer, sim, metrics, log)

	resp := health.CheckHealth()

	if resp.Status != models.StatusHealthy {
		t.Errorf("Expected Healthy, got %s", resp.Status)
	}
	if resp.Price != 1.00 {
		t.Errorf("Expected price 1.00, got %f", resp.Price)
	}
}

func TestHealthService_CheckHealth_Critical_DePeg(t *testing.T) {
	// Mock Pricer backend (De-pegged Price)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"usd-coin": {"usd": 0.90}}`)) // CRASH
	}))
	defer ts.Close()

	cfg := &config.Config{CoinGeckoURL: ts.URL, CacheTTLSeconds: 1}
	log := logger.InitLogger("error")
	log.SetOutput(new(NullWriter))

	pricer := NewPricerService(cfg, log)
	sim := NewSimulatorService(log)
	metrics := NewMetricsService()
	health := NewHealthService(pricer, sim, metrics, log)

	resp := health.CheckHealth()

	if resp.Status != models.StatusCritical {
		t.Errorf("Expected Critical, got %s", resp.Status)
	}
	if resp.Reason != "USDC de-pegged (threshold < 0.98 or > 1.02)" {
		t.Errorf("Unexpected reason: %s", resp.Reason)
	}
}

func TestHealthService_CheckHealth_Simulation(t *testing.T) {
	log := logger.InitLogger("error")
	log.SetOutput(new(NullWriter))

	// No backend needed for simulation check ideally, but pricer triggers in health check?
	// The code checks simulation FIRST.
	pricer := NewPricerService(&config.Config{}, log)
	sim := NewSimulatorService(log)
	metrics := NewMetricsService()
	health := NewHealthService(pricer, sim, metrics, log)

	// Activate Simulation
	sim.ActivateSimulation(models.SimulateRequest{
		ForceCrash:      true,
		DurationSeconds: 10,
		CustomReason:    "Test Crash",
	})

	resp := health.CheckHealth()

	if resp.Status != models.StatusCritical {
		t.Errorf("Expected Critical (Simulated), got %s", resp.Status)
	}
	if resp.DataSource != "simulation" {
		t.Errorf("Expected source simulation, got %s", resp.DataSource)
	}
}
