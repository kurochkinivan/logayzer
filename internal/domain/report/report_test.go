package report_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

const (
	epsilon = 1e-2
)

type ReportTestSuite struct {
	suite.Suite
	mockStats              *MockStatistics
	files                  []*log_file.LogFile
	from                   time.Time
	to                     time.Time
	quantile95             float64
	topNRequestedResources int
}

func TestReportSuite(t *testing.T) {
	suite.Run(t, new(ReportTestSuite))
}

func (s *ReportTestSuite) SetupTest() {
	s.mockStats = NewMockStatistics(s.T())
	s.files = []*log_file.LogFile{log_file.NewLocal("file1.log"), log_file.NewLocal("file2.log")}
	s.from = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	s.to = time.Date(2024, 1, 31, 23, 59, 59, 0, time.UTC)
	s.quantile95 = report.Percintile95
	s.topNRequestedResources = report.TopNRequestedResources
}

func (s *ReportTestSuite) TestNewReport_Success() {
	// Arrange
	quantileResult := 1024.0
	topResources := []statistics.ResourceStat{
		{Resource: "/api/users", Count: 100},
		{Resource: "/api/products", Count: 50},
	}
	totalRequests := 500
	avgSize := 512.5
	maxSize := 2048
	codes := []statistics.CodesStat{
		{Code: 200, Count: 400},
		{Code: 404, Count: 100},
	}
	weekdayStats := statistics.WeekdayStat{
		entities.Monday:    100,
		entities.Tuesday:   80,
		entities.Wednesday: 70,
		entities.Thursday:  90,
		entities.Friday:    80,
		entities.Saturday:  40,
		entities.Sunday:    40,
	}
	protocols := []string{"HTTP/1.1", "HTTP/2.0"}

	s.mockStats.EXPECT().ResponseSizeQuantile(s.quantile95).Return(quantileResult, nil)
	s.mockStats.EXPECT().TopNRequestedResources(s.topNRequestedResources).Return(topResources, nil)
	s.mockStats.EXPECT().TotalRequestsCount().Return(totalRequests)
	s.mockStats.EXPECT().ResponseSizeAvg().Return(avgSize)
	s.mockStats.EXPECT().ResponseSizeMax().Return(maxSize)
	s.mockStats.EXPECT().ResponseCodes().Return(codes)
	s.mockStats.EXPECT().RequestsPerWeekday().Return(weekdayStats)
	s.mockStats.EXPECT().Protocols().Return(protocols)

	// Act
	result, err := report.NewReport(s.mockStats, s.files, s.from, s.to)

	// Assert
	s.Require().NoError(err)
	s.NotNil(result)

	s.Equal(s.files[0].Path(), result.Files[0])
	s.Equal(s.files[1].Path(), result.Files[1])
	s.Equal(s.from, result.From)
	s.Equal(s.to, result.To)
	s.Equal(totalRequests, result.TotalRequestsCount)

	s.InEpsilon(avgSize, result.ResponseSizeInBytes.Average, epsilon)
	s.Equal(maxSize, result.ResponseSizeInBytes.Max)
	s.InEpsilon(quantileResult, result.ResponseSizeInBytes.P95, epsilon)

	s.Len(result.Resources, len(topResources))
	s.Equal(topResources[0].Resource, result.Resources[0].Resource)
	s.Equal(topResources[0].Count, result.Resources[0].Count)

	s.Len(result.ResponseCodes, len(codes))
	s.Equal(codes[0].Code, result.ResponseCodes[0].Code)
	s.Equal(codes[0].Count, result.ResponseCodes[0].Count)

	s.Len(result.RequestsPerWeekday, 7)
	s.Equal(entities.Monday, result.RequestsPerWeekday[0].Weekday)
	s.Equal(weekdayStats[entities.Monday], result.RequestsPerWeekday[0].RequestsCount)
	expectedPercentage := (float64(weekdayStats[entities.Monday]) / float64(totalRequests)) * 100
	s.InDelta(expectedPercentage, result.RequestsPerWeekday[0].RequestsPercentage, 0.01)

	s.Equal(protocols, result.UniqueProtocols)
}

func (s *ReportTestSuite) TestNewReport_QuantileError() {
	// Arrange
	expectedErr := errors.New("quantile calculation failed")

	s.mockStats.EXPECT().ResponseSizeQuantile(s.quantile95).Return(0.0, expectedErr)

	// Act
	result, err := report.NewReport(s.mockStats, s.files, s.from, s.to)

	// Assert
	s.Require().Error(err)
	s.Nil(result)
	s.Require().ErrorContains(err, "failed to get response size quantile")
	s.ErrorIs(err, expectedErr)
}

func (s *ReportTestSuite) TestNewReport_TopResourcesError() {
	// Arrange
	quantileResult := 1024.0
	expectedErr := errors.New("resources calculation failed")

	s.mockStats.EXPECT().ResponseSizeQuantile(s.quantile95).Return(quantileResult, nil)
	s.mockStats.EXPECT().TopNRequestedResources(s.topNRequestedResources).Return(nil, expectedErr)

	// Act
	result, err := report.NewReport(s.mockStats, s.files, s.from, s.to)

	// Assert
	s.Require().Error(err)
	s.Require().ErrorContains(err, "failed to get top 10 requested resources")
	s.Nil(result)
	s.ErrorIs(err, expectedErr)
}

func (s *ReportTestSuite) TestNewReport_EmptyData() {
	// Arrange
	emptyFiles := []*log_file.LogFile{}
	quantileResult := 0.0
	topResources := []statistics.ResourceStat{}
	totalRequests := 0
	avgSize := 0.0
	maxSize := 0
	codes := []statistics.CodesStat{}
	weekdayStats := statistics.WeekdayStat{}
	protocols := []string{}

	s.mockStats.EXPECT().ResponseSizeQuantile(s.quantile95).Return(quantileResult, nil)
	s.mockStats.EXPECT().TopNRequestedResources(s.topNRequestedResources).Return(topResources, nil)
	s.mockStats.EXPECT().TotalRequestsCount().Return(totalRequests)
	s.mockStats.EXPECT().ResponseSizeAvg().Return(avgSize)
	s.mockStats.EXPECT().ResponseSizeMax().Return(maxSize)
	s.mockStats.EXPECT().ResponseCodes().Return(codes)
	s.mockStats.EXPECT().RequestsPerWeekday().Return(weekdayStats)
	s.mockStats.EXPECT().Protocols().Return(protocols)

	// Act
	result, err := report.NewReport(s.mockStats, emptyFiles, time.Time{}, time.Time{})
	s.Require().NoError(err)

	// Assert
	s.NotNil(result)
	s.Empty(result.Files)
	s.Equal(totalRequests, result.TotalRequestsCount)
	s.Empty(result.Resources)
	s.Empty(result.ResponseCodes)
	s.Len(result.RequestsPerWeekday, 7) // Always 7 weekdays
	s.Empty(result.UniqueProtocols)
}

func (s *ReportTestSuite) TestNewReport_WeekdayPercentageCalculation() {
	// Arrange
	quantileResult := 100.0
	topResources := []statistics.ResourceStat{}
	totalRequests := 1000
	avgSize := 100.0
	maxSize := 200
	codes := []statistics.CodesStat{}
	weekdayStats := statistics.WeekdayStat{
		entities.Monday:    250, // 25%
		entities.Tuesday:   100, // 10%
		entities.Wednesday: 100, // 10%
		entities.Thursday:  200, // 20%
		entities.Friday:    150, // 15%
		entities.Saturday:  100, // 10%
		entities.Sunday:    100, // 10%
	}
	protocols := []string{}

	s.mockStats.EXPECT().ResponseSizeQuantile(s.quantile95).Return(quantileResult, nil)
	s.mockStats.EXPECT().TopNRequestedResources(s.topNRequestedResources).Return(topResources, nil)
	s.mockStats.EXPECT().TotalRequestsCount().Return(totalRequests)
	s.mockStats.EXPECT().ResponseSizeAvg().Return(avgSize)
	s.mockStats.EXPECT().ResponseSizeMax().Return(maxSize)
	s.mockStats.EXPECT().ResponseCodes().Return(codes)
	s.mockStats.EXPECT().RequestsPerWeekday().Return(weekdayStats)
	s.mockStats.EXPECT().Protocols().Return(protocols)

	// Act
	result, err := report.NewReport(s.mockStats, s.files, s.from, s.to)

	// Assert
	s.Require().NoError(err)
	s.NotNil(result)
	s.Len(result.RequestsPerWeekday, 7)

	// Check percentages
	mondayPercentage := (float64(weekdayStats[entities.Monday]) / float64(totalRequests)) * 100
	tuesdayPercentage := (float64(weekdayStats[entities.Tuesday]) / float64(totalRequests)) * 100
	thursdayPercentage := (float64(weekdayStats[entities.Thursday]) / float64(totalRequests)) * 100

	const delta = 0.01
	s.InDelta(mondayPercentage, result.RequestsPerWeekday[0].RequestsPercentage, delta)
	s.InDelta(tuesdayPercentage, result.RequestsPerWeekday[1].RequestsPercentage, delta)
	s.InDelta(thursdayPercentage, result.RequestsPerWeekday[3].RequestsPercentage, delta)
}

func (s *ReportTestSuite) TestNewReport_SlicesCopied() {
	// Arrange
	originalFiles := []*log_file.LogFile{log_file.NewLocal("file1.log"), log_file.NewLocal("file2.log")}
	originalProtocols := []string{"HTTP/1.1", "HTTP/2.0"}
	quantileResult := 100.0
	topResources := []statistics.ResourceStat{}
	totalRequests := 100
	avgSize := 100.0
	maxSize := 200
	codes := []statistics.CodesStat{}
	weekdayStats := statistics.WeekdayStat{}

	s.mockStats.EXPECT().ResponseSizeQuantile(s.quantile95).Return(quantileResult, nil)
	s.mockStats.EXPECT().TopNRequestedResources(s.topNRequestedResources).Return(topResources, nil)
	s.mockStats.EXPECT().TotalRequestsCount().Return(totalRequests)
	s.mockStats.EXPECT().ResponseSizeAvg().Return(avgSize)
	s.mockStats.EXPECT().ResponseSizeMax().Return(maxSize)
	s.mockStats.EXPECT().ResponseCodes().Return(codes)
	s.mockStats.EXPECT().RequestsPerWeekday().Return(weekdayStats)
	s.mockStats.EXPECT().Protocols().Return(originalProtocols)

	// Act
	result, err := report.NewReport(s.mockStats, originalFiles, s.from, s.to)

	// Assert
	s.Require().NoError(err)
	s.NotNil(result)

	// Check that protocols were actually copied
	originalProtocols[0] = "modified"
	s.Equal("HTTP/1.1", result.UniqueProtocols[0])
}
