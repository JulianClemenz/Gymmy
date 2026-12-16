package services

import (
	"AppFitness/dto"
	"AppFitness/models"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type memExRepo struct {
	items []models.Excercise
}

func (m *memExRepo) PostExcercise(e models.Excercise) (*mongo.InsertOneResult, error) {
	if e.ID.IsZero() {
		e.ID = primitive.NewObjectID()
	}
	m.items = append(m.items, e)
	return &mongo.InsertOneResult{InsertedID: e.ID}, nil
}
func (m *memExRepo) GetExcercises() ([]models.Excercise, error) { return m.items, nil }
func (m *memExRepo) GetExcerciseByID(id string) (models.Excercise, error) {
	for _, e := range m.items {
		if e.ID.Hex() == id {
			return e, nil
		}
	}
	return models.Excercise{}, nil
}
func (m *memExRepo) PutExcercise(e models.Excercise) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *memExRepo) DeleteExcercise(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *memExRepo) ExistByName(name string) (bool, error) {
	for _, e := range m.items {
		if strings.EqualFold(e.Name, name) {
			return true, nil
		}
	}
	return false, nil
}
func (m *memExRepo) GetByFilters(f dto.ExerciseFilterDTO) ([]*models.Excercise, error) {
	return nil, nil
}

type memRoutineRepo struct {
	routines []*models.Routine
}

func (m *memRoutineRepo) PostRoutine(r models.Routine) (*mongo.InsertOneResult, error) {
	if r.ID.IsZero() {
		r.ID = primitive.NewObjectID()
	}
	rCopy := r
	m.routines = append(m.routines, &rCopy)
	return &mongo.InsertOneResult{InsertedID: r.ID}, nil
}
func (m *memRoutineRepo) GetRoutines() ([]*models.Routine, error) { return m.routines, nil }
func (m *memRoutineRepo) GetRoutinesByUserID(uid string) ([]*models.Routine, error) {
	var out []*models.Routine
	for _, r := range m.routines {
		if !r.IsTemplate && r.CreatorUserID.Hex() == uid {
			out = append(out, r)
		}
	}
	return out, nil
}
func (m *memRoutineRepo) GetTemplateRoutines() ([]*models.Routine, error) {
	var out []*models.Routine
	for _, r := range m.routines {
		if r.IsTemplate {
			out = append(out, r)
		}
	}
	return out, nil
}
func (m *memRoutineRepo) GetRoutineByID(id string) (*models.Routine, error) {
	for _, r := range m.routines {
		if r.ID.Hex() == id {
			return r, nil
		}
	}
	return nil, nil
}
func (m *memRoutineRepo) PutRoutine(r models.Routine) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *memRoutineRepo) DeleteRoutine(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *memRoutineRepo) AddExerciseRutine(e models.ExcerciseInRoutine, id primitive.ObjectID) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
}
func (m *memRoutineRepo) UpdateExerciseInRoutine(r, e primitive.ObjectID, mod models.ExcerciseInRoutine) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
}
func (m *memRoutineRepo) DeleteExerciseToRutine(r, e primitive.ObjectID) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{MatchedCount: 1, ModifiedCount: 1}, nil
}
func (m *memRoutineRepo) ExistByRutineName(n string) (bool, error) { return false, nil }
func (m *memRoutineRepo) ExistByRoutineNameForUser(n string, creator primitive.ObjectID, tpl bool) (bool, error) {
	for _, r := range m.routines {
		if r.IsTemplate == tpl && (tpl || r.CreatorUserID == creator) && strings.EqualFold(r.Name, n) {
			return true, nil
		}
	}
	return false, nil
}
func (m *memRoutineRepo) AggregateTopUsedExercises() ([]*dto.TopUsedExcerciseDTO, error) {
	return []*dto.TopUsedExcerciseDTO{}, nil
}

type memWorkoutRepo struct {
	workouts []models.Workout
}

func (m *memWorkoutRepo) PostWorkout(w models.Workout) (*mongo.InsertOneResult, error) {
	if w.ID.IsZero() {
		w.ID = primitive.NewObjectID()
	}
	m.workouts = append(m.workouts, w)
	return &mongo.InsertOneResult{InsertedID: w.ID}, nil
}
func (m *memWorkoutRepo) GetWorkouts() ([]models.Workout, error) { return m.workouts, nil }
func (m *memWorkoutRepo) GetWorkoutByID(id string) (models.Workout, error) {
	for _, w := range m.workouts {
		if w.ID.Hex() == id {
			return w, nil
		}
	}
	return models.Workout{}, nil
}
func (m *memWorkoutRepo) GetWorkoutsByUserID(uid string) ([]models.Workout, error) {
	var out []models.Workout
	for _, w := range m.workouts {
		if w.UserID.Hex() == uid {
			out = append(out, w)
		}
	}
	return out, nil
}
func (m *memWorkoutRepo) PutWorkout(w models.Workout) (*mongo.UpdateResult, error) {
	return &mongo.UpdateResult{ModifiedCount: 1}, nil
}
func (m *memWorkoutRepo) DeleteWorkout(id string) (*mongo.DeleteResult, error) {
	return &mongo.DeleteResult{DeletedCount: 1}, nil
}
func (m *memWorkoutRepo) AggregateUserWorkoutStats(uid string) (*dto.WorkoutStatsDTO, error) {
	return &dto.WorkoutStatsDTO{}, nil
}

func TestProgressiveOverloadPrefillTableDriven(t *testing.T) {
	uid := primitive.NewObjectID()
	exID := primitive.NewObjectID()
	rID := primitive.NewObjectID()

	uRepo := &memUserRepo{users: []models.User{{ID: uid, Name: "Mateo", Email: "m@test.com", Role: models.Client}}}
	eRepo := &memExRepo{items: []models.Excercise{{
		ID: exID, Name: "Sentadilla Libre", Category: models.Strength, MainMuscleGroup: "Piernas",
	}}}
	// Rutina objetivo: 2 series x 8 repeticiones con 80 kg base
	rRepo := &memRoutineRepo{routines: []*models.Routine{{
		ID: rID, Name: "Piernas Fuerza", CreatorUserID: uid,
		ExcerciseList: []models.ExcerciseInRoutine{{
			ExcerciseID: exID, Series: 2, Repetitions: 8, Weight: "80", RestSeconds: 120,
		}},
	}}}

	makeWorkout := func(daysAgo int, sets []models.WorkoutSet) models.Workout {
		return models.Workout{
			ID:        primitive.NewObjectID(),
			UserID:    uid,
			RoutineID: rID,
			Date:      time.Now().AddDate(0, 0, -daysAgo),
			Exercises: []models.WorkoutExercise{{ExcerciseID: exID, ExcerciseName: "Sentadilla Libre", Sets: sets}},
		}
	}

	cases := []struct {
		name            string
		history         []models.Workout
		wantSuggestUp   bool
		wantSuggestedKg float64
		wantPrefillKg   float64
	}{
		{
			name: "2 sesiones seguidas cumpliendo series y reps dispara sugerencia +2.5 kg",
			history: []models.Workout{
				makeWorkout(5, []models.WorkoutSet{{SetNumber: 1, Repetitions: 8, Weight: 80}, {SetNumber: 2, Repetitions: 8, Weight: 80}}),
				makeWorkout(2, []models.WorkoutSet{{SetNumber: 1, Repetitions: 9, Weight: 85}, {SetNumber: 2, Repetitions: 8, Weight: 85}}),
			},
			wantSuggestUp:   true,
			wantSuggestedKg: 87.5,
			wantPrefillKg:   85.0,
		},
		{
			name: "falló 1 repetición en la última sesión -> mantiene peso sin sugerir subida",
			history: []models.Workout{
				makeWorkout(5, []models.WorkoutSet{{SetNumber: 1, Repetitions: 8, Weight: 85}, {SetNumber: 2, Repetitions: 8, Weight: 85}}),
				makeWorkout(2, []models.WorkoutSet{{SetNumber: 1, Repetitions: 8, Weight: 85}, {SetNumber: 2, Repetitions: 7, Weight: 85}}),
			},
			wantSuggestUp:   false,
			wantSuggestedKg: 85.0,
			wantPrefillKg:   85.0,
		},
		{
			name: "solo 1 sesión previa -> precarga último peso pero aún no sugiere subida",
			history: []models.Workout{
				makeWorkout(2, []models.WorkoutSet{{SetNumber: 1, Repetitions: 10, Weight: 82.5}, {SetNumber: 2, Repetitions: 10, Weight: 82.5}}),
			},
			wantSuggestUp:   false,
			wantSuggestedKg: 82.5,
			wantPrefillKg:   82.5,
		},
		{
			name:            "sin historial previo -> precarga peso planificado de la rutina",
			history:         nil,
			wantSuggestUp:   false,
			wantSuggestedKg: 80.0,
			wantPrefillKg:   80.0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			wRepo := &memWorkoutRepo{workouts: tc.history}
			wSvc := NewWorkoutService(wRepo, rRepo, uRepo, eRepo)

			prefill, err := wSvc.GetWorkoutPrefill(rID.Hex(), uid.Hex())
			if err != nil || len(prefill.Exercises) != 1 {
				t.Fatalf("GetWorkoutPrefill falló: err=%v len=%d", err, len(prefill.Exercises))
			}

			got := prefill.Exercises[0]
			if got.SuggestIncreaseWeight != tc.wantSuggestUp {
				t.Fatalf("SuggestIncreaseWeight = %v, esperaba %v", got.SuggestIncreaseWeight, tc.wantSuggestUp)
			}
			if got.SuggestedWeight != tc.wantSuggestedKg {
				t.Fatalf("SuggestedWeight = %.1f, esperaba %.1f", got.SuggestedWeight, tc.wantSuggestedKg)
			}
			if len(got.PrefilledSets) == 0 || got.PrefilledSets[0].Weight != tc.wantPrefillKg {
				t.Fatalf("PrefilledSets[0].Weight = %.1f, esperaba %.1f", got.PrefilledSets[0].Weight, tc.wantPrefillKg)
			}
		})
	}
}

func TestCloneTemplateAutoNumberingOnCollision(t *testing.T) {
	uid := primitive.NewObjectID()
	tplID := primitive.NewObjectID()

	rRepo := &memRoutineRepo{routines: []*models.Routine{{
		ID: tplID, Name: "Full Body Base", IsTemplate: true,
		Description: "Plantilla inicial",
	}}}
	rSvc := NewRoutineService(rRepo, &memExRepo{}, &memUserRepo{})

	first, err := rSvc.CloneTemplate(tplID.Hex(), uid.Hex(), "")
	if err != nil || first.Name != "Full Body Base" || first.IsTemplate {
		t.Fatalf("1er clon inesperado: %+v, err=%v", first, err)
	}

	second, err := rSvc.CloneTemplate(tplID.Hex(), uid.Hex(), "")
	if err != nil || second.Name != "Full Body Base (2)" {
		t.Fatalf("2do clon debía renombrarse a 'Full Body Base (2)', obtuvo %q (err=%v)", second.Name, err)
	}
}

func TestExerciseRecommenderPrioritizesUserProfile(t *testing.T) {
	uid := primitive.NewObjectID()
	uRepo := &memUserRepo{users: []models.User{{
		ID: uid, Experience: models.Beginner, Objetive: models.LoseWeight, Role: models.Client,
	}}}
	eRepo := &memExRepo{items: []models.Excercise{
		{ID: primitive.NewObjectID(), Name: "Dominadas Lastradas", Category: models.Strength, DifficultLevel: "advanced"},
		{ID: primitive.NewObjectID(), Name: "Caminata Inclinada Cardio", Category: models.Cardio, DifficultLevel: "beginner"},
	}}

	exSvc := NewExcerciseService(eRepo, uRepo)
	recs, err := exSvc.GetRecommendedForUser(uid.Hex())
	if err != nil || len(recs) != 2 {
		t.Fatalf("GetRecommendedForUser falló: len=%d err=%v", len(recs), err)
	}
	if recs[0].Name != "Caminata Inclinada Cardio" || recs[0].MatchScore <= recs[1].MatchScore {
		t.Fatalf("recomendador no priorizó Cardio+Beginner para usuario principiante pérdida de peso: %+v", recs)
	}
}

func TestUserServiceValidationsAndBMI(t *testing.T) {
	uRepo := &memUserRepo{}
	uSvc := NewUserService(uRepo)

	validBirth := time.Now().AddDate(-25, 0, 0)
	futureBirth := time.Now().AddDate(1, 0, 0)

	created, err := uSvc.PostUser(&dto.UserRegisterDTO{
		Name:       "Camila",
		LastName:   "Test",
		UserName:   "cami_fit",
		Email:      "cami@test.com",
		Password:   "ClaveSegura123",
		BirthDate:  validBirth,
		Weight:     64,
		Height:     168,
		Experience: "beginner",
		Objetive:   "maintain",
	})
	if err != nil {
		t.Fatalf("registro válido falló: %v", err)
	}
	if created.BMICategory != "Saludable" || created.BMI <= 20 || created.BMI >= 25 {
		t.Fatalf("cálculo IMC inesperado: BMI=%.1f cat=%q", created.BMI, created.BMICategory)
	}

	errorCases := []struct {
		name  string
		input dto.UserRegisterDTO
	}{
		{
			name: "email duplicado",
			input: dto.UserRegisterDTO{
				UserName: "otro_user", Email: "CAMI@test.com", Password: "123456", BirthDate: validBirth,
			},
		},
		{
			name: "user_name duplicado",
			input: dto.UserRegisterDTO{
				UserName: "cami_fit", Email: "nuevo@test.com", Password: "123456", BirthDate: validBirth,
			},
		},
		{
			name: "peso negativo",
			input: dto.UserRegisterDTO{
				UserName: "peso_mal", Email: "peso@test.com", Password: "123456", BirthDate: validBirth, Weight: -10,
			},
		},
		{
			name: "fecha de nacimiento futura",
			input: dto.UserRegisterDTO{
				UserName: "futuro_user", Email: "futuro@test.com", Password: "123456", BirthDate: futureBirth,
			},
		},
	}

	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := uSvc.PostUser(&tc.input); err == nil {
				t.Fatalf("esperaba error de validación para %s", tc.name)
			}
		})
	}

	// Registrar nuevo pesaje corporal actualiza historial e IMC
	afterWeight, err := uSvc.AddWeightEntry(created.ID, &dto.WeightEntryRequestDTO{
		Weight: 65.5,
		Note:   "Semana 2",
	})
	if err != nil || afterWeight.Weight != 65.5 || len(afterWeight.WeightHistory) < 2 {
		t.Fatalf("AddWeightEntry inesperado: weight=%v histLen=%d err=%v", afterWeight.Weight, len(afterWeight.WeightHistory), err)
	}
}
