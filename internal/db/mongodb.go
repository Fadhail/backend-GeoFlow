package db

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client
var DB *mongo.Database

// Init initializes MongoDB connection
func Init(ctx context.Context, mongoURI string) error {
	var err error
	Client, err = mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return fmt.Errorf("failed to create mongo client: %w", err)
	}

	// Test connection
	testCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err = Client.Ping(testCtx, nil)
	if err != nil {
		return fmt.Errorf("failed to ping mongodb: %w", err)
	}

	DB = Client.Database("map_tracker_db")

	// Create geospatial index
	collection := DB.Collection("tracking_data")
	indexModel := mongo.IndexModel{
		Keys: bson.D{bson.E{Key: "location", Value: "2dsphere"}},
	}
	_, err = collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	fmt.Println("Connected to MongoDB successfully")
	return nil
}

// Close closes MongoDB connection
func Close(ctx context.Context) error {
	if Client != nil {
		return Client.Disconnect(ctx)
	}
	return nil
}

// GetCollection returns a collection from database
func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}
