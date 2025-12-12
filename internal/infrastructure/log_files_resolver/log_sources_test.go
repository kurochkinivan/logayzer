package log_files_resolver_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/suite"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_files_resolver"
)

type LogFilesResolverTestSuite struct {
	suite.Suite
	resolver         *log_files_resolver.Resolver
	tmp1, tmp2, tmp3 *os.File
	tempDir          string
}

func TestLogFilesResolverTestSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(LogFilesResolverTestSuite))
}

func (s *LogFilesResolverTestSuite) SetupTest() {
	log := slog.New(slog.DiscardHandler)
	s.resolver = log_files_resolver.New(log)
	s.tempDir = s.T().TempDir()

	var err error
	s.tmp1, err = os.CreateTemp(s.tempDir, "*.txt")
	s.Require().NoError(err)
	s.Require().NoError(s.tmp1.Close())

	s.tmp2, err = os.CreateTemp(s.tempDir, "*.txt")
	s.Require().NoError(err)
	s.Require().NoError(s.tmp2.Close())

	s.tmp3, err = os.CreateTemp(s.tempDir, "*.txt")
	s.Require().NoError(err)
	s.Require().NoError(s.tmp3.Close())
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_SingleLocalFile_HappyPath() {
	tmp := s.tmp1
	logFiles, err := s.resolver.ResolveLogFiles(tmp.Name())
	s.Require().NoError(err)

	s.Require().Len(logFiles, 1)
	file := logFiles[0]

	s.Equal(tmp.Name(), file.Path())
	s.False(file.IsRemote())
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_SeveralLocalFiles_HappyPath() {
	paths := []string{s.tmp1.Name(), s.tmp2.Name(), s.tmp3.Name()}

	logFiles, err := s.resolver.ResolveLogFiles(paths...)
	s.Require().NoError(err)

	s.Require().Len(logFiles, 3)
	fileNames := []string{logFiles[0].Path(), logFiles[1].Path(), logFiles[2].Path()}

	s.ElementsMatch(paths, fileNames)
	s.False(logFiles[0].IsRemote())
	s.False(logFiles[1].IsRemote())
	s.False(logFiles[2].IsRemote())
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_GlobPattern_HappyPath() {
	// s.tempDir has 3 *.txt files already created in SetupTest
	globPattern := filepath.Join(s.tempDir, "*.txt")

	logFiles, err := s.resolver.ResolveLogFiles(globPattern)
	s.Require().NoError(err)

	s.Require().Len(logFiles, 3)
	expectedPaths := []string{s.tmp1.Name(), s.tmp2.Name(), s.tmp3.Name()}
	actualPaths := make([]string, len(logFiles))
	for i, lf := range logFiles {
		actualPaths[i] = lf.Path()
		s.False(lf.IsRemote())
	}

	s.ElementsMatch(expectedPaths, actualPaths)
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_GlobPattern_NoMatches() {
	// Create a glob that matches nothing
	globPattern := filepath.Join(s.tempDir, "nonexistent*.txt")

	_, err := s.resolver.ResolveLogFiles(globPattern)
	s.Require().Error(err)
	s.ErrorContains(err, "no files found for the given glob pattern")
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_DuplicatesSkipped_Local() {
	paths := []string{s.tmp1.Name(), s.tmp1.Name(), s.tmp2.Name()}

	logFiles, err := s.resolver.ResolveLogFiles(paths...)
	s.Require().NoError(err)

	s.Require().Len(logFiles, 2)
	expectedPaths := []string{s.tmp1.Name(), s.tmp2.Name()}
	actualPaths := []string{logFiles[0].Path(), logFiles[1].Path()}

	s.ElementsMatch(expectedPaths, actualPaths)
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_RemoteFile_HappyPath() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	remoteURL := server.URL

	logFiles, err := s.resolver.ResolveLogFiles(remoteURL)
	s.Require().NoError(err)

	s.Require().Len(logFiles, 1)
	file := logFiles[0]

	s.Equal(remoteURL, file.Path())
	s.True(file.IsRemote())
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_RemoteFile_NotFound() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	remoteURL := server.URL

	_, err := s.resolver.ResolveLogFiles(remoteURL)
	s.Require().Error(err)
	s.ErrorContains(err, "remote file not found at")
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_MixedLocalAndRemote() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	localPath := s.tmp1.Name()
	remoteURL := server.URL
	paths := []string{localPath, remoteURL}

	logFiles, err := s.resolver.ResolveLogFiles(paths...)
	s.Require().NoError(err)

	s.Require().Len(logFiles, 2)
	files := []string{logFiles[0].Path(), logFiles[1].Path()}

	s.ElementsMatch(paths, files)
	s.False(logFiles[0].IsRemote())
	s.True(logFiles[1].IsRemote())
}

func (s *LogFilesResolverTestSuite) TestResolveLogFiles_EmptyInput() {
	logFiles, err := s.resolver.ResolveLogFiles()
	s.Require().NoError(err)
	s.Require().Empty(logFiles)
}
