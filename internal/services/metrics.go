package services

import (
	"sync/atomic"
	"time"

	"github.com/ifeoluwa/defi-circuit-breaker/internal/models"
)

type MetricsService struct {
	startTime      time.Time
	totalAPICalls  int64
	totalErrors    int64
	cacheHits      int64
	cacheMisses    int64
	lastCheckTime  int64
}

func NewMetricsService() *MetricsService {
	return &MetricsService{
		startTime: time.Now(),
	}
}

func (s *MetricsService) RecordRequest() {
	atomic.AddInt64(&s.totalAPICalls, 1)
}

func (s *MetricsService) RecordError() {
	atomic.AddInt64(&s.totalErrors, 1)
}

func (s *MetricsService) RecordCacheHit() {
	atomic.AddInt64(&s.cacheHits, 1)
}

func (s *MetricsService) RecordCacheMiss() {
	atomic.AddInt64(&s.cacheMisses, 1)
}

func (s *MetricsService) UpdateLastCheckTime() {
	atomic.StoreInt64(&s.lastCheckTime, time.Now().Unix())
}

func (s *MetricsService) GetMetrics() models.MetricsResponse {
	total := atomic.LoadInt64(&s.totalAPICalls)
	errors := atomic.LoadInt64(&s.totalErrors)
	hits := atomic.LoadInt64(&s.cacheHits)
	misses := atomic.LoadInt64(&s.cacheMisses)
	
	errorRate := 0.0
	if total > 0 {
		errorRate = float64(errors) / float64(total)
	}

	hitRatio := 0.0
	cacheTotal := hits + misses
	if cacheTotal > 0 {
		hitRatio = float64(hits) / float64(cacheTotal)
	}

	return models.MetricsResponse{
		UptimeSeconds: int64(time.Since(s.startTime).Seconds()),
		TotalAPICalls: total,
		ErrorRate:     errorRate,
		LastCheckTime: atomic.LoadInt64(&s.lastCheckTime),
		CacheHitRatio: hitRatio,
		TotalRequests: total, // Alias for API calls for clarity
		TotalErrors:   errors,
		CacheHits:     hits,
		CacheMisses:   misses,
	}
}
