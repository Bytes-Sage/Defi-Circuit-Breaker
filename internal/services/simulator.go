package services

import (
	"sync"
	"time"

	"github.com/ifeoluwa/defi-circuit-breaker/internal/models"
	"github.com/ifeoluwa/defi-circuit-breaker/pkg/logger"
)

type SimulatorService struct {
	mu             sync.RWMutex
	isActive       bool
	customReason   string
	expirationTime time.Time
	logger         logger.Logger
}

func NewSimulatorService(log logger.Logger) *SimulatorService {
	return &SimulatorService{
		logger: log,
	}
}

func (s *SimulatorService) ActivateSimulation(req models.SimulateRequest) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	duration := time.Duration(req.DurationSeconds) * time.Second
	s.isActive = req.ForceCrash
	s.customReason = req.CustomReason
	s.expirationTime = time.Now().Add(duration)

	s.logger.Warnf("Simulation activated: %v, expires at %v", req.CustomReason, s.expirationTime)

	// Auto-expire
	go func() {
		time.Sleep(duration)
		s.mu.Lock()
		defer s.mu.Unlock()
		if time.Now().After(s.expirationTime) {
			s.isActive = false
			s.customReason = ""
			s.logger.Info("Simulation expired")
		}
	}()

	return s.expirationTime.Unix(), nil
}

func (s *SimulatorService) GetSimulationState() (bool, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.isActive && time.Now().Before(s.expirationTime) {
		return true, s.customReason
	}
	return false, ""
}
