package handlers

import (
	"AppFitness/repositories"
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db        Pinger
	cache     repositories.CacheProvider
	startedAt time.Time
	minProbe  time.Duration

	mu              sync.Mutex
	lastProbeAt     time.Time
	lastDBConnected bool
	lastCacheStatus string
}

func NewHealthHandler(db Pinger, cache repositories.CacheProvider) *HealthHandler {
	return &HealthHandler{
		db:        db,
		cache:     cache,
		startedAt: time.Now(),
		minProbe:  60 * time.Second,
	}
}

// Check responde a GET y HEAD /health (para Render y cron-job.org cada 14 min),
// reutilizando durante 60s el estado de Mongo/Redis para no gastar comandos del plan gratis de Upstash.
func (h *HealthHandler) Check(c *gin.Context) {
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Header("Pragma", "no-cache")

	forceDeep := c.Query("deep") == "true"

	h.mu.Lock()
	needsProbe := forceDeep || h.lastProbeAt.IsZero() || time.Since(h.lastProbeAt) >= h.minProbe
	dbOK := h.lastDBConnected
	cacheStatus := h.lastCacheStatus
	h.mu.Unlock()

	if needsProbe {
		pingCtx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		dbOK = h.db != nil && h.db.Ping(pingCtx) == nil
		if h.cache != nil {
			cacheStatus = h.cache.Status(pingCtx)
		} else {
			cacheStatus = "disabled"
		}

		h.mu.Lock()
		h.lastProbeAt = time.Now()
		h.lastDBConnected = dbOK
		h.lastCacheStatus = cacheStatus
		h.mu.Unlock()
	}

	httpCode := http.StatusOK
	statusLabel := "ok"
	dbLabel := "connected"
	if !dbOK {
		httpCode = http.StatusServiceUnavailable
		statusLabel = "degraded"
		dbLabel = "disconnected"
	}

	if c.Request.Method == http.MethodHead {
		c.Status(httpCode)
		return
	}

	c.JSON(httpCode, gin.H{
		"status":         statusLabel,
		"app":            "Gymmy",
		"database":       dbLabel,
		"cache":          cacheStatus,
		"uptime_seconds": int64(time.Since(h.startedAt).Seconds()),
	})
}
