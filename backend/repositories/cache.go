package repositories

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	CacheKeyExercisesAll      = "gymmy:exercises:all"
	CacheKeyRoutineTemplates  = "gymmy:routines:templates"
	CachePrefixAdminAnalytics = "gymmy:analytics:admin:"
	CachePrefixUserAnalytics  = "gymmy:analytics:user:"

	CacheTTLCatalog        = 15 * time.Minute
	CacheTTLUserAnalytics  = 5 * time.Minute
	CacheTTLAdminAnalytics = 3 * time.Minute
)

func AdminAnalyticsKey(metric string) string {
	return CachePrefixAdminAnalytics + metric
}

func UserAnalyticsKey(userID, rangeKey string) string {
	if strings.TrimSpace(rangeKey) == "" {
		rangeKey = "90d"
	}
	return CachePrefixUserAnalytics + userID + ":" + rangeKey
}

func UserAnalyticsPrefix(userID string) string {
	return CachePrefixUserAnalytics + userID + ":"
}

// CacheProvider abstrae el patrón Cache-Aside con fallback transparente:
// cualquier fallo de red o ausencia de Redis degrada silenciosamente a MongoDB.
type CacheProvider interface {
	Enabled() bool
	Status(ctx context.Context) string
	GetJSON(key string, dest any) bool
	SetJSON(key string, val any, ttl time.Duration)
	Delete(keys ...string)
	DeleteByPrefix(prefix string)
	Close() error
}

type noopCache struct{}

func NewNoopCache() CacheProvider                          { return noopCache{} }
func (noopCache) Enabled() bool                            { return false }
func (noopCache) Status(_ context.Context) string          { return "disabled" }
func (noopCache) GetJSON(_ string, _ any) bool             { return false }
func (noopCache) SetJSON(_ string, _ any, _ time.Duration) {}
func (noopCache) Delete(_ ...string)                       {}
func (noopCache) DeleteByPrefix(_ string)                  {}
func (noopCache) Close() error                             { return nil }

type RedisCache struct {
	client *redis.Client
}

// NewRedisCache inicializa el cliente Upstash/Redis sobre redis:// o rediss:// (TLS).
// Si redisURL está vacío o es inválido, devuelve un NoopCache para operar directo contra MongoDB.
func NewRedisCache(redisURL string) CacheProvider {
	cleanURL := strings.TrimSpace(redisURL)
	if cleanURL == "" {
		log.Println("Caché Redis deshabilitada (REDIS_URL vacío) -> operando con fallback directo a MongoDB.")
		return NewNoopCache()
	}

	opts, err := redis.ParseURL(cleanURL)
	if err != nil {
		log.Printf("Aviso: REDIS_URL inválida (%v) -> operando con fallback directo a MongoDB.", err)
		return NewNoopCache()
	}

	// Timeouts cortos: si Upstash demora o cae, no frenamos la API y caemos a MongoDB rápido
	opts.DialTimeout = 2 * time.Second
	opts.ReadTimeout = 400 * time.Millisecond
	opts.WriteTimeout = 400 * time.Millisecond
	opts.MaxRetries = 1
	opts.PoolSize = 10

	client := redis.NewClient(opts)

	pingCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		log.Printf("Aviso: Redis no respondió al ping inicial (%v). Se reintentará en caliente con fallback a MongoDB.", err)
	} else {
		log.Println("Conectado a Redis (Cache-Aside activo).")
	}

	return &RedisCache{client: client}
}

func (rc *RedisCache) Enabled() bool {
	return rc != nil && rc.client != nil
}

func (rc *RedisCache) Status(ctx context.Context) string {
	if !rc.Enabled() {
		return "disabled"
	}
	if err := rc.client.Ping(ctx).Err(); err != nil {
		return "degraded"
	}
	return "connected"
}

func (rc *RedisCache) GetJSON(key string, dest any) bool {
	if !rc.Enabled() || key == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()

	raw, err := rc.client.Get(ctx, key).Bytes()
	if err != nil {
		if err != redis.Nil {
			log.Printf("[cache fallback] GET %s falló: %v", key, err)
		}
		return false
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		log.Printf("[cache fallback] JSON corrupto en %s: %v", key, err)
		return false
	}
	return true
}

func (rc *RedisCache) SetJSON(key string, val any, ttl time.Duration) {
	if !rc.Enabled() || key == "" || ttl <= 0 {
		return
	}
	payload, err := json.Marshal(val)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()

	if err := rc.client.Set(ctx, key, payload, ttl).Err(); err != nil {
		log.Printf("[cache fallback] SET %s falló: %v", key, err)
	}
}

func (rc *RedisCache) Delete(keys ...string) {
	if !rc.Enabled() || len(keys) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()

	if err := rc.client.Del(ctx, keys...).Err(); err != nil {
		log.Printf("[cache fallback] DEL falló: %v", err)
	}
}

// DeleteByPrefix usa SCAN no bloqueante (evitando KEYS * en producción) para invalidar claves relacionadas.
func (rc *RedisCache) DeleteByPrefix(prefix string) {
	if !rc.Enabled() || prefix == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()

	var cursor uint64
	var toDelete []string
	pattern := prefix + "*"

	for {
		keys, nextCursor, err := rc.client.Scan(ctx, cursor, pattern, 50).Result()
		if err != nil {
			log.Printf("[cache fallback] SCAN %s falló: %v", pattern, err)
			return
		}
		toDelete = append(toDelete, keys...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	if len(toDelete) > 0 {
		if err := rc.client.Del(ctx, toDelete...).Err(); err != nil {
			log.Printf("[cache fallback] DEL prefix %s falló: %v", prefix, err)
		}
	}
}

func (rc *RedisCache) Close() error {
	if !rc.Enabled() {
		return nil
	}
	return rc.client.Close()
}
