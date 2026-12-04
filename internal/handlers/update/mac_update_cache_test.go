package update

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestFindCachedMacUpdateVerifiesCurrentAssetAndExpiresOldImages(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	t.Setenv("TMP", temp)
	t.Setenv("TEMP", temp)
	now := time.Now()
	const asset = "MrRSS-darwin-universal.dmg"
	const installer = "verified release image"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(installer)))

	writeUpdate := func(name, data string) string {
		t.Helper()
		path, err := createUpdateDownloadPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	stale := writeUpdate("prior-release.dmg", installer)
	expired := now.Add(-macUpdateRetention - time.Hour)
	if err := os.Chtimes(stale, expired, expired); err != nil {
		t.Fatal(err)
	}
	writeUpdate(asset, "invalid content")
	writeUpdate(asset+".part", installer)
	if path, _ := findCachedMacUpdate(t.Context(), asset, digest, now); path != "" {
		t.Fatalf("unexpected cached image %q", path)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("expired image was retained: %v", err)
	}

	valid := writeUpdate(asset, installer)
	path, size := findCachedMacUpdate(t.Context(), asset, digest, now)
	if path != valid || size != int64(len(installer)) {
		t.Fatalf("got cached image %q (%d bytes), want %q", path, size, valid)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if path, _ := findCachedMacUpdate(ctx, asset, digest, now); path != "" {
		t.Fatalf("reused cached image %q despite cancellation", path)
	}
}
