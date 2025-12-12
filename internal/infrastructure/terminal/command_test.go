package terminal

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateFromAndToFlags(t *testing.T) {
	t.Parallel()

	h := New(nil, nil, "1.0")

	now := time.Now()
	before := now.Add(-time.Hour)

	tests := []struct {
		name    string
		from    time.Time
		to      time.Time
		wantErr bool
	}{
		{"ok both zero", time.Time{}, time.Time{}, false},
		{"ok only from", before, time.Time{}, false},
		{"ok only to", time.Time{}, now, false},
		{"ok from < to", before, now, false},
		{"err from == to", now, now, true},
		{"err from > to", now, before, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := h.validateFromAndToFlags(tt.from, tt.to)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateFormatOutputFlags(t *testing.T) {
	t.Parallel()

	h := New(nil, nil, "v")

	tests := []struct {
		name    string
		format  string
		output  string
		wantErr bool
	}{
		{"ok markdown", "markdown", "a.md", false},
		{"ok json", "json", "out.json", false},
		{"ok adoc", "adoc", "r.ad", false},

		{"err markdown", "markdown", "a.json", true},
		{"err json", "json", "foo.ad", true},
		{"err adoc", "adoc", "x.md", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := h.validateFormatOutputFlags(tt.format, tt.output)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateFormat(t *testing.T) {
	t.Parallel()

	h := New(nil, nil, "v")

	tests := []struct {
		name    string
		format  string
		wantErr bool
	}{
		{"ok json", "json", false},
		{"ok markdown", "markdown", false},
		{"ok adoc", "adoc", false},

		{"err empty", "", true},
		{"err unknown", "txt", true},
		{"err random", "something", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := h.validateFormat(tt.format)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateOutput(t *testing.T) {
	t.Parallel()

	h := New(nil, nil, "v")
	tempDir := t.TempDir()

	tmpExistingFile, err := os.CreateTemp(tempDir, "exist-*.md")
	require.NoError(t, err)
	require.NoError(t, tmpExistingFile.Close())

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{
			name:    "ok md new file",
			path:    filepath.Join(tempDir, "res.md"),
			wantErr: false,
		},
		{
			name:    "ok json new file",
			path:    filepath.Join(tempDir, "res.json"),
			wantErr: false,
		},
		{
			name:    "err existing file",
			path:    tmpExistingFile.Name(),
			wantErr: true,
		},
		{
			name:    "err dir does not exist",
			path:    filepath.Join(tempDir, "nope", "a.md"),
			wantErr: true,
		},
		{
			name:    "err bad ext",
			path:    filepath.Join(tempDir, "x.txt"),
			wantErr: true,
		},
		{
			name:    "err not local",
			path:    "/dev/null/x.md",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := h.validateOutput(tt.path)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidatePath(t *testing.T) {
	t.Parallel()
	h := New(nil, nil, "v")

	// Создаём временную директорию для локальных файлов
	tempDir := t.TempDir()

	// Генерация реальных .txt и .log файлов
	tmpLog, err := os.CreateTemp(tempDir, "*.log")
	require.NoError(t, err)
	require.NoError(t, tmpLog.Close())

	tmpTxt, err := os.CreateTemp(tempDir, "*.txt")
	require.NoError(t, err)
	require.NoError(t, tmpTxt.Close())

	tests := []struct {
		name    string
		paths   []string
		wantErr bool
	}{
		{"ok local .log", []string{tmpLog.Name()}, false},
		{"ok local .txt", []string{tmpTxt.Name()}, false},
		{"ok glob", []string{filepath.Join(tempDir, "*.log")}, false},
		{"ok remote", []string{"https://site.com/log.txt"}, false},

		{"err ext", []string{filepath.Join(tempDir, "bad.md")}, true},
		{"err mixed with one bad", []string{tmpLog.Name(), filepath.Join(tempDir, "bad.bin")}, true},
		{"err not existing file", []string{filepath.Join(tempDir, "nonexistent.txt")}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := h.validatePath(tt.paths)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
