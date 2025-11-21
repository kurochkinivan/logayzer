package renderer

import (
	"fmt"
	"io"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/adoc"
)

type AdocWriter struct {
	tables *ReportTables
}

func NewAdocWriter() *AdocWriter {
	return &AdocWriter{
		tables: &ReportTables{},
	}
}

func (a *AdocWriter) Write(w io.Writer, report *Report) error {
	err := adoc.New(w).
		H2("Отчет по анализу логов").
		H3("Общая информация").
		Table(adoc.Table{
			Header: []string{"Метрика", "Значение"},
			Rows:   a.tables.CommonInformation(report),
		}).
		H3("Запрашиваемые ресурсы").
		Table(adoc.Table{
			Header: []string{"Ресурс", "Количество"},
			Rows:   a.tables.RequestedResources(report.Resources),
		}).
		H3("Коды ответа").
		Table(adoc.Table{
			Header: []string{"Код", "Имя", "Количество"},
			Rows:   a.tables.CodesCount(report.ResponseCodes),
		}).
		H3("Статистика по дням недели").
		Table(adoc.Table{
			Header: []string{"День недели", "Количество запросов", "Доля запросов (%)"},
			Rows:   a.tables.RequestsPerWeekday(report.RequestsPerWeekday),
		}).
		H3("Уникальные протоколы").
		OrderedList(report.UniqueProtocols...).
		Build()
	if err != nil {
		return fmt.Errorf("failed to build adoc: %w", err)
	}
	
	return nil
}
