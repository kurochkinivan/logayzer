package terminal

import (
	"context"
	"fmt"
	"time"

	"github.com/urfave/cli/v3"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
)

const (
	percentile    = 0.95
	topNResources = 10

	ExitCodeUnexpectedErr = 1
	ExitCodeInvalidInput  = 2
)

// Handler processes CLI commands for generating and writing reports.
type Handler struct {
	reportGenerator ReportGenerator
	reportWriter    ReportWriter
	version         string
}

// ReportGenerator defines the interface for generating a report from log files.
type ReportGenerator interface {
	GenerateReport(
		ctx context.Context,
		paths []string,
		from, to time.Time,
		percentile float64,
		topNResorces int,
	) (*report.Report, error)
}

// ReportWriter defines the interface for writing a generated report in a specific format.
type ReportWriter interface {
	WriteReport(format string, outputPath string, report *report.Report) error
}

func New(reportGenerator ReportGenerator, reportWriter ReportWriter, version string) *Handler {
	return &Handler{
		reportGenerator: reportGenerator,
		reportWriter:    reportWriter,
		version:         version,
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
	report, err := h.reportGenerator.GenerateReport(ctx, paths, from, to, percentile, topNResources)
	if err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	err = h.reportWriter.WriteReport(format, output, report)
	if err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}
