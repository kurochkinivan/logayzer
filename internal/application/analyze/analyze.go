package analyze

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/statistics"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/pkg/sl"
	"golang.org/x/sync/errgroup"
)

const (
	workers = 5
)

// LogsUseCase encapsulates the logic for analyzing Nginx log files concurrently.
type LogsUseCase struct {
	log          *slog.Logger
	sourceOpener SourceOpener
}

type SourceOpener interface {
	OpenSource(ctx context.Context, source *entities.LogSource) (Reader, error)
}

type Reader interface {
	Next(ctx context.Context) (*entities.LogEntry, error)
	Close() error
}

// New creates a new LogsUseCase by initializing the Nginx parser.
// Returns an error if the parser cannot be created from the given configuration.
func New(log *slog.Logger, sourceOpener SourceOpener) (*LogsUseCase, error) {
	return &LogsUseCase{
		log:          log,
		sourceOpener: sourceOpener,
	}, nil
}

// Analyze processes multiple log files concurrently and returns aggregated statistics.
// It filters log entries by the specified time range [from, to].
// Returns an error if any file fails to process or statistics cannot be summarized.
func (l *LogsUseCase) Analyze(
	ctx context.Context,
	from, to time.Time,
	logSource ...*entities.LogSource,
) (*statistics.Statistics, error) {
	l.log.InfoContext(ctx, "Starting log analysis",
		slog.Int("source_count", len(logSource)),
		slog.Time("from", from),
		slog.Time("to", to),
	)
	startAnalyze := time.Now()

	erg, _ := errgroup.WithContext(ctx)
	erg.SetLimit(workers)

	allStats := make(chan *statistics.Statistics, len(logSource))

	// Analyze all sources
	for _, logSource := range logSource {
		l.log.DebugContext(ctx, "Scheduling file for analysis",
			slog.String("path", logSource.Path()),
			slog.Bool("is_remote", logSource.IsRemote()),
		)

		// Schedule source processing concurrently
		erg.Go(func() error {
			log := l.log.With(slog.String("path", logSource.Path()))
			log.Debug("Starting file processing")
			startFileAnalyze := time.Now()

			stat, err := l.processSource(ctx, log, logSource, from, to)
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
	finalStatistics, err := l.summarizeStatistics(ctx, allStats)
	if err != nil {
		l.log.ErrorContext(ctx, "Failed to summarize statistics", sl.Err(err))
		return nil, fmt.Errorf("failed to summarize statistics: %w", err)
	}

	if err := erg.Wait(); err != nil {
		l.log.ErrorContext(ctx, "Error during concurrent file analysis", sl.Err(err))
		return nil, err
	}

	l.log.InfoContext(ctx, "Log analysis completed successfully",
		slog.Duration("duration", time.Since(startAnalyze)),
	)

	return finalStatistics, nil
}

// processFile opens a log file and analyzes its content, returning statistics for that file.
// Returns an error if the file cannot be opened or analyzed.
func (l *LogsUseCase) processSource(
	ctx context.Context,
	log *slog.Logger,
	logSource *entities.LogSource,
	from, to time.Time,
) (*statistics.Statistics, error) {
	log.DebugContext(ctx, "Opening source")

	logReader, err := l.sourceOpener.OpenSource(ctx, logSource)
	if err != nil {
		return nil, fmt.Errorf("failed to open source: %w", err)
	}
	defer logReader.Close()

	stat, err := l.analyzeSource(ctx, log, logReader, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze source %q: %w", logSource.Path(), err)
	}

	return stat, nil
}

// analyzeFile scans the log file line by line, parses each line, and updates statistics.
// Lines outside the time range [from, to] are skipped.
func (l *LogsUseCase) analyzeSource(
	ctx context.Context,
	log *slog.Logger,
	logReader Reader,
	from, to time.Time,
) (*statistics.Statistics, error) {
	statistics, err := statistics.New(statistics.DefaultAccuracy)
	if err != nil {
		return nil, fmt.Errorf("failed to create statistics: %w", err)
	}

	var lineNum int
	for {
		lineNum++

		logEntry, err := logReader.Next(ctx)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			log.WarnContext(ctx, "Failed to analyze log line",
				slog.Int("line", lineNum),
				sl.Err(err),
			)
			continue
		}

		if !l.inInterval(logEntry.LogTime, from, to) {
			continue
		}

		err = statistics.ProcessLog(logEntry)
		if err != nil {
			log.WarnContext(ctx, "Failed to process log",
				slog.Int("line", lineNum),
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
func (l *LogsUseCase) summarizeStatistics(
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

		l.log.DebugContext(ctx, "Merged statistics", slog.Int("merged_count", merged))
	}

	l.log.InfoContext(ctx, "Summarization completed", slog.Int("merged_count", merged))

	return finalStat, nil
}

// inInterval returns true if timestamp falls within [from, to],
// handling nil-equivalent zero values as open bounds.
func (l *LogsUseCase) inInterval(timestamp, from, to time.Time) bool {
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
