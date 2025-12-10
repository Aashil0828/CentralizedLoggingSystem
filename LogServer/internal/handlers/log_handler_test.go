package handlers

import (
	"LogServer/internal/models"
	"LogServer/internal/storage"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MockStorage implements storage.LogStorage interface for testing
type MockStorage struct {
	StoreLogFunc  func(ctx context.Context, log *models.Log) error
	QueryLogsFunc func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error)
	CloseFunc     func(ctx context.Context) error
	PingFunc      func(ctx context.Context) error
}

func (mock *MockStorage) StoreLog(ctx context.Context, log *models.Log) error {
	if mock.StoreLogFunc != nil {
		return mock.StoreLogFunc(ctx, log)
	}
	return nil
}

func (mock *MockStorage) QueryLogs(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
	if mock.QueryLogsFunc != nil {
		return mock.QueryLogsFunc(ctx, filter, options)
	}
	return []*models.Log{}, nil
}

func (mock *MockStorage) Close(ctx context.Context) error {
	if mock.CloseFunc != nil {
		return mock.CloseFunc(ctx)
	}
	return nil
}

func (mock *MockStorage) Ping(ctx context.Context) error {
	if mock.PingFunc != nil {
		return mock.PingFunc(ctx)
	}
	return nil
}

func setupTestRouter(handler *LogHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/ingest", handler.IngestLog)
	router.GET("/logs", handler.QueryLogs)
	router.GET("/health", handler.HealthCheck)
	return router
}

func TestIngestLog_Success(t *testing.T) {
	mockStorage := &MockStorage{
		StoreLogFunc: func(ctx context.Context, log *models.Log) error {
			return nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	requestBody := models.IngestRequest{
		Service:       "linux_login",
		Level:         "info",
		Username:      "root",
		Message:       "SSH login successful",
		IsBlacklisted: false,
	}

	jsonBody, _ := json.Marshal(requestBody)
	request := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBuffer(jsonBody))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, recorder.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(recorder.Body.Bytes(), &response)

	if response["message"] != "Log ingested successfully" {
		t.Errorf("Unexpected response message: %v", response["message"])
	}

	if response["id"] == nil {
		t.Error("Expected id in response")
	}
}

func TestIngestLog_InvalidJSON(t *testing.T) {
	mockStorage := &MockStorage{}
	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBufferString("invalid json"))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestIngestLog_MissingRequiredFields(t *testing.T) {
	mockStorage := &MockStorage{}
	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	tests := []struct {
		name        string
		requestBody map[string]interface{}
	}{
		{
			name: "Missing service",
			requestBody: map[string]interface{}{
				"level":   "info",
				"message": "test",
			},
		},
		{
			name: "Missing level",
			requestBody: map[string]interface{}{
				"service": "test",
				"message": "test",
			},
		},
		{
			name: "Missing message",
			requestBody: map[string]interface{}{
				"service": "test",
				"level":   "info",
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(testCase.requestBody)
			request := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBuffer(jsonBody))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, request)
			
		})
	}
}

func TestIngestLog_StorageError(t *testing.T) {
	mockStorage := &MockStorage{
		StoreLogFunc: func(ctx context.Context, log *models.Log) error {
			return errors.New("storage error")
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	requestBody := models.IngestRequest{
		Service: "test",
		Level:   "info",
		Message: "test message",
	}

	jsonBody, _ := json.Marshal(requestBody)
	request := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewBuffer(jsonBody))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}
}

func TestQueryLogs_Success(t *testing.T) {
	mockLogs := []*models.Log{
		{
			ID:            primitive.NewObjectID(),
			Service:       "linux_login",
			Level:         "info",
			Username:      "root",
			Message:       "Test message",
			IsBlacklisted: false,
		},
	}

	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			return mockLogs, nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(recorder.Body.Bytes(), &response)

	if response["count"] != float64(1) {
		t.Errorf("Expected count 1, got %v", response["count"])
	}
}

func TestQueryLogs_WithFilters(t *testing.T) {
	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			// Verify filters are passed correctly
			if filter.Service != "linux_login" {
				t.Errorf("Expected service filter 'linux_login', got '%s'", filter.Service)
			}
			if filter.Level != "error" {
				t.Errorf("Expected level filter 'error', got '%s'", filter.Level)
			}
			if filter.Username != "root" {
				t.Errorf("Expected username filter 'root', got '%s'", filter.Username)
			}
			return []*models.Log{}, nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?service=linux_login&level=error&username=root", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestQueryLogs_WithBlacklistedFilter(t *testing.T) {
	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			if filter.IsBlacklisted == nil {
				t.Error("Expected IsBlacklisted filter to be set")
			} else if *filter.IsBlacklisted != true {
				t.Error("Expected IsBlacklisted to be true")
			}
			return []*models.Log{}, nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?is.blacklisted=true", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestQueryLogs_InvalidBlacklistedValue(t *testing.T) {
	mockStorage := &MockStorage{}
	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?is.blacklisted=invalid", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestQueryLogs_WithLimit(t *testing.T) {
	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			if options.Limit != 50 {
				t.Errorf("Expected limit 50, got %d", options.Limit)
			}
			return []*models.Log{}, nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?limit=50", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestQueryLogs_InvalidLimit(t *testing.T) {
	mockStorage := &MockStorage{}
	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?limit=invalid", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestQueryLogs_WithSort(t *testing.T) {
	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			if options.Sort != "-timestamp" {
				t.Errorf("Expected sort '-timestamp', got '%s'", options.Sort)
			}
			return []*models.Log{}, nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?sort=-timestamp", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestQueryLogs_WithSkip(t *testing.T) {
	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			if options.Skip != 20 {
				t.Errorf("Expected skip 20, got %d", options.Skip)
			}
			return []*models.Log{}, nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?skip=20", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestQueryLogs_InvalidSkip(t *testing.T) {
	mockStorage := &MockStorage{}
	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs?skip=invalid", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestQueryLogs_StorageError(t *testing.T) {
	mockStorage := &MockStorage{
		QueryLogsFunc: func(ctx context.Context, filter *models.LogQueryFilter, options *models.LogQueryOptions) ([]*models.Log, error) {
			return nil, errors.New("storage error")
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/logs", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, recorder.Code)
	}
}

func TestHealthCheck_Healthy(t *testing.T) {
	mockStorage := &MockStorage{
		PingFunc: func(ctx context.Context) error {
			return nil
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(recorder.Body.Bytes(), &response)

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%v'", response["status"])
	}
}

func TestHealthCheck_Unhealthy(t *testing.T) {
	mockStorage := &MockStorage{
		PingFunc: func(ctx context.Context) error {
			return errors.New("connection error")
		},
	}

	handler := NewLogHandler(mockStorage)
	router := setupTestRouter(handler)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status %d, got %d", http.StatusServiceUnavailable, recorder.Code)
	}

	var response map[string]interface{}
	json.Unmarshal(recorder.Body.Bytes(), &response)

	if response["status"] != "unhealthy" {
		t.Errorf("Expected status 'unhealthy', got '%v'", response["status"])
	}
}

func TestNewLogHandler(t *testing.T) {
	mockStorage := &MockStorage{}
	handler := NewLogHandler(mockStorage)

	if handler == nil {
		t.Error("Expected non-nil handler")
	}

	if handler.storage != mockStorage {
		t.Error("Handler storage not set correctly")
	}
}

// Ensure MockStorage implements storage.LogStorage interface
var _ storage.LogStorage = (*MockStorage)(nil)
