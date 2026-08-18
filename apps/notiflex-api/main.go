package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const maxRequestBodyBytes = 1 << 20

var (
	version = "dev"
	commit  = "unknown"
)

type application struct {
	logger *slog.Logger
}

type notificationRequest struct {
	Recipient string `json:"recipient"`
	Channel   string `json:"channel"`
	Message   string `json:"message"`
}

type notificationResponse struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Accepted string `json:"acceptedAt"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app := &application{logger: logger}

	server := &http.Server{
		Addr:              ":" + envOrDefault("PORT", "8080"),
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	shutdownSignal, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("server starting", "address", server.Addr, "version", version, "commit", commit)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-shutdownSignal.Done():
		logger.Info("shutdown signal received")
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.serviceInfo)
	mux.HandleFunc("GET /healthz", app.health)
	mux.HandleFunc("GET /readyz", app.health)
	mux.HandleFunc("POST /api/v1/notifications", app.createNotification)
	return app.requestLogger(mux)
}

func (app *application) serviceInfo(writer http.ResponseWriter, _ *http.Request) {
	app.writeJSON(writer, http.StatusOK, map[string]string{
		"name":    "notiflex-api",
		"status":  "running",
		"version": version,
		"commit":  commit,
	})
}

func (app *application) health(writer http.ResponseWriter, _ *http.Request) {
	app.writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func (app *application) createNotification(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, maxRequestBodyBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()

	var input notificationRequest
	if err := decoder.Decode(&input); err != nil {
		app.writeError(writer, http.StatusBadRequest, "request body must be valid JSON")
		return
	}

	input.Recipient = strings.TrimSpace(input.Recipient)
	input.Channel = strings.ToLower(strings.TrimSpace(input.Channel))
	input.Message = strings.TrimSpace(input.Message)
	if input.Recipient == "" || input.Message == "" {
		app.writeError(writer, http.StatusBadRequest, "recipient and message are required")
		return
	}
	if input.Channel != "email" && input.Channel != "sms" && input.Channel != "webhook" {
		app.writeError(writer, http.StatusBadRequest, "channel must be email, sms, or webhook")
		return
	}

	id, err := newID()
	if err != nil {
		app.logger.Error("notification id generation failed", "error", err)
		app.writeError(writer, http.StatusInternalServerError, "notification could not be accepted")
		return
	}

	app.logger.Info("notification accepted", "id", id, "channel", input.Channel)
	app.writeJSON(writer, http.StatusAccepted, notificationResponse{
		ID:       id,
		Status:   "accepted",
		Accepted: time.Now().UTC().Format(time.RFC3339),
	})
}

func (app *application) requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(writer, request)
		app.logger.Info("request completed",
			"method", request.Method,
			"path", request.URL.Path,
			"durationMs", time.Since(started).Milliseconds(),
		)
	})
}

func (app *application) writeError(writer http.ResponseWriter, status int, message string) {
	app.writeJSON(writer, status, map[string]string{"error": message})
}

func (app *application) writeJSON(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(body); err != nil {
		app.logger.Error("response encoding failed", "error", err)
	}
}

func newID() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	return "ntf_" + hex.EncodeToString(buffer), nil
}

func envOrDefault(name, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(name)); value != "" {
		return value
	}
	return fallback
}
