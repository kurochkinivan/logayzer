package renderer

import (
	"net/http"
	"strconv"
)

type ReportTables struct{}

// CommonInformation returns key metrics of the report as table rows
func (r *ReportTables) CommonInformation(report *Report) [][]string {
	return [][]string{
		{"Файл(-ы)", report.Files.String()},                     // files
		{"Начальная дата", report.From.String()},               // start date
		{"Конечная дата", report.To.String()},                  // end date
		{"Количество запросов", strconv.Itoa(report.TotalRequestsCount)}, // total requests
		{"Средний размер ответа", strconv.FormatFloat(report.ResponseSizeInBytes.Average, 'f', 2, 64)}, // avg response size
		{"Максимальный размер ответа", strconv.Itoa(report.ResponseSizeInBytes.Max)}, // max response size
		{"95p размера ответа", strconv.FormatFloat(report.ResponseSizeInBytes.P95, 'f', 2, 64)}, // 95th percentile
	}
}

// RequestedResources returns table rows for requested resources
func (r *ReportTables) RequestedResources(stats []ResourceStats) [][]string {
	rows := make([][]string, len(stats))
	for i, s := range stats {
		rows[i] = []string{s.Resource, strconv.Itoa(s.Count)} // resource and count
	}
	return rows
}

// CodesCount returns table rows for HTTP response codes
func (r *ReportTables) CodesCount(stats []ResponseCodeStats) [][]string {
	rows := make([][]string, len(stats))
	for i, s := range stats {
		rows[i] = []string{
			strconv.Itoa(s.Code),       // HTTP code
			http.StatusText(s.Code),    // code name
			strconv.Itoa(s.Count),      // count
		}
	}
	return rows
}

// RequestsPerWeekday returns table rows for requests per weekday
func (r *ReportTables) RequestsPerWeekday(stats []RequestsPerWeekdayStats) [][]string {
	const precision = 2
	rows := make([][]string, len(stats))
	for i, s := range stats {
		rows[i] = []string{
			s.Weekday,                                          // weekday name
			strconv.Itoa(s.RequestsCount),                      // request count
			strconv.FormatFloat(s.RequestsPercentage, 'f', precision, 32), // percentage
		}
	}
	return rows
}
