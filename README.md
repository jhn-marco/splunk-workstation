# splunk-workspace

A local, zero-dependency Go + JavaScript workspace for writing Splunk investigation reports, standalone incident reports, and practicing BOTSv3 Capture the Flag challenges, plus the Splunk lab environment that backs it. Tickets, incident reports, and CTF progress are stored as plain markdown/JSON files and automatically committed and pushed to Git.

## Write-ups & public portfolio

The generated local write-ups are here:

- [Assignment Write-up](docs/WRITEUP.md) — assignment progress, SPL deep dives, and evidence.
- [Reports Write-up](docs/REPORTS_WRITEUP.md) — standalone incident reports, detection analysis, IOCs, containment, and evidence.
- [CTF Write-up](docs/CTF_WRITEUP.md) — BOTSv3 scoreboard, solved-question notes, and hints revealed.

Inside the app, open **Portfolio write-ups** in the sidebar to read, copy, or download any of the three documents. Click any screenshot in the viewer to open a larger preview (or open it in a new tab).

A public storage copy lives in the sibling repo `../writeups` (`git@github.com:jhn-marco/splunk-investigation-writeups.git`), arranged for GitHub browsing and GitHub Pages:

```text
writeups/
├── index.html                          # web-based viewer (three tabs, TOC, section filter)
├── README.md
├── splunktutorial/
│   ├── tutorial-write-up.md            # link-rewritten assignment write-up
│   ├── assignments/                    # level-01..05 briefs, reports, SPL, screenshots
│   └── tutorialdata.zip                # synthetic Buttercup Games logs
├── reports/
│   ├── reports-write-up.md             # link-rewritten standalone incident reports write-up
│   └── inc-01-.../                     # incident.md, report.md, SPL, screenshots
└── splunkbotsv3/
    ├── botsv3-write-up.md              # link-rewritten CTF write-up
    ├── ctf/                            # CTF reports, SPL, screenshots
    └── questions.csv                   # prompts only (no answers or hints)
```

Every auto-commit action in this app (import, new report, submit/close, save, screenshot, CTF hint/flag/reset) also syncs and pushes that portfolio repo. Failures there surface as a `git_warning` without blocking the action. Enable GitHub Pages on `main` / root of `writeups` to serve `index.html`.

## Layout

```text
cmd/ticketing/        application entrypoint
cmd/writeup/          one-off write-up regeneration CLI
cmd/syncportfolio/    one-off portfolio mirror/push CLI
internal/app/         ticket/CTF file storage, reports, write-ups, Git + portfolio sync
internal/server/      HTTP API, embedded asset serving, localhost/CSRF guard
web/                  embedded single-page UI (index.html + assets/)
docs/                 generated write-ups, templates, architecture notes
ctf/                  BOTSv3 CTF question, answer, and hint CSVs (default bank)
data/                 example assignment brief markdown
tickets/              investigation tickets (level-01..05), standalone reports (reports/), and CTF progress (ctf/)
lab/                  Splunk lab apps (BOTSv3) and tutorialdata.zip
```

## Running

Requires Go 1.22+ and an existing `tickets/` folder (included in this repo):

```bash
go run ./cmd/ticketing
```

Then open `http://127.0.0.1:8080`. Environment variables:

- `TICKETS_DIR` — tickets root (default `tickets`)
- `HOST` — listen address (default `127.0.0.1`; Docker uses `0.0.0.0`)
- `CTF_CONTENT_DIR` — folder with `ctf_questions.csv`, `ctf_answers.csv`, `ctf_hints.csv`
- `PORT` — listen port (default `8080`)
- `PORTFOLIO_DIR` — public portfolio repo (default `../writeups`, created automatically at startup if missing); disable with `PORTFOLIO_AUTO_SYNC=0`
- `PORTFOLIO_TEMPLATES`, `TUTORIAL_DATA`, `CTF_QUESTIONS_CSV` — override portfolio viewer/README template dir, `tutorialdata.zip`, and `ctf_questions.csv` sources (`tutorialdata.zip` defaults to `lab/tutorialdata.zip`; `SPLUNK_DOCKER_LAB_DIR` is still supported)

The app loads CTF content from `CTF_CONTENT_DIR` if set, otherwise `ctf/` (BOTSv3 question/answer/hint CSVs) or legacy `botsv3content/`.

### Docker

```bash
docker compose up --build
```

This starts both services: the ticketing app at `http://127.0.0.1:8080` and the Splunk lab (BOTSv3) at `http://127.0.0.1:8000` (`Splunk_PASSWORD=changeme`). The ticketing container mounts `./tickets` at `/app/tickets`, the repo `.git` at `/app/.git`, your `~/.gitconfig` for commit identity, and the sibling `../writeups` at `/writeups`. The image includes Git and SSH for portfolio commits and pushes, `lab/tutorialdata.zip` for the portfolio dataset, and the `ctf/` CSV bank at `/app/ctf`. The Splunk service mounts `./lab/apps/botsv3` read-only and can take several minutes to become healthy. To build and run just the ticketing app without Compose:

```bash
docker build -t splunk-ticketing .
docker run --rm -p 127.0.0.1:8080:8080 \
  -e GIT_DISCOVERY_ACROSS_FILESYSTEM=1 \
  -v "$PWD/tickets:/app/tickets" \
  -v "$PWD/.git:/app/.git" \
  -v "$HOME/.gitconfig:/home/app/.gitconfig:ro" \
  -v "$PWD/../writeups:/writeups" \
  splunk-ticketing
```

## Tickets

The workspace repo tracks only each assignment ticket's `assignment.md` (the imported assignment brief, Part 1). All other ticket data — `report.md` (investigation report, Part 2), `*.spl` (saved query), `screenshots/` (evidence images), `.status`, `.ctf`, and standalone report folders under `tickets/reports/` — is stored in the sibling `../writeups` repo. On startup the app restores missing or older ticket data from `../writeups`, and `syncportfolio` mirrors changes back there.

Legacy combined `report.md` files (Part 1 + Part 2 in one file) are still supported for backward compatibility. The app will not create the tickets folder automatically.

## Standalone incident reports

Use the **Assignments / Reports / Capture the Flag** switch in the sidebar and choose **Reports**. Click **New report**, enter an Incident ID and title, and the app creates `tickets/reports/<slug>/` with:

- `incident.md` — Incident ID and title metadata (the standalone equivalent of an assignment brief).
- `report.md` — the block editor report, starting empty.
- `.status` — open/closed state and closed date.
- optional `.spl` files and `screenshots/` evidence.

Standalone reports are not tied to an assignment brief or CTF question. They reuse the same report block editor, screenshot upload/paste/drop, markdown rendering, auto-save, copy/download export, and git/portfolio flow. Use the incident presets **Incident Header**, **Incident Overview**, **Detection & Query Analysis**, **Indicators of Compromise (IOCs)**, and **Containment & Remediation**, or add custom markdown sections.

## Capture the Flag (BOTSv3)

Use the **Assignments / Reports / Capture the Flag** switch in the sidebar to enter CTF mode. The server loads the question bank at startup; answers and hints are never sent to the browser before reveal.

- Each question is stored under `tickets/ctf/qNNN/` (`.ctf`, `.status`, and optionally `report.md`, `.spl`, `screenshots/`) and auto-commits and pushes to the `writeups` repo on every save, including unsolved questions. No empty `report.md` is created or pushed unless you add a report.
- Flags are matched exactly (case-sensitive) against `ctf_answers.csv`. The report is optional: submitting a correct flag alone awards the base points, regardless of hints revealed.
- Hints are free, revealed one at a time in order, and never deduct points or require an earned balance. The sidebar and write-up scoreboard show **Solved points** and hints revealed, and the sidebar filters questions by **All / Unsolved / Solved**.
- To earn the 5-point technique bonus, write an SPL query or a description of the technique in the report before submitting the flag. Solving locks the report; Reset clears that question's progress.

## Auto-generated write-ups

Three portfolio write-ups are regenerated in the `../writeups` repo on every ticket action and committed with the change. Only closed assignments, closed standalone reports, and solved CTF questions appear in the write-up text; open assignments and reports are left out of both the write-ups and mirrored evidence, while all saved CTF evidence is mirrored to `splunkbotsv3/ctf/` immediately:

- `splunktutorial/tutorial-write-up.md` — assignment progress plus a deep dive for every assignment: SPL, query explanation, findings, verdict/limitations, recommendations, and all screenshots.
- `reports/reports-write-up.md` — standalone incident report progress plus a deep dive for every closed report: incident header, overview, detection/query analysis, IOCs, containment/remediation, custom sections, and all screenshots. Closed reports are mirrored to `reports/<slug>/`; open reports stay local.
- `splunkbotsv3/botsv3-write-up.md` — CTF scoreboard (solved points), solved notes, and hints revealed.

They are derived from current state (no answers/hint text). Edit framing in `docs/templates/` (`writeup-intro.md`, `writeup-outro.md`, `reports-writeup-intro.md`, `reports-writeup-outro.md`, `ctf-writeup-intro.md`, `ctf-writeup-outro.md`) and the public viewer templates in `docs/templates/portfolio/`; the generator only replaces the marked auto section. Manual regen: `go run ./cmd/writeup`.

## Security

`ctf/` contains the real BOTSv3 question bank: `ctf_answers.csv` contains flags and scenario answers, and `ctf_hints.csv` contains hints. Keep this repository private and do not publish `ctf/ctf_answers.csv` or `ctf/ctf_hints.csv`. The legacy `botsv3content/` folder remains excluded by `.gitignore`. Tests create temporary synthetic CTF fixtures.

## Tests

```bash
go test ./...
go vet ./...
```
