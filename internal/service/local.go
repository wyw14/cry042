package service

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/wyw14/cry042/internal/domain"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type Clock struct{}

func (Clock) Now() time.Time { return time.Now().UTC() }

type IDs struct{ n atomic.Uint64 }

func (i *IDs) NewID() string { return fmt.Sprintf("studio-%08d", i.n.Add(1)) }

type LocalPackageWriter struct{ Root string }

func (w LocalPackageWriter) Write(ctx context.Context, t domain.ExportTask, contents []domain.ScheduledContent) (string, string, error) {
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	if strings.Contains(t.Preset, "..") || strings.ContainsAny(t.Preset, "/\\") {
		return "", "", fmt.Errorf("unsafe preset")
	}
	if filepath.Base(t.ID) != t.ID || t.ID == "." || t.ID == ".." {
		return "", "", fmt.Errorf("unsafe export id")
	}
	if err := os.MkdirAll(w.Root, 0o750); err != nil {
		return "", "", err
	}
	path := filepath.Join(w.Root, t.ID+".zip")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return "", "", err
	}
	zw := zip.NewWriter(f)
	for _, content := range contents {
		if err := ctx.Err(); err != nil {
			_ = zw.Close()
			_ = f.Close()
			_ = os.Remove(path)
			return "", "", err
		}
		if filepath.Base(content.ID) != content.ID {
			_ = zw.Close()
			_ = f.Close()
			_ = os.Remove(path)
			return "", "", fmt.Errorf("unsafe content id")
		}
		entry, createErr := zw.Create(content.ID + ".json")
		if createErr != nil {
			return "", "", createErr
		}
		b, _ := json.MarshalIndent(content, "", "  ")
		if _, err = entry.Write(b); err != nil {
			return "", "", err
		}
	}
	if err = zw.Close(); err != nil {
		return "", "", err
	}
	if err = f.Close(); err != nil {
		return "", "", err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(b)
	return path, hex.EncodeToString(sum[:]), nil
}
