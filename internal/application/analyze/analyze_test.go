package analyze_test

import (
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/analyze"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

type AnalyzeTestSuite struct {
	suite.Suite
	analyzer         *analyze.LogsUseCase
	mockSourceOpener *MockSourceOpener
	from, to         time.Time
}

func TestAnalyzeTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyzeTestSuite))
}

func (s *AnalyzeTestSuite) SetupTest() {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	mockSourceOpener := NewMockSourceOpener(s.T())

	analyzer, err := analyze.New(log, mockSourceOpener)

	s.Require().NoError(err)
	s.Require().NotNil(analyzer)

	s.analyzer = analyzer
	s.mockSourceOpener = mockSourceOpener
	s.from = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	s.to = time.Now()
}

// ========== Existing tests ==========

func (s *AnalyzeTestSuite) TestAnalyze_HappyPath() {
	logEntries := []*entities.LogEntry{
		{
			RemoteAddr:    "93.180.71.3",
			RemoteUser:    "",
			LogTime:       time.Date(2015, 5, 17, 8, 5, 32, 0, time.UTC),
			Request:       entities.Request{Method: "GET", Resource: "/downloads/product_1", Protocol: "HTTP/1.1"},
			Status:        304,
			BodyBytesSent: 120,
			HTTPReferer:   "",
			HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
		{
			RemoteAddr:    "93.180.71.3",
			RemoteUser:    "",
			LogTime:       time.Date(2015, 5, 17, 8, 5, 23, 0, time.UTC),
			Request:       entities.Request{Method: "GET", Resource: "/downloads/product_1", Protocol: "HTTP/1.1"},
			Status:        304,
			BodyBytesSent: 780,
			HTTPReferer:   "",
			HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
		{
			RemoteAddr:    "80.91.33.133",
			RemoteUser:    "",
			LogTime:       time.Date(2015, 5, 17, 8, 5, 24, 0, time.UTC),
			Request:       entities.Request{Method: "GET", Resource: "/downloads/product_1", Protocol: "HTTP/1.1"},
			Status:        304,
			BodyBytesSent: 953,
			HTTPReferer:   "",
			HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.17)",
		},
	}

	mockReader := NewMockReader(s.T())
	for _, entry := range logEntries {
		mockReader.EXPECT().Next(s.T().Context()).Return(entry, nil).Once()
	}
	mockReader.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
	mockReader.EXPECT().Close().Return(nil).Once()

	logSource := entities.NewLocal("dummy.txt")
	s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource).Return(mockReader, nil).Once()

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logSource)
	s.Require().NoError(err)
	s.Require().NotNil(stat)

	s.Equal(len(logEntries), stat.TotalRequestsCount())
	s.InEpsilon((120+780+953)/(float64(len(logEntries))), stat.ResponseSizeAvg(), 1e-2)
	s.Equal(953, stat.ResponseSizeMax())
}

func (s *AnalyzeTestSuite) TestAnalyze_NoFiles() {
	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to)
	s.Require().NoError(err)
	s.Nil(stat)
}

func (s *AnalyzeTestSuite) TestAnalyze_EmptyFile() {
	mockReader := NewMockReader(s.T())
	mockReader.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
	mockReader.EXPECT().Close().Return(nil).Once()

	logSource := entities.NewLocal("empty.txt")
	s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource).Return(mockReader, nil).Once()

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logSource)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(0, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_OutOfTimeRange() {
	s.from = time.Now().Add(time.Hour)
	s.to = time.Now().Add(2 * time.Hour)

	logEntry := &entities.LogEntry{
		RemoteAddr:    "93.180.71.3",
		RemoteUser:    "",
		LogTime:       time.Date(2015, 5, 17, 8, 5, 32, 0, time.UTC),
		Request:       entities.Request{Method: "GET", Resource: "/downloads/product_1", Protocol: "HTTP/1.1"},
		Status:        304,
		BodyBytesSent: 120,
		HTTPReferer:   "",
		HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
	}

	mockReader := NewMockReader(s.T())
	mockReader.EXPECT().Next(s.T().Context()).Return(logEntry, nil).Once()
	mockReader.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
	mockReader.EXPECT().Close().Return(nil).Once()

	logSource := entities.NewLocal("outofrange.txt")
	s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource).Return(mockReader, nil).Once()

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logSource)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(0, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_InvalidLines() {
	logEntry := &entities.LogEntry{
		RemoteAddr:    "93.180.71.3",
		RemoteUser:    "",
		LogTime:       time.Date(2015, 5, 17, 8, 5, 32, 0, time.UTC),
		Request:       entities.Request{Method: "GET", Resource: "/downloads/product_1", Protocol: "HTTP/1.1"},
		Status:        304,
		BodyBytesSent: 120,
		HTTPReferer:   "",
		HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
	}

	mockReader := NewMockReader(s.T())
	mockReader.EXPECT().Next(s.T().Context()).Return(nil, errors.New("invalid line")).Once()
	mockReader.EXPECT().Next(s.T().Context()).Return(logEntry, nil).Once()
	mockReader.EXPECT().Next(s.T().Context()).Return(nil, errors.New("another invalid")).Once()
	mockReader.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
	mockReader.EXPECT().Close().Return(nil).Once()

	logSource := entities.NewLocal("invalid.txt")
	s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource).Return(mockReader, nil).Once()

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logSource)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(1, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_MultipleFiles() {
	logEntry1 := &entities.LogEntry{
		RemoteAddr:    "93.180.71.3",
		RemoteUser:    "",
		LogTime:       time.Date(2015, 5, 17, 8, 5, 32, 0, time.UTC),
		Request:       entities.Request{Method: "GET", Resource: "/downloads/product_1", Protocol: "HTTP/1.1"},
		Status:        304,
		BodyBytesSent: 120,
		HTTPReferer:   "",
		HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
	}

	logEntry2 := &entities.LogEntry{
		RemoteAddr:    "217.168.17.5",
		RemoteUser:    "",
		LogTime:       time.Date(2015, 5, 17, 8, 5, 34, 0, time.UTC),
		Request:       entities.Request{Method: "GET", Resource: "/downloads/product_2", Protocol: "HTTP/1.1"},
		Status:        200,
		BodyBytesSent: 490,
		HTTPReferer:   "",
		HTTPUserAgent: "Debian APT-HTTP/1.3 (0.8.10.3)",
	}

	mockReader1 := NewMockReader(s.T())
	mockReader1.EXPECT().Next(s.T().Context()).Return(logEntry1, nil).Once()
	mockReader1.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
	mockReader1.EXPECT().Close().Return(nil).Once()

	mockReader2 := NewMockReader(s.T())
	mockReader2.EXPECT().Next(s.T().Context()).Return(logEntry2, nil).Once()
	mockReader2.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
	mockReader2.EXPECT().Close().Return(nil).Once()

	logSource1 := entities.NewLocal("file1.txt")
	logSource2 := entities.NewLocal("file2.txt")
	s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource1).Return(mockReader1, nil).Once()
	s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource2).Return(mockReader2, nil).Once()

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logSource1, logSource2)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(2, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_FileNotFound() {
	logSource := entities.NewLocal("/nonexistent/path.txt")
	s.mockSourceOpener.EXPECT().
		OpenSource(s.T().Context(), logSource).
		Return(nil, errors.New("failed to open file")).
		Once()

	_, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logSource)
	s.ErrorContains(err, "failed to open file")
}

func (s *AnalyzeTestSuite) TestAnalyze_TimeRange_Table() {
	logEntry := &entities.LogEntry{
		RemoteAddr:    "93.180.71.3",
		RemoteUser:    "",
		LogTime:       time.Date(2020, 1, 10, 10, 0, 0, 0, time.UTC),
		Request:       entities.Request{Method: "GET", Resource: "/x", Protocol: "HTTP/1.1"},
		Status:        200,
		BodyBytesSent: 100,
		HTTPReferer:   "",
		HTTPUserAgent: "ua",
	}

	ts := logEntry.LogTime

	tests := []struct {
		name    string
		from    time.Time
		to      time.Time
		wantCnt int
	}{
		{
			name:    "from=nil to=nil → include all",
			from:    time.Time{},
			to:      time.Time{},
			wantCnt: 1,
		},
		{
			name:    "from=ts to=nil → include",
			from:    ts,
			to:      time.Time{},
			wantCnt: 1,
		},
		{
			name:    "from=ts+1ns to=nil → exclude",
			from:    ts.Add(time.Nanosecond),
			to:      time.Time{},
			wantCnt: 0,
		},
		{
			name:    "from=nil to=ts → include",
			from:    time.Time{},
			to:      ts,
			wantCnt: 1,
		},
		{
			name:    "from=nil to=ts-1ns → exclude",
			from:    time.Time{},
			to:      ts.Add(-time.Nanosecond),
			wantCnt: 0,
		},
		{
			name:    "[ts, ts] inclusive → include",
			from:    ts,
			to:      ts,
			wantCnt: 1,
		},
		{
			name:    "[ts+1ns, ts+1ns] both outside → exclude",
			from:    ts.Add(time.Nanosecond),
			to:      ts.Add(time.Nanosecond),
			wantCnt: 0,
		},
		{
			name:    "[ts-1ns, ts+1ns] → include",
			from:    ts.Add(-time.Nanosecond),
			to:      ts.Add(time.Nanosecond),
			wantCnt: 1,
		},
		{
			name:    "[ts+1ns, ts-1ns] invalid range → exclude",
			from:    ts.Add(time.Nanosecond),
			to:      ts.Add(-time.Nanosecond),
			wantCnt: 0,
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			mockReader := NewMockReader(s.T())
			mockReader.EXPECT().Next(s.T().Context()).Return(logEntry, nil).Once()
			mockReader.EXPECT().Next(s.T().Context()).Return(nil, io.EOF).Once()
			mockReader.EXPECT().Close().Return(nil).Once()

			logSource := entities.NewLocal("timerange.txt")
			s.mockSourceOpener.EXPECT().OpenSource(s.T().Context(), logSource).Return(mockReader, nil).Once()

			stat, err := s.analyzer.Analyze(s.T().Context(), tc.from, tc.to, logSource)
			s.Require().NoError(err)
			s.Require().NotNil(stat)
			s.Equal(tc.wantCnt, stat.TotalRequestsCount())
		})
	}
}
