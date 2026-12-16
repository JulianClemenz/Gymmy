package middleware

import (
	"AppFitness/utils"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestAuthAndRoleMiddlewares(t *testing.T) {
	gin.SetMode(gin.TestMode)
	utils.ConfigureJWT("middleware_test_secret", 15*time.Minute)

	clientToken, _ := utils.GenerateToken(primitive.NewObjectID(), "client@gymmy.app", "client")
	adminToken, _ := utils.GenerateToken(primitive.NewObjectID(), "admin@gymmy.app", "admin")

	router := gin.New()
	api := router.Group("/api")
	api.Use(AuthMiddleware())
	api.GET("/client-only", CheckUser(), func(c *gin.Context) { c.Status(http.StatusOK) })
	api.GET("/admin-only", CheckAdmin(), func(c *gin.Context) { c.Status(http.StatusOK) })

	cases := []struct {
		name       string
		path       string
		authHeader string
		wantCode   int
	}{
		{"sin header Authorization", "/api/client-only", "", http.StatusUnauthorized},
		{"prefijo inválido sin Bearer", "/api/client-only", "Basic " + clientToken, http.StatusUnauthorized},
		{"token corrupto", "/api/client-only", "Bearer token_falso", http.StatusUnauthorized},
		{"cliente accediendo ruta de cliente", "/api/client-only", "Bearer " + clientToken, http.StatusOK},
		{"cliente intentando acceder ruta de admin", "/api/admin-only", "Bearer " + clientToken, http.StatusForbidden},
		{"admin accediendo ruta de admin", "/api/admin-only", "Bearer " + adminToken, http.StatusOK},
		{"admin intentando acceder ruta exclusiva de cliente", "/api/client-only", "Bearer " + adminToken, http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("%s: obtuvo HTTP %d, quería %d", tc.name, rec.Code, tc.wantCode)
			}
		})
	}
}
