package renderer

import (
	"fmt"
	"io"

	md "github.com/nao1215/markdown"
)

type MarkdownWriter struct {
	tables *ReportTables
}

func NewMarkdownWriter() *MarkdownWriter {
	return &MarkdownWriter{
		tables: &ReportTables{},
	}
}

func (m *MarkdownWriter) Write(w io.Writer, report *Report) error {
	err := md.NewMarkdown(w).
		H1("Отчет по анализу логов").
		H3("Общая информация").
		Table(md.TableSet{
			Header: []string{"Метрика", "Значение"},
			Rows:   m.tables.CommonInformation(report),
		}).
		H3("Запрашиваемые ресурсы").
		Table(md.TableSet{
			Header: []string{"Ресурс", "Количество"},
			Rows:   m.tables.RequestedResources(report.Resources),
		}).
		H3("Коды ответа").
		Table(md.TableSet{
			Header: []string{"Код", "Имя", "Количество"},
			Rows:   m.tables.CodesCount(report.ResponseCodes),
		}).
		H3("Статистика по дням недели").
		Table(md.TableSet{
			Header: []string{"День недели", "Количество запросов", "Доля запросов (%)"},
			Rows:   m.tables.RequestsPerWeekday(report.RequestsPerWeekday),
		}).
		H3("Уникальные протоколы").
		OrderedList(report.UniqueProtocols...).
		Build()
	if err != nil {
		return fmt.Errorf("failed to build markdown: %w", err)
	}
	return nil
}
