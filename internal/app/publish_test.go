package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.com")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestPortfolioAutoSync(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	q1 := filepath.Join(tickets, "level-01", "a01-inventory")
	writeTestFile(t, filepath.Join(q1, "assignment.md"), "# A01 brief\n")
	writeTestFile(t, filepath.Join(q1, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nFound things.\n")
	writeTestFile(t, filepath.Join(q1, "A01.spl"), "index=tutorial earliest=0\n")
	writeTestFile(t, filepath.Join(q1, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q1, ".status"), `{"status":"closed","submitted":"2026-12-26"}`)
	writeTestFile(t, filepath.Join(q1, "scratch.txt"), "private")

	q1Open := filepath.Join(tickets, "level-01", "a02-open")
	writeTestFile(t, filepath.Join(q1Open, "assignment.md"), "| Assignment ID | `A02` |\n| Assignment Title | Open Assignment |\n| Level | `1 - SPL Fundamentals` |\n")
	writeTestFile(t, filepath.Join(q1Open, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nNot done.\n")
	writeTestFile(t, filepath.Join(q1Open, "A02.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(q1Open, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q1Open, ".status"), `{"status":"open"}`)

	q200 := filepath.Join(tickets, "ctf", "q200")
	writeTestFile(t, filepath.Join(q200, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nAWS users.\n")
	writeTestFile(t, filepath.Join(q200, "query.spl"), "index=botsv3\n")
	writeTestFile(t, filepath.Join(q200, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q200, ".ctf"), `{"number":"200","hintsUsed":1,"solvedAt":"2026-12-26","points":105}`)
	writeTestFile(t, filepath.Join(q200, ".status"), `{"status":"open"}`)

	q201 := filepath.Join(tickets, "ctf", "q201")
	writeTestFile(t, filepath.Join(q201, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nStill open.\n")
	writeTestFile(t, filepath.Join(q201, "query.spl"), "index=botsv3\n")
	writeTestFile(t, filepath.Join(q201, ".ctf"), `{"number":"201","hintsUsed":2}`)
	writeTestFile(t, filepath.Join(q201, ".status"), `{"status":"open"}`)

	dataSrc := filepath.Join(root, "tutorialdata.zip")
	writeTestFile(t, dataSrc, "zipdata")
	questionsSrc := filepath.Join(root, "ctf_questions.csv")
	writeTestFile(t, questionsSrc, "_key,Number,Question\n,200,Which users?\n,201,What bucket?\n")

	// Local portfolio clone with a bare remote so push is exercised offline.
	portfolio := filepath.Join(root, "writeups")
	remote := filepath.Join(root, "remote.git")
	if err := os.MkdirAll(portfolio, 0o755); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "init", "--bare", "-b", "main", remote)
	gitCmd(t, portfolio, "init", "-b", "main")
	gitCmd(t, portfolio, "remote", "add", "origin", remote)
	writeTestFile(t, filepath.Join(portfolio, "README.md"), "initial\n")
	gitCmd(t, portfolio, "add", "README.md")
	gitCmd(t, portfolio, "commit", "-m", "init")

	a := New(Config{
		TicketsDir:           tickets,
		PortfolioDir:         portfolio,
		PortfolioTemplateDir: repoPath("docs", "templates", "portfolio"),
		TutorialDataSrc:      dataSrc,
		CTFQuestionsSrc:      questionsSrc,
	})
	a.ctf = testCTFBank(t)

	if warn := a.syncPortfolioLocked("A01: imported"); warn != "" {
		t.Fatalf("syncPortfolioLocked: %s", warn)
	}

	wantFiles := []string{
		"index.html", "README.md",
		"splunktutorial/tutorial-write-up.md",
		"splunktutorial/assignments/level-01/a01-inventory/assignment.md",
		"splunktutorial/assignments/level-01/a01-inventory/report.md",
		"splunktutorial/assignments/level-01/a01-inventory/A01.spl",
		"splunktutorial/assignments/level-01/a01-inventory/.status",
		"splunktutorial/assignments/level-01/a01-inventory/screenshots/01.png",
		"splunktutorial/tutorialdata.zip",
		"splunkbotsv3/botsv3-write-up.md",
		"splunkbotsv3/ctf/q200/report.md",
		"splunkbotsv3/ctf/q200/query.spl",
		"splunkbotsv3/ctf/q200/.ctf",
		"splunkbotsv3/ctf/q200/.status",
		"splunkbotsv3/ctf/q200/screenshots/01.png",
		"splunkbotsv3/ctf/q201/report.md",
		"splunkbotsv3/ctf/q201/query.spl",
		"splunkbotsv3/ctf/q201/.ctf",
		"splunkbotsv3/ctf/q201/.status",
		"splunkbotsv3/questions.csv",
	}
	for _, rel := range wantFiles {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	for _, rel := range []string{
		"splunktutorial/assignments/level-01/a01-inventory/scratch.txt",
		"splunktutorial/assignments/level-01/a02-open/assignment.md",
		"splunktutorial/assignments/level-01/a02-open/report.md",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("unexpected unpublished file %s", rel)
		}
	}
	assignDoc, err := os.ReadFile(filepath.Join(portfolio, "splunktutorial", "tutorial-write-up.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(assignDoc), "](assignments/level-01/a01-inventory/report.md)") {
		t.Error("assignment write-up missing portfolio link")
	}
	if strings.Contains(string(assignDoc), "](../tickets/") {
		t.Error("assignment write-up still has ../tickets/ links")
	}
	if strings.Contains(string(assignDoc), "Open Assignment") || strings.Contains(string(assignDoc), "a02-open") || strings.Contains(string(assignDoc), "A02") {
		t.Error("assignment write-up contains open assignment")
	}
	ctfDoc, err := os.ReadFile(filepath.Join(portfolio, "splunkbotsv3", "botsv3-write-up.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ctfDoc), "[tutorial-write-up.md](../splunktutorial/tutorial-write-up.md)") {
		t.Error("CTF write-up missing portfolio cross-link")
	}
	if strings.Contains(string(ctfDoc), "Q201") {
		t.Error("CTF write-up contains unsolved question")
	}

	// Verify the push reached the remote.
	logOut, err := exec.Command("git", "-C", remote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "A01: imported") {
		t.Fatalf("remote log = %q, err = %v", logOut, err)
	}

	// Deleting a screenshot in tickets removes it from the portfolio too.
	if err := os.Remove(filepath.Join(q1, "screenshots", "01.png")); err != nil {
		t.Fatal(err)
	}
	if warn := a.syncPortfolioLocked("A01: remove screenshot"); warn != "" {
		t.Fatalf("second sync: %s", warn)
	}
	if _, err := os.Stat(filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "screenshots", "01.png")); !os.IsNotExist(err) {
		t.Error("deleted screenshot was not removed from portfolio")
	}
}

func TestGitCommitTicketPushesBothRepos(t *testing.T) {
	root := t.TempDir()
	working := filepath.Join(root, "workspace")
	portfolio := filepath.Join(root, "writeups")
	workingRemote := filepath.Join(root, "working-remote.git")
	portfolioRemote := filepath.Join(root, "portfolio-remote.git")
	for _, repo := range []struct{ dir, remote string }{{working, workingRemote}, {portfolio, portfolioRemote}} {
		if err := os.MkdirAll(repo.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		gitCmd(t, root, "init", "--bare", "-b", "main", repo.remote)
		gitCmd(t, repo.dir, "init", "-b", "main")
		gitCmd(t, repo.dir, "remote", "add", "origin", repo.remote)
		writeTestFile(t, filepath.Join(repo.dir, "README.md"), "init\n")
		gitCmd(t, repo.dir, "add", "README.md")
		gitCmd(t, repo.dir, "commit", "-m", "init")
	}

	ticket := filepath.Join(working, "tickets", "level-01", "a01-inventory")
	writeTestFile(t, filepath.Join(ticket, "assignment.md"), "# brief\n")
	writeTestFile(t, filepath.Join(ticket, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nDone.\n")
	writeTestFile(t, filepath.Join(ticket, "A01.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(ticket, ".status"), `{"status":"closed","submitted":"2026-12-26"}`)
	writeTestFile(t, filepath.Join(ticket, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(root, "tutorialdata.zip"), "zip")
	writeTestFile(t, filepath.Join(root, "ctf_questions.csv"), "_key,Number,Question\n,1,Prompt\n")

	a := New(Config{
		TicketsDir:           filepath.Join(working, "tickets"),
		TicketsRepo:          working,
		PortfolioDir:         portfolio,
		PortfolioTemplateDir: repoPath("docs", "templates", "portfolio"),
		TutorialDataSrc:      filepath.Join(root, "tutorialdata.zip"),
		CTFQuestionsSrc:      filepath.Join(root, "ctf_questions.csv"),
	})
	a.ctf = testCTFBank(t)

	if warn := a.gitCommitTicket(ticket, "A01: submitted"); warn != "" {
		t.Fatalf("gitCommitTicket: %s", warn)
	}
	logOut, err := exec.Command("git", "-C", portfolioRemote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "A01: submitted") {
		t.Errorf("portfolio remote log = %q, err = %v", logOut, err)
	}
	if _, err := os.Stat(filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "report.md")); err != nil {
		t.Errorf("missing portfolio report: %v", err)
	}
	for _, want := range []string{
		"splunktutorial/assignments/level-01/a01-inventory/report.md",
		"splunktutorial/assignments/level-01/a01-inventory/A01.spl",
		"splunktutorial/assignments/level-01/a01-inventory/.status",
		"splunktutorial/assignments/level-01/a01-inventory/screenshots/01.png",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(want))); err != nil {
			t.Errorf("missing %s in portfolio: %v", want, err)
		}
	}

	// The workspace repo commits the assignment brief but never generated
	// ticket data, even when the temp repo has no .gitignore.
	logOut, err = exec.Command("git", "-C", workingRemote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "A01: submitted") {
		t.Errorf("working remote log = %q, err = %v", logOut, err)
	}
	treeOut, err := exec.Command("git", "-C", working, "ls-tree", "-r", "--name-only", "HEAD").CombinedOutput()
	if err != nil {
		t.Fatalf("workspace ls-tree: %v", err)
	}
	tree := string(treeOut)
	if !strings.Contains(tree, "tickets/level-01/a01-inventory/assignment.md") {
		t.Errorf("workspace repo missing assignment brief:\n%s", tree)
	}
	for _, unwanted := range []string{
		"tickets/level-01/a01-inventory/report.md",
		"tickets/level-01/a01-inventory/A01.spl",
		"tickets/level-01/a01-inventory/.status",
		"tickets/level-01/a01-inventory/screenshots/01.png",
	} {
		if strings.Contains(tree, unwanted) {
			t.Errorf("workspace repo tracked generated file %s\n%s", unwanted, tree)
		}
	}

	// A later report change syncs the portfolio without creating another
	// workspace commit.
	before, err := exec.Command("git", "-C", working, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(ticket, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nUpdated.\n")
	if warn := a.gitCommitTicket(ticket, "A01: update"); warn != "" {
		t.Fatalf("second gitCommitTicket: %s", warn)
	}
	after, err := exec.Command("git", "-C", working, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("workspace HEAD changed on generated-only edit: %q -> %q", before, after)
	}
	if out, err := exec.Command("git", "-C", portfolioRemote, "log", "--oneline", "main").CombinedOutput(); err != nil || !strings.Contains(string(out), "A01: update") {
		t.Errorf("portfolio remote did not get update commit: %q, err = %v", out, err)
	}
}

func TestGitCommitTicketCTFAutoSync(t *testing.T) {
	root := t.TempDir()
	working := filepath.Join(root, "workspace")
	portfolio := filepath.Join(root, "writeups")
	workingRemote := filepath.Join(root, "working-remote.git")
	portfolioRemote := filepath.Join(root, "portfolio-remote.git")
	for _, repo := range []struct{ dir, remote string }{{working, workingRemote}, {portfolio, portfolioRemote}} {
		if err := os.MkdirAll(repo.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		gitCmd(t, root, "init", "--bare", "-b", "main", repo.remote)
		gitCmd(t, repo.dir, "init", "-b", "main")
		gitCmd(t, repo.dir, "remote", "add", "origin", repo.remote)
		writeTestFile(t, filepath.Join(repo.dir, "README.md"), "init\n")
		gitCmd(t, repo.dir, "add", "README.md")
		gitCmd(t, repo.dir, "commit", "-m", "init")
	}
	writeTestFile(t, filepath.Join(working, ".gitignore"), "tickets/**\n")
	gitCmd(t, working, "add", ".gitignore")
	gitCmd(t, working, "commit", "-m", "ignore tickets")

	tickets := filepath.Join(working, "tickets")
	q1 := filepath.Join(tickets, "ctf", "q1")
	writeTestFile(t, filepath.Join(q1, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nUnsolved draft.\n")
	writeTestFile(t, filepath.Join(q1, "query.spl"), "index=botsv3\n")
	writeTestFile(t, filepath.Join(q1, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(q1, ".ctf"), `{"number":"1","hintsUsed":1}`)
	writeTestFile(t, filepath.Join(q1, ".status"), `{"status":"open"}`)
	questionsSrc := filepath.Join(root, "ctf_questions.csv")
	writeTestFile(t, questionsSrc, "_key,Number,Question\n,1,Prompt\n")

	before, err := exec.Command("git", "-C", working, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	a := New(Config{
		TicketsDir:           tickets,
		TicketsRepo:          working,
		PortfolioDir:         portfolio,
		PortfolioTemplateDir: repoPath("docs", "templates", "portfolio"),
		CTFQuestionsSrc:      questionsSrc,
	})
	a.ctf = testCTFBank(t)

	if warn := a.gitCommitTicket(q1, "CTF 1: save report"); warn != "" {
		t.Fatalf("CTF gitCommitTicket: %s", warn)
	}
	after, err := exec.Command("git", "-C", working, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("workspace HEAD changed for CTF save: %q -> %q", before, after)
	}
	treeOut, err := exec.Command("git", "-C", working, "ls-tree", "-r", "--name-only", "HEAD").CombinedOutput()
	if err != nil {
		t.Fatalf("workspace ls-tree: %v", err)
	}
	if strings.Contains(string(treeOut), "tickets/ctf") {
		t.Errorf("workspace repo tracked CTF data:\n%s", treeOut)
	}
	for _, rel := range []string{
		"splunkbotsv3/ctf/q1/report.md",
		"splunkbotsv3/ctf/q1/query.spl",
		"splunkbotsv3/ctf/q1/screenshots/01.png",
		"splunkbotsv3/ctf/q1/.ctf",
		"splunkbotsv3/ctf/q1/.status",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s in portfolio: %v", rel, err)
		}
	}
	logOut, err := exec.Command("git", "-C", portfolioRemote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "CTF 1: save report") {
		t.Errorf("portfolio remote log = %q, err = %v", logOut, err)
	}

	// A reset prunes old evidence and pushes the fresh open status.
	for _, p := range []string{"report.md", "query.spl", ".ctf"} {
		if err := os.Remove(filepath.Join(q1, p)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(filepath.Join(q1, "screenshots")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(q1, ".status"), `{"status":"open"}`)
	if warn := a.gitCommitTicket(q1, "CTF 1: reset"); warn != "" {
		t.Fatalf("CTF reset gitCommitTicket: %s", warn)
	}
	for _, rel := range []string{
		"splunkbotsv3/ctf/q1/report.md",
		"splunkbotsv3/ctf/q1/query.spl",
		"splunkbotsv3/ctf/q1/screenshots/01.png",
		"splunkbotsv3/ctf/q1/.ctf",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("stale file %s still in portfolio after reset", rel)
		}
	}
	logOut, err = exec.Command("git", "-C", portfolioRemote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "CTF 1: reset") {
		t.Errorf("portfolio remote log after reset = %q, err = %v", logOut, err)
	}
}

func TestPortfolioAutoCreatesFolder(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	ticket := filepath.Join(tickets, "level-01", "a01-inventory")
	writeTestFile(t, filepath.Join(ticket, "assignment.md"), "# brief\n")
	writeTestFile(t, filepath.Join(ticket, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## 5. Findings\nDone.\n")
	writeTestFile(t, filepath.Join(ticket, "A01.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(ticket, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(ticket, ".status"), `{"status":"closed"}`)

	portfolio := filepath.Join(root, "new-writeups")
	a := New(Config{
		TicketsDir:           tickets,
		PortfolioDir:         portfolio,
		PortfolioTemplateDir: repoPath("docs", "templates", "portfolio"),
		// A missing tutorial dataset is optional and must not produce a warning.
		TutorialDataSrc: filepath.Join(root, "missing-tutorialdata.zip"),
	})
	a.ctf = testCTFBank(t)

	if warn := a.syncPortfolioLocked("first run"); warn != "" {
		t.Fatalf("syncPortfolioLocked: %s", warn)
	}
	for _, rel := range []string{
		"index.html",
		"splunktutorial/tutorial-write-up.md",
		"splunktutorial/assignments/level-01/a01-inventory/report.md",
		"splunktutorial/assignments/level-01/a01-inventory/.status",
		"splunktutorial/assignments/level-01/a01-inventory/screenshots/01.png",
		"splunkbotsv3/botsv3-write-up.md",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing generated file %s: %v", rel, err)
		}
	}
}

func TestHydrateTicketsFromPortfolio(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	portfolio := filepath.Join(root, "writeups")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "assignment.md"), "# brief\n")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "report.md"), "# report\n")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "A01.spl"), "index=tutorial\n")
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", ".status"), `{"status":"closed"}`)
	writeTestFile(t, filepath.Join(portfolio, "splunktutorial", "assignments", "level-01", "a01-inventory", "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(portfolio, "splunkbotsv3", "ctf", "q200", "report.md"), "# ctf report\n")
	writeTestFile(t, filepath.Join(portfolio, "splunkbotsv3", "ctf", "q200", ".ctf"), `{"number":"200","hintsUsed":1}`)
	writeTestFile(t, filepath.Join(portfolio, "splunkbotsv3", "ctf", "q200", ".status"), `{"status":"open"}`)
	writeTestFile(t, filepath.Join(portfolio, "reports", "inc-01-bruteforce", "incident.md"), "| Incident ID | `INC-01` |\n| Incident Title | `Brute Force` |\n")
	writeTestFile(t, filepath.Join(portfolio, "reports", "inc-01-bruteforce", "report.md"), "# report\n")
	writeTestFile(t, filepath.Join(portfolio, "reports", "inc-01-bruteforce", ".status"), `{"status":"closed"}`)
	writeTestFile(t, filepath.Join(portfolio, "reports", "inc-01-bruteforce", "screenshots", "01.png"), "png")

	a := New(Config{TicketsDir: tickets, PortfolioDir: portfolio})
	if err := a.hydrateTicketsFromPortfolio(); err != nil {
		t.Fatalf("hydrateTicketsFromPortfolio: %v", err)
	}
	for _, rel := range []string{
		"level-01/a01-inventory/assignment.md",
		"level-01/a01-inventory/report.md",
		"level-01/a01-inventory/A01.spl",
		"level-01/a01-inventory/.status",
		"level-01/a01-inventory/screenshots/01.png",
		"ctf/q200/report.md",
		"ctf/q200/.ctf",
		"ctf/q200/.status",
		"reports/inc-01-bruteforce/incident.md",
		"reports/inc-01-bruteforce/report.md",
		"reports/inc-01-bruteforce/.status",
		"reports/inc-01-bruteforce/screenshots/01.png",
	} {
		if _, err := os.Stat(filepath.Join(tickets, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing hydrated file %s: %v", rel, err)
		}
	}
}

func TestCopyQuestionsCSVRRefusesSensitiveColumns(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "in.csv")
	dst := filepath.Join(dir, "out.csv")
	writeTestFile(t, src, "Number,Question,Answer\n200,Who?,bob\n")
	if err := copyQuestionsCSV(src, dst); err == nil || !strings.Contains(err.Error(), "sensitive column") {
		t.Fatalf("expected refusal for Answer column, got %v", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatal("sensitive CSV was written")
	}
}

func TestPortfolioStandaloneReports(t *testing.T) {
	root := t.TempDir()
	tickets := filepath.Join(root, "tickets")
	portfolio := filepath.Join(root, "writeups")

	closed := filepath.Join(tickets, "reports", "inc-01-web-bruteforce")
	writeTestFile(t, filepath.Join(closed, "incident.md"), "# Incident\n\n| Field | Details |\n| --- | --- |\n| Incident ID | `INC-01` |\n| Incident Title | `Web Brute Force` |\n")
	writeTestFile(t, filepath.Join(closed, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## Incident Overview\n\nMany failed logins.\n\n## Indicators of Compromise (IOCs)\n\n- Source IP: 10.0.0.5\n")
	writeTestFile(t, filepath.Join(closed, "query.spl"), "index=tutorial status=401\n")
	writeTestFile(t, filepath.Join(closed, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(closed, ".status"), `{"status":"closed","submitted":"2026-12-27"}`)
	writeTestFile(t, filepath.Join(closed, "scratch.txt"), "private")

	open := filepath.Join(tickets, "reports", "inc-02-open")
	writeTestFile(t, filepath.Join(open, "incident.md"), "# Incident\n\n| Field | Details |\n| --- | --- |\n| Incident ID | `INC-02` |\n| Incident Title | `Open Incident` |\n")
	writeTestFile(t, filepath.Join(open, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## Incident Overview\n\nStill open.\n")
	writeTestFile(t, filepath.Join(open, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(open, ".status"), `{"status":"open"}`)

	a := New(Config{
		TicketsDir:           tickets,
		PortfolioDir:         portfolio,
		PortfolioTemplateDir: repoPath("docs", "templates", "portfolio"),
	})
	a.ctf = testCTFBank(t)
	if warn := a.syncPortfolioLocked("INC-01: closed"); warn != "" {
		t.Fatalf("syncPortfolioLocked: %s", warn)
	}

	for _, rel := range []string{
		"reports/reports-write-up.md",
		"reports/inc-01-web-bruteforce/incident.md",
		"reports/inc-01-web-bruteforce/report.md",
		"reports/inc-01-web-bruteforce/query.spl",
		"reports/inc-01-web-bruteforce/.status",
		"reports/inc-01-web-bruteforce/screenshots/01.png",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing portfolio report file %s: %v", rel, err)
		}
	}
	for _, rel := range []string{
		"reports/inc-01-web-bruteforce/scratch.txt",
		"reports/inc-02-open/incident.md",
		"reports/inc-02-open/report.md",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("unexpected unpublished report file %s", rel)
		}
	}
	doc, err := os.ReadFile(filepath.Join(portfolio, "reports", "reports-write-up.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"## Incident report progress", "INC-01", "Web Brute Force", "closed", "2026-12-27",
		"### INC-01 — Web Brute Force", "**Incident overview**", "Many failed logins.",
		"**Indicators of Compromise (IOCs)**", "- Source IP: 10.0.0.5",
		"[Report](inc-01-web-bruteforce/report.md)",
		"inc-01-web-bruteforce/screenshots/01.png",
	} {
		if !strings.Contains(string(doc), want) {
			t.Errorf("reports write-up missing %q", want)
		}
	}
	if strings.Contains(string(doc), "INC-02") || strings.Contains(string(doc), "Open Incident") {
		t.Error("reports write-up contains open report")
	}
	indexHTML, err := os.ReadFile(filepath.Join(portfolio, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(indexHTML), `"reports":`) || !strings.Contains(string(indexHTML), "inc-01-web-bruteforce/report.md") {
		t.Error("portfolio index did not embed standalone reports content")
	}
	if !strings.Contains(string(indexHTML), `data-track="reports"`) {
		t.Error("portfolio index missing reports tab")
	}

	// Removing a local screenshot prunes it from the published report.
	if err := os.Remove(filepath.Join(closed, "screenshots", "01.png")); err != nil {
		t.Fatal(err)
	}
	if warn := a.syncPortfolioLocked("INC-01: remove screenshot"); warn != "" {
		t.Fatalf("second sync: %s", warn)
	}
	if _, err := os.Stat(filepath.Join(portfolio, "reports", "inc-01-web-bruteforce", "screenshots", "01.png")); !os.IsNotExist(err) {
		t.Error("deleted report screenshot was not pruned from portfolio")
	}

	// A fresh workspace restores published standalone reports from the portfolio.
	freshTickets := filepath.Join(root, "fresh-tickets")
	fresh := New(Config{TicketsDir: freshTickets, PortfolioDir: portfolio})
	if err := fresh.hydrateTicketsFromPortfolio(); err != nil {
		t.Fatalf("hydrateTicketsFromPortfolio: %v", err)
	}
	for _, rel := range []string{
		"reports/inc-01-web-bruteforce/incident.md",
		"reports/inc-01-web-bruteforce/report.md",
		"reports/inc-01-web-bruteforce/.status",
	} {
		if _, err := os.Stat(filepath.Join(freshTickets, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing hydrated report file %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(freshTickets, "reports", "inc-02-open")); !os.IsNotExist(err) {
		t.Error("open report should not hydrate from portfolio")
	}
}

func TestGitCommitTicketStandaloneReportSyncsPortfolioOnly(t *testing.T) {
	root := t.TempDir()
	working := filepath.Join(root, "workspace")
	portfolio := filepath.Join(root, "writeups")
	workingRemote := filepath.Join(root, "working-remote.git")
	portfolioRemote := filepath.Join(root, "portfolio-remote.git")
	for _, repo := range []struct{ dir, remote string }{{working, workingRemote}, {portfolio, portfolioRemote}} {
		if err := os.MkdirAll(repo.dir, 0o755); err != nil {
			t.Fatal(err)
		}
		gitCmd(t, root, "init", "--bare", "-b", "main", repo.remote)
		gitCmd(t, repo.dir, "init", "-b", "main")
		gitCmd(t, repo.dir, "remote", "add", "origin", repo.remote)
		writeTestFile(t, filepath.Join(repo.dir, "README.md"), "init\n")
		gitCmd(t, repo.dir, "add", "README.md")
		gitCmd(t, repo.dir, "commit", "-m", "init")
	}
	reportDir := filepath.Join(working, "tickets", "reports", "inc-01-bruteforce")
	writeTestFile(t, filepath.Join(reportDir, "incident.md"), "| Incident ID | `INC-01` |\n| Incident Title | `Brute Force` |\n")
	writeTestFile(t, filepath.Join(reportDir, "report.md"), "# PART 2: INVESTIGATION REPORT\n\n## Incident Overview\n\nMany failed logins.\n")
	writeTestFile(t, filepath.Join(reportDir, "screenshots", "01.png"), "png")
	writeTestFile(t, filepath.Join(reportDir, ".status"), `{"status":"closed","submitted":"2026-12-27"}`)

	before, err := exec.Command("git", "-C", working, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	a := New(Config{
		TicketsDir:           filepath.Join(working, "tickets"),
		TicketsRepo:          working,
		PortfolioDir:         portfolio,
		PortfolioTemplateDir: repoPath("docs", "templates", "portfolio"),
	})
	a.ctf = testCTFBank(t)
	if warn := a.gitCommitTicket(reportDir, "INC-01: closed"); warn != "" {
		t.Fatalf("gitCommitTicket: %s", warn)
	}
	after, err := exec.Command("git", "-C", working, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Errorf("workspace HEAD changed for standalone report action: %q -> %q", before, after)
	}
	treeOut, err := exec.Command("git", "-C", working, "ls-tree", "-r", "--name-only", "HEAD").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(treeOut), "tickets/reports") {
		t.Errorf("workspace repo tracked standalone report data:\n%s", treeOut)
	}
	for _, rel := range []string{
		"reports/inc-01-bruteforce/incident.md",
		"reports/inc-01-bruteforce/report.md",
		"reports/inc-01-bruteforce/.status",
		"reports/inc-01-bruteforce/screenshots/01.png",
	} {
		if _, err := os.Stat(filepath.Join(portfolio, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s in portfolio: %v", rel, err)
		}
	}
	logOut, err := exec.Command("git", "-C", portfolioRemote, "log", "--oneline", "main").CombinedOutput()
	if err != nil || !strings.Contains(string(logOut), "INC-01: closed") {
		t.Errorf("portfolio remote log = %q, err = %v", logOut, err)
	}
}
