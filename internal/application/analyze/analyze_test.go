package analyze_test

import (
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	nginx_config "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/configs/nginx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application/analyze"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
)

const (
	epsilon = 1e-2
)

type AnalyzeTestSuite struct {
	suite.Suite
	analyzer *analyze.LogsUseCase
	from, to time.Time
}

func TestAnalyzeTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyzeTestSuite))
}

func (s *AnalyzeTestSuite) SetupTest() {
	log := slog.New(slog.DiscardHandler)
	analyzer, err := analyze.New(
		log,
		nginx_config.NGINXConf,
		nginx_config.NGINXLogFormatName,
		nginx_config.NGINXTimeLayout,
	)
	s.Require().NoError(err)
	s.Require().NotNil(analyzer)

	s.analyzer = analyzer
	s.from = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC) // 1st of January, 2000
	s.to = time.Now()                                    // now
}

func (s *AnalyzeTestSuite) TestAnalyze_HappyPath() {
	tmpContent := []string{
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
		`93.180.71.3 - - [17/May/2015:08:05:23 +0000] "GET /downloads/product_1 HTTP/1.1" 304 780 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
		`80.91.33.133 - - [17/May/2015:08:05:24 +0000] "GET /downloads/product_1 HTTP/1.1" 304 953 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.17)"`,
	}

	tmp, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	for _, contentLine := range tmpContent {
		_, err = tmp.WriteString(contentLine + "\n")
		s.Require().NoError(err)
	}
	s.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logfiles...)
	s.Require().NoError(err)
	s.Require().NotNil(stat)

	s.Equal(len(tmpContent), stat.TotalRequestsCount())
	s.InEpsilon((120+780+953)/(float64(len(tmpContent))), stat.ResponseSizeAvg(), epsilon)
	s.Equal(953, stat.ResponseSizeMax())

	quantile, err := stat.ResponseSizeQuantile(0.95)
	s.Require().NoError(err)
	s.InEpsilon(780, quantile, epsilon)

	topResources, err := stat.TopNRequestedResources(10)
	s.Require().NoError(err)
	s.NotEmpty(topResources)

	weekdayStat := stat.RequestsPerWeekday()
	s.NotNil(weekdayStat)

	codesStat := stat.ResponseCodes()
	s.NotEmpty(codesStat)
}

func (s *AnalyzeTestSuite) TestAnalyze_NoFiles() {
	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to)
	s.Require().NoError(err)
	s.Nil(stat)
}

func (s *AnalyzeTestSuite) TestAnalyze_EmptyFile() {
	tmp, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	s.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logfiles...)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(0, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_OutOfTimeRange() {
	s.from = time.Now().Add(time.Hour)
	s.to = time.Now().Add(2 * time.Hour)

	tmpContent := []string{
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
	}

	tmp, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	for _, contentLine := range tmpContent {
		_, err = tmp.WriteString(contentLine + "\n")
		s.Require().NoError(err)
	}
	s.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logfiles...)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(0, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_InvalidLines() {
	tmpContent := []string{
		`invalid line`,
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
		`another invalid`,
	}

	tmp, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	for _, contentLine := range tmpContent {
		_, err = tmp.WriteString(contentLine + "\n")
		s.Require().NoError(err)
	}
	s.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logfiles...)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	// Only one valid line, others skipped
	s.Equal(1, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_MultipleFiles() {
	tmpContent1 := []string{
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
	}

	tmp1, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	for _, contentLine := range tmpContent1 {
		_, err = tmp1.WriteString(contentLine + "\n")
		s.Require().NoError(err)
	}
	s.Require().NoError(tmp1.Close())

	tmpContent2 := []string{
		`217.168.17.5 - - [17/May/2015:08:05:34 +0000] "GET /downloads/product_2 HTTP/1.1" 200 490 "-" "Debian APT-HTTP/1.3 (0.8.10.3)"`,
	}

	tmp2, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	for _, contentLine := range tmpContent2 {
		_, err = tmp2.WriteString(contentLine + "\n")
		s.Require().NoError(err)
	}
	s.Require().NoError(tmp2.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp1.Name()),
		log_file.NewLocal(tmp2.Name()),
	}

	stat, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logfiles...)
	s.Require().NoError(err)
	s.Require().NotNil(stat)
	s.Equal(2, stat.TotalRequestsCount())
}

func (s *AnalyzeTestSuite) TestAnalyze_FileNotFound() {
	logfiles := []*log_file.LogFile{
		log_file.NewLocal("/nonexistent/path.txt"),
	}

	_, err := s.analyzer.Analyze(s.T().Context(), s.from, s.to, logfiles...)
	s.ErrorContains(err, "failed to open file")
}

func (s *AnalyzeTestSuite) TestAnalyze_TimeRange_Table() {
	const logLine = `93.180.71.3 - - [10/Jan/2020:10:00:00 +0000] "GET /x HTTP/1.1" 200 100 "-" "ua"`

	tmp, err := os.CreateTemp(s.T().TempDir(), "*.txt")
	s.Require().NoError(err)
	_, err = tmp.WriteString(logLine + "\n")
	s.Require().NoError(err)
	s.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	// timestamp used inside logLine
	ts := time.Date(2020, 1, 10, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		from     time.Time
		to       time.Time
		wantCnt  int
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
			stat, err := s.analyzer.Analyze(
				s.T().Context(),
				tc.from,
				tc.to,
				logfiles...,
			)
			s.Require().NoError(err)
			s.Require().NotNil(stat)
			s.Equal(tc.wantCnt, stat.TotalRequestsCount())
		})
	}
}

