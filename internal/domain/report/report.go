package report

import (
	"fmt"
	"math"
	"sort"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

const (
	Percintile95           = 0.95
	TopNRequestedResources = 10
)

// Report contains aggregated statistics for logs over a time period.
type Report struct {
	Files               []string
	From, To            time.Time
	TotalRequestsCount  int
	ResponseSizeInBytes ResponseSizeInBytes
	Resources           []ResourceStats
	ResponseCodes       []ResponseCodeStats
	RequestsPerWeekday  []RequestsPerWeekdayStats
	UniqueProtocols     []string
}

// ResponseSizeInBytes holds metrics for response sizes.
type ResponseSizeInBytes struct {
	Average float64
	Max     int
	P95     float64
}

// ResourceStats stores request counts for a specific resource.
type ResourceStats struct {
	Resource string
	Count    int
}

// ResponseCodeStats stores request counts for a specific HTTP status code.
type ResponseCodeStats struct {
	Code  int
	Count int
}

// RequestsPerWeekdayStats holds statistics for requests per weekday.
type RequestsPerWeekdayStats struct {
	Weekday            entities.Weekday
	RequestsCount      int
	RequestsPercentage float64
}

// Statistics is the interface through which Report fetches its data.
type Statistics interface {
	TotalRequestsCount() int
	ResponseSizeAvg() float64
	ResponseSizeMax() int
	ResponseSizeQuantile(q float64) (float64, error)
	TopNRequestedResources(n int) ([]statistics.ResourceStat, error)
	ResponseCodes() []statistics.CodesStat
	RequestsPerWeekday() statistics.WeekdayStat
	Protocols() []string
}

// NewReport creates a new report based on Statistics data.
// Returns an error if fetching the response size quantile or top N resources fails.
func NewReport(
	stat Statistics,
	logFiles []*log_file.LogFile,
	from, to time.Time,
) (*Report, error) {
	q95, err := stat.ResponseSizeQuantile(Percintile95)
	if err != nil {
		return nil, fmt.Errorf("failed to get response size quantile %.2f: %w", Percintile95, err)
	}

	resources, err := stat.TopNRequestedResources(TopNRequestedResources)
	if err != nil {
		return nil, fmt.Errorf("failed to get top %d requested resources: %w", TopNRequestedResources, err)
	}

	fileNames := make([]string, len(logFiles))
	for idx, lf := range logFiles {
		fileNames[idx] = lf.Path()
	}

	protocols := stat.Protocols()
	sort.Strings(protocols)

	roundedAvg := math.Round(stat.ResponseSizeAvg()*100) / 100
	roundedP95 := math.Round(q95*100) / 100

	return &Report{
		Files:              fileNames,
		From:               from,
		To:                 to,
		TotalRequestsCount: stat.TotalRequestsCount(),
		ResponseSizeInBytes: ResponseSizeInBytes{
			Average: roundedAvg,
			Max:     stat.ResponseSizeMax(),
			P95:     roundedP95,
		},
		Resources:          mapResourcesToReport(resources),
		ResponseCodes:      mapCodesToReport(stat.ResponseCodes()),
		RequestsPerWeekday: mapRequestsPerWeekdayToReport(stat.RequestsPerWeekday(), stat.TotalRequestsCount()),
		UniqueProtocols: append([]string{}, protocols...),
	}, nil
}

func mapResourcesToReport(domainResources []statistics.ResourceStat) []ResourceStats {
	reportResources := make([]ResourceStats, len(domainResources))

	for idx, domainResource := range domainResources {
		reportResources[idx] = ResourceStats{
			Resource: domainResource.Resource,
			Count:    domainResource.Count,
		}
	}

	return reportResources
}

func mapCodesToReport(domainCodes []statistics.CodesStat) []ResponseCodeStats {
	out := make([]ResponseCodeStats, len(domainCodes))

	for i, c := range domainCodes {
		out[i] = ResponseCodeStats{
			Code:  c.Code,
			Count: c.Count,
		}
	}

	return out
}

func mapRequestsPerWeekdayToReport(src statistics.WeekdayStat, totalRequestsCount int) []RequestsPerWeekdayStats {
	const weekdays = 7
	out := make([]RequestsPerWeekdayStats, 0, weekdays)

	for weekday := entities.Monday; weekday <= entities.Sunday; weekday++ {
		count := src[weekday]
		percentage := (float64(count) / float64(totalRequestsCount)) * 100

		out = append(out, RequestsPerWeekdayStats{
			Weekday:            weekday,
			RequestsCount:      count,
			RequestsPercentage: percentage,
		})
	}

	return out
}
