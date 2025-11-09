package db

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type DBI interface {
	Connect() (*mongo.Client, error)
	Disconnect() error
	GetCollection(string) *mongo.Collection
}

type databaseConfig struct {
	cs     string
	db     string
	client *mongo.Client
}

func NewDB(cs, db string) DBI {
	return &databaseConfig{cs: cs, db: db}
}

func (dbc *databaseConfig) Connect() (*mongo.Client, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(dbc.cs).SetServerAPIOptions(serverAPI)

	// Create a new client and connect to the server
	client, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		return nil, fmt.Errorf("connection error: %v", err.Error())
	}

	// Send a ping to confirm a successful connection
	if err := client.Ping(context.Background(), readpref.Primary()); err != nil {
		return nil, fmt.Errorf("ping error: %v", err.Error())
	}

	// Verify to databse exists
	if client.Database(dbc.db) == nil {
		return nil, fmt.Errorf("database does not exist")
	}

	dbc.client = client
	return client, nil
}

func (dbc *databaseConfig) Disconnect() error {
	if dbc.client == nil {
		return fmt.Errorf("no client to disconnect")
	}

	if err := dbc.client.Disconnect(context.Background()); err != nil {
		return fmt.Errorf("disconnect error: %v", err.Error())
	}

	return nil
}

func (dbc *databaseConfig) GetCollection(collectionName string) *mongo.Collection {
	return dbc.client.Database(dbc.db).Collection(collectionName)
}
