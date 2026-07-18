package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoggingMiddlewareLogsProductionFields(t *testing.T) {
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
	})

	handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("created"))
	}))

	request := httptest.NewRequest(http.MethodPost, "/api/v1/users?token=secret", nil)
	request.Header.Set("X-Request-ID", "req-123")
	request.Header.Set("X-Forwarded-For", "203.0.113.10, 10.0.0.1")
	request.Header.Set("User-Agent", "go-test")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Header().Get("X-Request-ID") != "req-123" {
		t.Fatalf("expected response request id header to be propagated")
	}

	logged := logs.String()
	expectedFields := []string{
		`msg="request completed"`,
		"request_id=req-123",
		"method=POST",
		"path=/api/v1/users",
		"status=201",
		"duration_ms=",
	}

	for _, field := range expectedFields {
		if !strings.Contains(logged, field) {
			t.Fatalf("expected log to contain %q, got %q", field, logged)
		}
	}

	if strings.Contains(logged, "token=secret") {
		t.Fatalf("expected log not to contain query string, got %q", logged)
	}

	removedFields := []string{"bytes=", "remote_ip=", "user_agent="}
	for _, field := range removedFields {
		if strings.Contains(logged, field) {
			t.Fatalf("expected log not to contain %q, got %q", field, logged)
		}
	}
}
