package log_repository

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/analyze"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_reader/nginx"
)

type Repository struct {
	nginxConf          []byte
	nginxLogFormatName string
	nginxTimeLayout    string
}

func New(
	nginxConf []byte,
	nginxLogFormatName string,
	nginxTimeLayout string,
) *Repository {
	return &Repository{
		nginxConf:          nginxConf,
		nginxLogFormatName: nginxLogFormatName,
		nginxTimeLayout:    nginxTimeLayout,
	}
}

func (r *Repository) OpenSource(ctx context.Context, source *entities.LogSource) (analyze.Reader, error) {
	var file io.ReadCloser
	var err error

	if source.IsRemote() {
		file, err = r.openRemote(ctx, source)
	} else {
		file, err = r.openLocal(source)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to open source: %w", err)
	}

	return nginx.NewLogReader(
		file,
		r.nginxConf,
		r.nginxLogFormatName,
		r.nginxTimeLayout,
	)
}

// openRemote sends a GET request to the remote URL and returns the response body.
// Returns an error if the request fails or the source is not found (404).
func (r *Repository) openRemote(ctx context.Context, source *entities.LogSource) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.Path(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request to %q: %w", source.Path(), err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send get request to %q: %w", source.Path(), err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("remote file not found at %q", source.Path())
	}

	return resp.Body, nil
}

// openLocal opens a local source for reading.
// Returns an error if the source does not exist or is inaccessible.
func (r *Repository) openLocal(source *entities.LogSource) (io.ReadCloser, error) {
	if _, err := os.Stat(source.Path()); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("local file not found at %q", source.Path())
		}
		return nil, fmt.Errorf("failed to stat local file %q: %w", source.Path(), err)
	}

	return os.Open(source.Path())
}
