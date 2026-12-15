package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
)

// DatabaseName se inicializa desde la configuración (MONGODB_DB) al conectar MongoDB.
var DatabaseName = "Gymmy"

type DB interface {
	Connect() error
	Disconnect() error
	Ping(ctx context.Context) error
	GetClient() *mongo.Client
}
