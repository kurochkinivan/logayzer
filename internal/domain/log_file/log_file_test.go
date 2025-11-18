package log_file_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
)

func TestNewLocalAndRemoteCreation(t *testing.T) {
	t.Parallel()
	t.Run("NewLocal", func(t *testing.T) {
		path := "/tmp/somefile.log"
		f := log_file.NewLocal(path)
		assert.False(t, f.IsRemote())
		assert.Equal(t, path, f.Path())
	})

	t.Run("NewRemote", func(t *testing.T) {
		path := "http://example.com/log"
		f := log_file.NewRemote(path)
		assert.True(t, f.IsRemote())
		assert.Equal(t, path, f.Path())
	})
}

func TestOpenLocal(t *testing.T) {
	t.Parallel()

	// create temp file
	tmpFile, err := os.CreateTemp(t.TempDir(), "logfile-test-*.log")
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"existing file", tmpFile.Name(), false},
		{"non-existent file", "/tmp/this_file_should_not_exist.log", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := log_file.NewLocal(tt.path)
			rc, err := f.Open()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, rc)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, rc)

			require.NoError(t, rc.Close())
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
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("log content"))
			},
			wantErr:     false,
			errContains: "",
		},
		{
			name: "404 not found",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantErr:     true,
			errContains: "remote file not found",
		},
		{
			name: "server error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErr:     true,
			errContains: "got non 200 code from server",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			f := log_file.NewRemote(server.URL)
			rc, err := f.Open()

			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				assert.Nil(t, rc)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, rc)

			content, err := io.ReadAll(rc)
			assert.NoError(t, err)
			assert.NotEmpty(t, content)

			require.NoError(t, rc.Close())
		})
	}
}

func TestOpenRemote_GetError(t *testing.T) {
	t.Parallel()

	f := log_file.NewRemote("http://127.0.0.1:0/unreachable")

	rc, err := f.Open()
	require.Error(t, err)
	assert.Nil(t, rc)
	assert.ErrorContains(t, err, "failed to send get request")
}

func TestOpenLocal_StatError(t *testing.T) {
	t.Parallel()

	path := "/root/forbidden_file.log"
	f := log_file.NewLocal(path)

	rc, err := f.Open()
	require.Error(t, err)
	assert.Nil(t, rc)
	assert.ErrorContains(t, err, "failed to stat local file")
}
