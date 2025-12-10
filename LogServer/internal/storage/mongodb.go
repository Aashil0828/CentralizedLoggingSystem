package storage

import (
	"LogServer/internal/config"
	"LogServer/internal/models"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDBStorage implements LogStorage interface using MongoDB
type MongoDBStorage struct {
	client        *mongo.Client
	database      *mongo.Database
	collection    *mongo.Collection
	configuration *config.DatabaseConfiguration
}

// NewMongoDBStorage creates a new MongoDB storage instance
func NewMongoDBStorage(configuration *config.DatabaseConfiguration) (*MongoDBStorage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(configuration.Timeout)*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(configuration.MongoURI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the database to verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(configuration.DatabaseName)
	collection := database.Collection(configuration.CollectionName)

	// Create indexes for better query performance
	err = createIndexes(ctx, collection)
	if err != nil {
		return nil, fmt.Errorf("failed to create indexes: %w", err)
	}

	fmt.Printf("Successfully connected to MongoDB: %s/%s\n",
		configuration.DatabaseName,
		configuration.CollectionName)

	return &MongoDBStorage{
		client:        client,
		database:      database,
		collection:    collection,
		configuration: configuration,
	}, nil
}

// createIndexes creates indexes on the logs collection
func createIndexes(ctx context.Context, collection *mongo.Collection) error {
	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "timestamp", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "service", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "level", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "username", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "is_blacklisted", Value: 1}},
		},
	}

	_, err := collection.Indexes().CreateMany(ctx, indexes)
	return err
}

// StoreLog stores a single log entry in MongoDB
func (storage *MongoDBStorage) StoreLog(ctx context.Context, log *models.Log) error {
	_, err := storage.collection.InsertOne(ctx, log)
	if err != nil {
		return fmt.Errorf("failed to insert log: %w", err)
	}
	return nil
}

// QueryLogs retrieves logs based on filters and options
func (storage *MongoDBStorage) QueryLogs(ctx context.Context, filter *models.LogQueryFilter, queryOptions *models.LogQueryOptions) ([]*models.Log, error) {
	// Build MongoDB filter
	mongoFilter := bson.M{}

	if filter.Service != "" {
		mongoFilter["service"] = filter.Service
	}

	if filter.Level != "" {
		mongoFilter["level"] = filter.Level
	}

	if filter.Username != "" {
		mongoFilter["username"] = filter.Username
	}

	if filter.IsBlacklisted != nil {
		mongoFilter["is_blacklisted"] = *filter.IsBlacklisted
	}

	// Build MongoDB options
	findOptions := options.Find()

	if queryOptions.Limit > 0 {
		findOptions.SetLimit(queryOptions.Limit)
	}

	if queryOptions.Skip > 0 {
		findOptions.SetSkip(queryOptions.Skip)
	}

	// Handle sorting
	if queryOptions.Sort != "" {
		sortOrder := 1 // ascending
		sortField := queryOptions.Sort

		// Check if sort field starts with '-' for descending order
		if len(sortField) > 0 && sortField[0] == '-' {
			sortOrder = -1
			sortField = sortField[1:]
		}

		findOptions.SetSort(bson.D{{Key: sortField, Value: sortOrder}})
	} else {
		// Default sort by timestamp descending
		findOptions.SetSort(bson.D{{Key: "timestamp", Value: -1}})
	}

	// Execute query
	cursor, err := storage.collection.Find(ctx, mongoFilter, findOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to query logs: %w", err)
	}
	defer cursor.Close(ctx)

	// Decode results
	var logs []*models.Log
	err = cursor.All(ctx, &logs)
	if err != nil {
		return nil, fmt.Errorf("failed to decode logs: %w", err)
	}
	return logs, nil
}

// Close closes the MongoDB connection
func (storage *MongoDBStorage) Close(ctx context.Context) error {
	if storage.client != nil {
		err := storage.client.Disconnect(ctx)
		if err != nil {
			return fmt.Errorf("failed to disconnect from MongoDB: %w", err)
		}
		fmt.Println("Disconnected from MongoDB")
	}
	return nil
}

// Ping checks if MongoDB is accessible
func (storage *MongoDBStorage) Ping(ctx context.Context) error {
	err := storage.client.Ping(ctx, nil)
	if err != nil {
		return fmt.Errorf("MongoDB ping failed: %w", err)
	}
	return nil
}
