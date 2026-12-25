package custom_css

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"MrRSS/internal/database"
	"MrRSS/internal/handlers/core"
	"MrRSS/internal/utils/fileutil"
)

func TestCSSStorage(t *testing.T) {
	dir := t.TempDir()
	if err := fileutil.ConfigureDataDir(dir); err != nil {
		t.Fatal(err)
	}
	db, err := database.NewDB(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Init(); err != nil {
		t.Fatal(err)
	}
	h := core.NewHandler(db, nil, nil, nil)
	if err := writeCSS(dir, strings.NewReader("body{}")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../custom_article.css", "./custom_article.css", "other.css", customCSSFileName} {
		if err := db.SetSetting("custom_css_file", name); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		HandleGetCSS(h, w, httptest.NewRequest(http.MethodGet, "/api/custom-css", nil))
		valid := name == customCSSFileName
		if valid && w.Body.String() != "body{}" || !valid && w.Code != http.StatusNotFound {
			t.Fatalf("unexpected response for %q: %d", name, w.Code)
		}
		HandleDeleteCSS(h, httptest.NewRecorder(), httptest.NewRequest(http.MethodDelete, "/api/custom-css/delete", nil))
		if _, err := os.Stat(filepath.Join(dir, customCSSFileName)); os.IsNotExist(err) != valid {
			t.Fatalf("incorrect removal for %q", name)
		}
	}
}

func TestCSSRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(target, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, customCSSFileName)); err != nil {
		t.Skip(err)
	}
	if _, err := readCSS(dir); err == nil {
		t.Fatal("read symlink")
	}
	if err := writeCSS(dir, strings.NewReader("css")); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "unchanged" {
		t.Fatal("overwrote target")
	}
}
