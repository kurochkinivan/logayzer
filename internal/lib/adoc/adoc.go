package adoc

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrMismatchColumn = errors.New("number of columns in header and rows do not match")

type Adoc struct {
	wr   io.Writer
	body []string
	err  error
}

func New(wr io.Writer) *Adoc {
	return &Adoc{
		wr:   wr,
		body: []string{},
	}
}

type Table struct {
	Header []string
	Rows   [][]string
}

// ValidateColumns checks if the number of columns in the header and records match.
func (t *Table) ValidateColumns() error {
	headerColumns := len(t.Header)
	for _, row := range t.Rows {
		if len(row) != headerColumns {
			return ErrMismatchColumn
		}
	}
	return nil
}

func (a *Adoc) H2(text string) *Adoc {
	a.body = append(a.body, fmt.Sprintf("== %s", text))
	return a
}

func (a *Adoc) H3(text string) *Adoc {
	a.body = append(a.body, fmt.Sprintf("=== %s", text))
	return a
}

func (a *Adoc) OrderedList(items ...string) *Adoc {
	for _, item := range items {
		a.body = append(a.body, fmt.Sprintf(". %s", item))
	}
	return a
}

func (a *Adoc) Table(t Table) *Adoc {
	if err := t.ValidateColumns(); err != nil {
		if a.err != nil {
			a.err = fmt.Errorf("failed to validate columns: %w: %s", err, a.err)
		} else {
			a.err = fmt.Errorf("failed to validate columns: %w", err)
		}
		return a
	}

	if len(t.Header) == 0 {
		return a
	}

	var buf strings.Builder

	// AsciiDoc table starts with [options="header"] and |===
	buf.WriteString("[options=\"header\"]")
	buf.WriteByte('\n')
	buf.WriteString("|===")
	buf.WriteByte('\n')

	// Write header row
	for _, header := range t.Header {
		buf.WriteByte('|')
		buf.WriteString(header)
		buf.WriteByte(' ')
	}
	buf.WriteByte('\n')

	// Write data rows
	for _, row := range t.Rows {
		buf.WriteByte('\n')
		for _, cell := range row {
			buf.WriteByte('|')
			buf.WriteString(cell)
			buf.WriteByte(' ')
		}
		buf.WriteByte('\n')
	}

	// Close table
	buf.WriteString("|===")

	a.body = append(a.body, buf.String())
	return a
}

func (a *Adoc) Build() error {
	content := strings.Join(a.body, "\n\n")
	if _, err := fmt.Fprint(a.wr, content); err != nil {
		if a.err != nil {
			return fmt.Errorf("failed to write adoc text: %w: %s", err, a.err.Error())
		}
		return fmt.Errorf("failed to write adoc text: %w", err)
	}
	return a.err
}

func (a *Adoc) Error() error {
	return a.err
}
