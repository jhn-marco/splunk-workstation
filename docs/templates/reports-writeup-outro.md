## Engineering notes

Standalone reports live beside assignment tickets in the same workspace and share the same report model:

- **Independent storage.** Each report is a directory under `tickets/reports/<slug>/` containing `incident.md` (Incident ID and Title metadata), `report.md` (the block-based report), optional `.spl` files, `.status`, and `screenshots/`. No `assignment.md` or CTF state is required.
- **Shared report editor.** The incident presets use the same round-trippable markdown blocks as assignment reports, including pasted/dropped screenshots in Detection & Query Analysis and generic markdown sections.
- **Portfolio publishing.** Closed incident reports are mirrored into the public `reports/` folder of the writeups repo and summarized in `reports/reports-write-up.md`; open reports stay local until closed.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the component diagram and request flow.

## Run locally

```bash
go run ./cmd/ticketing   # http://127.0.0.1:8080, switch to Reports
go test ./...            # integration tests
```
