package handlers

import (
	"AppFitness/dto"
	"AppFitness/services"
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Stubs de servicios para aislar y probar códigos HTTP y contratos JSON de los Handlers
type stubAuthService struct{}

func (s *stubAuthService) Login(req *dto.LoginRequestDTO) (*dto.LoginResponseDTO, error) {
	if req.Email == "mateo@gymmy.app" && req.Password == "Gymmy1234" {
		return &dto.LoginResponseDTO{AccessToken: "jwt_ok", RefreshToken: "ref_ok"}, nil
	}
	return nil, errors.New("credenciales inválidas: contraseña incorrecta")
}
func (s *stubAuthService) Logout(req *dto.RefreshRequestDTO) error { return nil }
func (s *stubAuthService) Refresh(req *dto.RefreshRequestDTO) (*dto.RefreshResponseDTO, error) {
	if req.RefreshToken == "expired" {
		return nil, errors.New("sesión expirada")
	}
	return &dto.RefreshResponseDTO{AccessToken: "new_jwt"}, nil
}

type stubUserService struct {
	lastRegisteredRole string
}

func (s *stubUserService) PostUser(u *dto.UserRegisterDTO) (*dto.UserResponseDTO, error) {
	s.lastRegisteredRole = u.Role
	if strings.EqualFold(u.Email, "duplicado@test.com") {
		return nil, errors.New("dicho email ya existe")
	}
	return &dto.UserResponseDTO{ID: "u1", Email: u.Email, Role: "client"}, nil
}
func (s *stubUserService) GetUsers() ([]*dto.UserResponseDTO, error) { return nil, nil }
func (s *stubUserService) GetUserByID(id string) (*dto.UserResponseDTO, error) {
	return &dto.UserResponseDTO{ID: id, Email: "mateo@gymmy.app"}, nil
}
func (s *stubUserService) PutUser(u *dto.UserModifyDTO) (*dto.UserResponseDTO, error) {
	if services.IsProtectedDemoEmail(u.Email) && u.Email != "mateo@gymmy.app" {
		return nil, errors.New("el email y rol de las cuentas demo están protegidos")
	}
	return &dto.UserResponseDTO{ID: u.ID, Email: u.Email}, nil
}
func (s *stubUserService) AddWeightEntry(id string, req *dto.WeightEntryRequestDTO) (*dto.UserResponseDTO, error) {
	return &dto.UserResponseDTO{ID: id, Weight: req.Weight}, nil
}
func (s *stubUserService) PasswordModify(_ dto.PasswordChange, id string) (bool, error) {
	if id == "demo_id" {
		return false, errors.New("las cuentas demo tienen la contraseña protegida")
	}
	return true, nil
}

type stubExerciseService struct{}

func (s *stubExerciseService) PostExcercise(e *dto.ExcerciseRegisterDTO) (*dto.ExcerciseResponseDTO, error) {
	return &dto.ExcerciseResponseDTO{Name: e.Name}, nil
}
func (s *stubExerciseService) PutExcercise(e *dto.ExcerciseModifyDTO) (*dto.ExcerciseModifyResponseDTO, error) {
	return &dto.ExcerciseModifyResponseDTO{Name: e.Name}, nil
}
func (s *stubExerciseService) DeleteExcercise(id string) (bool, error) {
	if id == "protected_seed_ex" {
		return false, errors.New("los ejercicios base de la demo están protegidos contra eliminación")
	}
	return true, nil
}
func (s *stubExerciseService) GetExcercises() ([]*dto.ExcerciseResponseDTO, error) { return nil, nil }
func (s *stubExerciseService) GetExcerciseByID(id string) (*dto.ExcerciseResponseDTO, error) {
	return &dto.ExcerciseResponseDTO{ID: id}, nil
}
func (s *stubExerciseService) GetByFilters(f dto.ExerciseFilterDTO) ([]*dto.ExcerciseResponseDTO, error) {
	return nil, nil
}
func (s *stubExerciseService) GetRecommendedForUser(uid string) ([]*dto.ExcerciseResponseDTO, error) {
	return nil, nil
}

func TestHTTPHandlersStatusCodesTableDriven(t *testing.T) {
	gin.SetMode(gin.TestMode)

	authH := NewAuthHandler(&stubAuthService{})
	userStub := &stubUserService{}
	userH := NewUserHandler(userStub)
	exH := NewExerciseHandler(&stubExerciseService{})

	router := gin.New()
	router.POST("/login", authH.PostLogin)
	router.POST("/refresh", authH.PostRefresh)
	router.POST("/register", userH.PostUser)

	// Grupo autenticado simulando claims inyectados por AuthMiddleware
	authed := router.Group("/api", func(c *gin.Context) {
		uid := c.GetHeader("X-Test-User")
		role := c.GetHeader("X-Test-Role")
		if uid != "" {
			c.Set("user_id", uid)
			c.Set("role", role)
		}
		c.Next()
	})
	authed.GET("/users/:id", userH.GetUserByID)
	authed.POST("/users/:id/password", userH.PasswordModify)
	authed.DELETE("/exercises/:id", exH.DeleteExcercise)

	cases := []struct {
		name     string
		method   string
		path     string
		body     string
		testUser string
		testRole string
		wantCode int
	}{
		{
			name: "POST /login válido -> 200 OK",
			method: http.MethodPost, path: "/login",
			body: `{"email":"mateo@gymmy.app","password":"Gymmy1234"}`, wantCode: http.StatusOK,
		},
		{
			name: "POST /login clave errónea -> 401 Unauthorized",
			method: http.MethodPost, path: "/login",
			body: `{"email":"mateo@gymmy.app","password":"mal"}`, wantCode: http.StatusUnauthorized,
		},
		{
			name: "POST /login payload inválido -> 400 Bad Request",
			method: http.MethodPost, path: "/login",
			body: `{"email":""}`, wantCode: http.StatusBadRequest,
		},
		{
			name: "POST /register nuevo usuario -> 201 Created (forzando rol client)",
			method: http.MethodPost, path: "/register",
			body: `{"user_name":"nuevo","email":"nuevo@test.com","password":"123456","birth_date":"1999-05-15T00:00:00Z","role":"admin"}`,
			wantCode: http.StatusCreated,
		},
		{
			name: "POST /register email duplicado -> 409 Conflict",
			method: http.MethodPost, path: "/register",
			body: `{"user_name":"dup","email":"duplicado@test.com","password":"123456","birth_date":"1999-05-15T00:00:00Z"}`,
			wantCode: http.StatusConflict,
		},
		{
			name: "GET /api/users/:id propio -> 200 OK",
			method: http.MethodGet, path: "/api/users/u_propio",
			testUser: "u_propio", testRole: "client", wantCode: http.StatusOK,
		},
		{
			name: "GET /api/users/:id ajeno siendo client -> 403 Forbidden",
			method: http.MethodGet, path: "/api/users/u_ajeno",
			testUser: "u_propio", testRole: "client", wantCode: http.StatusForbidden,
		},
		{
			name: "POST /api/users/:id/password en cuenta demo -> 403 Forbidden",
			method: http.MethodPost, path: "/api/users/demo_id/password",
			body: `{"current_password":"a","new_password":"b","confirm_password":"b"}`,
			testUser: "demo_id", testRole: "client", wantCode: http.StatusForbidden,
		},
		{
			name: "DELETE /api/exercises/:id sobre ejercicio base demo -> 403 Forbidden",
			method: http.MethodDelete, path: "/api/exercises/protected_seed_ex",
			testUser: "admin_1", testRole: "admin", wantCode: http.StatusForbidden,
		},
		{
			name: "DELETE /api/exercises/:id sobre ejercicio personalizado -> 200 OK",
			method: http.MethodDelete, path: "/api/exercises/custom_ex",
			testUser: "admin_1", testRole: "admin", wantCode: http.StatusOK,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			if tc.testUser != "" {
				req.Header.Set("X-Test-User", tc.testUser)
				req.Header.Set("X-Test-Role", tc.testRole)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("%s: obtuvo HTTP %d (%s), quería %d", tc.name, rec.Code, rec.Body.String(), tc.wantCode)
			}
		})
	}

	if userStub.lastRegisteredRole != "client" {
		t.Fatalf("UserHandler.PostUser debía sobreescribir role='client', envió %q", userStub.lastRegisteredRole)
	}
}
