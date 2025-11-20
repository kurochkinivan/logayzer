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
	analyzer *analyze.AnalyzeLogsUseCase
}

func TestAnalyzeTestSuite(t *testing.T) {
	suite.Run(t, new(AnalyzeTestSuite))
}

func (suite *AnalyzeTestSuite) SetupTest() {
	log := slog.New(slog.DiscardHandler)
	analyzer, err := analyze.New(
		log,
		nginx_config.NGINXConf,
		nginx_config.NGINXLogFormatName,
		nginx_config.NGINXTimeLayout,
	)
	suite.Require().NoError(err)
	suite.Require().NotNil(analyzer)

	suite.analyzer = analyzer
}

func (suite *AnalyzeTestSuite) TestAnalyze_HappyPath() {
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC) // 1st of January, 2000
	to := time.Now()                                    // now

	tmpContent := []string{
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
		`93.180.71.3 - - [17/May/2015:08:05:23 +0000] "GET /downloads/product_1 HTTP/1.1" 304 780 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
		`80.91.33.133 - - [17/May/2015:08:05:24 +0000] "GET /downloads/product_1 HTTP/1.1" 304 953 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.17)"`,
	}

	tmp, err := os.CreateTemp(suite.T().TempDir(), "*.txt")
	suite.Require().NoError(err)
	for _, contentLine := range tmpContent {
		_, err := tmp.WriteString(contentLine + "\n")
		suite.Require().NoError(err)
	}
	suite.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := suite.analyzer.Analyze(suite.T().Context(), from, to, logfiles...)
	suite.Require().NoError(err)
	suite.Require().NotNil(stat)

	suite.Equal(len(tmpContent), stat.TotalRequestsCount())
	suite.InEpsilon((120+780+953)/(float64(len(tmpContent))), stat.ResponseSizeAvg(), epsilon)
	suite.Equal(953, stat.ResponseSizeMax())

	quantile, err := stat.ResponseSizeQuantile(0.95)
	suite.NoError(err)
	suite.InEpsilon(780, quantile, epsilon)

	topResources, err := stat.TopNRequestedResources(10)
	suite.NoError(err)
	suite.NotEmpty(topResources)

	weekdayStat := stat.RequestsPerWeekday()
	suite.NotNil(weekdayStat)

	codesStat := stat.ResponseCodes()
	suite.NotEmpty(codesStat)
}

func (suite *AnalyzeTestSuite) TestAnalyze_NoFiles() {
	from := time.Now().Add(-time.Hour)
	to := time.Now().Add(time.Hour)

	stat, err := suite.analyzer.Analyze(suite.T().Context(), from, to)
	suite.NoError(err)
	suite.Nil(stat)
}

func (suite *AnalyzeTestSuite) TestAnalyze_EmptyFile() {
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Now()

	tmp, err := os.CreateTemp(suite.T().TempDir(), "*.txt")
	suite.Require().NoError(err)
	suite.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := suite.analyzer.Analyze(suite.T().Context(), from, to, logfiles...)
	suite.Require().NoError(err)
	suite.Require().NotNil(stat)
	suite.Equal(0, stat.TotalRequestsCount())
}

func (suite *AnalyzeTestSuite) TestAnalyze_OutOfTimeRange() {
	from := time.Now().Add(time.Hour)
	to := time.Now().Add(2 * time.Hour)

	tmpContent := []string{
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
	}

	tmp, err := os.CreateTemp(suite.T().TempDir(), "*.txt")
	suite.Require().NoError(err)
	for _, contentLine := range tmpContent {
		_, err := tmp.WriteString(contentLine + "\n")
		suite.Require().NoError(err)
	}
	suite.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := suite.analyzer.Analyze(suite.T().Context(), from, to, logfiles...)
	suite.Require().NoError(err)
	suite.Require().NotNil(stat)
	suite.Equal(0, stat.TotalRequestsCount())
}

func (suite *AnalyzeTestSuite) TestAnalyze_InvalidLines() {
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Now()

	tmpContent := []string{
		`invalid line`,
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
		`another invalid`,
	}

	tmp, err := os.CreateTemp(suite.T().TempDir(), "*.txt")
	suite.Require().NoError(err)
	for _, contentLine := range tmpContent {
		_, err := tmp.WriteString(contentLine + "\n")
		suite.Require().NoError(err)
	}
	suite.Require().NoError(tmp.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp.Name()),
	}

	stat, err := suite.analyzer.Analyze(suite.T().Context(), from, to, logfiles...)
	suite.Require().NoError(err)
	suite.Require().NotNil(stat)
	// Only one valid line, others skipped
	suite.Equal(1, stat.TotalRequestsCount())
}

func (suite *AnalyzeTestSuite) TestAnalyze_MultipleFiles() {
	from := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Now()

	tmpContent1 := []string{
		`93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 120 "-" "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"`,
	}

	tmp1, err := os.CreateTemp(suite.T().TempDir(), "*.txt")
	suite.Require().NoError(err)
	for _, contentLine := range tmpContent1 {
		_, err := tmp1.WriteString(contentLine + "\n")
		suite.Require().NoError(err)
	}
	suite.Require().NoError(tmp1.Close())

	tmpContent2 := []string{
		`217.168.17.5 - - [17/May/2015:08:05:34 +0000] "GET /downloads/product_2 HTTP/1.1" 200 490 "-" "Debian APT-HTTP/1.3 (0.8.10.3)"`,
	}

	tmp2, err := os.CreateTemp(suite.T().TempDir(), "*.txt")
	suite.Require().NoError(err)
	for _, contentLine := range tmpContent2 {
		_, err := tmp2.WriteString(contentLine + "\n")
		suite.Require().NoError(err)
	}
	suite.Require().NoError(tmp2.Close())

	logfiles := []*log_file.LogFile{
		log_file.NewLocal(tmp1.Name()),
		log_file.NewLocal(tmp2.Name()),
	}

	stat, err := suite.analyzer.Analyze(suite.T().Context(), from, to, logfiles...)
	suite.Require().NoError(err)
	suite.Require().NotNil(stat)
	suite.Equal(2, stat.TotalRequestsCount())
}

func (suite *AnalyzeTestSuite) TestAnalyze_FileNotFound() {
	from := time.Now().Add(-time.Hour)
	to := time.Now().Add(time.Hour)

	logfiles := []*log_file.LogFile{
		log_file.NewLocal("/nonexistent/path.txt"),
	}

	_, err := suite.analyzer.Analyze(suite.T().Context(), from, to, logfiles...)
	suite.ErrorContains(err, "failed to open file")
}
