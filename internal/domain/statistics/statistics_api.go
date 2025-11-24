package statistics

import (
	"fmt"
	"maps"
	"sort"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

type WeekdayStat map[entities.Weekday]int

type CodesStat struct {
	Code  int
	Count int
}

type ResourceStat struct {
	Resource string
	Count    int
}

// TotalRequestsCount returns the total number of processed log entries.
func (s *Statistics) TotalRequestsCount() int {
	return s.totalReqCount
}

// ResponseSizeAvg returns the incremental average of response sizes.
func (s *Statistics) ResponseSizeAvg() float64 {
	return s.avgrespSize
}

// ResponseSizeMax returns the maximum observed response size.
func (s *Statistics) ResponseSizeMax() int {
	return s.maxrespSize
}

// ResponseSizeQuantile returns the estimated response size corresponding to the given quantile [0.0-1.0].
// If no data was fed for quantile calculator, it returns 0.
func (s *Statistics) ResponseSizeQuantile(q float64) (float64, error) {
	if s.ddSketch.IsEmpty() {
		return 0, nil
	}

	quantile, err := s.ddSketch.GetValueAtQuantile(q)
	if err != nil {
		return -1, fmt.Errorf("failed to get quantile %f: %w", q, err)
	}

	return quantile, nil
}

// TopNRequestedResources returns up to N most requested resources sorted by count.
// Returns an error if N is less than zero.
func (s *Statistics) TopNRequestedResources(n int) ([]ResourceStat, error) {
	if n <= 0 {
		return nil, fmt.Errorf("n must be greater than 0")
	}

	resourceStat := make([]ResourceStat, 0, len(s.resourcesRequestCount))

	for resource, count := range s.resourcesRequestCount {
		resourceStat = append(resourceStat, ResourceStat{
			Resource: resource,
			Count:    count,
		})
	}

	sort.Slice(resourceStat, func(i, j int) bool {
		return resourceStat[i].Count > resourceStat[j].Count
	})

	n = min(n, len(s.resourcesRequestCount))

	return resourceStat[:n], nil
}

// ResponseCodes returns all HTTP response code counters sorted ascending by count.
func (s *Statistics) ResponseCodes() []CodesStat {
	codesStat := make([]CodesStat, 0, len(s.respCodesCount))

	for code, count := range s.respCodesCount {
		codesStat = append(codesStat, CodesStat{
			Code:  code,
			Count: count,
		})
	}

	sort.Slice(codesStat, func(i, j int) bool {
		return codesStat[i].Count < codesStat[j].Count
	})

	return codesStat
}

// RequestsPerWeekday returns the statistics of requests per weekday.
func (s *Statistics) RequestsPerWeekday() WeekdayStat {
	requestsPerWeekday := make(WeekdayStat, len(s.requestsPerWeekday))
	maps.Copy(requestsPerWeekday, s.requestsPerWeekday)
	return requestsPerWeekday
}

// Protocols returns the list of unique request protocols observed in the logs.
func (s *Statistics) Protocols() []string {
	return s.protocols.Values()
}
