package services

import (
	"time"

	"github.com/ifeoluwa/defi-circuit-breaker/internal/models"
	"github.com/ifeoluwa/defi-circuit-breaker/pkg/logger"
)

type HealthService struct {
	pricer    *PricerService
	simulator *SimulatorService
	metrics   *MetricsService
	logger    logger.Logger
}

func NewHealthService(p *PricerService, s *SimulatorService, m *MetricsService, log logger.Logger) *HealthService {
	return &HealthService{
		pricer:    p,
		simulator: s,
		metrics:   m,
		logger:    log,
	}
}

func (s *HealthService) CheckHealth() models.HealthResponse {
	s.metrics.RecordRequest()
	s.metrics.UpdateLastCheckTime()

	// 1. Check Simulation
	if active, reason := s.simulator.GetSimulationState(); active {
		s.logger.Warn("Returning simulated CRITICAL state")
		return models.HealthResponse{
			Status:     models.StatusCritical,
			Reason:     reason,
			Price:      0.9750, // Simulated de-peg
			Timestamp:  time.Now().Unix(),
			DataSource: "simulation",
			Cached:     false,
		}
	}

	// 2. Fetch Price
	result, cached, err := s.pricer.GetUSDCPrice()

	// Update Metrics
	if cached {
		s.metrics.RecordCacheHit()
	} else {
		s.metrics.RecordCacheMiss()
	}

	if err != nil {
		s.metrics.RecordError()
		s.logger.Errorf("Health check failed: %v", err)
		return models.HealthResponse{
			Status:     models.StatusCritical, // Default to critical if we can't verify price? Or keep last known?
			Reason:     "Failed to fetch price data",
			Price:      0,
			Timestamp:  time.Now().Unix(),
			DataSource: "error",
			Cached:     false,
		}
	}

	// 3. Evaluate Status
	status := models.StatusHealthy
	reason := ""

	if result.Price < 0.98 || result.Price > 1.02 {
		status = models.StatusCritical
		reason = "USDC de-pegged (threshold < 0.98 or > 1.02)"
	}

	return models.HealthResponse{
		Status:     status,
		Reason:     reason,
		Price:      result.Price,
		Timestamp:  result.Timestamp,
		DataSource: result.Source,
		Cached:     cached,
	}
}
