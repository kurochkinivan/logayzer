package log_file

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
)

// LogFile represents a log file, which can be either local or remote.
type LogFile struct {
	path     string
	isRemote bool
}

// NewLocal creates a new LogFile pointing to a local file.
func NewLocal(path string) *LogFile {
	return &LogFile{
		path:     path,
		isRemote: false,
	}
}

// NewRemote creates a new LogFile pointing to a remote file (URL).
func NewRemote(url string) *LogFile {
	return &LogFile{
		path:     url,
		isRemote: true,
	}
}

// Open opens the log file for reading.
// Returns an io.ReadCloser and an error if opening fails.
func (l *LogFile) Open() (io.ReadCloser, error) {
	if l.isRemote {
		return l.openRemote()
	}
	return l.openLocal()
}

// openRemote sends a GET request to the remote URL and returns the response body.
// Returns an error if the request fails, the file is not found (404), or the response code is not 200.
func (l *LogFile) openRemote() (io.ReadCloser, error) {
	resp, err := http.Get(l.path)
	if err != nil {
		return nil, fmt.Errorf("failed to send get request to %q: %w", l.path, err)
	}

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("remote file not found at %q", l.path)
	} else if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("got non 200 code from server: %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// openLocal opens a local file for reading.
// Returns an error if the file does not exist or is inaccessible.
func (l *LogFile) openLocal() (io.ReadCloser, error) {
	if _, err := os.Stat(l.path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("local file not found at %q", l.path)
		}
		return nil, fmt.Errorf("failed to stat local file %q: %w", l.path, err)
	}

	return os.Open(l.path)
}

// Path returns the path or URL of the LogFile.
func (l *LogFile) Path() string {
	return l.path
}

// IsRemote returns true if the LogFile is remote, false otherwise.
func (l *LogFile) IsRemote() bool {
	return l.isRemote
}
