package repositories

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// EnsureIndexes declara de forma idempotente todos los índices necesarios para consultas
// rápidas en MongoDB Atlas M0 y limpieza automática (TTL) de sesiones antiguas.
func EnsureIndexes(db DB) error {
	if db == nil || db.GetClient() == nil {
		return fmt.Errorf("cliente MongoDB no disponible para crear índices")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	database := db.GetClient().Database(DatabaseName)

	// 1. Users: login instantáneo por email, unicidad de email/user_name y segmentación por rol
	usersIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("idx_users_email_unique"),
		},
		{
			Keys:    bson.D{{Key: "user_name", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("idx_users_username_unique"),
		},
		{
			Keys:    bson.D{{Key: "role", Value: 1}},
			Options: options.Index().SetName("idx_users_role"),
		},
	}
	if _, err := database.Collection("users").Indexes().CreateMany(ctx, usersIndexes); err != nil {
		return fmt.Errorf("índices users: %w", err)
	}

	// 2. Excercises: unicidad por nombre y filtros combinados del catálogo/recomendador
	exerciseIndexes := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "name", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("idx_exercises_name_unique"),
		},
		{
			Keys: bson.D{
				{Key: "category", Value: 1},
				{Key: "difficult_level", Value: 1},
				{Key: "main_muscle_group", Value: 1},
			},
			Options: options.Index().SetName("idx_exercises_catalog_filters"),
		},
	}
	if _, err := database.Collection("excercises").Indexes().CreateMany(ctx, exerciseIndexes); err != nil {
		return fmt.Errorf("índices excercises: %w", err)
	}

	// 3. Routines: búsqueda de rutinas personales por usuario y listado de plantillas oficiales
	routineIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "creator_user_id", Value: 1},
				{Key: "is_template", Value: 1},
			},
			Options: options.Index().SetName("idx_routines_creator_template"),
		},
		{
			Keys:    bson.D{{Key: "is_template", Value: 1}},
			Options: options.Index().SetName("idx_routines_is_template"),
		},
	}
	if _, err := database.Collection("routines").Indexes().CreateMany(ctx, routineIndexes); err != nil {
		return fmt.Errorf("índices routines: %w", err)
	}

	// 4. Workouts: historial ordenado por usuario/fecha descendente y cruce por rutina
	workoutIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "date_and_hours", Value: -1},
			},
			Options: options.Index().SetName("idx_workouts_user_date_desc"),
		},
		{
			Keys:    bson.D{{Key: "routine_id", Value: 1}},
			Options: options.Index().SetName("idx_workouts_routine_id"),
		},
	}
	if _, err := database.Collection("workouts").Indexes().CreateMany(ctx, workoutIndexes); err != nil {
		return fmt.Errorf("índices workouts: %w", err)
	}

	// 5. Sessions: validación rápida de sesiones activas + TTL Index (purga automática 30 días post-expiración
	// para cuidar los 512 MB de Atlas M0 conservando la ventana de 30 días de MAU y horarios pico)
	ttlThirtyDays := int32(30 * 24 * 60 * 60)
	sessionIndexes := []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "user_id", Value: 1},
				{Key: "estatus", Value: 1},
				{Key: "expires", Value: -1},
			},
			Options: options.Index().SetName("idx_sessions_user_active"),
		},
		{
			Keys:    bson.D{{Key: "expires", Value: 1}},
			Options: options.Index().SetExpireAfterSeconds(ttlThirtyDays).SetName("idx_sessions_expires_ttl_30d"),
		},
	}
	if _, err := database.Collection("sessions").Indexes().CreateMany(ctx, sessionIndexes); err != nil {
		return fmt.Errorf("índices sessions: %w", err)
	}

	return nil
}
