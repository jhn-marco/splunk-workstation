# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A24` |
| Assignment Title | Correlate Multi-Server Login Failures with Web Server Errors |
| Level | `3 - Intermediate SPL` |
| Category | Multivalue Fields / Cross-Source Correlation |
| Query File | `A24_multiserver_probing_web_errors.spl` |

### 1. Overview

The SOC wants to prioritize source IPs that (1) failed SSH logins on **all three** web servers, and (2) also triggered at least one **5xx** response on the web tier. Each IP's servers and status codes are naturally **multivalue** data. Your objective is a single-search correlation that evaluates both conditions per IP.

### 2. Task

Return the **top 10 source IPs by failed SSH attempts** that satisfy both conditions, with these columns:

| Column | Definition |
|---|---|
| Source IP | `clientip` |
| Failed attempts | SSH failures for the IP |
| SSH servers | Distinct web servers targeted by SSH, shown as a comma-separated list |
| Web statuses | Distinct HTTP status codes the IP received, shown as a comma-separated list |
| 5xx statuses | Number of distinct 5xx codes the IP received |

### 3. Validation

1. Report the funnel: total IPs, IPs that targeted all three servers, and IPs that also received at least one 5xx.
2. Reconcile failed attempts: total across all IPs against the failed-password baseline. State both numbers.
3. State why `mvcount` is the right test for "all three servers", and what could go wrong if the SSH and web host values were pooled into one multivalue field.
4. Identify any IP excluded by condition (1) or by a missing source, and state what that means for coverage.
5. Explain what happens to a multivalue field when it is passed to `table` or `where` without handling, and how you avoided problems.

### 4. Hint

Read both sourcetypes in one search, then derive separate fields for each source before aggregating. Keep SSH servers and web statuses in **separate** multivalue fields. Evaluate conditions on the multivalue results after aggregation, using multivalue functions: count the values, filter them by pattern, and join them into readable text for display. Normalize the IP field name across both sources first.

### 5. Requirements

**Scope**

- **Allowed:** `rex`, `eval` (including `if`, `mvcount`, `mvfilter`, `match`, `mvjoin`, `isnotnull`), `stats` (including `count`, `sum`, `values`, `dc`), `where`, `sort`, `head`, `table`.
- **Not allowed yet:** `join`, `append`, `eventstats`, `streamstats`, `mvexpand`, lookups, and any other command not listed.

**Search requirements**

- Scope: tutorial index; authentication sourcetype with the three web hosts and a case-insensitive failed-password match; access sourcetype for web events.
- Time range: **All time**.
- No hard-coded IPs or counts.
- Save the search in the `.spl` file with a comment above it (comment syntax from A13).
