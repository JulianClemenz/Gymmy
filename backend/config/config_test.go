package config

import (
	"testing"
	"time"
)

func TestConfigLoadScenarios(t *testing.T) {
	cases := []struct {
		name        string
		ginMode     string
		jwtSecret   string
		origins     string
		ttlMin      string
		wantErr     bool
		wantOrigins int
		wantTTL     time.Duration
	}{
		{
			name:        "desarrollo local con valores por defecto",
			ginMode:     "debug",
			jwtSecret:   "",
			origins:     "",
			ttlMin:      "",
			wantErr:     false,
			wantOrigins: 0,
			wantTTL:     60 * time.Minute,
		},
		{
			name:        "release rechaza secreto por defecto inseguro",
			ginMode:     "release",
			jwtSecret:   "dev_only_gymmy_jwt_secret_change_me",
			origins:     "https://gymmy-web.onrender.com",
			ttlMin:      "30",
			wantErr:     true,
			wantOrigins: 0,
			wantTTL:     0,
		},
		{
			name:        "release válido con múltiples orígenes y TTL personalizado",
			ginMode:     "release",
			jwtSecret:   "prod_256_bit_random_secret_value_ok",
			origins:     "https://gymmy-web.onrender.com/, http://localhost:5173",
			ttlMin:      "45",
			wantErr:     false,
			wantOrigins: 2,
			wantTTL:     45 * time.Minute,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GIN_MODE", tc.ginMode)
			t.Setenv("JWT_SECRET", tc.jwtSecret)
			t.Setenv("ALLOWED_ORIGINS", tc.origins)
			t.Setenv("JWT_ACCESS_TTL_MINUTES", tc.ttlMin)

			cfg, err := Load()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("esperaba error de validación, pero obtuvo nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(cfg.AllowedOrigins) != tc.wantOrigins {
				t.Fatalf("AllowedOrigins = %v, esperaba %d", cfg.AllowedOrigins, tc.wantOrigins)
			}
			if cfg.AccessTokenTTL != tc.wantTTL {
				t.Fatalf("AccessTokenTTL = %v, esperaba %v", cfg.AccessTokenTTL, tc.wantTTL)
			}
		})
	}
}
