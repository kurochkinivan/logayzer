package renderer

import (
	"fmt"
	"io"
	"net/http"
	"strconv"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/adoc"
)

type AdocWriter struct{}

func NewAdocWriter() *AdocWriter {
	return &AdocWriter{}
}

func (a *AdocWriter) Write(w io.Writer, report *Report) error {
	err := adoc.New(w).
		H2("Отчет по анализу логов").
		H3("Общая информация").
		Table(a.commonInformation(report)).
		H3("Запрашиваемые ресурсы").
		Table(a.requestedResources(report.Resources)).
		H3("Коды ответа").
		Table(a.codesCount(report.ResponseCodes)).
		H3("Статистика по дням недели").
		Table(a.requestsPerWeekday(report.RequestsPerWeekday)).
		H3("Уникальные протоколы").
		OrderedList(report.UniqueProtocols...).
		Build()
	if err != nil {
		return fmt.Errorf("failed to build adoc: %w", err)
	}

	return nil
}

func (a *AdocWriter) commonInformation(report *Report) adoc.Table {
	return adoc.Table{
		Header: []string{"Метрика", "Значение"},
		Rows: [][]string{
			{"Файл(-ы)", report.Files.String()},
			{"Начальная дата", report.From.String()},
			{"Конечная дата", report.To.String()},
			{"Количество запросов", strconv.Itoa(report.TotalRequestsCount)},
			{"Средний размер ответа", strconv.Itoa(report.ResponseSizeInBytes.Average)},
			{"Максимальный размер ответа", strconv.Itoa(report.ResponseSizeInBytes.Max)},
			{"95p размера ответа", strconv.Itoa(report.ResponseSizeInBytes.P95)},
		},
	}
}

func (a *AdocWriter) requestedResources(resourceStats []ResourceStats) adoc.Table {
	rows := make([][]string, len(resourceStats))
	for idx, stat := range resourceStats {
		rows[idx] = []string{
			stat.Resource,
			strconv.Itoa(stat.Count),
		}
	}

	return adoc.Table{
		Header: []string{"Ресурс", "Количество"},
		Rows:   rows,
	}
}

func (a *AdocWriter) codesCount(codeStat []ResponseCodeStats) adoc.Table {
	rows := make([][]string, len(codeStat))
	for idx, stat := range codeStat {
		rows[idx] = []string{
			strconv.Itoa(stat.Code),
			http.StatusText(stat.Code),
			strconv.Itoa(stat.Count),
		}
	}

	return adoc.Table{
		Header: []string{"Код", "Имя", "Количество"},
		Rows:   rows,
	}
}

func (a *AdocWriter) requestsPerWeekday(requestsStat []RequestsPerWeekdayStats) adoc.Table {
	const sharePrecision = 2
	const weekdays = 7

	rows := make([][]string, 0, weekdays)

	for _, stat := range requestsStat {
		rows = append(rows, []string{
			stat.Weekday,
			strconv.Itoa(stat.RequestsCount),
			strconv.FormatFloat(stat.RequestsPercentage, 'f', sharePrecision, 32),
		})
	}

	return adoc.Table{
		Header: []string{"День недели", "Количество запросов", "Доля запросов (%)"},
		Rows:   rows,
	}
}
