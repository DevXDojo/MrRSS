package update

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const macUpdateRetention = 7 * 24 * time.Hour

var macUpdateDownload = make(chan struct{}, 1)

func isMacUpdateImage(name string) bool {
	return runtime.GOOS == "darwin" && strings.EqualFold(filepath.Ext(name), ".dmg")
}

// Reuse only a regular file matching the current release digest in a dedicated
// update directory. Older images expire on the next disk-image download.
func findCachedMacUpdate(ctx context.Context, assetName, digest string, now time.Time) (string, int64) {
	tempDir := os.TempDir()
	directories, err := os.ReadDir(tempDir)
	if err != nil {
		return "", 0
	}
	var cachedPath string
	var cachedSize int64
	for _, dir := range directories {
		if ctx.Err() != nil {
			return "", 0
		}
		if !dir.IsDir() || !strings.HasPrefix(dir.Name(), "mrrss-update-") {
			continue
		}
		dirPath := filepath.Join(tempDir, dir.Name())
		files, err := os.ReadDir(dirPath)
		if err != nil {
			continue
		}
		for _, file := range files {
			if !file.Type().IsRegular() || !strings.EqualFold(filepath.Ext(file.Name()), ".dmg") {
				continue
			}
			path, err := validateUpdateDownload(filepath.Join(dirPath, file.Name()))
			if err != nil {
				continue
			}
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			if now.Sub(info.ModTime()) > macUpdateRetention {
				cleanupUpdateDownload(path)
				continue
			}
			if cachedPath == "" && file.Name() == assetName && verifyUpdateDigest(ctx, path, digest) == nil {
				cachedPath, cachedSize = path, info.Size()
				_ = os.Chtimes(path, now, now)
			}
		}
	}
	return cachedPath, cachedSize
}
