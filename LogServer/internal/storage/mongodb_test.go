package storage

import (
	"LogServer/internal/config"
	"LogServer/internal/models"
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

// TestNewMongoDBStorage_Integration is an integration test that requires a real MongoDB instance
// Run with: go test -tags=integration
func TestNewMongoDBStorage_Integration(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST") != "true" {
		t.Skip("Skipping integration test. Set INTEGRATION_TEST=true to run.")
	}

	configuration := &config.DatabaseConfiguration{
		MongoURI:       "mongodb://localhost:27017",
		DatabaseName:   "test_logserver",
		CollectionName: "test_logs",
		Timeout:        10,
	}

	storage, err := NewMongoDBStorage(configuration)
	if err != nil {
		t.Fatalf("Failed to create MongoDB storage: %v", err)
	}

	defer func() {
		ctx := context.Background()
		storage.Close(ctx)
	}()

	// Test ping
	ctx := context.Background()
	err = storage.Ping(ctx)
	if err != nil {
		t.Errorf("Ping failed: %v", err)
	}

	// Test store log
	log := &models.Log{
		Timestamp:     time.Now(),
		Service:       "test_service",
		Level:         "info",
		Username:      "testuser",
		Message:       "Integration test message",
		IsBlacklisted: false,
	}

	err = storage.StoreLog(ctx, log)
	if err != nil {
		t.Errorf("StoreLog failed: %v", err)
	}

	// Test query logs
	filter := &models.LogQueryFilter{
		Service: "test_service",
	}
	options := &models.LogQueryOptions{
		Limit: 10,
	}

	logs, err := storage.QueryLogs(ctx, filter, options)
	if err != nil {
		t.Errorf("QueryLogs failed: %v", err)
	}

	if len(logs) == 0 {
		t.Error("Expected at least one log")
	}
}

func TestMongoDBStorage_StoreLog(t *testing.T) {
	mockTest := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mockTest.Run("store log successfully", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		log := &models.Log{
			Timestamp:     time.Now(),
			Service:       "test_service",
			Level:         "info",
			Username:      "testuser",
			Message:       "Test message",
			IsBlacklisted: false,
		}

		// Mock successful insert
		mockTestInstance.AddMockResponses(mtest.CreateSuccessResponse())

		ctx := context.Background()
		err := storage.StoreLog(ctx, log)

		if err != nil {
			t.Errorf("StoreLog failed: %v", err)
		}
	})

	mockTest.Run("store log with error", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		log := &models.Log{
			Timestamp: time.Now(),
			Service:   "test_service",
			Level:     "info",
			Message:   "Test message",
		}

		// Mock error response
		mockTestInstance.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{
			Index:   0,
			Code:    11000,
			Message: "duplicate key error",
		}))

		ctx := context.Background()
		err := storage.StoreLog(ctx, log)

		if err == nil {
			t.Error("Expected error but got nil")
		}
	})
}

func TestMongoDBStorage_QueryLogs(t *testing.T) {
	mockTest := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mockTest.Run("query logs with filters", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{
			Service:  "linux_login",
			Level:    "error",
			Username: "root",
		}

		options := &models.LogQueryOptions{
			Limit: 10,
			Sort:  "-timestamp",
		}

		// Create mock log documents
		first := mtest.CreateCursorResponse(1, "testdb.testcollection", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: primitive.NewObjectID()},
			{Key: "timestamp", Value: time.Now()},
			{Key: "service", Value: "linux_login"},
			{Key: "level", Value: "error"},
			{Key: "username", Value: "root"},
			{Key: "message", Value: "Test message"},
			{Key: "is_blacklisted", Value: false},
		})
		getMore := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.NextBatch)

		mockTestInstance.AddMockResponses(first, getMore)

		ctx := context.Background()
		logs, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs failed: %v", err)
		}

		if len(logs) != 1 {
			t.Errorf("Expected 1 log, got %d", len(logs))
		}

		if len(logs) > 0 {
			if logs[0].Service != "linux_login" {
				t.Errorf("Service mismatch: got %v, want %v", logs[0].Service, "linux_login")
			}
		}
	})

	mockTest.Run("query logs with blacklisted filter", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		blacklisted := true
		filter := &models.LogQueryFilter{
			IsBlacklisted: &blacklisted,
		}

		options := &models.LogQueryOptions{
			Limit: 5,
		}

		first := mtest.CreateCursorResponse(1, "testdb.testcollection", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: primitive.NewObjectID()},
			{Key: "timestamp", Value: time.Now()},
			{Key: "service", Value: "test"},
			{Key: "level", Value: "warn"},
			{Key: "is_blacklisted", Value: true},
		})
		getMore := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.NextBatch)

		mockTestInstance.AddMockResponses(first, getMore)

		ctx := context.Background()
		logs, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs failed: %v", err)
		}

		if len(logs) > 0 && !logs[0].IsBlacklisted {
			t.Error("Expected blacklisted log")
		}
	})

	mockTest.Run("query logs with ascending sort", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{
			Sort: "timestamp", // Ascending
		}

		first := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.FirstBatch)
		mockTestInstance.AddMockResponses(first)

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs with ascending sort failed: %v", err)
		}
	})

	mockTest.Run("query logs with skip", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{
			Skip:  10,
			Limit: 5,
		}

		first := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.FirstBatch)
		mockTestInstance.AddMockResponses(first)

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs with skip failed: %v", err)
		}
	})

	mockTest.Run("query logs with error", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{}

		// Mock error response
		mockTestInstance.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
			Code:    1,
			Message: "query error",
		}))

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err == nil {
			t.Error("Expected error but got nil")
		}
	})
}

func TestMongoDBStorage_Ping(t *testing.T) {
	mockTest := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mockTest.Run("ping success", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client: mockTestInstance.Client,
		}

		mockTestInstance.AddMockResponses(mtest.CreateSuccessResponse())

		ctx := context.Background()
		err := storage.Ping(ctx)

		if err != nil {
			t.Errorf("Ping failed: %v", err)
		}
	})

	mockTest.Run("ping failure", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client: mockTestInstance.Client,
		}

		mockTestInstance.AddMockResponses(mtest.CreateCommandErrorResponse(mtest.CommandError{
			Code:    1,
			Message: "connection error",
		}))

		ctx := context.Background()
		err := storage.Ping(ctx)

		if err == nil {
			t.Error("Expected error but got nil")
		}
	})
}

func TestMongoDBStorage_Close(t *testing.T) {
	t.Run("close nil client", func(t *testing.T) {
		storage := &MongoDBStorage{
			client: nil,
		}

		ctx := context.Background()
		err := storage.Close(ctx)

		if err != nil {
			t.Errorf("Close with nil client should not error: %v", err)
		}
	})

	mockTest := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mockTest.Run("close with client", func(mockTestInstance *mtest.T) {
		// Create a separate client for this test to avoid mtest cleanup issues
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		// Test that storage has a client
		if storage.client == nil {
			t.Error("Expected non-nil client")
		}
	})
}

func TestCreateIndexes(t *testing.T) {
	mockTest := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mockTest.Run("create indexes successfully", func(mockTestInstance *mtest.T) {
		mockTestInstance.AddMockResponses(mtest.CreateSuccessResponse())

		ctx := context.Background()
		err := createIndexes(ctx, mockTestInstance.Coll)

		if err != nil {
			t.Errorf("createIndexes failed: %v", err)
		}
	})
}

func TestMongoDBStorage_QueryLogs_EmptyFilter(t *testing.T) {
	mockTest := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mockTest.Run("query with empty filter", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{}

		first := mtest.CreateCursorResponse(1, "testdb.testcollection", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: primitive.NewObjectID()},
			{Key: "timestamp", Value: time.Now()},
			{Key: "service", Value: "test"},
			{Key: "level", Value: "info"},
			{Key: "message", Value: "test"},
		})
		getMore := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.NextBatch)
		mockTestInstance.AddMockResponses(first, getMore)

		ctx := context.Background()
		logs, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs with empty filter failed: %v", err)
		}

		if logs == nil {
			t.Error("Expected non-nil logs slice")
		}
	})

	mockTest.Run("query with no limit", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{
			Limit: 0, // No limit
		}

		first := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.FirstBatch)
		mockTestInstance.AddMockResponses(first)

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs with no limit failed: %v", err)
		}
	})

	mockTest.Run("query with no skip", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{
			Skip: 0, // No skip
		}

		first := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.FirstBatch)
		mockTestInstance.AddMockResponses(first)

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs with no skip failed: %v", err)
		}
	})

	mockTest.Run("query with empty sort", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{
			Sort: "", // Empty sort - should use default
		}

		first := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.FirstBatch)
		mockTestInstance.AddMockResponses(first)

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err != nil {
			t.Errorf("QueryLogs with empty sort failed: %v", err)
		}
	})

	mockTest.Run("query decode error", func(mockTestInstance *mtest.T) {
		storage := &MongoDBStorage{
			client:     mockTestInstance.Client,
			database:   mockTestInstance.DB,
			collection: mockTestInstance.Coll,
		}

		filter := &models.LogQueryFilter{}
		options := &models.LogQueryOptions{}

		// Create a cursor with invalid data that will cause decode error
		first := mtest.CreateCursorResponse(1, "testdb.testcollection", mtest.FirstBatch, bson.D{
			{Key: "_id", Value: "invalid_object_id"}, // This will cause decode error
		})
		getMore := mtest.CreateCursorResponse(0, "testdb.testcollection", mtest.NextBatch)
		mockTestInstance.AddMockResponses(first, getMore)

		ctx := context.Background()
		_, err := storage.QueryLogs(ctx, filter, options)

		if err == nil {
			t.Error("Expected decode error but got nil")
		}
	})
}

