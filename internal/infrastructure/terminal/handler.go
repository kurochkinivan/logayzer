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
)

type Handler struct {
	reportGenerator ReportGenerator
	reportWriter    ReportWriter
	version         string
}

type ReportGenerator interface {
	GenerateReport(ctx context.Context, paths []string, from, to time.Time, percentile float64, topNResorces int) (*report.Report, error)
}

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

func (h *Handler) AnalyzeCommand(ctx context.Context, cmd *cli.Command) error {
	paths := cmd.StringSlice("path")
	format := cmd.String("format")
	output := cmd.String("output")
	from := cmd.Timestamp("from")
	to := cmd.Timestamp("to")

	report, err := h.reportGenerator.GenerateReport(ctx, paths, from, to, percentile, topNResources)
	if err != nil {
		return cli.Exit(fmt.Errorf("failed to generate report: %w", err), ExitCodeUnexpectedErr)
	}

	if err := h.reportWriter.WriteReport(format, output, report); err != nil {
		return cli.Exit(fmt.Errorf("failed to write report: %w", err), ExitCodeUnexpectedErr)
	}

	return nil
}
