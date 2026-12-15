package repositories

import (
	"AppFitness/dto"
	"AppFitness/models"
	"AppFitness/utils"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type WorkoutRepositoryInterface interface {
	PostWorkout(workout models.Workout) (*mongo.InsertOneResult, error)
	GetWorkouts() ([]models.Workout, error)
	GetWorkoutByID(id string) (models.Workout, error)
	GetWorkoutsByUserID(userID string) ([]models.Workout, error)
	PutWorkout(workout models.Workout) (*mongo.UpdateResult, error)
	DeleteWorkout(id string) (*mongo.DeleteResult, error)
	AggregateUserWorkoutStats(userID string) (*dto.WorkoutStatsDTO, error)
}

type WorkoutRepository struct {
	db DB
}

func NewWorkoutRepository(db DB) *WorkoutRepository {
	return &WorkoutRepository{
		db: db,
	}
}

func (repository WorkoutRepository) PostWorkout(workout models.Workout) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	result, err := collection.InsertOne(context.TODO(), workout)
	if err != nil {
		return result, fmt.Errorf("error al insertar el workout en WorkoutRepository.PostWorkout(): %v", err)
	}
	return result, nil
}

func (repository WorkoutRepository) GetWorkouts() ([]models.Workout, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	opts := options.Find().SetSort(bson.D{{Key: "date_and_hours", Value: -1}})

	cursor, err := collection.Find(context.TODO(), bson.M{}, opts)
	if err != nil {
		return nil, fmt.Errorf("error al consultar workouts: %w", err)
	}
	defer cursor.Close(context.TODO())

	var workouts []models.Workout
	for cursor.Next(context.Background()) {
		var workout models.Workout
		if err := cursor.Decode(&workout); err != nil {
			return nil, fmt.Errorf("error al decodificar el workout en WorkoutRepository.GetWorkouts(): %v", err)
		}
		workouts = append(workouts, workout)
	}
	return workouts, cursor.Err()
}

func (repository WorkoutRepository) GetWorkoutByID(id string) (models.Workout, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	objectID, err := utils.GetObjectIDFromStringID(id)
	if err != nil {
		return models.Workout{}, err
	}
	filter := bson.M{"_id": objectID}

	result := collection.FindOne(context.TODO(), filter)

	var workout models.Workout
	err = result.Decode(&workout)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return models.Workout{}, nil
		}
		return models.Workout{}, fmt.Errorf("error al obtener el workout en WorkoutRepository.GetWorkoutByID(): %v", err)
	}
	return workout, nil
}

func (repository WorkoutRepository) PutWorkout(workout models.Workout) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	filter := bson.M{"_id": workout.ID}
	entity := bson.M{"$set": workout}

	result, err := collection.UpdateOne(context.TODO(), filter, entity)
	if err != nil {
		return result, fmt.Errorf("error al actualizar el workout en WorkoutRepository.PutWorkout(): %v", err)
	}
	return result, nil
}

func (repository WorkoutRepository) DeleteWorkout(id string) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	objectID, err := utils.GetObjectIDFromStringID(id)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"_id": objectID}
	result, err := collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return result, fmt.Errorf("error al eliminar el workout en WorkoutRepository.DeleteWorkout(): %v", err)
	}
	return result, nil
}

func (repository WorkoutRepository) GetWorkoutsByUserID(userID string) ([]models.Workout, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	userObjectID, err := utils.GetObjectIDFromStringID(userID)
	if err != nil {
		return nil, err
	}
	// Aprovecha directamente el índice compuesto { user_id: 1, date_and_hours: -1 }
	filter := bson.M{"user_id": userObjectID}
	opts := options.Find().SetSort(bson.D{{Key: "date_and_hours", Value: -1}})

	result, err := collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, fmt.Errorf("error al ejecutar la consulta Find() en WorkoutRepository.GetWorkoutsByUserID(): %v", err)
	}
	defer result.Close(context.TODO())

	var workouts []models.Workout
	for result.Next(context.Background()) {
		var workout models.Workout
		if err := result.Decode(&workout); err != nil {
			return nil, fmt.Errorf("error al decodificar el workout en WorkoutRepository.GetWorkoutsByUserID(): %v", err)
		}
		workouts = append(workouts, workout)
	}
	return workouts, result.Err()
}

// AggregateUserWorkoutStats ejecuta un único pipeline $facet en MongoDB para calcular totales,
// frecuencia semanal, rutinas más usadas y progreso mensual sin transferir documentos completos a RAM.
func (repository WorkoutRepository) AggregateUserWorkoutStats(userID string) (*dto.WorkoutStatsDTO, error) {
	userObjectID, err := utils.GetObjectIDFromStringID(userID)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := repository.db.GetClient().Database(DatabaseName).Collection("workouts")
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{{Key: "user_id", Value: userObjectID}}}},
		{{Key: "$facet", Value: bson.D{
			{Key: "summary", Value: mongo.Pipeline{
				{{Key: "$group", Value: bson.D{
					{Key: "_id", Value: nil},
					{Key: "total_workouts", Value: bson.D{{Key: "$sum", Value: 1}}},
					{Key: "first_date", Value: bson.D{{Key: "$min", Value: "$date_and_hours"}}},
					{Key: "last_date", Value: bson.D{{Key: "$max", Value: "$date_and_hours"}}},
				}}},
			}},
			{Key: "routines", Value: mongo.Pipeline{
				{{Key: "$group", Value: bson.D{
					{Key: "_id", Value: "$routine_name"},
					{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
				}}},
				{{Key: "$sort", Value: bson.D{
					{Key: "count", Value: -1},
					{Key: "_id", Value: 1},
				}}},
			}},
			{Key: "monthly", Value: mongo.Pipeline{
				{{Key: "$group", Value: bson.D{
					{Key: "_id", Value: bson.D{
						{Key: "$dateToString", Value: bson.D{
							{Key: "format", Value: "%Y-%m"},
							{Key: "date", Value: "$date_and_hours"},
						}},
					}},
					{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
				}}},
				{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
			}},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("error en pipeline AggregateUserWorkoutStats: %w", err)
	}
	defer cursor.Close(ctx)

	stats := &dto.WorkoutStatsDTO{
		TotalWorkouts:    0,
		WeeklyFrequency:  0.0,
		MostUsedRoutines: []dto.RoutineUsageDTO{},
		ProgressOverTime: []dto.ProgressPointDTO{},
	}

	type facetResult struct {
		Summary []struct {
			TotalWorkouts int       `bson:"total_workouts"`
			FirstDate     time.Time `bson:"first_date"`
			LastDate      time.Time `bson:"last_date"`
		} `bson:"summary"`
		Routines []struct {
			RoutineName string `bson:"_id"`
			Count       int    `bson:"count"`
		} `bson:"routines"`
		Monthly []struct {
			Month string `bson:"_id"`
			Count int    `bson:"count"`
		} `bson:"monthly"`
	}

	if cursor.Next(ctx) {
		var res facetResult
		if err := cursor.Decode(&res); err != nil {
			return nil, fmt.Errorf("error decodificando AggregateUserWorkoutStats: %w", err)
		}
		if len(res.Summary) > 0 {
			sum := res.Summary[0]
			stats.TotalWorkouts = sum.TotalWorkouts
			if sum.TotalWorkouts == 1 {
				stats.WeeklyFrequency = 1.0
			} else if sum.TotalWorkouts > 1 {
				dayDiff := sum.LastDate.Sub(sum.FirstDate).Hours() / 24.0
				if dayDiff < 1 {
					stats.WeeklyFrequency = float64(sum.TotalWorkouts)
				} else {
					stats.WeeklyFrequency = math.Round((float64(sum.TotalWorkouts)/(dayDiff/7.0))*10) / 10
				}
			}
		}
		for _, r := range res.Routines {
			stats.MostUsedRoutines = append(stats.MostUsedRoutines, dto.RoutineUsageDTO{
				RoutineName: r.RoutineName,
				Count:       r.Count,
			})
		}
		for _, m := range res.Monthly {
			stats.ProgressOverTime = append(stats.ProgressOverTime, dto.ProgressPointDTO{
				Date:  m.Month,
				Count: m.Count,
			})
		}
	}

	return stats, cursor.Err()
}
