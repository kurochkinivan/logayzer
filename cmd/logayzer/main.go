package main

import (
	"context"
	"log/slog"
	"os"

	_ "embed"

	nginx_config "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/configs/nginx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/analyze"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/report_generator"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_files_resolver"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/renderer"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/terminal"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/sl"
)

var (
	version = "dev"
	env     = "dev" // dev or prod
)

func main() {
	log := setUpLogger(env)
	log.Info("Initializing application", slog.String("version", version))

	renderer := renderer.New()
	logFilesResolverUseCase := log_files_resolver.New(log)
	analyzeUseCase, err := analyze.New(
		log,
		nginx_config.NGINXConf,
		nginx_config.NGINXLogFormatName,
		nginx_config.NGINXTimeLayout,
	)
	if err != nil {
		log.Error("Failed to create AnalyzeLogsUseCase", sl.Err(err))
		return
	}
	reportGeneratorUseCase := report_generator.New(logFilesResolverUseCase, analyzeUseCase, renderer)

	h := terminal.New(reportGeneratorUseCase, version)
	if err := h.Run(context.Background(), os.Args); err != nil {
		log.Error("Terminal handler failed", sl.Err(err))
		return
	}
}

func setUpLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case "dev":
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	case "prod":
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	default:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))
	}

	return log
}
