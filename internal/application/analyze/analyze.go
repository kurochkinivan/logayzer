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
	relativeAccuracy = 0.01
)

type AnalyzeLogsUseCase struct {
	log             *slog.Logger
	parser          *gonx.Parser
	nginxTimeLayout string
}

func New(log *slog.Logger, nginxConf []byte, nginxLogFormatName, nginxTimeLayout string) (*AnalyzeLogsUseCase, error) {
	nginxConfReader := bytes.NewReader(nginxConf)

	parser, err := gonx.NewNginxParser(nginxConfReader, nginxLogFormatName)
	if err != nil {
		return nil, fmt.Errorf("failed to create ngingx reader: %w", err)
	}

	return &AnalyzeLogsUseCase{
		log:             log,
		parser:          parser,
		nginxTimeLayout: nginxTimeLayout,
	}, nil
}

func (a *AnalyzeLogsUseCase) Analyze(
	ctx context.Context,
	from, to time.Time,
	logFiles ...*log_file.LogFile,
) (*statistics.Statistics, error) {
	a.log.Info("Starting log analysis",
		slog.Int("file_count", len(logFiles)),
		slog.Time("from", from),
		slog.Time("to", to),
	)
	startAnalyze := time.Now()

	erg, _ := errgroup.WithContext(ctx)
	erg.SetLimit(workers)

	allStats := make(chan *statistics.Statistics, len(logFiles))

	for _, logFile := range logFiles {
		a.log.Debug("Scheduling file for analysis",
			slog.String("path", logFile.Path()),
			slog.Bool("is_remote", logFile.IsRemote()),
		)

		erg.Go(func() error {
			log := a.log.With(slog.String("path", logFile.Path()))
			log.Debug("Starting file processing")
			startFileAnalyze := time.Now()

			stat, err := a.processFile(log, logFile, from, to)
			if err != nil {
				log.Error("Failed to process file", sl.Err(err))
				return fmt.Errorf("failed to process file: %w", err)
			}

			log.Info("Finished processing file",
				slog.Duration("duration", time.Since(startFileAnalyze)),
			)

			allStats <- stat

			return nil
		})
	}

	go func() {
		erg.Wait()
		close(allStats)
	}()

	finalStatistics, err := a.summarizeStatistics(allStats)
	if err != nil {
		a.log.Error("Failed to summarize statistics", sl.Err(err))
		return nil, fmt.Errorf("failed to summarize statistics: %w", err)
	}

	if err := erg.Wait(); err != nil {
		a.log.Error("Error during concurrent file analysis", sl.Err(err))
		return nil, err
	}

	a.log.Info("Log analysis completed successfully",
		slog.Duration("duration", time.Since(startAnalyze)),
	)

	return finalStatistics, nil
}

func (a *AnalyzeLogsUseCase) processFile(
	log *slog.Logger,
	logFile *log_file.LogFile,
	from, to time.Time,
) (*statistics.Statistics, error) {
	log.Debug("Opening file")

	file, err := logFile.Open()
	if err != nil {
		log.Error("Failed to open file", sl.Err(err))
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	stat, err := a.analyzeFile(log, file, from, to)
	if err != nil {
		log.Error("Failed to analyze file", sl.Err(err))
		return nil, fmt.Errorf("failed to analyze file %q: %w", file, err)
	}

	return stat, nil
}

func (a *AnalyzeLogsUseCase) analyzeFile(log *slog.Logger, file io.Reader, from, to time.Time) (*statistics.Statistics, error) {
	sc := bufio.NewScanner(file)
	sc.Split(bufio.ScanLines)

	statistics, err := statistics.New(relativeAccuracy)
	if err != nil {
		log.Error("Failed to create statistics instance", sl.Err(err))
		return nil, fmt.Errorf("failed to create statistics: %w", err)
	}

	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := sc.Text()

		gonxEntry, err := a.parser.ParseString(line)
		if err != nil {
			log.Warn("Failed to parse log line",
				slog.Int("line", lineNum),
				slog.String("line_content", line),
				sl.Err(err),
			)
			continue
		}

		logEntry, err := a.mapGonxEntryToLogEntry(gonxEntry)
		if err != nil {
			log.Warn("Failed to map gonx entry to logEntry",
				slog.Int("line", lineNum),
				sl.Err(err),
			)
			continue
		}

		if !(logEntry.LogTime.After(from) && logEntry.LogTime.Before(to)) {
			continue
		}

		statistics.ProcessLog(logEntry)
	}

	log.Debug("Completed scanning file",
		slog.Int("lines_processed", lineNum),
	)

	return statistics, nil
}

func (a *AnalyzeLogsUseCase) summarizeStatistics(allStats <-chan *statistics.Statistics) (*statistics.Statistics, error) {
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
			a.log.Error("Failed to merge statistics",
				slog.Int("merged_count", merged),
				sl.Err(err),
			)
			return nil, fmt.Errorf("failed to merge two statistics: %w", err)
		}

		a.log.Debug("Merged statistics", slog.Int("merged_count", merged))
	}

	a.log.Info("Summarization completed", slog.Int("merged_count", merged))

	return finalStat, nil
}
