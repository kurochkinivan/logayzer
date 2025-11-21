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
	Analyze(ctx context.Context, from time.Time, to time.Time, logFiles ...*log_file.LogFile) (*statistics.Statistics, error)
}

type GenerateReportUseCase struct {
	logParser LogParser
	analyzer  Analyzer
}

func New(logParser LogParser, analyzer Analyzer) *GenerateReportUseCase {
	return &GenerateReportUseCase{
		logParser: logParser,
		analyzer:  analyzer,
	}
}

// GenerateReport parses log files, analyzes them, and returns a report.
func (u *GenerateReportUseCase) GenerateReport(
	ctx context.Context,
	paths []string,
	from, to time.Time,
	p95 float64,
	topN int,
) (*report.Report, error) {
	// 1. Parse files and convert them to []*domain.LogFile
	logFiles, err := u.logParser.ParseLogFiles(paths...)
	if err != nil {
		return nil, fmt.Errorf("failed to parse log files: %w", err)
	}

	// 2. Analyze files
	stats, err := u.analyzer.Analyze(ctx, from, to, logFiles...)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze files: %w", err)
	}

	// 3. Build report based on statistics
	rep, err := report.NewReport(stats, paths, from, to, p95, topN)
	if err != nil {
		return nil, fmt.Errorf("failed to create report: %w", err)
	}

	return rep, nil
}
