package log_repository_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	nginx_config "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/configs/nginx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/repository/log_repository"
)

func newRepo() *log_repository.Repository {
	return log_repository.New(nginx_config.NGINXConf, nginx_config.NGINXLogFormatName, nginx_config.NGINXTimeLayout)
}

func TestNewLocalAndRemoteCreation(t *testing.T) {
	t.Parallel()

	t.Run("Local", func(t *testing.T) {
		src := entities.NewLocal("/tmp/log.log")
		assert.False(t, src.IsRemote())
		assert.Equal(t, "/tmp/log.log", src.Path())
	})

	t.Run("Remote", func(t *testing.T) {
		src := entities.NewRemote("http://example.com/log")
		assert.True(t, src.IsRemote())
		assert.Equal(t, "http://example.com/log", src.Path())
	})
}

func TestOpenLocal(t *testing.T) {
	t.Parallel()

	tmpFile, err := os.CreateTemp(t.TempDir(), "repo-test-*.log")
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"existing file", tmpFile.Name(), false},
		{"non-existent file", "/tmp/file_should_not_exist_123.log", true},
	}

	repo := newRepo()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := entities.NewLocal(tt.path)
			reader, err := repo.OpenSource(t.Context(), src)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, reader)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, reader)

			require.NoError(t, reader.Close())
		})
	}
}

func TestOpenRemote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		handler     http.HandlerFunc
		wantErr     bool
		errContains string
	}{
		{
			name: "successful GET",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("log content"))
			},
			wantErr:     false,
			errContains: "",
		},
		{
			name: "404",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantErr:     true,
			errContains: "remote file not found",
		},
		{
			name: "500 (should still return body)",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr: false,
		},
	}

	repo := newRepo()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(tt.handler)
			defer server.Close()

			src := entities.NewRemote(server.URL)

			reader, err := repo.OpenSource(t.Context(), src)

			if tt.wantErr {
				require.Error(t, err)
				require.ErrorContains(t, err, tt.errContains)
				assert.Nil(t, reader)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, reader)
			reader.Close()
		})
	}
}

func TestOpenRemote_GetError(t *testing.T) {
	t.Parallel()

	repo := newRepo()

	// несуществующий порт → всегда ошибка
	src := entities.NewRemote("http://127.0.0.1:0/unreachable")

	reader, err := repo.OpenSource(t.Context(), src)

	require.Error(t, err)
	assert.Nil(t, reader)
	assert.ErrorContains(t, err, "failed to send get request")
}

func TestOpenLocal_StatError(t *testing.T) {
	t.Parallel()

	repo := newRepo()

	// недоступный файл
	src := entities.NewLocal("/root/forbidden_12345.log")

	reader, err := repo.OpenSource(t.Context(), src)

	require.Error(t, err)
	assert.Nil(t, reader)
	assert.ErrorContains(t, err, "failed to stat local file")
}
