package dto

import (
	"AppFitness/models"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestBMICalculationCategoriesTableDriven(t *testing.T) {
	cases := []struct {
		name     string
		weightKg float32
		height   float32
		wantCat  string
	}{
		{"bajo peso", 50, 175, "Bajo peso"},
		{"saludable en centímetros", 72, 178, "Saludable"},
		{"saludable si envían altura en metros", 72, 1.78, "Saludable"},
		{"sobrepeso", 88, 175, "Sobrepeso"},
		{"obesidad", 105, 175, "Obesidad"},
		{"sin datos cuando peso es 0", 0, 175, "Sin datos"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := NewUserResponseDTO(models.User{
				ID:     primitive.NewObjectID(),
				Weight: tc.weightKg,
				Height: tc.height,
			})
			if resp.BMICategory != tc.wantCat {
				t.Fatalf("BMICategory(w=%v, h=%v) = %q, esperaba %q (BMI=%.1f)", tc.weightKg, tc.height, resp.BMICategory, tc.wantCat, resp.BMI)
			}
		})
	}
}

func TestComputeWorkoutVolume(t *testing.T) {
	vol := ComputeWorkoutVolume([]models.WorkoutExercise{
		{
			Sets: []models.WorkoutSet{
				{SetNumber: 1, Repetitions: 10, Weight: 60},   // 600
				{SetNumber: 2, Repetitions: 8, Weight: 65.5},  // 524
				{SetNumber: 3, Repetitions: 45, Weight: 0},    // isométrico 0 kg -> 0
			},
		},
	})
	if vol != 1124.0 {
		t.Fatalf("ComputeWorkoutVolume = %.1f, esperaba 1124.0", vol)
	}
}
