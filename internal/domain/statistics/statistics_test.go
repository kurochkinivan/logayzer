package statistics_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

const (
	relativeAccuracy = 0.01
)

func TestProcessLog(t *testing.T) {
	t.Parallel()

	stat, _ := statistics.New(relativeAccuracy)

	logs := []*entities.LogEntry{
		{BodyBytesSent: 100, Status: 200, Request: entities.Request{Resource: "/a", Protocol: "HTTP/1.1"}},
		{BodyBytesSent: 50, Status: 404, Request: entities.Request{Resource: "/a", Protocol: "HTTP/1.1"}},
		{BodyBytesSent: 200, Status: 200, Request: entities.Request{Resource: "/b", Protocol: "HTTP/2"}},
	}

	for _, l := range logs {
		stat.ProcessLog(l)
	}

	require.Equal(t, 3, stat.TotalRequestsCount())
	require.Equal(t, 200, stat.ResponseSizeMax())
	require.InEpsilon(t, (100+50+200)/3.0, stat.ResponseSizeAvg(), 0.1)

	// resources
	top10, _ := stat.TopNRequestedResources(10)
	require.Equal(t, 2, top10[0].Count)

	// codes
	codes := stat.ResponseCodes()
	require.Len(t, codes, 2)

	// protocols
	require.ElementsMatch(t, []string{"HTTP/1.1", "HTTP/2"}, stat.Protocols())

	// quantile sanity check
	_, err := stat.ResponseSizeQuantile(0.5)
	require.NoError(t, err)
}

func TestStatisticsMerge(t *testing.T) {
	t.Parallel()

	s1, _ := statistics.New(relativeAccuracy)
	s2, _ := statistics.New(relativeAccuracy)

	s1.ProcessLog(
		&entities.LogEntry{
			BodyBytesSent: 100,
			Status:        200,
			Request:       entities.Request{Resource: "/a", Protocol: "HTTP/1.1"},
		},
	)
	s1.ProcessLog(
		&entities.LogEntry{
			BodyBytesSent: 200,
			Status:        404,
			Request:       entities.Request{Resource: "/b", Protocol: "HTTP/1.1"},
		},
	)

	s2.ProcessLog(
		&entities.LogEntry{
			BodyBytesSent: 300,
			Status:        200,
			Request:       entities.Request{Resource: "/a", Protocol: "HTTP/2"},
		},
	)

	err := s1.Merge(s2)
	require.NoError(t, err)

	// total request count and max response size
	require.Equal(t, 3, s1.TotalRequestsCount())
	require.Equal(t, 300, s1.ResponseSizeMax())

	// merged average
	require.InEpsilon(t, (100+200+300)/3.0, s1.ResponseSizeAvg(), 0.1)

	// resources
	top, _ := s1.TopNRequestedResources(10)
	require.Equal(t, 2, top[0].Count) // "/a" should be 2

	// codes
	codes := s1.ResponseCodes()
	total200 := 0
	for _, c := range codes {
		if c.Code == 200 {
			total200 = c.Count
			break
		}
	}
	require.Equal(t, 2, total200)

	// protocols
	require.ElementsMatch(t, []string{"HTTP/1.1", "HTTP/2"}, s1.Protocols())
}

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		accuracy float64
		wantErr  bool
	}{
		{
			name:     "valid accuarcy",
			accuracy: 0.01,
			wantErr:  false,
		},
		{
			name:     "invalid accuracy - zero",
			accuracy: 0,
			wantErr:  true,
		},
		{
			name:     "invalid accuracy - one",
			accuracy: 1,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			st, err := statistics.New(tt.accuracy)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.NotNil(t, st)
		})
	}
}
