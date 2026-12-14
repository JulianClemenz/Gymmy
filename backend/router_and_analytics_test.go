package main

import (
	"AppFitness/dto"
	"AppFitness/handlers"
	"AppFitness/middleware"
	"AppFitness/models"
	"AppFitness/services"
	"net/http"
	"net/http/httptest"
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

type mockExRepo struct{ items []models.Excercise }

func (m *mockExRepo) PostExcercise(e models.Excercise) (*mongo.InsertOneResult, error) {
	return &mongo.InsertOneResult{InsertedID: e.ID}, nil
}
func (m *mockExRepo) GetExcercises() ([]models.Excercise, error) { return m.items, nil }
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

type mockSessionRepo struct{}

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
	sRepo := &mockSessionRepo{}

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
}
