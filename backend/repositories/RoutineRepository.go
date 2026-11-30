package repositories

import (
	"AppFitness/models"
	"AppFitness/utils"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type RoutineRepositoryInterface interface {
	PostRoutine(models.Routine) (*mongo.InsertOneResult, error)
	GetRoutines() ([]*models.Routine, error)
	GetRoutinesByUserID(userID string) ([]*models.Routine, error)
	GetTemplateRoutines() ([]*models.Routine, error)
	GetRoutineByID(id string) (*models.Routine, error)
	PutRoutine(routine models.Routine) (*mongo.UpdateResult, error)
	DeleteRoutine(id string) (*mongo.DeleteResult, error)
	AddExerciseRutine(exercise models.ExcerciseInRoutine, idRutine primitive.ObjectID) (*mongo.UpdateResult, error)
	UpdateExerciseInRoutine(idRutine primitive.ObjectID, idExercise primitive.ObjectID, exerciseMod models.ExcerciseInRoutine) (*mongo.UpdateResult, error)
	DeleteExerciseToRutine(rutineID primitive.ObjectID, exerciseID primitive.ObjectID) (*mongo.UpdateResult, error)
	ExistByRutineName(rutineName string) (bool, error)
	ExistByRoutineNameForUser(rutineName string, creatorID primitive.ObjectID, isTemplate bool) (bool, error)
}

type RoutineRepository struct {
	db DB
}

func NewRoutineRepository(db DB) *RoutineRepository {
	return &RoutineRepository{
		db: db,
	}
}

func (repository RoutineRepository) PostRoutine(routine models.Routine) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	result, err := collection.InsertOne(context.TODO(), routine)
	if err != nil {
		return result, fmt.Errorf("error al insertar la rutina en RoutineRepository.PostRoutine(): %v", err)
	}
	return result, nil
}

func (repository RoutineRepository) GetRoutines() ([]*models.Routine, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	filter := bson.M{}

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, fmt.Errorf("error en Find() RoutineRepository.GetRoutines(): %v", err)
	}
	defer cursor.Close(context.TODO())

	var routines []*models.Routine
	for cursor.Next(context.Background()) {
		var routine *models.Routine
		err := cursor.Decode(&routine)
		if err != nil {
			return nil, fmt.Errorf("error al decodificar la rutina en RoutineRepository.GetRoutines(): %v", err)
		}
		routines = append(routines, routine)
	}
	return routines, err
}

func (repository RoutineRepository) GetRoutinesByUserID(userID string) ([]*models.Routine, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	objID, err := utils.GetObjectIDFromStringID(userID)
	if err != nil {
		return nil, fmt.Errorf("ID de usuario inválido: %w", err)
	}

	filter := bson.M{
		"creator_user_id": objID,
		"is_template":     bson.M{"$ne": true},
	}

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, fmt.Errorf("error en Find() RoutineRepository.GetRoutinesByUserID(): %v", err)
	}
	defer cursor.Close(context.TODO())

	var routines []*models.Routine
	for cursor.Next(context.Background()) {
		var routine models.Routine
		if err := cursor.Decode(&routine); err != nil {
			return nil, fmt.Errorf("error al decodificar rutina: %v", err)
		}
		rCopy := routine
		routines = append(routines, &rCopy)
	}
	return routines, nil
}

func (repository RoutineRepository) GetTemplateRoutines() ([]*models.Routine, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	filter := bson.M{"is_template": true}

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, fmt.Errorf("error en Find() RoutineRepository.GetTemplateRoutines(): %v", err)
	}
	defer cursor.Close(context.TODO())

	var routines []*models.Routine
	for cursor.Next(context.Background()) {
		var routine models.Routine
		if err := cursor.Decode(&routine); err != nil {
			return nil, fmt.Errorf("error al decodificar plantilla: %v", err)
		}
		rCopy := routine
		routines = append(routines, &rCopy)
	}
	return routines, nil
}

func (repository RoutineRepository) GetRoutineByID(id string) (*models.Routine, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	objID, err := utils.GetObjectIDFromStringID(id)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"_id": objID}

	result := collection.FindOne(context.TODO(), filter)

	var routine *models.Routine
	err = result.Decode(&routine)
	if err != nil {
		return nil, fmt.Errorf("error al obtener la rutina en RoutineRepository.GetRoutineByID(): %v", err)
	}
	return routine, nil
}

func (repository RoutineRepository) PutRoutine(routine models.Routine) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	filter := bson.M{"_id": routine.ID}
	entity := bson.M{"$set": routine}
	result, err := collection.UpdateOne(context.TODO(), filter, entity)
	if err != nil {
		return result, fmt.Errorf("error al actualizar la rutina en RoutineRepository.PutRoutine(): %v", err)
	}
	return result, nil
}

func (repository RoutineRepository) DeleteRoutine(id string) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")
	objectID, err := utils.GetObjectIDFromStringID(id)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"_id": objectID}
	result, err := collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return result, fmt.Errorf("error al eliminar la rutina en RoutineRepository.DeleteRoutine(): %v", err)
	}
	return result, nil
}

func (repository RoutineRepository) AddExerciseRutine(exercise models.ExcerciseInRoutine, idRutine primitive.ObjectID) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")

	update := bson.M{
		"$push": bson.M{
			"exercise_list": exercise,
		},
		"$set": bson.M{
			"edition_date": time.Now(),
		},
	}

	result, err := collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": idRutine},
		update,
	)

	if err != nil {
		return nil, fmt.Errorf("error al agregar ejercicio a la rutina: %v", err)
	}

	if result.MatchedCount == 0 {
		return nil, fmt.Errorf("no se encontró ninguna rutina con el ID especificado")
	}

	return result, nil
}

func (repository RoutineRepository) UpdateExerciseInRoutine(idRutine primitive.ObjectID, idExercise primitive.ObjectID, exerciseMod models.ExcerciseInRoutine) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")

	set := bson.M{}
	if exerciseMod.Series > 0 {
		set["exercise_list.$[e].series"] = exerciseMod.Series
	}
	if exerciseMod.Repetitions > 0 {
		set["exercise_list.$[e].repetitions"] = exerciseMod.Repetitions
	}
	if exerciseMod.RestSeconds > 0 {
		set["exercise_list.$[e].rest_seconds"] = exerciseMod.RestSeconds
	}
	set["exercise_list.$[e].weight"] = exerciseMod.Weight
	if len(set) == 0 {
		return nil, fmt.Errorf("no se enviaron campos para actualizar")
	}
	opts := options.Update().SetArrayFilters(options.ArrayFilters{
		Filters: []interface{}{bson.M{"e.excercise_id": idExercise}},
	})

	res, err := collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": idRutine},
		bson.M{"$set": set},
		opts,
	)
	if err != nil {
		return nil, fmt.Errorf("error al actualizar ejercicio en rutina: %v", err)
	}
	if res.MatchedCount == 0 {
		return nil, fmt.Errorf("no se encontró la rutina")
	}
	if res.ModifiedCount == 0 {
		return nil, fmt.Errorf("no se encontró el ejercicio dentro de la rutina")
	}
	return res, nil
}

func (repository RoutineRepository) DeleteExerciseToRutine(rutineID primitive.ObjectID, exerciseID primitive.ObjectID) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("routines")

	update := bson.M{
		"$pull": bson.M{
			"exercise_list": bson.M{
				"excercise_id": exerciseID,
			},
		},
	}
	result, err := collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": rutineID},
		update,
	)
	if err != nil {
		return nil, fmt.Errorf("error al eliminar ejercicio de la rutina: %v", err)
	}

	if result.MatchedCount == 0 {
		return nil, fmt.Errorf("no se encontró la rutina especificada")
	}

	if result.ModifiedCount == 0 {
		return nil, fmt.Errorf("no se encontró el ejercicio dentro de la rutina")
	}

	return result, nil
}

func (r RoutineRepository) ExistByRutineName(rutineName string) (bool, error) {
	collection := r.db.GetClient().Database(DatabaseName).Collection("routines")
	filter := bson.M{"name": rutineName}

	count, err := collection.CountDocuments(context.TODO(), filter)
	if err != nil {
		return false, fmt.Errorf("error al verificar nombre de rutina: %w", err)
	}

	return count > 0, err
}

func (r RoutineRepository) ExistByRoutineNameForUser(rutineName string, creatorID primitive.ObjectID, isTemplate bool) (bool, error) {
	collection := r.db.GetClient().Database(DatabaseName).Collection("routines")
	var filter bson.M
	if isTemplate {
		filter = bson.M{
			"name":        bson.M{"$regex": primitive.Regex{Pattern: "^" + rutineName + "$", Options: "i"}},
			"is_template": true,
		}
	} else {
		filter = bson.M{
			"name":            bson.M{"$regex": primitive.Regex{Pattern: "^" + rutineName + "$", Options: "i"}},
			"creator_user_id": creatorID,
			"is_template":     bson.M{"$ne": true},
		}
	}

	count, err := collection.CountDocuments(context.TODO(), filter)
	if err != nil {
		return false, fmt.Errorf("error al verificar nombre de rutina: %w", err)
	}
	return count > 0, nil
}
