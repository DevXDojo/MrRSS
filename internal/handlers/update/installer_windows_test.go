package update

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"MrRSS/internal/handlers/core"
	"golang.org/x/sys/windows"
)

func TestWindowsInstallerHandoff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "MrRSS test-windows-"+runtime.GOARCH+"-installer.exe")
	data := []byte("test fixture only")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	called := false
	launch := func(_ windows.Handle, verb, file, args, _ *uint16, _ int32) error {
		called = true
		if windows.UTF16PtrToString(verb) != "runas" || windows.UTF16PtrToString(file) != path || windows.UTF16PtrToString(args) != fmt.Sprintf("/MRRSS_PID=%d", os.Getpid()) {
			t.Error("invalid installer arguments")
		}
		if err := os.WriteFile(path, []byte("changed"), 0600); err == nil {
			t.Error("installer was writable during launch")
		}
		return windows.ERROR_CANCELLED
	}
	if err := launchInstaller(t.Context(), path, "invalid", launch); err == nil || called {
		t.Fatal("launched without matching digest")
	}
	if err := launchInstaller(t.Context(), path, digest, launch); !errors.Is(err, windows.ERROR_CANCELLED) || !called {
		t.Fatalf("elevation cancellation: %v", err)
	}
}

func TestUpdateUsesDesktopQuit(t *testing.T) {
	done := make(chan struct{})
	quitAfterUpdate(&core.Handler{QuitForUpdate: func() { close(done) }})
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("desktop quit not requested")
	}
}
