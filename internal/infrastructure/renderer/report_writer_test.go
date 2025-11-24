package renderer_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/renderer"
)

const (
	epsilon = 1e-2
)

func TestWriteReportJSON(t *testing.T) {
	rw := renderer.New()
	report := getReport()

	outputPath := filepath.Join(t.TempDir(), "test_report.json")
	format := entities.FormatJSON.String()

	err := rw.WriteReport(format, outputPath, report)
	require.NoError(t, err)

	data, err := os.ReadFile(outputPath)
	require.NoError(t, err)

	var got renderer.Report
	require.NoError(t, json.Unmarshal(data, &got))

	assert.ElementsMatch(t, report.Files, got.Files)
	assert.Equal(t, report.TotalRequestsCount, got.TotalRequestsCount)
	assert.InEpsilon(t, report.ResponseSizeInBytes.Average, got.ResponseSizeInBytes.Average, epsilon)
	assert.Equal(t, report.ResponseSizeInBytes.Max, got.ResponseSizeInBytes.Max)
	assert.Equal(t, report.ResponseSizeInBytes.P95, got.ResponseSizeInBytes.P95)
	assert.ElementsMatch(t, report.UniqueProtocols, got.UniqueProtocols)
}

func TestWriteReportMarkdown(t *testing.T) {
	rw := renderer.New()
	rep := getReport()

	outputPath := filepath.Join(t.TempDir(), "report.md")
	format := entities.FormatMarkdown.String()

	require.NoError(t, rw.WriteReport(format, outputPath, rep))

	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	s := string(content)

	assert.Contains(t, s, "# Отчет по анализу логов")
	assert.Contains(t, s, "## Общая информация")
	assert.Contains(t, s, "/index.html")
	assert.Contains(t, s, "HTTP/1.1")
}

func TestWriteReportAdoc(t *testing.T) {
	rw := renderer.New()
	rep := getReport()

	outputPath := filepath.Join(t.TempDir(), "report.adoc")
	format := entities.FormatADOC.String()

	require.NoError(t, rw.WriteReport(format, outputPath, rep))

	content, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	s := string(content)

	assert.Contains(t, s, "= Отчет по анализу логов")
	assert.Contains(t, s, "Общая информация")
	assert.Contains(t, s, "Запрашиваемые ресурсы")
	assert.Contains(t, s, "Коды ответа")
	assert.Contains(t, s, "Статистика по дням недели")
	assert.Contains(t, s, "Уникальные протоколы")
}

func getReport() *report.Report {
	return &report.Report{
		Files:              []string{"test.log"},
		From:               time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		To:                 time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC),
		TotalRequestsCount: 100,
		ResponseSizeInBytes: report.ResponseSizeInBytes{
			Average: 512,
			Max:     1024,
			P95:     800,
		},
		Resources: []report.ResourceStats{
			{Resource: "/index.html", Count: 50},
		},
		ResponseCodes: []report.ResponseCodeStats{
			{Code: 200, Count: 80},
			{Code: 404, Count: 20},
		},
		RequestsPerWeekday: []report.RequestsPerWeekdayStats{
			{Weekday: 0, RequestsCount: 10, RequestsPercentage: 10.0},
		},
		UniqueProtocols: []string{"HTTP/1.1"},
	}
}
