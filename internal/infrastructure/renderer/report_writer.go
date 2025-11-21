package renderer

import (
	"fmt"
	"io"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
)

type ReportWriter struct{}

func New() *ReportWriter {
	return &ReportWriter{}
}

type Writer interface {
	Write(w io.Writer, report *Report) error
}

func (rw *ReportWriter) WriteReport(format, outputPath string, report *report.Report) error {
	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file for report: %w", err)
	}
	defer f.Close()

	writer, err := rw.Writer(format)
	if err != nil {
		return fmt.Errorf("failed to get writer by format: %w", err)
	}

	local := NewLocalReport(report)
	if err := writer.Write(f, local); err != nil {
		return fmt.Errorf("failed to write report to file: %w", err)
	}

	return nil
}

func (rw *ReportWriter) Writer(format string) (Writer, error) {
	var writer Writer
	f := entities.Format(format)

	switch f {
	case entities.FormatJSON:
		writer = NewJSONWriter()
	case entities.FormatMarkdown:
		writer = NewMarkdownWriter()
	case entities.FormatADOC:
		writer = NewAdocWriter()
	default:
		return nil, fmt.Errorf("unknown format %q", format)
	}
	return writer, nil
}
