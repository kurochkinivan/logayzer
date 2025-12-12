package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	_ "embed"

	nginx_config "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/configs/nginx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/analyze"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/report_generator"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_files_resolver"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/renderer"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/repository/log_repository"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/terminal"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/pkg/sl"
)

var version = "dev"

const (
	defaultLogLevel = slog.LevelInfo
	logLevelEnvVar  = "LOG_LEVEL"
)

func main() {
	logLevel := os.Getenv(logLevelEnvVar)
	log := setupLogger(logLevel)
	log.Info("Initializing application", slog.String("version", version))

	renderer := renderer.New()
	logSourceRepository := log_repository.New(
		nginx_config.NGINXConf,
		nginx_config.NGINXLogFormatName,
		nginx_config.NGINXTimeLayout,
	)
	analyzeUseCase, err := analyze.New(log, logSourceRepository)
	if err != nil {
		log.Error("Failed to create AnalyzeLogsUseCase", sl.Err(err))
		return
	}
	reportGeneratorUseCase := report_generator.New(analyzeUseCase, renderer)
	logFilesResolver := log_files_resolver.New(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	h := terminal.New(logFilesResolver, reportGeneratorUseCase, version)
	if err := h.Run(ctx, os.Args); err != nil {
		log.Error("Terminal handler failed", sl.Err(err))
		return
	}
}

func setupLogger(logLevel string) *slog.Logger {
	level := parseLogLevel(logLevel)

	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
}

func parseLogLevel(logLevel string) slog.Level {
	switch strings.ToUpper(logLevel) {
	case "DEBUG":
		return slog.LevelDebug
	case "INFO":
		return slog.LevelInfo
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return defaultLogLevel
	}
}
