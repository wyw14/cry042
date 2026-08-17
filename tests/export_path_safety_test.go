package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/wyw14/cry042/internal/domain"
	"github.com/wyw14/cry042/internal/service"
)

func TestCancelledExportCannotEscapeControlledPackageDirectory(t *testing.T) {
	base := t.TempDir()
	controlled := filepath.Join(base, "packages")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	task := domain.ExportTask{ID: "../escaped", Preset: "../raw", Status: domain.ExportRunning}
	_, _, err := (service.LocalPackageWriter{Root: controlled}).Write(ctx, task, []domain.ScheduledContent{{ID: "safe-content", Title: "draft"}})
	if err == nil {
		t.Fatal("cancelled traversal export unexpectedly succeeded")
	}
	outside := filepath.Join(base, "escaped.zip")
	if _, statErr := os.Stat(outside); !os.IsNotExist(statErr) {
		t.Fatalf("export escaped controlled root: %s", outside)
	}
}
