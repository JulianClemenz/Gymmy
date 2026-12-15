package main

import (
	"AppFitness/config"
	"AppFitness/docs"
	"AppFitness/dto"
	"AppFitness/handlers"
	"AppFitness/middleware"
	"AppFitness/models"
	"AppFitness/repositories"
	"AppFitness/services"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Mocks livianos en memoria para verificar rutas Gin y cálculos analíticos sin requerir instancia externa
type mockUserRepo struct{ users []models.User }

func (m *mockUserRepo) GetUsers() ([]models.User, error) { return m.users, nil }
func (m *mockUserRepo) GetUsersByID(id string) (models.User, error) {
	for _, u := range m.users {
		if u.ID.Hex() == id {
			return u, nil
		}
	}
	return models.User{}, nil
}
func (m *mockUserRepo) GetUserByEmail(email string) (models.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return models.User{}, mongo.ErrNoDocuments
}
func (m *mockUserRepo) PostUser(user models.User) (*mongo.InsertOneResult, error) {
	return &mongo.InsertOneResult{InsertedID: user.ID}, nil
}
func (m *mockUserRepo) PutUser(user models.User) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockUserRepo) AddWeightEntry(id string, entry models.WeightEntry) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockUserRepo) UpdateNewPassword(d dto.PasswordChange, id string) (int64, error) {
	return 1, nil
}
func (m *mockUserRepo) DeleteUser(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *mockUserRepo) ExistByEmail(email string) (bool, error)                      { return false, nil }
func (m *mockUserRepo) ExistByUserName(userName string) (bool, error)                { return false, nil }
func (m *mockUserRepo) ExistByUserNameExceptID(id, u string) (bool, error)           { return false, nil }

type mockExRepo struct {
	items    []models.Excercise
	getCalls int
}

func (m *mockExRepo) PostExcercise(e models.Excercise) (*mongo.InsertOneResult, error) {
	if e.ID.IsZero() {
		e.ID = primitive.NewObjectID()
	}
	m.items = append(m.items, e)
	return &mongo.InsertOneResult{InsertedID: e.ID}, nil
}
func (m *mockExRepo) GetExcercises() ([]models.Excercise, error) {
	m.getCalls++
	return m.items, nil
}
func (m *mockExRepo) GetExcerciseByID(id string) (models.Excercise, error) {
	for _, e := range m.items {
		if e.ID.Hex() == id {
			return e, nil
		}
	}
	return models.Excercise{}, nil
}
func (m *mockExRepo) PutExcercise(e models.Excercise) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockExRepo) DeleteExcercise(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *mockExRepo) ExistByName(name string) (bool, error) { return false, nil }
func (m *mockExRepo) GetByFilters(f dto.ExerciseFilterDTO) ([]*models.Excercise, error) {
	return nil, nil
}

type mockRoutineRepo struct{ routines []*models.Routine }

func (m *mockRoutineRepo) PostRoutine(r models.Routine) (*mongo.InsertOneResult, error) {
	return &mongo.InsertOneResult{InsertedID: r.ID}, nil
}
func (m *mockRoutineRepo) GetRoutines() ([]*models.Routine, error) { return m.routines, nil }
func (m *mockRoutineRepo) GetRoutinesByUserID(uid string) ([]*models.Routine, error) {
	return m.routines, nil
}
func (m *mockRoutineRepo) GetTemplateRoutines() ([]*models.Routine, error) { return m.routines, nil }
func (m *mockRoutineRepo) GetRoutineByID(id string) (*models.Routine, error) {
	for _, r := range m.routines {
		if r.ID.Hex() == id {
			return r, nil
		}
	}
	return nil, nil
}
func (m *mockRoutineRepo) PutRoutine(r models.Routine) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockRoutineRepo) DeleteRoutine(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *mockRoutineRepo) AddExerciseRutine(e models.ExcerciseInRoutine, id primitive.ObjectID) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockRoutineRepo) UpdateExerciseInRoutine(r, e primitive.ObjectID, mod models.ExcerciseInRoutine) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockRoutineRepo) DeleteExerciseToRutine(r, e primitive.ObjectID) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockRoutineRepo) ExistByRutineName(n string) (bool, error) { return false, nil }
func (m *mockRoutineRepo) ExistByRoutineNameForUser(n string, c primitive.ObjectID, tpl bool) (bool, error) {
	return false, nil
}
func (m *mockRoutineRepo) AggregateTopUsedExercises() ([]*dto.TopUsedExcerciseDTO, error) {
	counts := make(map[string]int)
	for _, r := range m.routines {
		for _, ex := range r.ExcerciseList {
			counts[ex.ExcerciseID.Hex()]++
		}
	}
	res := make([]*dto.TopUsedExcerciseDTO, 0, len(counts))
	for id, c := range counts {
		res = append(res, &dto.TopUsedExcerciseDTO{ExcerciseID: id, ExcerciseName: "MockEx", Count: c})
	}
	return res, nil
}

type mockWorkoutRepo struct{ workouts []models.Workout }

func (m *mockWorkoutRepo) PostWorkout(w models.Workout) (*mongo.InsertOneResult, error) {
	return &mongo.InsertOneResult{InsertedID: w.ID}, nil
}
func (m *mockWorkoutRepo) GetWorkouts() ([]models.Workout, error) { return m.workouts, nil }
func (m *mockWorkoutRepo) GetWorkoutByID(id string) (models.Workout, error) {
	return models.Workout{}, nil
}
func (m *mockWorkoutRepo) GetWorkoutsByUserID(uid string) ([]models.Workout, error) {
	return m.workouts, nil
}
func (m *mockWorkoutRepo) PutWorkout(w models.Workout) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockWorkoutRepo) DeleteWorkout(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *mockWorkoutRepo) AggregateUserWorkoutStats(uid string) (*dto.WorkoutStatsDTO, error) {
	return &dto.WorkoutStatsDTO{
		TotalWorkouts:    len(m.workouts),
		WeeklyFrequency:  2.0,
		MostUsedRoutines: []dto.RoutineUsageDTO{{RoutineName: "Push", Count: len(m.workouts)}},
		ProgressOverTime: []dto.ProgressPointDTO{},
	}, nil
}

type mockSessionRepo struct{ activeIDs map[string]bool }

func (m *mockSessionRepo) PostSession(s models.Session) (*mongo.InsertOneResult, error) {
	return &mongo.InsertOneResult{InsertedID: s.ID}, nil
}
func (m *mockSessionRepo) GetSessions() ([]models.Session, error)          { return nil, nil }
func (m *mockSessionRepo) GetSessionByID(id string) (models.Session, error) { return models.Session{}, nil }
func (m *mockSessionRepo) PutSession(s models.Session) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *mockSessionRepo) DeleteSession(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *mockSessionRepo) IsUserActive(uid string) (bool, error) { return true, nil }
func (m *mockSessionRepo) GetActiveUserIDs() (map[string]bool, error) {
	if m.activeIDs != nil {
		return m.activeIDs, nil
	}
	return map[string]bool{}, nil
}

func TestAnalyticsAndRouterRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uID := primitive.NewObjectID()
	exID := primitive.NewObjectID()
	rID := primitive.NewObjectID()

	uRepo := &mockUserRepo{users: []models.User{{
		ID: uID, Name: "Mateo", LastName: "Test", Email: "m@test.com",
		Role: models.Client, Weight: 75, Height: 178,
		Experience: models.Intermediate, Objetive: models.GainWeight, WeeklyGoal: 4,
	}}}
	eRepo := &mockExRepo{items: []models.Excercise{{
		ID: exID, Name: "Press Banca", Category: models.Strength,
		MainMuscleGroup: "Pecho", DifficultLevel: "intermediate",
	}}}
	rRepo := &mockRoutineRepo{routines: []*models.Routine{{
		ID: rID, Name: "Push", CreatorUserID: uID,
		ExcerciseList: []models.ExcerciseInRoutine{{
			ExcerciseID: exID, Series: 2, Repetitions: 8, Weight: "70", RestSeconds: 90,
		}},
	}}}
	wRepo := &mockWorkoutRepo{workouts: []models.Workout{
		{
			ID: primitive.NewObjectID(), UserID: uID, RoutineID: rID, RoutineName: "Push",
			Date: time.Now().AddDate(0, 0, -5), DurationSeconds: 3000, RPE: 8,
			Exercises: []models.WorkoutExercise{{
				ExcerciseID: exID, ExcerciseName: "Press Banca",
				Sets: []models.WorkoutSet{{SetNumber: 1, Repetitions: 9, Weight: 70}, {SetNumber: 2, Repetitions: 9, Weight: 70}},
			}},
		},
		{
			ID: primitive.NewObjectID(), UserID: uID, RoutineID: rID, RoutineName: "Push",
			Date: time.Now().AddDate(0, 0, -2), DurationSeconds: 3100, RPE: 8,
			Exercises: []models.WorkoutExercise{{
				ExcerciseID: exID, ExcerciseName: "Press Banca",
				Sets: []models.WorkoutSet{{SetNumber: 1, Repetitions: 9, Weight: 72.5}, {SetNumber: 2, Repetitions: 9, Weight: 72.5}},
			}},
		},
	}}
	sRepo := &mockSessionRepo{activeIDs: map[string]bool{uID.Hex(): true}}

	workoutSvc := services.NewWorkoutService(wRepo, rRepo, uRepo, eRepo)
	prefill, err := workoutSvc.GetWorkoutPrefill(rID.Hex(), uID.Hex())
	if err != nil {
		t.Fatalf("error prefill: %v", err)
	}
	if len(prefill.Exercises) != 1 || !prefill.Exercises[0].SuggestIncreaseWeight {
		t.Fatalf("se esperaba sugerencia de sobrecarga progresiva activa")
	}
	if prefill.Exercises[0].SuggestedWeight != 75.0 {
		t.Fatalf("se esperaba peso sugerido 75.0, obtenido %v", prefill.Exercises[0].SuggestedWeight)
	}

	ana, err := workoutSvc.GetAdvancedAnalytics(uID.Hex(), "30d")
	if err != nil {
		t.Fatalf("error analytics: %v", err)
	}
	if len(ana.ExerciseProgress) != 1 || ana.ExerciseProgress[0].Best1RM <= 72.5 {
		t.Fatalf("cálculo 1RM inválido: %+v", ana.ExerciseProgress)
	}

	adminSvc := services.NewAdminService(uRepo, eRepo, rRepo, sRepo, wRepo)
	if _, err := adminSvc.GetOverviewAnalytics("30d"); err != nil {
		t.Fatalf("admin overview error: %v", err)
	}
	if _, err := adminSvc.GetCatalogAnalytics(); err != nil {
		t.Fatalf("admin catalog error: %v", err)
	}
	if _, err := adminSvc.GetDemographicsAnalytics(); err != nil {
		t.Fatalf("admin demographics error: %v", err)
	}
	topStats, err := adminSvc.GetGlobalStats()
	if err != nil || len(topStats) != 1 || topStats[0].Count != 1 {
		t.Fatalf("GetGlobalStats pipeline inesperado: %+v, err=%v", topStats, err)
	}
	logs, totalLogs, err := adminSvc.GetLogs()
	if err != nil || totalLogs != 1 || !logs[0].IsActive {
		t.Fatalf("GetLogs pipeline inesperado: total=%d, logs=%+v, err=%v", totalLogs, logs, err)
	}
	uStats, err := workoutSvc.GetWorkoutStats(uID.Hex())
	if err != nil || uStats.TotalWorkouts != 2 {
		t.Fatalf("GetWorkoutStats pipeline inesperado: %+v, err=%v", uStats, err)
	}

	// Validar árbol de rutas Gin sin conflictos de comodines
	router := gin.New()
	router.Use(middleware.CORSMiddleware())
	exHandler := handlers.NewExerciseHandler(services.NewExcerciseService(eRepo, uRepo))
	routHandler := handlers.NewRoutineHandler(services.NewRoutineService(rRepo, eRepo, uRepo))
	workHandler := handlers.NewWorkoutHadler(workoutSvc)
	admHandler := handlers.NewAdminHandler(adminSvc)

	api := router.Group("/api")
	exGroup := api.Group("/exercises")
	exGroup.GET("", exHandler.GetExcercises)
	exGroup.GET("/filter", exHandler.GetByFilters)
	exGroup.GET("/recommended", exHandler.GetRecommended)
	exGroup.GET("/:id", exHandler.GetExcerciseByID)

	rGroup := api.Group("/routines")
	rGroup.GET("/templates", routHandler.GetTemplates)
	rGroup.GET("", routHandler.GetRoutines)
	rGroup.POST("/:id/clone", routHandler.CloneTemplate)
	rGroup.GET("/:id", routHandler.GetRoutineByID)
	rGroup.DELETE("/:id", routHandler.DeleteRoutine)
	rGroup.DELETE("/exercises", routHandler.RemoveExerciseFromRoutine)

	wGroup := api.Group("/workouts")
	wGroup.GET("/analytics", workHandler.GetAdvancedAnalytics)
	wGroup.GET("/prefill/:id_routine", workHandler.GetWorkoutPrefill)
	wGroup.GET("/:id", workHandler.GetWorkoutByID)

	aGroup := api.Group("/admin")
	aGroup.GET("/analytics/overview", admHandler.GetOverviewAnalytics)
	aGroup.GET("/analytics/catalog", admHandler.GetCatalogAnalytics)
	aGroup.GET("/analytics/demographics", admHandler.GetDemographicsAnalytics)

	req := httptest.NewRequest(http.MethodOptions, "/api/workouts/analytics", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("CORS preflight esperaba 204, obtuvo %d", rec.Code)
	}

	// Validar protecciones sobre cuentas y recursos demo
	demoUID := primitive.NewObjectID()
	demoExID := primitive.NewObjectID()
	demoTplID := primitive.NewObjectID()

	demoUserRepo := &mockUserRepo{users: []models.User{{
		ID: demoUID, Name: "Mateo", Email: "mateo@gymmy.app", Role: models.Client,
	}}}
	demoExRepo := &mockExRepo{items: []models.Excercise{{
		ID: demoExID, Name: "Press de Banca Plano", Category: models.Strength,
	}}}
	demoRoutineRepo := &mockRoutineRepo{routines: []*models.Routine{{
		ID: demoTplID, Name: "Full Body Esencial", IsTemplate: true, CreatorUserID: demoUID,
	}}}

	userSvc := services.NewUserService(demoUserRepo)
	if _, err := userSvc.PasswordModify(dto.PasswordChange{
		CurrentPassword: "Gymmy1234", NewPassword: "Nueva1234", ConfirmPassword: "Nueva1234",
	}, demoUID.Hex()); err == nil {
		t.Fatalf("se esperaba bloqueo al cambiar contraseña de cuenta demo")
	}
	if _, err := userSvc.PutUser(&dto.UserModifyDTO{
		ID: demoUID.Hex(), Email: "otro@correo.com", Role: string(models.Client),
	}); err == nil {
		t.Fatalf("se esperaba bloqueo al cambiar email de cuenta demo")
	}

	exSvc := services.NewExcerciseService(demoExRepo, demoUserRepo)
	if _, err := exSvc.DeleteExcercise(demoExID.Hex()); err == nil {
		t.Fatalf("se esperaba bloqueo al eliminar ejercicio base demo")
	}

	routSvc := services.NewRoutineService(demoRoutineRepo, demoExRepo, demoUserRepo)
	if _, err := routSvc.DeleteRoutine(demoTplID.Hex(), demoUID.Hex(), true); err == nil {
		t.Fatalf("se esperaba bloqueo al eliminar plantilla oficial demo")
	}

	// Validar que el registro público nunca permita escalar a rol Admin
	regModel := (dto.UserRegisterDTO{
		UserName:  "attacker",
		Email:     "attacker@test.com",
		Password:  "Secret123",
		Role:      "admin",
		BirthDate: time.Now().AddDate(-20, 0, 0),
	}).GetModelUserRegister()
	if regModel.Role != models.Client {
		t.Fatalf("registro público debe forzar rol client, obtuvo %s", regModel.Role)
	}

	// Validar configuración en modo release sin JWT_SECRET seguro
	t.Setenv("GIN_MODE", "release")
	t.Setenv("JWT_SECRET", "")
	if _, err := config.Load(); err == nil {
		t.Fatalf("se esperaba error en GIN_MODE=release cuando falta JWT_SECRET seguro")
	}
	t.Setenv("JWT_SECRET", "super_secure_production_secret_256_bits")
	cfg, err := config.Load()
	if err != nil || cfg.GinMode != "release" {
		t.Fatalf("config.Load falló con secreto válido: %v", err)
	}

	// Validar CORS estricto con ALLOWED_ORIGINS
	strictRouter := gin.New()
	strictRouter.Use(middleware.CORSMiddleware("https://gymmy-web.onrender.com"))
	strictRouter.GET("/health", func(c *gin.Context) { c.Status(http.StatusOK) })

	badOriginReq := httptest.NewRequest(http.MethodOptions, "/health", nil)
	badOriginReq.Header.Set("Origin", "https://evil.example.com")
	badRec := httptest.NewRecorder()
	strictRouter.ServeHTTP(badRec, badOriginReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("CORS estricto debía rechazar origen no autorizado con 403, obtuvo %d", badRec.Code)
	}

	goodOriginReq := httptest.NewRequest(http.MethodOptions, "/health", nil)
	goodOriginReq.Header.Set("Origin", "https://gymmy-web.onrender.com")
	goodRec := httptest.NewRecorder()
	strictRouter.ServeHTTP(goodRec, goodOriginReq)
	if goodRec.Code != http.StatusNoContent {
		t.Fatalf("CORS estricto debía aceptar origen permitido con 204, obtuvo %d", goodRec.Code)
	}
}

// fakeMemCache simula Redis en memoria (y permite forzar caída de red) para validar Cache-Aside + Fallback.
type fakeMemCache struct {
	store  map[string][]byte
	broken bool
}

func newFakeMemCache() *fakeMemCache {
	return &fakeMemCache{store: make(map[string][]byte)}
}
func (f *fakeMemCache) Enabled() bool { return !f.broken }
func (f *fakeMemCache) Status(_ context.Context) string {
	if f.broken {
		return "degraded"
	}
	return "connected"
}
func (f *fakeMemCache) GetJSON(key string, dest any) bool {
	if f.broken {
		return false
	}
	raw, ok := f.store[key]
	if !ok {
		return false
	}
	return json.Unmarshal(raw, dest) == nil
}
func (f *fakeMemCache) SetJSON(key string, val any, _ time.Duration) {
	if f.broken {
		return
	}
	if b, err := json.Marshal(val); err == nil {
		f.store[key] = b
	}
}
func (f *fakeMemCache) Delete(keys ...string) {
	for _, k := range keys {
		delete(f.store, k)
	}
}
func (f *fakeMemCache) DeleteByPrefix(prefix string) {
	for k := range f.store {
		if strings.HasPrefix(k, prefix) {
			delete(f.store, k)
		}
	}
}
func (f *fakeMemCache) Close() error { return nil }

func TestCacheAsideInvalidationAndFallback(t *testing.T) {
	adminID := primitive.NewObjectID()
	eRepo := &mockExRepo{items: []models.Excercise{{
		ID: primitive.NewObjectID(), Name: "Remo con Barra", Category: models.Strength,
		MainMuscleGroup: "Espalda", DifficultLevel: "intermediate",
	}}}
	uRepo := &mockUserRepo{users: []models.User{{ID: adminID, Email: "a@test.com", Role: models.Admin}}}

	memCache := newFakeMemCache()
	exSvc := services.NewExcerciseService(eRepo, uRepo).WithCache(memCache)

	// 1. Primer llamado: Cache Miss -> lee de Mongo (getCalls = 1) y guarda en caché
	list1, err := exSvc.GetExcercises()
	if err != nil || len(list1) != 1 || eRepo.getCalls != 1 {
		t.Fatalf("esperaba 1 lectura a Mongo en Cache Miss, obtuvo calls=%d, err=%v", eRepo.getCalls, err)
	}

	// 2. Segundo llamado: Cache Hit -> 0 lecturas nuevas a Mongo (getCalls sigue en 1)
	list2, err := exSvc.GetExcercises()
	if err != nil || len(list2) != 1 || eRepo.getCalls != 1 {
		t.Fatalf("esperaba Cache Hit sin tocar Mongo, obtuvo calls=%d", eRepo.getCalls)
	}

	// 3. Mutación (PostExcercise) -> invalida caché automáticamente
	_, err = exSvc.PostExcercise(&dto.ExcerciseRegisterDTO{
		Name:            "Curl Martillo",
		Description:     "Braquial y antebrazo",
		Category:        "strength",
		MainMuscleGroup: "Brazos",
		DifficultLevel:  "beginner",
		Example:         "https://example.com/v",
		Instructions:    "Controlar descenso",
		CreatorUserID:   adminID.Hex(),
	})
	if err != nil {
		t.Fatalf("PostExcercise falló: %v", err)
	}

	// 4. Siguiente lectura tras invalidación -> vuelve a Mongo y trae 2 ejercicios (getCalls = 2)
	list3, err := exSvc.GetExcercises()
	if err != nil || len(list3) != 2 || eRepo.getCalls != 2 {
		t.Fatalf("esperaba recarga tras invalidación con 2 items y calls=2, obtuvo items=%d calls=%d", len(list3), eRepo.getCalls)
	}

	// 5. Fallback transparente si Redis cae (broken = true) -> sigue respondiendo desde Mongo sin error
	memCache.broken = true
	list4, err := exSvc.GetExcercises()
	if err != nil || len(list4) != 2 || eRepo.getCalls != 3 {
		t.Fatalf("esperaba fallback transparente a Mongo con Redis caído, obtuvo calls=%d err=%v", eRepo.getCalls, err)
	}

	// 6. Verificar que NewRedisCache("") retorna NoopCache (status "disabled") sin fallar
	noop := repositories.NewRedisCache("")
	if noop.Enabled() || noop.Status(context.Background()) != "disabled" {
		t.Fatalf("esperaba NoopCache disabled cuando REDIS_URL está vacío")
	}
}

type countingPinger struct{ pings int }

func (p *countingPinger) Ping(_ context.Context) error {
	p.pings++
	return nil
}

func TestHealthEndpointThrottleAndHead(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pinger := &countingPinger{}
	memCache := newFakeMemCache()
	hh := handlers.NewHealthHandler(pinger, memCache)

	r := gin.New()
	r.GET("/health", hh.Check)
	r.HEAD("/health", hh.Check)

	// 1er golpe ejecuta Ping real (pings = 1) y setea Cache-Control: no-store
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec1.Code != http.StatusOK || pinger.pings != 1 || !strings.Contains(rec1.Header().Get("Cache-Control"), "no-store") {
		t.Fatalf("falló 1er /health: code=%d pings=%d cc=%s", rec1.Code, pinger.pings, rec1.Header().Get("Cache-Control"))
	}

	// 2do golpe inmediato (HEAD) reutiliza resultado durante 60s (pings sigue en 1)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, httptest.NewRequest(http.MethodHead, "/health", nil))
	if rec2.Code != http.StatusOK || pinger.pings != 1 || rec2.Body.Len() != 0 {
		t.Fatalf("falló throttle /health HEAD: code=%d pings=%d bodyLen=%d", rec2.Code, pinger.pings, rec2.Body.Len())
	}

	// Verificar endpoints de Swagger UI y especificación OpenAPI 3.0 embebida
	docs.RegisterRoutes(r)
	swUI := httptest.NewRecorder()
	r.ServeHTTP(swUI, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if swUI.Code != http.StatusOK || !strings.Contains(swUI.Body.String(), "SwaggerUIBundle") {
		t.Fatalf("falló GET /swagger: code=%d", swUI.Code)
	}
	swSpec := httptest.NewRecorder()
	r.ServeHTTP(swSpec, httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil))
	if swSpec.Code != http.StatusOK || !strings.Contains(swSpec.Body.String(), "openapi: 3.0.3") {
		t.Fatalf("falló GET /swagger/openapi.yaml: code=%d", swSpec.Code)
	}
}
