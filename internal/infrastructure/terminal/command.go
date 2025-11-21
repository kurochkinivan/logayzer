package terminal

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain/entities"
)

func (h *Handler) Run(ctx context.Context, osArgs []string) error {
	err := h.app().Run(ctx, osArgs)
	if err != nil {
		if strings.Contains(err.Error(), "Required flag") {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(ExitCodeInvalidInput)
		}
		return err
	}

	return nil
}

func (h *Handler) app() *cli.Command {
	return &cli.Command{
		Name:    "logayzer",
		Usage:   "Log analyzer",
		Version: h.version,
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:      "path",
				Aliases:   []string{"p"},
				Usage:     "One or more NGINX log files (local path, glob, or URL). Supported: .log, .txt.",
				Config:    cli.StringConfig{TrimSpace: true},
				Required:  true,
				Validator: h.validatePath,
			},
			&cli.StringFlag{
				Name:      "format",
				Aliases:   []string{"f"},
				Usage:     "Output format: json, markdown, adoc.",
				Config:    cli.StringConfig{TrimSpace: true},
				Required:  true,
				Validator: h.validateFormat,
			},
			&cli.StringFlag{
				Name:      "output",
				Aliases:   []string{"o"},
				Usage:     "Output file path. Extension must match format (.json/.md/.ad).",
				Config:    cli.StringConfig{TrimSpace: true},
				Required:  true,
				Validator: h.validateOutput,
			},
			&cli.TimestampFlag{
				Name:   "from",
				Usage:  "Start time for analysis (ISO8601). Defaults to first log entry if omitted.",
				Config: cli.TimestampConfig{Layouts: []string{time.RFC3339}},
			},
			&cli.TimestampFlag{
				Name:   "to",
				Usage:  "End time for analysis (ISO8601). Defaults to last log entry if omitted.",
				Value:  time.Now(),
				Config: cli.TimestampConfig{Layouts: []string{time.RFC3339}},
			},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			format := cmd.String("format")
			output := cmd.String("output")
			from := cmd.Timestamp("from")
			to := cmd.Timestamp("to")

			if err := h.validateFormatOutputFlags(format, output); err != nil {
				return nil, cli.Exit(err, ExitCodeInvalidInput)
			}

			if err := h.validateFromAndToFlags(from, to); err != nil {
				return nil, cli.Exit(err, ExitCodeInvalidInput)
			}

			return ctx, nil
		},
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error {
			return cli.Exit(err, ExitCodeInvalidInput)
		},
		Action: h.AnalyzeCommand,
	}
}

// validateFromAndToFlags verifies that 'from' is earlier than 'to' when both values are set.
func (h *Handler) validateFromAndToFlags(from, to time.Time) error {
	if !from.IsZero() && !to.IsZero() && !from.Before(to) {
		return fmt.Errorf("'from' must be earlier than 'to'")
	}

	return nil
}

// validateFormatOutputFlags checks that the output file extension matches the given format.
// Expected mappings: markdown -> .md, json -> .json, adoc -> .ad.
func (h *Handler) validateFormatOutputFlags(format, output string) error {
	outputExt := filepath.Ext(output)
	f := entities.Format(format)

	if f.Extension() != outputExt {
		return fmt.Errorf("output extension %q and format %q do not match", outputExt, format)
	}

	return nil
}

// validateOutput ensures that the output path is local and has a supported extension (.md, .ad, .json).
func (h *Handler) validateOutput(output string) error {
	// output has valid extension
	ext := filepath.Ext(output)
	if ext != ".md" && ext != ".ad" && ext != ".json" {
		return fmt.Errorf("unsupported extension %q", ext)
	}

	// output file does not exist
	if _, err := os.Stat(output); err == nil {
		return fmt.Errorf("output file %q already exists", output)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to stat file %q: %w", output, err)
	}

	// directory exists
	dir := filepath.Dir(output)
	dirInfo, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("directory %q does not exist", dir)
		}
		return fmt.Errorf("failed to stat directory %q: %w", dir, err)
	}

	if !dirInfo.IsDir() {
		return fmt.Errorf("%q is not directory: %w", dir, err)
	}

	// check that file can be created in directory
	tempFile := filepath.Join(dir, ".write_test_"+filepath.Base(output))
	f, err := os.Create(tempFile)
	if err != nil {
		return fmt.Errorf("directory %q is unavailable for creating files: %w", dir, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("failed to close temp file: %w", err)
	}
	if err := os.Remove(tempFile); err != nil {
		return fmt.Errorf("failed to remove temp file: %w", err)
	}

	return nil
}

// validateFormat checks that the format is one of the supported types: json, markdown, or adoc.
func (h *Handler) validateFormat(format string) error {
	if !entities.Format(format).IsValid() {
		return fmt.Errorf("unsupported format: %q", format)
	}

	return nil
}

// validatePath checks that each path is either a valid remote URL
// or a valid glob pattern that matches at least one file.
// If a glob is syntactically valid but matches nothing, it's treated as an error.
func (h *Handler) validatePath(paths []string) error {
	for _, path := range paths {
		ext := filepath.Ext(path)
		if ext != "" && ext != ".txt" && ext != ".log" {
			return fmt.Errorf("unsupported file extension in path %q", path)
		}

		// Remote URL
		if h.isValidRemote(path) {
			continue
		}

		// Try glob
		matches, globErr := filepath.Glob(path)
		if globErr != nil {
			return fmt.Errorf("invalid glob pattern %q: %w", path, globErr)
		}
		if len(matches) == 0 {
			return fmt.Errorf("no files found for pattern %q", path)
		}
	}

	return nil
}

// isValidRemote returns true if the given path is a valid remote URL.
func (h *Handler) isValidRemote(path string) bool {
	u, err := url.Parse(path)
	if err != nil {
		return false
	}

	return u.Scheme != "" && u.Host != ""
}
