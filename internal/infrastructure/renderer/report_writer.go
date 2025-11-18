package renderer

import (
	"fmt"
	"io"
	"os"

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

	local := NewLocalReport(report)

	var writer Writer
	switch format {
	case "json":
		writer = NewJSONWriter()
	case "markdown":
		writer = NewMarkdownWriter()
	case "adoc":
		writer = NewAdocWriter()
	default:
		return fmt.Errorf("unknown format %q", format)
	}

	if err := writer.Write(f, local); err != nil {
		return fmt.Errorf("failed to write report to file: %w", err)
	}

	return nil
}
