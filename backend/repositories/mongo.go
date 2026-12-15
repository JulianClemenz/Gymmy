package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	Client *mongo.Client
	URI    string
}

func NewMongoDBWithConfig(uri string, dbName string) (*MongoDB, error) {
	if strings.TrimSpace(uri) == "" {
		uri = "mongodb://localhost:27019"
	}
	if strings.TrimSpace(dbName) != "" {
		DatabaseName = strings.TrimSpace(dbName)
	}
	instancia := &MongoDB{URI: uri}
	if err := instancia.Connect(); err != nil {
		return nil, err
	}
	return instancia, nil
}

func NewMongoDB() *MongoDB {
	instancia, _ := NewMongoDBWithConfig("mongodb://localhost:27019", DatabaseName)
	return instancia
}

func (mongoDB *MongoDB) GetClient() *mongo.Client {
	return mongoDB.Client
}

// Connect configura el pool optimizado para MongoDB Atlas M0 Free (límite controlado de conexiones y ServerAPI v1).
func (mongoDB *MongoDB) Connect() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	uri := mongoDB.URI
	if uri == "" {
		uri = "mongodb://localhost:27019"
	}

	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	clientOptions := options.Client().
		ApplyURI(uri).
		SetServerAPIOptions(serverAPI).
		SetMaxPoolSize(20).
		SetMinPoolSize(1).
		SetMaxConnIdleTime(2 * time.Minute).
		SetServerSelectionTimeout(8 * time.Second)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("error conectando a MongoDB: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return fmt.Errorf("no se pudo verificar ping con MongoDB: %w", err)
	}

	mongoDB.Client = client
	return nil
}

func (mongoDB *MongoDB) Ping(ctx context.Context) error {
	if mongoDB == nil || mongoDB.Client == nil {
		return fmt.Errorf("cliente MongoDB no inicializado")
	}
	return mongoDB.Client.Ping(ctx, nil)
}

func (mongoDB *MongoDB) Disconnect() error {
	if mongoDB == nil || mongoDB.Client == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return mongoDB.Client.Disconnect(ctx)
}
