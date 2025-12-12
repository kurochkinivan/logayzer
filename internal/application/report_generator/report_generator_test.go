package report_generator_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/report_generator"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

func TestGenerateReport_HappyPath(t *testing.T) {
	ctx := t.Context()
	from, to := time.Now().Add(-time.Hour), time.Now()
	format, output := "json", "report.json"

	logFile1, logFile2 := entities.NewLocal("a.log"), entities.NewLocal("b.log")
	logFiles := []*entities.LogSource{logFile1, logFile2}

	stat, err := statistics.New(statistics.DefaultAccuracy)
	require.NoError(t, err)

	analyzer := NewMockAnalyzer(t)
	analyzer.EXPECT().Analyze(ctx, from, to, logFiles).Return(stat, nil)

	reportWriter := NewMockReportWriter(t)
	reportWriter.EXPECT().WriteReport(format, output, mock.Anything).Return(nil)

	generator := report_generator.New(analyzer, reportWriter)

	err = generator.GenerateReport(t.Context(), logFiles, from, to, format, output)
	require.NoError(t, err)
}
