package terminal_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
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

	logSources := []*entities.LogSource{
		entities.NewLocal("a.log"),
	}

	// mocks
	resolver := NewMockLogFilesResolver(t)
	resolver.EXPECT().ResolveLogFiles(paths).Return(logSources, nil)

	gen := NewMockReportGenerator(t)
	gen.EXPECT().GenerateReport(ctx, logSources, from, to, format, output).Return(nil)

	h := terminal.New(resolver, gen, version)

	err := h.AnalyzeWithFlags(ctx, paths, format, output, from, to)
	require.NoError(t, err)
}
