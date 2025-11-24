package renderer

import (
	"fmt"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/report"
)

type Report struct {
	Files               Files                     `json:"files"`
	From                Date                      `json:"from"`
	To                  Date                      `json:"to"`
	TotalRequestsCount  int                       `json:"totalRequestsCount"`
	ResponseSizeInBytes ResponseSizeInBytes       `json:"responseSizeInBytes"`
	Resources           []ResourceStats           `json:"resources"`
	ResponseCodes       []ResponseCodeStats       `json:"responseCodes"`
	RequestsPerWeekday  []RequestsPerWeekdayStats `json:"requestsPerWeekday"`
	UniqueProtocols     []string                  `json:"uniqueProtocols"`
}

type Files []string

type Date time.Time

type ResponseSizeInBytes struct {
	Average float64 `json:"average"`
	Max     int     `json:"max"`
	P95     int     `json:"p95"`
}

type ResourceStats struct {
	Resource string `json:"resource"`
	Count    int    `json:"totalRequestsCount"`
}

type ResponseCodeStats struct {
	Code  int `json:"code"`
	Count int `json:"totalResponsesCount"`
}

type RequestsPerWeekdayStats struct {
	WeekdayRU          string  `json:"-"`
	WeekdayEN          string  `json:"weekday"`
	RequestsCount      int     `json:"totalRequestsCount"`
	RequestsPercentage float64 `json:"totalRequestsPercentage"`
}

func (f Files) String() string {
	var files strings.Builder

	for idx, file := range f {
		files.WriteString(file)
		if idx != len(f)-1 {
			files.WriteByte(',')
		}
	}

	return files.String()
}

func (d *Date) String() string {
	t := time.Time(*d)

	if t.IsZero() {
		return "-"
	}

	return t.Format(time.DateOnly)
}

func (d *Date) MarshalJSON() ([]byte, error) {
	t := time.Time(*d)

	if t.IsZero() {
		return []byte(`"-"`), nil
	}

	return []byte(`"` + t.Format(time.DateOnly) + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	s := strings.Trim(string(data), `"`)
	if s == "-" || s == "" {
		*d = Date(time.Time{})
		return nil
	}

	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return fmt.Errorf("invalid date format: %w", err)
	}

	*d = Date(t)
	return nil
}

func NewLocalReport(src *report.Report) *Report {
	return &Report{
		Files:              append(Files{}, src.Files...),
		From:               Date(src.From),
		To:                 Date(src.To),
		TotalRequestsCount: src.TotalRequestsCount,
		ResponseSizeInBytes: ResponseSizeInBytes{
			Average: src.ResponseSizeInBytes.Average,
			Max:     src.ResponseSizeInBytes.Max,
			P95:     src.ResponseSizeInBytes.P95,
		},
		Resources: func() []ResourceStats {
			out := make([]ResourceStats, len(src.Resources))
			for i, stat := range src.Resources {
				out[i] = ResourceStats{
					Resource: stat.Resource,
					Count:    stat.Count,
				}
			}
			return out
		}(),
		ResponseCodes: func() []ResponseCodeStats {
			out := make([]ResponseCodeStats, len(src.ResponseCodes))
			for i, stat := range src.ResponseCodes {
				out[i] = ResponseCodeStats{
					Code:  stat.Code,
					Count: stat.Count,
				}
			}
			return out
		}(),
		RequestsPerWeekday: func() []RequestsPerWeekdayStats {
			out := make([]RequestsPerWeekdayStats, 0, len(src.RequestsPerWeekday))
			for _, stat := range src.RequestsPerWeekday {
				out = append(out, RequestsPerWeekdayStats{
					WeekdayEN:          stat.Weekday.String(),
					WeekdayRU:          stat.Weekday.StringRU(),
					RequestsCount:      stat.RequestsCount,
					RequestsPercentage: stat.RequestsPercentage,
				})
			}
			return out
		}(),
		UniqueProtocols: append([]string{}, src.UniqueProtocols...),
	}
}
