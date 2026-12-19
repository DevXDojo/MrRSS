//go:build !android && !ios

package database

import (
	"errors"
	"strconv"

	"modernc.org/sqlite"
)

const sqliteDriver = "sqlite"

func sqlitePragmas() string {
	// _error_rc suppresses stale error messages while preserving the result code.
	return "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)" +
		"&_pragma=cache_size(-" + strconv.Itoa(sqliteCacheSizeKiB) + ")" +
		"&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_error_rc=1"
}

func sqliteCode(err error) int {
	var e *sqlite.Error
	if errors.As(err, &e) {
		return e.Code() & 0xff
	}
	return 0
}
