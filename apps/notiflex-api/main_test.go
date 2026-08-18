package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testApplication() *application {
	return &application{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

func TestHealth(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()

	testApplication().routes().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}
}

func TestCreateNotification(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", strings.NewReader(`{
		"recipient":"ops@example.com",
		"channel":"email",
		"message":"deployment complete"
	}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	testApplication().routes().ServeHTTP(response, request)
	if response.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d: %s", http.StatusAccepted, response.Code, response.Body.String())
	}

	var result notificationResponse
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !strings.HasPrefix(result.ID, "ntf_") || result.Status != "accepted" {
		t.Fatalf("unexpected response: %#v", result)
	}
}

func TestCreateNotificationRejectsInvalidChannel(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", strings.NewReader(`{
		"recipient":"ops@example.com",
		"channel":"push",
		"message":"deployment complete"
	}`))
	response := httptest.NewRecorder()

	testApplication().routes().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, response.Code)
	}
}
