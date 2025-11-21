package renderer

import (
	"net/http"
	"strconv"
)

// ReportTables формирует табличные данные для отчетов.
type ReportTables struct{}

func (r *ReportTables) CommonInformation(report *Report) [][]string {
	return [][]string{
		{"Файл(-ы)", report.Files.String()},
		{"Начальная дата", report.From.String()},
		{"Конечная дата", report.To.String()},
		{"Количество запросов", strconv.Itoa(report.TotalRequestsCount)},
		{"Средний размер ответа", strconv.Itoa(report.ResponseSizeInBytes.Average)},
		{"Максимальный размер ответа", strconv.Itoa(report.ResponseSizeInBytes.Max)},
		{"95p размера ответа", strconv.Itoa(report.ResponseSizeInBytes.P95)},
	}
}

func (r *ReportTables) RequestedResources(stats []ResourceStats) [][]string {
	rows := make([][]string, len(stats))
	for i, s := range stats {
		rows[i] = []string{s.Resource, strconv.Itoa(s.Count)}
	}
	return rows
}

func (r *ReportTables) CodesCount(stats []ResponseCodeStats) [][]string {
	rows := make([][]string, len(stats))
	for i, s := range stats {
		rows[i] = []string{strconv.Itoa(s.Code), http.StatusText(s.Code), strconv.Itoa(s.Count)}
	}
	return rows
}

func (r *ReportTables) RequestsPerWeekday(stats []RequestsPerWeekdayStats) [][]string {
	const precision = 2
	rows := make([][]string, len(stats))
	for i, s := range stats {
		rows[i] = []string{
			s.Weekday,
			strconv.Itoa(s.RequestsCount),
			strconv.FormatFloat(s.RequestsPercentage, 'f', precision, 32),
		}
	}
	return rows
}
