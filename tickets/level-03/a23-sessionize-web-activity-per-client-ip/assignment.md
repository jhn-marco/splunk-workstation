# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A23` |
| Assignment Title | Sessionize Web Activity per Client IP |
| Level | `3 - Intermediate SPL` |
| Category | Sequence Analysis / Web Operations |
| Query File | `A23_sessionize_web_activity.spl` |

### 1. Overview

The web team measures engagement in **sessions**, not requests. The logs contain only individual requests, so sessions must be derived. Your objective is to reconstruct sessions per client IP, using an **inactivity timeout of 30 minutes**: a request starts a new session when more than 1,800 seconds have elapsed since the same IP's previous request.

### 2. Task

For all web access events, derive a session boundary per client IP, then return the **top 5 client IPs by number of sessions** with:

| Column | Definition |
|---|---|
| Client IP | `clientip` |
| Requests | Total requests from the IP |
| Sessions | Number of sessions derived with the 30-minute timeout |
| Requests per session | Requests divided by sessions, rounded to 2 decimals |

Sort by sessions, descending.

### 3. Validation

1. Report total requests and total sessions across **all** IPs, before the top 5 limit. State the number of IPs.
2. Verify the session count by a second method (for example, count distinct IP and session identifier pairs against the sum of session-start flags). State both numbers.
3. **Ordering test:** run the derivation without ordering the events oldest-first, and report the total session count. Explain the difference and why.
4. State the effect of the default `sort` row limit on this dataset, and how you avoided it. Mark what you did not verify in your instance.
5. Explain what a boundary condition is, and how you treat the **first** event of each IP (which has no previous event).

### 4. Hint

Splunk returns events newest first, but sequence calculations need chronological order. A running calculation can carry the previous event's timestamp to the current event, per group, which gives you the gap. A gap above the timeout marks a session start. A running sum of session-start flags then gives each event its session number within the IP. Handle the first event explicitly, because it has no gap.

### 5. Requirements

**Scope**

- **Allowed:** `sort`, `streamstats` (with `current`, `last`, `sum`, `by`), `eval`, `stats` (with `count`, `dc`, `sum`), `where`, `head`, `table`.
- **Not allowed yet:** `transaction`, `eventstats`, `join`, `append`, lookups, and any other command not listed. (`transaction` can sessionize, but this assignment practices the underlying logic.)

**Search requirements**

- Scope: tutorial index and access sourcetype.
- Time range: **All time**.
- Timeout fixed at 1,800 seconds. No hard-coded IPs or counts.
- Save the search in the `.spl` file with a comment above it (comment syntax from A13). The ordering test does not need to be saved.
