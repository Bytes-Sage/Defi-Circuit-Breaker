package models

type HealthStatus string

const (
	StatusHealthy  HealthStatus = "HEALTHY"
	StatusCritical HealthStatus = "CRITICAL"
)

type HealthResponse struct {
	Status     HealthStatus `json:"status"`
	Reason     string       `json:"reason"`
	Price      float64      `json:"price"`
	Timestamp  int64        `json:"timestamp"`
	DataSource string       `json:"data_source"`
	Cached     bool         `json:"cached"`
}

type SimulateRequest struct {
	ForceCrash      bool   `json:"force_crash"`
	DurationSeconds int    `json:"duration_seconds" binding:"required,min=10,max=3600"`
	CustomReason    string `json:"custom_reason"`
}

type SimulateResponse struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	ExpiresAt int64  `json:"expires_at"`
}

type MetricsResponse struct {
	UptimeSeconds   int64   `json:"uptime_seconds"`
	TotalAPICalls   int64   `json:"total_api_calls"`
	ErrorRate       float64 `json:"error_rate"`
	LastCheckTime   int64   `json:"last_check_time"`
	CacheHitRatio   float64 `json:"cache_hit_ratio"`
	TotalRequests   int64   `json:"total_requests"`
	TotalErrors     int64   `json:"total_errors"`
	CacheHits       int64   `json:"cache_hits"`
	CacheMisses     int64   `json:"cache_misses"`
}
