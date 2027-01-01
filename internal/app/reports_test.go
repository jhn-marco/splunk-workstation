package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandaloneReportLifecycle(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	a := New(Config{TicketsDir: tickets})

	res, err := a.CreateReport("INC-01", "Web Brute Force Attempt")
	if err != nil {
		t.Fatalf("CreateReport: %v", err)
	}
	if res["existed"] == true {
		t.Fatal("fresh report reported as existing")
	}
	key, _ := res["key"].(string)
	if key != "reports/inc-01-web-brute-force-attempt" {
		t.Fatalf("key = %q", key)
	}
	dir := filepath.Join(tickets, "reports", "inc-01-web-brute-force-attempt")
	if _, err := os.Stat(filepath.Join(dir, "incident.md")); err != nil {
		t.Fatalf("missing incident.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "report.md")); err != nil {
		t.Fatalf("missing report.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "assignment.md")); !os.IsNotExist(err) {
		t.Fatalf("standalone report should not create assignment.md")
	}

	list := a.ListReports()
	if len(list) != 1 || list[0]["key"] != key || list[0]["id"] != "INC-01" || list[0]["title"] != "Web Brute Force Attempt" || list[0]["status"] != "open" {
		t.Fatalf("ListReports = %+v", list)
	}

	again, err := a.CreateReport("INC-01", "Web Brute Force Attempt")
	if err != nil || again["existed"] != true {
		t.Fatalf("duplicate CreateReport = %+v, err = %v", again, err)
	}

	view, err := a.GetTicket(key)
	if err != nil {
		t.Fatalf("GetTicket: %v", err)
	}
	m, _ := view["meta"].(meta)
	if m.ID != "INC-01" || m.Title != "Web Brute Force Attempt" {
		t.Fatalf("meta = %+v", m)
	}

	payload := "{\"blocks\":[" +
		"{\"type\":\"incident_header\",\"heading\":\"Incident Header\",\"content\":\"INC-01 web brute force\"}," +
		"{\"type\":\"incident_overview\",\"heading\":\"Incident Overview\",\"content\":\"An attacker attempted many logins.\"}," +
		"{\"type\":\"detection_analysis\",\"heading\":\"Detection & Query Analysis\",\"content\":\"```spl\\nindex=tutorial status=401 | stats count by ip\\n```\\n\\n![screenshot 01.png](screenshots/01.png)\"}," +
		"{\"type\":\"iocs\",\"heading\":\"Indicators of Compromise (IOCs)\",\"content\":\"- Source IP: 10.0.0.5\"}," +
		"{\"type\":\"containment_remediation\",\"heading\":\"Containment & Remediation\",\"content\":\"- Block: 10.0.0.5\"}" +
		"]}"
	if _, err := a.SaveTicket(key, []byte(payload)); err != nil {
		t.Fatalf("SaveTicket: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "assignment.md")); !os.IsNotExist(err) {
		t.Fatal("SaveTicket created assignment.md for standalone report")
	}

	shot, err := a.SaveScreenshot(key, "image/png", []byte("png-data"))
	if err != nil {
		t.Fatalf("SaveScreenshot: %v", err)
	}
	name, _ := shot["name"].(string)
	if name == "" {
		t.Fatal("SaveScreenshot did not return name")
	}
	path, ok := a.ScreenshotFile(key, name)
	if !ok {
		t.Fatal("ScreenshotFile rejected standalone report screenshot")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("screenshot not written: %v", err)
	}

	// Closing requires report content and at least one referenced screenshot.
	if _, err := a.SetStatus(key, "closed"); err != nil {
		t.Fatalf("SetStatus closed: %v", err)
	}
	if _, err := a.SaveTicket(key, []byte(payload)); err == nil {
		t.Fatal("closed standalone report accepted edits")
	}
	exp, err := a.ExportTicket(key, "ticket")
	if err != nil {
		t.Fatalf("ExportTicket: %v", err)
	}
	if !strings.Contains(exp["content"].(string), "Incident Overview") || !strings.Contains(exp["content"].(string), "An attacker attempted many logins.") {
		t.Fatalf("export content = %q", exp["content"])
	}
	rep, err := a.ExportTicket(key, "report")
	if err != nil || !strings.Contains(rep["content"].(string), "Incident Overview") || strings.Contains(rep["content"].(string), "| Incident ID |") {
		t.Fatalf("report export = %+v, err = %v", rep, err)
	}

	if _, err := a.SetStatus(key, "open"); err != nil {
		t.Fatalf("SetStatus reopen: %v", err)
	}
	if _, err := a.DeleteScreenshot(key, name); err != nil {
		t.Fatalf("DeleteScreenshot: %v", err)
	}
	if _, err := a.DeleteTicket(key); err != nil {
		t.Fatalf("DeleteTicket: %v", err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("report directory still exists after delete")
	}
}

func TestRenderStandaloneReportWriteup(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	writeFile(t, filepath.Join(root, "docs", "templates", "reports-writeup-intro.md"), "# Reports Intro\n\nCurated reports framing.\n")
	writeFile(t, filepath.Join(root, "docs", "templates", "reports-writeup-outro.md"), "## Reports Outro\n\nCurated reports reflection.\n")

	closed := filepath.Join(tickets, "reports", "inc-01-web-bruteforce")
	writeFile(t, filepath.Join(closed, "incident.md"), "# Incident\n\n| Field | Details |\n| --- | --- |\n| Incident ID | `INC-01` |\n| Incident Title | `Web Brute Force` |\n")
	writeFile(t, filepath.Join(closed, "report.md"), `# PART 2: INVESTIGATION REPORT

## Incident Header

INC-01 — Web Brute Force

## Incident Overview

An attacker attempted many logins.

## Detection & Query Analysis

`+"```spl\nindex=tutorial status=401 | stats count by ip\n```"+`

The query counts failed logins per source IP.

## Indicators of Compromise (IOCs)

- Source IP: 10.0.0.5

## Containment & Remediation

- Block: 10.0.0.5

## Lessons Learned

Add alerting.
`)
	writeFile(t, filepath.Join(closed, "screenshots", "01.png"), "png")
	writeFile(t, filepath.Join(closed, ".status"), `{"status":"closed","submitted":"2026-12-27"}`)

	open := filepath.Join(tickets, "reports", "inc-02-open")
	writeFile(t, filepath.Join(open, "incident.md"), "| Incident ID | `INC-02` |\n| Incident Title | `Open Incident` |\n")
	writeFile(t, filepath.Join(open, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## Incident Overview\nStill investigating.\n")
	writeFile(t, filepath.Join(open, ".status"), `{"status":"open"}`)

	application := New(Config{TicketsDir: tickets})
	cfg := application.writeupConfigFor(filepath.Join(root, "docs", "templates"), "", "")
	doc, err := renderReportsWriteup(cfg)
	if err != nil {
		t.Fatalf("renderReportsWriteup: %v", err)
	}
	for _, want := range []string{
		"Curated reports framing.", "Curated reports reflection.", reportsMarkerStart, reportsMarkerEnd,
		"## Incident report progress", "1 of 2 incident reports closed",
		"| INC-01 | Web Brute Force | closed | 2026-12-27 | [Report](../tickets/reports/inc-01-web-bruteforce/report.md) |",
		"### INC-01 — Web Brute Force",
		"**Status:** closed · submitted 2026-12-27 · [Report](../tickets/reports/inc-01-web-bruteforce/report.md) · [Incident metadata](../tickets/reports/inc-01-web-bruteforce/incident.md)",
		"**Incident overview**", "An attacker attempted many logins.",
		"**Detection & query analysis**", "index=tutorial status=401 | stats count by ip",
		"**Indicators of Compromise (IOCs)**", "- Source IP: 10.0.0.5",
		"**Containment & remediation**", "- Block: 10.0.0.5",
		"**Lessons learned**", "Add alerting.",
		"**Evidence (1 screenshot)**", "../tickets/reports/inc-01-web-bruteforce/screenshots/01.png",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("reports write-up missing %q\n%s", want, doc)
		}
	}
	for _, unwanted := range []string{"INC-02", "Open Incident", "Still investigating.", "inc-02-open"} {
		if strings.Contains(doc, unwanted) {
			t.Errorf("reports write-up should exclude open report %q", unwanted)
		}
	}

	// Portfolio config links resolve relative to reports/reports-write-up.md.
	portfolioCfg := application.writeupConfigFor(filepath.Join(root, "docs", "templates"), "assignments", "ctf")
	portfolioDoc, err := renderReportsWriteup(portfolioCfg)
	if err != nil {
		t.Fatalf("portfolio renderReportsWriteup: %v", err)
	}
	if !strings.Contains(portfolioDoc, "[Report](inc-01-web-bruteforce/report.md)") ||
		!strings.Contains(portfolioDoc, "inc-01-web-bruteforce/screenshots/01.png") {
		t.Errorf("portfolio reports write-up has wrong links:\n%s", portfolioDoc)
	}
}
