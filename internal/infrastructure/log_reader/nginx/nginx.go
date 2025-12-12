package nginx

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/satyrius/gonx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/log_reader"
)

type LogReader struct {
	file            io.ReadCloser
	parser          *gonx.Parser
	scanner         *bufio.Scanner
	nginxTimeLayout string
}

func NewLogReader(
	file io.ReadCloser,
	nginxConf []byte,
	nginxLogFormatName, nginxTimeLayout string,
) (*LogReader, error) {
	nginxConfReader := bytes.NewReader(nginxConf)

	parser, err := gonx.NewNginxParser(nginxConfReader, nginxLogFormatName)
	if err != nil {
		return nil, fmt.Errorf("failed to create ngingx reader: %w", err)
	}

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	return &LogReader{
		file:            file,
		scanner:         scanner,
		parser:          parser,
		nginxTimeLayout: nginxTimeLayout,
	}, nil
}

func (r *LogReader) Next(ctx context.Context) (*entities.LogEntry, error) {
	if !r.scanner.Scan() {
		if err := r.scanner.Err(); err != nil {
			return nil, errors.Join(log_reader.ErrScannerErr, err)
		}
		return nil, io.EOF
	}

	line := r.scanner.Text()

	gonxEntry, err := r.parser.ParseString(line)
	if err != nil {
		err = fmt.Errorf("failed to parse log line %q: %w", line, err)
		return nil, errors.Join(log_reader.ErrInvalidLine, err)
	}

	logEntry, err := r.mapGonxEntryToLogEntry(gonxEntry)
	if err != nil {
		err = fmt.Errorf("failed to map gonx entry %q: %w", line, err)
		return nil, errors.Join(log_reader.ErrInvalidLine, err)
	}

	return logEntry, nil
}

func (r *LogReader) Close() error {
	return r.file.Close()
}
