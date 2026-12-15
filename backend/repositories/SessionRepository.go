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
)

type SessionRepositoryInterface interface {
	PostSession(models.Session) (*mongo.InsertOneResult, error)
	GetSessions() ([]models.Session, error)
	GetSessionByID(id string) (models.Session, error)
	PutSession(session models.Session) (*mongo.UpdateResult, error)
	DeleteSession(id string) (*mongo.DeleteResult, error)
	IsUserActive(userID string) (bool, error)
	GetActiveUserIDs() (map[string]bool, error)
}

type SessionRepository struct {
	db DB
}

func NewSessionRepository(db DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (repository SessionRepository) PostSession(session models.Session) (*mongo.InsertOneResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	result, err := collection.InsertOne(context.TODO(), session)
	if err != nil {
		return result, fmt.Errorf("error al insertar la session en SessionRepository.PostSession(): %v", err)
	}
	return result, nil
}

func (repository SessionRepository) GetSessions() ([]models.Session, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, fmt.Errorf("error al consultar sessions: %w", err)
	}
	defer cursor.Close(context.TODO())

	var sessions []models.Session
	for cursor.Next(context.Background()) {
		var session models.Session
		if err := cursor.Decode(&session); err != nil {
			return nil, fmt.Errorf("error al decodificar la session en SessionRepository.GetSessions(): %v", err)
		}
		sessions = append(sessions, session)
	}
	return sessions, cursor.Err()
}

func (repository SessionRepository) GetSessionByID(id string) (models.Session, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	objectID, err := utils.GetObjectIDFromStringID(id)
	if err != nil {
		return models.Session{}, err
	}
	filter := bson.M{"_id": objectID}

	result := collection.FindOne(context.TODO(), filter)
	var session models.Session
	if err = result.Decode(&session); err != nil {
		return models.Session{}, fmt.Errorf("error al obtener la session en SessionRepository.GetSessionByID(): %v", err)
	}
	return session, nil
}

func (repository SessionRepository) PutSession(session models.Session) (*mongo.UpdateResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	objectID, err := utils.GetObjectIDFromStringID(session.ID.Hex())
	if err != nil {
		return nil, err
	}
	filtro := bson.M{"_id": objectID}
	entity := bson.M{"$set": session}
	result, err := collection.UpdateOne(context.TODO(), filtro, entity)
	if err != nil {
		return result, fmt.Errorf("error al obtener la session SessionRepository.PutSession(): %v", err)
	}
	return result, nil
}

func (repository SessionRepository) DeleteSession(id string) (*mongo.DeleteResult, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	objectID, err := utils.GetObjectIDFromStringID(id)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"_id": objectID}

	result, err := collection.DeleteOne(context.TODO(), filter)
	if err != nil {
		return result, fmt.Errorf("error al eliminar la session en SessionRepository.DeleteSession(): %v", err)
	}
	return result, nil
}

func (repository SessionRepository) IsUserActive(userID string) (bool, error) {
	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	objectID, err := utils.GetObjectIDFromStringID(userID)
	if err != nil {
		return false, err
	}

	filter := bson.M{
		"user_id": objectID,
		"estatus": true,
		"expires": bson.M{"$gt": time.Now()},
	}

	count, err := collection.CountDocuments(context.TODO(), filter)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// GetActiveUserIDs obtiene en 1 solo Aggregation Pipeline todos los usuarios con sesión activa
// vigente, eliminando las N+1 consultas al listar usuarios en el panel de administración.
func (repository SessionRepository) GetActiveUserIDs() (map[string]bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	collection := repository.db.GetClient().Database(DatabaseName).Collection("sessions")
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.D{
			{Key: "estatus", Value: true},
			{Key: "expires", Value: bson.D{{Key: "$gt", Value: time.Now()}}},
		}}},
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$user_id"},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("error en pipeline GetActiveUserIDs: %w", err)
	}
	defer cursor.Close(ctx)

	active := make(map[string]bool)
	type activeDoc struct {
		ID primitive.ObjectID `bson:"_id"`
	}
	for cursor.Next(ctx) {
		var row activeDoc
		if err := cursor.Decode(&row); err == nil && !row.ID.IsZero() {
			active[row.ID.Hex()] = true
		}
	}
	return active, cursor.Err()
}
