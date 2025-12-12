package terminal

import (
	"context"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

const (
	ExitCodeUnexpectedErr = 1
	ExitCodeInvalidInput  = 2
)

// Handler processes CLI commands for generating and writing reports.
type Handler struct {
	logFilesResolver LogFilesResolver
	reportGenerator  ReportGenerator
	version          string
}

// ReportGenerator defines the interface for generating a report from log files.
type ReportGenerator interface {
	GenerateReport(
		ctx context.Context,
		logSources []*entities.LogSource,
		from, to time.Time,
		format, output string,
	) error
}

type LogFilesResolver interface {
	ResolveLogFiles(paths ...string) ([]*entities.LogSource, error)
}

func New(logFilesResolver LogFilesResolver, reportGenerator ReportGenerator, version string) *Handler {
	return &Handler{
		logFilesResolver: logFilesResolver,
		reportGenerator:  reportGenerator,
		version:          version,
	}
}

// AnalyzeCommand extracts flags from cli.Command and runs the analysis using AnalyzeWithFlags.
// It is intended as a bridge between CLI input and the internal use-case.
func (h *Handler) AnalyzeCommand(ctx context.Context, cmd *cli.Command) error {
	paths := cmd.StringSlice("path")
	format := cmd.String("format")
	output := cmd.String("output")
	from := cmd.Timestamp("from")
	to := cmd.Timestamp("to")

	err := h.AnalyzeWithFlags(ctx, paths, format, output, from, to)
	if err != nil {
		return cli.Exit(err, ExitCodeUnexpectedErr)
	}

	return nil
}

// AnalyzeWithFlags executes the report generation and writing process using explicit parameters.
func (h *Handler) AnalyzeWithFlags(
	ctx context.Context,
	paths []string,
	format string,
	output string,
	from, to time.Time,
) error {
	logSources, err := h.logFilesResolver.ResolveLogFiles(paths...)
	if err != nil {
		return fmt.Errorf("failed to parse log files: %w", err)
	}

	err = h.reportGenerator.GenerateReport(ctx, logSources, from, to, format, output)
	if err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	return nil
}
