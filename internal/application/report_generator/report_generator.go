package report_generator

import (
	"context"
	"fmt"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

// Analyzer defines the interface for analyzing log sources into statistics.
type Analyzer interface {
	Analyze(ctx context.Context, from, to time.Time, logSource ...*entities.LogSource) (*statistics.Statistics, error)
}

// ReportWriter defines the interface for writing a generated report in a specific format.
type ReportWriter interface {
	WriteReport(format string, outputPath string, report *report.Report) error
}

type GenerateReportUseCase struct {
	analyzer     Analyzer
	reportWriter ReportWriter
}

func New(analyzer Analyzer, reportWriter ReportWriter) *GenerateReportUseCase {
	return &GenerateReportUseCase{
		analyzer:     analyzer,
		reportWriter: reportWriter,
	}
}

// GenerateReport parses log files, analyzes them, and returns a report.
func (u *GenerateReportUseCase) GenerateReport(
	ctx context.Context,
	logSources []*entities.LogSource,
	from, to time.Time,
	format, output string,
) error {
	// 1. Analyze files
	stats, err := u.analyzer.Analyze(ctx, from, to, logSources...)
	if err != nil {
		return fmt.Errorf("failed to analyze files: %w", err)
	}

	// 2. Build report based on statistics
	report, err := report.NewReport(stats, logSources, from, to)
	if err != nil {
		return fmt.Errorf("failed to create report: %w", err)
	}

	// 3. Write generated report to the output path using format
	err = u.reportWriter.WriteReport(format, output, report)
	if err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}
