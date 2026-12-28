package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"splunk-ticketing/internal/app"
)

func TestWebDirServesDiskWithoutRebuild(t *testing.T) {
	webDir := t.TempDir()
	writeTestFile(t, filepath.Join(webDir, "index.html"), "<html><body>disk-v1</body></html>")
	writeTestFile(t, filepath.Join(webDir, "assets", "app.css"), "body{color:red}")
	a := app.New(app.Config{TicketsDir: t.TempDir()})
	h := NewWithWebDir(a, webDir)

	check := func(wantPage, wantCSS string) {
		t.Helper()
		req := httptest.NewRequest("GET", "/", nil)
		req.Host = "127.0.0.1:8080"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), wantPage) {
			t.Fatalf("GET / = %d %q, want %q", rec.Code, rec.Body.String(), wantPage)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET / Cache-Control = %q, want no-store", got)
		}

		req = httptest.NewRequest("GET", "/assets/app.css", nil)
		req.Host = "127.0.0.1:8080"
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != 200 || rec.Body.String() != wantCSS {
			t.Fatalf("GET /assets/app.css = %d %q, want %q", rec.Code, rec.Body.String(), wantCSS)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET /assets/app.css Cache-Control = %q, want no-store", got)
		}
	}

	check("disk-v1", "body{color:red}")

	// Edit files on disk; the same handler must pick them up without restart.
	writeTestFile(t, filepath.Join(webDir, "index.html"), "<html><body>disk-v2</body></html>")
	writeTestFile(t, filepath.Join(webDir, "assets", "app.css"), "body{color:blue}")
	check("disk-v2", "body{color:blue}")

	if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyWebDirUsesEmbeddedAssets(t *testing.T) {
	a := app.New(app.Config{TicketsDir: t.TempDir()})
	h := NewWithWebDir(a, "")

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = "127.0.0.1:8080"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<title>SPL Workspace</title>") {
		t.Fatalf("GET / = %d, body does not contain embedded title", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got == "no-store" {
		t.Errorf("embedded mode should not force no-store")
	}
}
