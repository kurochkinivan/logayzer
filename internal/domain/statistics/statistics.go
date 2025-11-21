package statistics

import (
	"fmt"

	"github.com/DataDog/sketches-go/ddsketch"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/set"
)

const (
	DefaultAccuracy = 1e-2
)

type Statistics struct {
	totalReqCount int
	respSizeStats
	resourcesRequestCount
	respCodesCount
	requestsPerWeekday
	protocols *set.Set[string]
}

type respSizeStats struct {
	ddSketch    *ddsketch.DDSketch
	avgrespSize float64
	maxrespSize int
}

type resourcesRequestCount map[string]int

type respCodesCount map[int]int

type requestsPerWeekday map[entities.Weekday]int

// New creates a new Statistics instance with all counters and sketches initialized.
// Returns an error if the underlying DDSketch cannot be created.
func New(relativeAccuracy float64) (*Statistics, error) {
	ddSketch, err := ddsketch.NewDefaultDDSketch(relativeAccuracy)
	if err != nil {
		return nil, fmt.Errorf("failed to create ddsketch: %w", err)
	}

	return &Statistics{
		totalReqCount: 0,
		respSizeStats: respSizeStats{
			ddSketch:    ddSketch,
			avgrespSize: 0,
			maxrespSize: 0,
		},
		resourcesRequestCount: make(map[string]int),
		respCodesCount:        make(map[int]int),
		requestsPerWeekday:    make(map[entities.Weekday]int),
		protocols:             set.New[string](0),
	}, nil
}

// ProcessLog updates all metrics based on a single log entry.
// It increments request count, updates max and average response size,
// feeds the quantile sketch, and updates resource, status code, and protocol stats.
func (s *Statistics) ProcessLog(log *entities.LogEntry) error {
	// Count total of requests
	s.totalReqCount++

	// Max
	s.maxrespSize = max(s.maxrespSize, log.BodyBytesSent)

	// Average (incrementaly)
	s.avgrespSize += (float64(log.BodyBytesSent) - s.avgrespSize) / float64(s.totalReqCount)

	// Add value to quantile calculator
	err := s.ddSketch.Add(float64(log.BodyBytesSent))
	if err != nil {
		return fmt.Errorf("failed to add value to ddSketch: %w", err)
	}

	// resource request counter
	s.resourcesRequestCount[log.Request.Resource]++

	// Response codes counter
	s.respCodesCount[log.Status]++

	// Requests per weekday counter
	weekday := log.LogTime.Weekday()
	s.requestsPerWeekday[entities.WeekdayFromTimeWeekday(weekday)]++

	// Add protocol to set to keep track of unique protocols
	s.protocols.Add(log.Request.Protocol)

	return nil
}

// Merge combines another Statistics instance into the current one.
// Useful for parallel/partitioned processing. Merges counts, max values,
// incremental averages, quantile sketches, maps, and protocol sets.
// Returns an error if merging DDSketch instances fails.
func (s *Statistics) Merge(s2 *Statistics) error {
	// Merge total requests count
	s1TotalReqCount := s.totalReqCount
	s.totalReqCount += s2.totalReqCount

	// Merge max response size
	s.maxrespSize = max(s.maxrespSize, s2.maxrespSize)

	// Merge average response size
	s.avgrespSize = mergeAverage(
		s1TotalReqCount,
		s2.totalReqCount,
		s.avgrespSize,
		s2.avgrespSize,
	)

	// Merge quantile calculators
	err := s.ddSketch.MergeWith(s2.ddSketch)
	if err != nil {
		return fmt.Errorf("failed to merge ddSketches: %w", err)
	}

	// Merge resource requests counters
	for resource, count := range s2.resourcesRequestCount {
		s.resourcesRequestCount[resource] += count
	}

	// Merge response code counters
	for code, count := range s2.respCodesCount {
		s.respCodesCount[code] += count
	}

	// Merge requests per weekday
	for weekday, count := range s2.requestsPerWeekday {
		s.requestsPerWeekday[weekday] += count
	}

	// Merge unique protocols
	for _, val := range s2.protocols.Values() {
		s.protocols.Add(val)
	}

	return nil
}

func mergeAverage(n1, n2 int, avg1, avg2 float64) float64 {
	return (float64(n1)*avg1 + float64(n2)*avg2) / float64(n1+n2)
}
