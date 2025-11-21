package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/terminal"
)

const (
	version = "1.0.0"
)

func TestAnalyzeWithFlags_HappyPath(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	paths := []string{"a.log", "b.log"}
	format := "json"
	output := "/tmp/out.json"
	from := time.Now().Add(-time.Hour)
	to := time.Now()

	// expected report returned by GenerateReport
	rep := &report.Report{}

	// mocks
	gen := NewMockReportGenerator(t)
	gen.EXPECT().GenerateReport(ctx, paths, from, to, 0.95, 10).Return(rep, nil)

	wr := NewMockReportWriter(t)
	wr.EXPECT().WriteReport(format, output, rep).Return(nil)

	h := terminal.New(gen, wr, version)

	err := h.AnalyzeWithFlags(ctx, paths, format, output, from, to)
	require.NoError(t, err)
}
