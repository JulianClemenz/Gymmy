package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultDevJWTSecret = "dev_only_gymmy_jwt_secret_change_me"

type AppConfig struct {
	Port           string
	GinMode        string
	MongoURI       string
	MongoDBName    string
	JWTSecret      string
	AccessTokenTTL time.Duration
	AllowedOrigins []string
	RedisURL       string
}

// Load lee un archivo .env local si existe (sin pisar variables ya definidas en el SO, como en Render)
// y devuelve la configuración validada de la aplicación.
func Load() (*AppConfig, error) {
	loadDotEnvIfPresent(".env")
	loadDotEnvIfPresent("backend/.env")

	ginMode := getEnv("GIN_MODE", "debug")
	port := getEnv("PORT", "8080")
	mongoURI := getEnv("MONGODB_URI", "mongodb://localhost:27019")
	mongoDB := getEnv("MONGODB_DB", "Gymmy")
	jwtSecret := getEnv("JWT_SECRET", defaultDevJWTSecret)
	redisURL := getEnv("REDIS_URL", "")

	if ginMode == "release" && (jwtSecret == "" || jwtSecret == defaultDevJWTSecret || jwtSecret == "firma_secretisima_del_token") {
		return nil, fmt.Errorf("JWT_SECRET seguro es obligatorio cuando GIN_MODE=release")
	}

	ttlMinutes := 60
	if rawTTL := strings.TrimSpace(os.Getenv("JWT_ACCESS_TTL_MINUTES")); rawTTL != "" {
		if parsed, err := strconv.Atoi(rawTTL); err == nil && parsed > 0 {
			ttlMinutes = parsed
		}
	}

	var origins []string
	if rawOrigins := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS")); rawOrigins != "" {
		for _, o := range strings.Split(rawOrigins, ",") {
			trimmed := strings.TrimRight(strings.TrimSpace(o), "/")
			if trimmed != "" && trimmed != "*" {
				origins = append(origins, trimmed)
			}
		}
	}

	return &AppConfig{
		Port:           port,
		GinMode:        ginMode,
		MongoURI:       mongoURI,
		MongoDBName:    mongoDB,
		JWTSecret:      jwtSecret,
		AccessTokenTTL: time.Duration(ttlMinutes) * time.Minute,
		AllowedOrigins: origins,
		RedisURL:       redisURL,
	}, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		trimmed := strings.TrimSpace(val)
		if trimmed != "" {
			return trimmed
		}
	}
	return fallback
}

func loadDotEnvIfPresent(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		if _, exists := os.LookupEnv(key); !exists && key != "" {
			_ = os.Setenv(key, val)
		}
	}
}
