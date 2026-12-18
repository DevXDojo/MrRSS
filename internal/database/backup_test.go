package database

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDatabaseSnapshot(t *testing.T) {
	db := setupIdentityDB(t)
	dir := t.TempDir()
	ctx := context.Background()
	for _, value := range []string{"first", "second"} {
		if err := db.SetSetting("backup_test", value); err != nil {
			t.Fatal(err)
		}
		name, err := db.BackupToDirectory(ctx, dir)
		if err != nil {
			t.Fatal(err)
		}
		copyDB, err := sql.Open("sqlite", filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var got, integrity string
		if err := copyDB.QueryRow("SELECT value FROM settings WHERE key='backup_test'").Scan(&got); err != nil || got != value {
			t.Fatalf("value=%s err=%v", got, err)
		}
		if err := copyDB.QueryRow("PRAGMA quick_check").Scan(&integrity); err != nil || integrity != "ok" {
			t.Fatalf("check=%s err=%v", integrity, err)
		}
		if err := copyDB.Close(); err != nil {
			t.Fatal(err)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := db.BackupToDirectory(cancelled, dir); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Fatalf("files=%v err=%v", files, err)
	}
}
