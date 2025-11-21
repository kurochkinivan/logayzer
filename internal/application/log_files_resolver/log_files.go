package log_files_resolver

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/set"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/sl"
)

// ResolveLogFilesUseCase handles resolution of local and remote log files.
type ResolveLogFilesUseCase struct {
	log *slog.Logger
}

// New creates a new instance of ResolveLogFilesUseCase.
func New(log *slog.Logger) *ResolveLogFilesUseCase {
	return &ResolveLogFilesUseCase{
		log: log,
	}
}

// ParseLogFiles parses a list of paths into LogFile objects, handling both local and remote files.
func (u *ResolveLogFilesUseCase) ParseLogFiles(paths ...string) ([]*log_file.LogFile, error) {
	u.log.Info("parsing log files", slog.Any("paths", paths))

	var logFiles []*log_file.LogFile
	logFilesSet := set.New[string](0)

	for _, path := range paths {
		log := u.log.With(slog.String("path", path))

		// Handle remote files
		if u.isRemote(path) {
			log.Debug("Detected remote file")
			logFile, err := u.processRemote(log, path)
			if err != nil {
				return nil, fmt.Errorf("failed to process remote file: %w", err)
			}

			if logFilesSet.Has(logFile.Path()) {
				log.Debug("Has met file more than one time, skipping", slog.String("file_path", logFile.Path()))
				continue
			}
			logFiles = append(logFiles, logFile)
			logFilesSet.Add(logFile.Path())
			log.Info("Successfully added remote file")

			continue
		}

		// Handle local files or glob patterns
		log.Debug("Detected local file or glob")
		localFiles, err := u.processLocal(log, path)
		if err != nil {
			log.Error("Failed to process local files", sl.Err(err))
			return nil, fmt.Errorf("failed to process local files: %w", err)
		}

		for _, localFile := range localFiles {
			if logFilesSet.Has(localFile.Path()) {
				log.Debug("Has met file more than one time, skipping", slog.String("file_path", localFile.Path()))
				continue
			}

			logFiles = append(logFiles, localFile)
			logFilesSet.Add(localFile.Path())
			log.Info("Successfully added local file", slog.String("file_path", localFile.Path()))
		}
	}

	u.log.Info("Finished parsing all log files", slog.Int("total_files", len(logFiles)))

	return logFiles, nil
}

// processLocal resolves local files using glob patterns and returns LogFile objects.
func (u *ResolveLogFilesUseCase) processLocal(log *slog.Logger, path string) ([]*log_file.LogFile, error) {
	var logFiles []*log_file.LogFile

	matches, err := filepath.Glob(path)
	if err != nil {
		return nil, fmt.Errorf("ivalid glob pattern %q: %w", path, err)
	}

	if len(matches) == 0 {
		return nil, fmt.Errorf("no files found for the given glob pattern %q", path)
	}

	for _, match := range matches {
		log.Debug("Adding local file", slog.String("path", match))
		logFiles = append(logFiles, log_file.NewLocal(match))
	}

	return logFiles, nil
}

// processRemote checks if a remote file exists and returns a LogFile object.
func (u *ResolveLogFilesUseCase) processRemote(log *slog.Logger, path string) (*log_file.LogFile, error) {
	log.Debug("Processing remote file")

	resp, err := http.Head(path)
	if err != nil {
		return nil, fmt.Errorf("failed to ping remote file %q: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("remote file not found at %q", path)
	}

	log.Debug("Remote file exists")
	return log_file.NewRemote(path), nil
}

// isRemote determines if a path is a remote URL.
func (u *ResolveLogFilesUseCase) isRemote(path string) bool {
	parsedURL, err := url.Parse(path)
	if err != nil {
		return false
	}

	return parsedURL.Scheme != "" && parsedURL.Host != ""
}
