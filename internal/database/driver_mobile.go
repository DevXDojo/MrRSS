//go:build android || ios

package database

import (
	"errors"
	"strconv"

	"github.com/mattn/go-sqlite3"
)

// Wails mobile already requires cgo. Use the native C library for filesystem
// access: Android rejects raw Linux lstat syscalls on x86_64.
const sqliteDriver = "sqlite3"

func sqlitePragmas() string {
	return "_busy_timeout=5000&_journal_mode=WAL&_cache_size=-" + strconv.Itoa(sqliteCacheSizeKiB) +
		"&_synchronous=NORMAL&_foreign_keys=on"
}

func sqliteCode(err error) int {
	var e sqlite3.Error
	if errors.As(err, &e) {
		return int(e.Code)
	}
	return 0
}
