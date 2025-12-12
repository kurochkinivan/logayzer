package nginx_test

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	nginx_config "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/configs/nginx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_reader"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_reader/nginx"
)

func newLogsReader(file io.ReadCloser) (*nginx.LogReader, error) {
	return nginx.NewLogReader(
		file,
		nginx_config.NGINXConf,
		nginx_config.NGINXLogFormatName,
		nginx_config.NGINXTimeLayout,
	)
}

func TestLogReader_ParseRealNginxLine(t *testing.T) {
	t.Parallel()

	line := `93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 0 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"` + "\n"

	file := io.NopCloser(bytes.NewBufferString(line))
	r, err := newLogsReader(file)
	require.NoError(t, err)

	entry, err := r.Next(context.Background())
	require.NoError(t, err)

	require.Equal(t, "93.180.71.3", entry.RemoteAddr)
	require.Equal(t, "-", entry.RemoteUser)

	// Проверяем время
	wantTime, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "17/May/2015:08:05:32 +0000")
	require.True(t, entry.LogTime.Equal(wantTime))

	// Request
	require.Equal(t, "GET", entry.Request.Method)
	require.Equal(t, "/downloads/product_1", entry.Request.Resource)
	require.Equal(t, "HTTP/1.1", entry.Request.Protocol)

	require.Equal(t, 304, entry.Status)
	require.Equal(t, 0, entry.BodyBytesSent)

	require.Equal(t, "-", entry.HTTPReferer)
	require.Equal(t, "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)", entry.HTTPUserAgent)
}

func TestLogReader_EOF(t *testing.T) {
	t.Parallel()

	file := io.NopCloser(bytes.NewBuffer(nil))

	r, err := newLogsReader(file)
	require.NoError(t, err)

	_, err = r.Next(context.Background())
	require.ErrorIs(t, err, io.EOF)
}

func TestLogReader_InvalidLine(t *testing.T) {
	t.Parallel()

	file := io.NopCloser(bytes.NewBufferString("garbage\n"))

	r, err := newLogsReader(file)
	require.NoError(t, err)

	_, err = r.Next(context.Background())
	require.Error(t, err)
	require.ErrorIs(t, err, log_reader.ErrInvalidLine)
}

func TestLogReader_Close(t *testing.T) {
	t.Parallel()

	file := io.NopCloser(bytes.NewBuffer(nil))
	r, err := newLogsReader(file)
	require.NoError(t, err)

	require.NoError(t, r.Close())
}
