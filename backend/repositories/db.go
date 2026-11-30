package repositories

import (
	"go.mongodb.org/mongo-driver/mongo"
)

const DatabaseName = "Gymmy"

type DB interface {
	Connect() error
	Disconnect() error
	GetClient() *mongo.Client
}
