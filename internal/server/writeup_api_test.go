package server

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"splunk-ticketing/internal/app"
)

func TestWriteupsAPI(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "WRITEUP.md"), []byte("# Assignment Write-up\n\nBody."), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "REPORTS_WRITEUP.md"), []byte("# Reports Write-up\n\nIncident body."), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Server{app: app.New(app.Config{TicketsDir: t.TempDir(), TicketsRepo: root})}

	req := httptest.NewRequest("GET", "/api/writeups", nil)
	rec := httptest.NewRecorder()
	s.api(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Docs []app.WriteupDoc `json:"docs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Docs) != 3 {
		t.Fatalf("docs = %d, want 3", len(resp.Docs))
	}
	byKind := map[string]app.WriteupDoc{}
	for _, d := range resp.Docs {
		byKind[d.Kind] = d
	}
	a := byKind["assignments"]
	if !a.Exists || a.Title != "Assignment Write-up" || a.File != "docs/WRITEUP.md" || a.Content != "# Assignment Write-up\n\nBody." || a.Updated == "" {
		t.Fatalf("assignment doc = %+v", a)
	}
	reports := byKind["reports"]
	if !reports.Exists || reports.Title != "Reports Write-up" || reports.File != "docs/REPORTS_WRITEUP.md" || reports.Content != "# Reports Write-up\n\nIncident body." || reports.Updated == "" {
		t.Fatalf("reports doc = %+v", reports)
	}
	ctf := byKind["ctf"]
	if ctf.Exists || ctf.Title != "CTF Write-up" || ctf.File != "docs/CTF_WRITEUP.md" || ctf.Content != "" {
		t.Fatalf("missing CTF doc = %+v", ctf)
	}
}
