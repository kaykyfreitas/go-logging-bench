package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/rs/zerolog"
)

const addr = ":8080"

func main() {
	logger := zerolog.New(os.Stdout).With().Timestamp().Logger()

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRequest(logger))
	mux.HandleFunc("/error", handleError(logger))

	logger.Info().Str("addr", addr).Msg("server started")
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Fatal().Err(err).Msg("server failed")
	}
}

func handleRequest(logger zerolog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))

		logger.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", http.StatusOK).
			Int64("duration_ms", time.Since(start).Milliseconds()).
			Str("request_id", requestID).
			Msg("request handled")
	}
}

func handleError(logger zerolog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := fmt.Sprintf("req-%d", time.Now().UnixNano())
		err := fmt.Errorf("simulated failure")

		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("error"))

		logger.Error().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", http.StatusInternalServerError).
			Int64("duration_ms", time.Since(start).Milliseconds()).
			Str("request_id", requestID).
			Err(err).
			Msg("request failed")
	}
}
