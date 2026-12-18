package database

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// BackupToDirectory takes a consistent snapshot including committed WAL changes.
// Keep SQLite's locks and temporary journal off network-mounted destinations.
func (db *DB) BackupToDirectory(ctx context.Context, dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("expected an absolute backup directory")
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-db.ready:
	}
	tmp, err := os.MkdirTemp("", "mrrss-snapshot-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	snapshot := filepath.Join(tmp, "rss.db")
	if _, err := db.ExecContext(ctx, "VACUUM main INTO ?", snapshot); err != nil {
		return "", fmt.Errorf("create database snapshot: %w", err)
	}
	src, err := os.Open(snapshot)
	if err != nil {
		return "", err
	}
	defer src.Close()
	out, err := os.CreateTemp(dir, time.Now().Format("MrRSS-20060102-150405-")+"*.partial")
	if err != nil {
		return "", err
	}
	defer os.Remove(out.Name())
	defer out.Close()
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		_, err := io.CopyN(out, src, 1<<20)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("copy snapshot: %w", err)
		}
	}
	if err := out.Sync(); err != nil {
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	name := strings.TrimSuffix(out.Name(), ".partial") + ".db"
	if _, err := os.Lstat(name); !os.IsNotExist(err) {
		return "", fmt.Errorf("backup name unavailable")
	}
	if err := os.Rename(out.Name(), name); err != nil {
		return "", err
	}
	return filepath.Base(name), nil
}
