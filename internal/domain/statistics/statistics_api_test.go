package statistics_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
)

type StatisticsSuite struct {
	suite.Suite
	st *statistics.Statistics
}

func TestStatisticsSuite(t *testing.T) {
	suite.Run(t, new(StatisticsSuite))
}

func (suite *StatisticsSuite) SetupTest() {
	suite.st, _ = statistics.New(relativeAccuracy)
}

func (suite *StatisticsSuite) TestTotalRequestsCount() {
	n := 10
	for range n {
		suite.st.ProcessLog(&entities.LogEntry{})
	}

	got := suite.st.TotalRequestsCount()
	suite.Equal(n, got)
}

func (suite *StatisticsSuite) TestResponseSizeAvg() {
	nums := []int{1000, 3000, 5000, 9000, 10000}

	for _, num := range nums {
		suite.st.ProcessLog(&entities.LogEntry{BodyBytesSent: num})
	}

	wantAvg := float64(sum(nums...)) / float64(len(nums))
	got := suite.st.ResponseSizeAvg()
	suite.InEpsilon(wantAvg, got, relativeAccuracy)
}

func (suite *StatisticsSuite) TestResponseSizeMax() {
	nums := []int{0, 1000}

	for _, num := range nums {
		suite.st.ProcessLog(&entities.LogEntry{BodyBytesSent: num})
	}

	got := suite.st.ResponseSizeMax()
	want := maxInt(nums...)
	suite.InEpsilon(want, got, relativeAccuracy)
}

func (suite *StatisticsSuite) TestResponseSizeQuantile() {
	tests := []struct {
		name         string
		feedData     []int
		q            float64
		wantErr      bool
		wantQuantile float64
	}{
		{
			name:         "less than zero",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            -1,
			wantErr:      true,
			wantQuantile: 0,
		},
		{
			name:         "greater than 1",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            2,
			wantErr:      true,
			wantQuantile: 0,
		},
		{
			name:         "0.00 quantile",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            0,
			wantErr:      false,
			wantQuantile: 1000,
		},
		{
			name:         "0.25 quantile",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            0.25,
			wantErr:      false,
			wantQuantile: 3000,
		},
		{
			name:         "0.50 quantile",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            0.50,
			wantErr:      false,
			wantQuantile: 5000,
		},
		{
			name:         "0.75 quantile",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            0.75,
			wantErr:      false,
			wantQuantile: 8000,
		},
		{
			name:         "1.00 - valid",
			feedData:     []int{1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000},
			q:            1,
			wantErr:      false,
			wantQuantile: 10000,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			for _, num := range tt.feedData {
				suite.st.ProcessLog(&entities.LogEntry{BodyBytesSent: num})
			}

			got, err := suite.st.ResponseSizeQuantile(tt.q)
			if tt.wantErr {
				suite.Require().Error(err)
				return
			}

			suite.Require().NoError(err)
			suite.InEpsilon(tt.wantQuantile, got, relativeAccuracy)
		})
	}
}

func (suite *StatisticsSuite) TestTopNRequestedResources() {
	resources := []string{"res1", "res2", "res3", "res1", "res2", "res1"}
	for _, r := range resources {
		suite.st.ProcessLog(&entities.LogEntry{Request: entities.Request{Resource: r}})
	}

	tests := []struct {
		name    string
		n       int
		wantErr bool
		wantTop []string
	}{
		{
			name:    "n zero",
			n:       0,
			wantErr: true,
			wantTop: nil,
		},
		{
			name:    "n negative",
			n:       -1,
			wantErr: true,
			wantTop: nil,
		},
		{
			name:    "n 2",
			n:       2,
			wantErr: false,
			wantTop: []string{"res1", "res2"},
		},
		{
			name:    "n greater than available",
			n:       10,
			wantErr: false,
			wantTop: []string{"res1", "res2", "res3"},
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			got, err := suite.st.TopNRequestedResources(tt.n)
			if tt.wantErr {
				suite.Require().Error(err)
				return
			}

			suite.Require().NoError(err)
			gotResources := make([]string, len(got))
			for i, r := range got {
				gotResources[i] = r.Resource
			}

			suite.Equal(tt.wantTop, gotResources)
		})
	}
}

func (suite *StatisticsSuite) TestResponseCodes() {
	statuses := []int{200, 404, 200, 500, 404, 200}
	for _, s := range statuses {
		suite.st.ProcessLog(&entities.LogEntry{Status: s})
	}

	got := suite.st.ResponseCodes()
	want := make(map[int]int)
	for _, status := range statuses {
		want[status]++
	}

	for _, codeStat := range got {
		suite.Equal(want[codeStat.Code], codeStat.Count)
	}
}

func (suite *StatisticsSuite) TestRequestsPerWeekday() {
	t1 := time.Date(2025, 1, 13, 10, 0, 0, 0, time.UTC) // Monday
	t2 := time.Date(2025, 1, 13, 12, 0, 0, 0, time.UTC) // Monday
	t3 := time.Date(2025, 1, 14, 9, 0, 0, 0, time.UTC)  // Tuesday

	for _, ts := range []time.Time{t1, t2, t3} {
		suite.st.ProcessLog(&entities.LogEntry{LogTime: ts})
	}

	got := suite.st.RequestsPerWeekday()

	suite.Equal(2, got[entities.Monday])
	suite.Equal(1, got[entities.Tuesday])
	suite.Equal(0, got[entities.Wednesday])
}

func (suite *StatisticsSuite) TestProtocols() {
	protos := []string{"HTTP/1.1", "HTTP/2", "HTTP/1.1", "HTTP/3"}
	for _, p := range protos {
		suite.st.ProcessLog(&entities.LogEntry{Request: entities.Request{Protocol: p}})
	}

	got := suite.st.Protocols()
	want := []string{"HTTP/1.1", "HTTP/2", "HTTP/3"}

	suite.ElementsMatch(got, want)
}

func maxInt(nums ...int) int {
	var m int
	for _, num := range nums {
		m = max(m, num)
	}
	return m
}

func sum(nums ...int) int {
	var s int
	for _, num := range nums {
		s += num
	}
	return s
}
