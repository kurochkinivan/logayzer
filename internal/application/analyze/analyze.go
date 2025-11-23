package analyze

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/satyrius/gonx"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/log_file"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/lib/sl"
	"golang.org/x/sync/errgroup"
)

const (
	workers = 5
)

// LogsUseCase encapsulates the logic for analyzing Nginx log files concurrently.
type LogsUseCase struct {
	log             *slog.Logger
	parser          *gonx.Parser
	nginxTimeLayout string
}

// New creates a new LogsUseCase by initializing the Nginx parser.
// Returns an error if the parser cannot be created from the given configuration.
func New(log *slog.Logger, nginxConf []byte, nginxLogFormatName, nginxTimeLayout string) (*LogsUseCase, error) {
	nginxConfReader := bytes.NewReader(nginxConf)

	parser, err := gonx.NewNginxParser(nginxConfReader, nginxLogFormatName)
	if err != nil {
		return nil, fmt.Errorf("failed to create ngingx reader: %w", err)
	}

	return &LogsUseCase{
		log:             log,
		parser:          parser,
		nginxTimeLayout: nginxTimeLayout,
	}, nil
}

// Analyze processes multiple log files concurrently and returns aggregated statistics.
// It filters log entries by the specified time range [from, to].
// Returns an error if any file fails to process or statistics cannot be summarized.
func (a *LogsUseCase) Analyze(
	ctx context.Context,
	from, to time.Time,
	logFiles ...*log_file.LogFile,
) (*statistics.Statistics, error) {
	a.log.InfoContext(ctx, "Starting log analysis",
		slog.Int("file_count", len(logFiles)),
		slog.Time("from", from),
		slog.Time("to", to),
	)
	startAnalyze := time.Now()

	erg, _ := errgroup.WithContext(ctx)
	erg.SetLimit(workers)

	allStats := make(chan *statistics.Statistics, len(logFiles))

	// Analyze all files
	for _, logFile := range logFiles {
		a.log.DebugContext(ctx, "Scheduling file for analysis",
			slog.String("path", logFile.Path()),
			slog.Bool("is_remote", logFile.IsRemote()),
		)

		// Schedule file processing concurrently
		erg.Go(func() error {
			log := a.log.With(slog.String("path", logFile.Path()))
			log.Debug("Starting file processing")
			startFileAnalyze := time.Now()

			stat, err := a.processFile(ctx, log, logFile, from, to)
			if err != nil {
				log.Error("Failed to process file", sl.Err(err))
				return fmt.Errorf("failed to process file: %w", err)
			}

			log.Info("Finished file processing",
				slog.Duration("duration", time.Since(startFileAnalyze)),
			)

			allStats <- stat
			return nil
		})
	}

	// Close the channel once all goroutines are done
	go func() {
		erg.Wait()
		close(allStats)
	}()

	// Aggregate all collected statistics
	finalStatistics, err := a.summarizeStatistics(ctx, allStats)
	if err != nil {
		a.log.ErrorContext(ctx, "Failed to summarize statistics", sl.Err(err))
		return nil, fmt.Errorf("failed to summarize statistics: %w", err)
	}

	if err := erg.Wait(); err != nil {
		a.log.ErrorContext(ctx, "Error during concurrent file analysis", sl.Err(err))
		return nil, err
	}

	a.log.InfoContext(ctx, "Log analysis completed successfully",
		slog.Duration("duration", time.Since(startAnalyze)),
	)

	return finalStatistics, nil
}

// processFile opens a log file and analyzes its content, returning statistics for that file.
// Returns an error if the file cannot be opened or analyzed.
func (a *LogsUseCase) processFile(
	ctx context.Context,
	log *slog.Logger,
	logFile *log_file.LogFile,
	from, to time.Time,
) (*statistics.Statistics, error) {
	log.DebugContext(ctx, "Opening file")

	file, err := logFile.Open(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	stat, err := a.analyzeFile(ctx, log, file, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze file %q: %w", file, err)
	}

	return stat, nil
}

// analyzeFile scans the log file line by line, parses each line, and updates statistics.
// Lines outside the time range [from, to] are skipped.
func (a *LogsUseCase) analyzeFile(
	ctx context.Context,
	log *slog.Logger,
	file io.Reader,
	from, to time.Time,
) (*statistics.Statistics, error) {
	sc := bufio.NewScanner(file)
	sc.Split(bufio.ScanLines)

	statistics, err := statistics.New(statistics.DefaultAccuracy)
	if err != nil {
		return nil, fmt.Errorf("failed to create statistics: %w", err)
	}

	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := sc.Text()

		gonxEntry, err := a.parser.ParseString(line)
		if err != nil {
			log.WarnContext(ctx, "Failed to parse log line",
				slog.Int("line", lineNum),
				slog.String("line_content", line),
				sl.Err(err),
			)
			continue
		}

		logEntry, err := a.mapGonxEntryToLogEntry(gonxEntry)
		if err != nil {
			log.WarnContext(ctx, "Failed to map gonx entry to logEntry",
				slog.Int("line", lineNum),
				sl.Err(err),
			)
			continue
		}

		if !a.inInterval(logEntry.LogTime, from, to) {
			continue
		}

		err = statistics.ProcessLog(logEntry)
		if err != nil {
			log.WarnContext(ctx, "Failed to process log",
				slog.Int("line", lineNum),
				slog.String("line_content", line),
				sl.Err(err),
			)
		}
	}

	log.DebugContext(ctx, "Completed scanning file",
		slog.Int("lines_processed", lineNum),
	)

	return statistics, nil
}

// summarizeStatistics merges multiple Statistics objects into a single one.
// Returns an error if merging fails.
func (a *LogsUseCase) summarizeStatistics(
	ctx context.Context,
	allStats <-chan *statistics.Statistics,
) (*statistics.Statistics, error) {
	var finalStat *statistics.Statistics

	var merged int
	for stat := range allStats {
		merged++

		if finalStat == nil {
			finalStat = stat
			continue
		}

		err := finalStat.Merge(stat)
		if err != nil {
			return nil, fmt.Errorf("failed to merge two statistics: %w", err)
		}

		a.log.DebugContext(ctx, "Merged statistics", slog.Int("merged_count", merged))
	}

	a.log.InfoContext(ctx, "Summarization completed", slog.Int("merged_count", merged))

	return finalStat, nil
}

// inInterval returns true if timestamp falls within [from, to],
// handling nil-equivalent zero values as open bounds.
func (a *LogsUseCase) inInterval(timestamp, from, to time.Time) bool {
	if from.IsZero() && to.IsZero() {
		return true
	}

	if !from.IsZero() && to.IsZero() {
		return !timestamp.Before(from)
	}

	if from.IsZero() && !to.IsZero() {
		return !timestamp.After(to)
	}

	return !timestamp.Before(from) && !timestamp.After(to)
}
