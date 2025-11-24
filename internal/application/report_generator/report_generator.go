package report_generator

import (
	"context"
	"fmt"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

// LogParser defines the interface for parsing log files into LogFile objects.
type LogParser interface {
	ParseLogFiles(paths ...string) ([]*log_file.LogFile, error)
}

// Analyzer defines the interface for analyzing log files into statistics.
type Analyzer interface {
	Analyze(ctx context.Context, from, to time.Time, logFiles ...*log_file.LogFile) (*statistics.Statistics, error)
}

// ReportWriter defines the interface for writing a generated report in a specific format.
type ReportWriter interface {
	WriteReport(format string, outputPath string, report *report.Report) error
}

type GenerateReportUseCase struct {
	logParser    LogParser
	analyzer     Analyzer
	reportWriter ReportWriter
}

func New(logParser LogParser, analyzer Analyzer, reportWriter ReportWriter) *GenerateReportUseCase {
	return &GenerateReportUseCase{
		logParser:    logParser,
		analyzer:     analyzer,
		reportWriter: reportWriter,
	}
}

// GenerateReport parses log files, analyzes them, and returns a report.
func (u *GenerateReportUseCase) GenerateReport(
	ctx context.Context,
	paths []string,
	from, to time.Time,
	format, output string,
) error {
	// 1. Parse files and convert them to []*domain.LogFile
	logFiles, err := u.logParser.ParseLogFiles(paths...)
	if err != nil {
		return fmt.Errorf("failed to parse log files: %w", err)
	}

	// 2. Analyze files
	stats, err := u.analyzer.Analyze(ctx, from, to, logFiles...)
	if err != nil {
		return fmt.Errorf("failed to analyze files: %w", err)
	}

	// 3. Build report based on statistics
	report, err := report.NewReport(stats, logFiles, from, to)
	if err != nil {
		return fmt.Errorf("failed to create report: %w", err)
	}

	// 4. Write generated report to the output path using format
	err = u.reportWriter.WriteReport(format, output, report)
	if err != nil {
		return fmt.Errorf("failed to write report: %w", err)
	}

	return nil
}
