package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"example.com/order-service/internal/order"
	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"
)

func newTestRouter(logs *bytes.Buffer) http.Handler {
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	svc := service.NewOrderService(memory.NewOrderRepository())
	return NewRouter(svc, logger)
}

func do(router http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

const validOrder = `{"items":[{"name":"Keyboard","quantity":2,"price":500000}]}`

func TestOrderFlow(t *testing.T) {
	router := newTestRouter(&bytes.Buffer{})

	rec := do(router, http.MethodGet, "/health", "")
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = do(router, http.MethodPost, "/api/v1/orders", validOrder)
	require.Equal(t, http.StatusCreated, rec.Code)
	var created order.Order
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	assert.Equal(t, int64(1), created.ID)
	assert.Equal(t, int64(1000000), created.TotalPrice)
	assert.Equal(t, order.StatusNew, created.Status)

	rec = do(router, http.MethodGet, "/api/v1/orders/1", "")
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = do(router, http.MethodGet, "/api/v1/orders", "")
	require.Equal(t, http.StatusOK, rec.Code)
	var list []order.Order
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	assert.Len(t, list, 1)

	rec = do(router, http.MethodPatch, "/api/v1/orders/1/status", `{"status":"processing"}`)
	assert.Equal(t, http.StatusOK, rec.Code)

	rec = do(router, http.MethodGet, "/api/v1/orders/1/history", "")
	require.Equal(t, http.StatusOK, rec.Code)
	var history []order.StatusChange
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &history))
	assert.Len(t, history, 2)
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		body       string
		wantStatus int
		wantCode   string
	}{
		{"invalid json", http.MethodPost, "/api/v1/orders", `{"items":`, 400, codeInvalidRequest},
		{"no items", http.MethodPost, "/api/v1/orders", `{"items":[]}`, 400, codeValidationError},
		{"empty name", http.MethodPost, "/api/v1/orders", `{"items":[{"name":"","quantity":1,"price":1}]}`, 400, codeValidationError},
		{"bad id", http.MethodGet, "/api/v1/orders/abc", "", 400, codeInvalidID},
		{"order not found", http.MethodGet, "/api/v1/orders/99", "", 404, codeOrderNotFound},
		{"history not found", http.MethodGet, "/api/v1/orders/99/history", "", 404, codeOrderNotFound},
		{"status: invalid json", http.MethodPatch, "/api/v1/orders/1/status", `x`, 400, codeInvalidRequest},
		{"status: unknown status", http.MethodPatch, "/api/v1/orders/1/status", `{"status":"shipped"}`, 400, codeInvalidStatus},
		{"status: not found", http.MethodPatch, "/api/v1/orders/99/status", `{"status":"processing"}`, 404, codeOrderNotFound},
		{"status: not allowed", http.MethodPatch, "/api/v1/orders/1/status", `{"status":"completed"}`, 409, codeInvalidStatusTransition},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newTestRouter(&bytes.Buffer{})
			do(router, http.MethodPost, "/api/v1/orders", validOrder)

			rec := do(router, tt.method, tt.target, tt.body)

			assert.Equal(t, tt.wantStatus, rec.Code)
			var body ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tt.wantCode, body.Code)
			assert.NotEmpty(t, body.Error)
		})
	}
}

type brokenService struct{ OrderService }

func (brokenService) List(context.Context) ([]order.Order, error) {
	return nil, assert.AnError
}

func TestInternalErrorIsNotExposed(t *testing.T) {
	logs := &bytes.Buffer{}
	router := NewRouter(brokenService{}, slog.New(slog.NewJSONHandler(logs, nil)))

	rec := do(router, http.MethodGet, "/api/v1/orders", "")

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), assert.AnError.Error())
	assert.Contains(t, logs.String(), assert.AnError.Error())
}

func TestRequestLogging(t *testing.T) {
	logs := &bytes.Buffer{}
	router := newTestRouter(logs)

	do(router, http.MethodGet, "/api/v1/orders/99", "")

	var record map[string]any
	require.NoError(t, json.Unmarshal(logs.Bytes(), &record))
	assert.Equal(t, "GET", record["method"])
	assert.Equal(t, "/api/v1/orders/99", record["path"])
	assert.EqualValues(t, 404, record["status"])
	assert.Contains(t, record, "duration")
	assert.NotEmpty(t, record["request_id"])
}

func TestRecoveryMiddleware(t *testing.T) {
	logs := &bytes.Buffer{}
	logger := slog.New(slog.NewJSONHandler(logs, nil))
	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret detail") })
	handler := recoveryMiddleware(logger)(panicking)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"error":"internal server error","code":"INTERNAL_ERROR"}`, rec.Body.String())
	assert.Contains(t, logs.String(), "secret detail")
}
