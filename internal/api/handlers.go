package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ifeoluwa/defi-circuit-breaker/internal/config"
	"github.com/ifeoluwa/defi-circuit-breaker/internal/models"
	"github.com/ifeoluwa/defi-circuit-breaker/internal/services"
	"golang.org/x/time/rate"
)

type Handler struct {
	cfg       *config.Config
	healthSvc *services.HealthService
	simSvc    *services.SimulatorService
	metricSvc *services.MetricsService
}

func NewHandler(cfg *config.Config, health *services.HealthService, sim *services.SimulatorService, metric *services.MetricsService) *Handler {
	return &Handler{
		cfg:       cfg,
		healthSvc: health,
		simSvc:    sim,
		metricSvc: metric,
	}
}

// @Summary Check System Health
// @Description Monitor USDC price and system status
// @Tags health
// @Produce json
// @Success 200 {object} models.HealthResponse
// @Failure 401 {object} map[string]string
// @Router /api/v1/health [get]
func (h *Handler) GetHealth(c *gin.Context) {
	response := h.healthSvc.CheckHealth()
	c.JSON(http.StatusOK, response)
}

// @Summary Trigger Simulation
// @Description Simulate crash scenarios
// @Tags simulation
// @Accept json
// @Produce json
// @Param request body models.SimulateRequest true "Simulation Request"
// @Success 200 {object} models.SimulateResponse
// @Failure 400 {object} map[string]string
// @Failure 429 {object} map[string]string
// @Router /api/v1/simulate [post]
func (h *Handler) SimulateCrash(c *gin.Context) {
	var req models.SimulateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	expiresAt, err := h.simSvc.ActivateSimulation(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to activate simulation"})
		return
	}

	c.JSON(http.StatusOK, models.SimulateResponse{
		Success:   true,
		Message:   "Crash simulation activated",
		ExpiresAt: expiresAt,
	})
}

// @Summary Get Metrics
// @Description Get system performance metrics
// @Tags metrics
// @Produce json
// @Success 200 {object} models.MetricsResponse
// @Router /api/v1/metrics [get]
func (h *Handler) GetMetrics(c *gin.Context) {
	metrics := h.metricSvc.GetMetrics()
	c.JSON(http.StatusOK, metrics)
}

// SetupRouter
func SetupRouter(h *Handler, cfg *config.Config) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(RequestLogger())
	r.Use(CORSMiddleware(cfg))

	// Rate Limiters
	globalLimiter := NewIPRateLimiter(rate.Limit(cfg.RateLimitPerMin/60.0), 5)
	simLimiter := NewIPRateLimiter(rate.Every(5*time.Minute), 1)

	// Liveness probes (Public)
	r.GET("/health/live", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/health/ready", func(c *gin.Context) { c.Status(http.StatusOK) })

	// API V1
	v1 := r.Group("/api/v1")
	v1.Use(AuthMiddleware(cfg))
	v1.Use(RateLimitMiddleware(globalLimiter))
	{
		v1.GET("/health", h.GetHealth)
		v1.GET("/metrics", h.GetMetrics)
		
		// Simulate endpoint with stricter rate limit
		v1.POST("/simulate", RateLimitMiddleware(simLimiter), h.SimulateCrash)
	}

	return r
}
