package benchmarks

import (
	"fmt"
	"io"
	"log"
	"log/slog"
	"testing"

	"github.com/rs/zerolog"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	benchErr       = fmt.Errorf("simulated failure")
	benchMethod    = "GET"
	benchPath      = "/"
	benchRequestID = "req-123456789"
)

func newStdLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}

func newSlogLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

func newSlogDisabledLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
}

func newZapLogger() *zap.Logger {
	encoder := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	core := zapcore.NewCore(encoder, zapcore.AddSync(io.Discard), zapcore.InfoLevel)
	return zap.New(core)
}

func newZapDisabledLogger() *zap.Logger {
	encoder := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	core := zapcore.NewCore(encoder, zapcore.AddSync(io.Discard), zapcore.ErrorLevel)
	return zap.New(core)
}

func newZerologLogger() zerolog.Logger {
	return zerolog.New(io.Discard).With().Timestamp().Logger()
}

func newZerologDisabledLogger() zerolog.Logger {
	return zerolog.New(io.Discard).Level(zerolog.ErrorLevel).With().Timestamp().Logger()
}

// --- stdlog ---

func BenchmarkStdLog_Info(b *testing.B) {
	logger := newStdLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Printf("request handled")
	}
}

func BenchmarkStdLog_InfoWithFields(b *testing.B) {
	logger := newStdLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Printf(
			"msg=request handled method=%s path=%s status=%d duration_ms=%d request_id=%s",
			benchMethod, benchPath, 200, 12, benchRequestID,
		)
	}
}

func BenchmarkStdLog_Error(b *testing.B) {
	logger := newStdLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Printf(
			"msg=request failed method=%s path=%s status=%d duration_ms=%d request_id=%s error=%v",
			benchMethod, benchPath, 500, 12, benchRequestID, benchErr,
		)
	}
}

// --- slog ---

func BenchmarkSlog_Info(b *testing.B) {
	logger := newSlogLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled")
	}
}

func BenchmarkSlog_InfoWithFields(b *testing.B) {
	logger := newSlogLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled",
			slog.String("method", benchMethod),
			slog.String("path", benchPath),
			slog.Int("status", 200),
			slog.Int64("duration_ms", 12),
			slog.String("request_id", benchRequestID),
		)
	}
}

func BenchmarkSlog_Error(b *testing.B) {
	logger := newSlogLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Error("request failed",
			slog.String("method", benchMethod),
			slog.String("path", benchPath),
			slog.Int("status", 500),
			slog.Int64("duration_ms", 12),
			slog.String("request_id", benchRequestID),
			slog.Any("error", benchErr),
		)
	}
}

func BenchmarkSlog_Contextual(b *testing.B) {
	logger := newSlogLogger().With(
		slog.String("service", "api"),
		slog.String("env", "prod"),
	)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled",
			slog.String("method", benchMethod),
			slog.String("path", benchPath),
			slog.Int("status", 200),
			slog.Int64("duration_ms", 12),
			slog.String("request_id", benchRequestID),
		)
	}
}

func BenchmarkSlog_Disabled(b *testing.B) {
	logger := newSlogDisabledLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled",
			slog.String("method", benchMethod),
			slog.String("path", benchPath),
			slog.Int("status", 200),
			slog.Int64("duration_ms", 12),
			slog.String("request_id", benchRequestID),
		)
	}
}

// --- zap ---

func BenchmarkZap_Info(b *testing.B) {
	logger := newZapLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled")
	}
}

func BenchmarkZap_InfoWithFields(b *testing.B) {
	logger := newZapLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled",
			zap.String("method", benchMethod),
			zap.String("path", benchPath),
			zap.Int("status", 200),
			zap.Int64("duration_ms", 12),
			zap.String("request_id", benchRequestID),
		)
	}
}

func BenchmarkZap_Error(b *testing.B) {
	logger := newZapLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Error("request failed",
			zap.String("method", benchMethod),
			zap.String("path", benchPath),
			zap.Int("status", 500),
			zap.Int64("duration_ms", 12),
			zap.String("request_id", benchRequestID),
			zap.Error(benchErr),
		)
	}
}

func BenchmarkZap_Contextual(b *testing.B) {
	logger := newZapLogger().With(
		zap.String("service", "api"),
		zap.String("env", "prod"),
	)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled",
			zap.String("method", benchMethod),
			zap.String("path", benchPath),
			zap.Int("status", 200),
			zap.Int64("duration_ms", 12),
			zap.String("request_id", benchRequestID),
		)
	}
}

func BenchmarkZap_Disabled(b *testing.B) {
	logger := newZapDisabledLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info("request handled",
			zap.String("method", benchMethod),
			zap.String("path", benchPath),
			zap.Int("status", 200),
			zap.Int64("duration_ms", 12),
			zap.String("request_id", benchRequestID),
		)
	}
}

// --- zerolog ---

func BenchmarkZerolog_Info(b *testing.B) {
	logger := newZerologLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info().Msg("request handled")
	}
}

func BenchmarkZerolog_InfoWithFields(b *testing.B) {
	logger := newZerologLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info().
			Str("method", benchMethod).
			Str("path", benchPath).
			Int("status", 200).
			Int64("duration_ms", 12).
			Str("request_id", benchRequestID).
			Msg("request handled")
	}
}

func BenchmarkZerolog_Error(b *testing.B) {
	logger := newZerologLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Error().
			Str("method", benchMethod).
			Str("path", benchPath).
			Int("status", 500).
			Int64("duration_ms", 12).
			Str("request_id", benchRequestID).
			Err(benchErr).
			Msg("request failed")
	}
}

func BenchmarkZerolog_Contextual(b *testing.B) {
	logger := newZerologLogger().With().
		Str("service", "api").
		Str("env", "prod").
		Logger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info().
			Str("method", benchMethod).
			Str("path", benchPath).
			Int("status", 200).
			Int64("duration_ms", 12).
			Str("request_id", benchRequestID).
			Msg("request handled")
	}
}

func BenchmarkZerolog_Disabled(b *testing.B) {
	logger := newZerologDisabledLogger()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		logger.Info().
			Str("method", benchMethod).
			Str("path", benchPath).
			Int("status", 200).
			Int64("duration_ms", 12).
			Str("request_id", benchRequestID).
			Msg("request handled")
	}
}
