package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"splunk-ticketing/internal/app"
)

func TestStandaloneReportAPILifecycle(t *testing.T) {
	tickets := t.TempDir()
	s := newTestServer(t, tickets, "")
	call := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		return callAPI(s, method, path, body)
	}

	rec := call("POST", "/api/reports/create", `{"id":"INC-01","title":"Web Brute Force"}`)
	if rec.Code != 200 {
		t.Fatalf("create status %d: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Key     string `json:"key"`
		Existed bool   `json:"existed"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Key != "reports/inc-01-web-brute-force" || created.Existed {
		t.Fatalf("created = %+v", created)
	}

	rec = call("GET", "/api/reports", "")
	if rec.Code != 200 {
		t.Fatalf("list reports status %d: %s", rec.Code, rec.Body.String())
	}
	var reports []struct {
		Key   string `json:"key"`
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &reports); err != nil {
		t.Fatal(err)
	}
	if len(reports) != 1 || reports[0].Key != created.Key || reports[0].ID != "INC-01" || reports[0].Title != "Web Brute Force" {
		t.Fatalf("reports = %+v", reports)
	}

	rec = call("GET", "/api/ticket?key="+created.Key, "")
	if rec.Code != 200 {
		t.Fatalf("get report status %d: %s", rec.Code, rec.Body.String())
	}
	var ticket struct {
		Meta struct {
			ID    string `json:"ID"`
			Title string `json:"Title"`
		} `json:"meta"`
		Part1  string `json:"part1"`
		Blocks []struct {
			Type string `json:"type"`
		} `json:"blocks"`
		Status struct {
			Status string `json:"status"`
		} `json:"status"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ticket); err != nil {
		t.Fatal(err)
	}
	if ticket.Meta.ID != "INC-01" || ticket.Meta.Title != "Web Brute Force" || ticket.Status.Status != "open" || len(ticket.Blocks) != 0 || !strings.Contains(ticket.Part1, "Incident ID") {
		t.Fatalf("ticket = %+v", ticket)
	}

	payload := "{\"blocks\":[" +
		"{\"type\":\"incident_header\",\"heading\":\"Incident Header\",\"content\":\"INC-01 brute force\"}," +
		"{\"type\":\"incident_overview\",\"heading\":\"Incident Overview\",\"content\":\"Many failed logins.\"}," +
		"{\"type\":\"detection_analysis\",\"heading\":\"Detection & Query Analysis\",\"content\":\"```spl\\nindex=tutorial status=401 | stats count by ip\\n```\\n\\n![screenshot 01.png](screenshots/01.png)\"}" +
		"]}"
	rec = call("POST", "/api/save?key="+created.Key, payload)
	if rec.Code != 200 {
		t.Fatalf("save status %d: %s", rec.Code, rec.Body.String())
	}

	req := httptest.NewRequest("POST", "/api/screenshot?key="+created.Key, strings.NewReader("png-data"))
	req.Header.Set("Content-Type", "image/png")
	srec := httptest.NewRecorder()
	s.api(srec, req)
	if srec.Code != 200 {
		t.Fatalf("screenshot status %d: %s", srec.Code, srec.Body.String())
	}
	var shot struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(srec.Body.Bytes(), &shot); err != nil {
		t.Fatal(err)
	}
	if shot.Name != "01.png" {
		t.Fatalf("screenshot name = %q", shot.Name)
	}

	rec = call("POST", "/api/status?key="+created.Key, `{"status":"closed"}`)
	if rec.Code != 200 {
		t.Fatalf("close status %d: %s", rec.Code, rec.Body.String())
	}
	rec = call("POST", "/api/save?key="+created.Key, payload)
	if rec.Code != 409 {
		t.Fatalf("save closed report status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	rec = call("GET", "/api/report?key="+created.Key+"&kind=ticket", "")
	if rec.Code != 200 {
		t.Fatalf("export status %d: %s", rec.Code, rec.Body.String())
	}
	var exported struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &exported); err != nil {
		t.Fatal(err)
	}
	if exported.Name != "inc-01-web-brute-force.md" || !strings.Contains(exported.Content, "Many failed logins.") || !strings.Contains(exported.Content, "Incident ID") {
		t.Fatalf("exported = %+v", exported)
	}

	rec = call("POST", "/api/status?key="+created.Key, `{"status":"open"}`)
	if rec.Code != 200 {
		t.Fatalf("reopen status %d: %s", rec.Code, rec.Body.String())
	}
	rec = call("POST", "/api/delete?key="+created.Key, `{}`)
	if rec.Code != 200 {
		t.Fatalf("delete status %d: %s", rec.Code, rec.Body.String())
	}
	rec = call("GET", "/api/reports", "")
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("reports after delete = %d %s", rec.Code, rec.Body.String())
	}
}

func TestFilesRouteServesStandaloneReportScreenshot(t *testing.T) {
	tickets := t.TempDir()
	a := app.New(app.Config{TicketsDir: tickets})
	res, err := a.CreateReport("INC-01", "Web Brute Force")
	if err != nil {
		t.Fatal(err)
	}
	key := res["key"].(string)
	if _, err := a.SaveScreenshot(key, "image/png", []byte("png-data")); err != nil {
		t.Fatal(err)
	}
	handler := NewWithWebDir(a, "")
	req := httptest.NewRequest("GET", "/files/"+key+"/screenshots/01.png", nil)
	req.Host = "127.0.0.1:8080"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Body.String() != "png-data" {
		t.Fatalf("file route = %d %q", rec.Code, rec.Body.String())
	}
}
