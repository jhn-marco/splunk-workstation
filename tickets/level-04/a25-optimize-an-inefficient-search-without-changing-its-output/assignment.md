# PART 1: ASSIGNMENT

## Assignment Information

| Field | Details |
|---|---|
| Assignment ID | `A25` |
| Assignment Title | Optimize an Inefficient Search Without Changing Its Output |
| Level | `4 - Advanced SPL` |
| Category | Search Optimization / Performance |
| Query File | `A25_optimized_search.spl` |

### 1. Overview

A scheduled report built by a former colleague runs slowly and loads the search head. It reports server-side errors per web server and status code. Your objective is to reduce its cost **without changing its output**, and to justify every change with evidence.

### 2. Baseline search

```spl
index=tutorial
| search sourcetype="access_combined_wcookie"
| eval status_class=substr(status,1,1)
| table _time, host, clientip, uri_path, status, status_class, bytes
| search status_class="5"
| stats count BY host, status
| sort - count
```

### 3. Task

1. Run the baseline with **All time**. Record, from the Job Inspector: events scanned, events returned by the base search, and run duration. Save the result table.
2. Rewrite the search so that it returns the **same rows and columns**, with less work.
3. Run your version and record the same three metrics.

### 4. Validation

1. Prove the outputs are identical: same row count, same values, same order. State how you compared them.
2. For each change you made, state the principle (for example: filter early, restrict fields, avoid unnecessary commands) and classify it as **meaningful** or **cosmetic** for this dataset. Justify with your recorded metrics.
3. Report the difference in events scanned and events returned. If run duration differs little, explain why this dataset hides the effect, and what would change on a production index.
4. Identify one baseline line that you removed entirely, and one you moved. Explain the risk of each change.
5. State which optimizations you chose **not** to make, and why. Mark any behaviour you did not verify in your instance.

### 5. Hint

Splunk is cheapest when it discards events **at retrieval**, using index, sourcetype, host, time and indexed terms in the base search. Every command after the first pipe works on events already retrieved. Ask of each line: could this be expressed in the base search, is its output used later, and does a later command need the fields it keeps or drops? Compare metrics, not impressions. Note that a field filter on a search-time field may not reduce events scanned.

### 6. Requirements

**Scope**

- **Allowed:** any command, provided the final output is identical to the baseline.
- **Constraint:** no changes to the output columns, row count, values or ordering.

**Search requirements**

- Time range: **All time** for both runs.
- Do not hard-code results.
- Save the optimized search in the `.spl` file with a comment above it (comment syntax from A13). Record the metrics for both runs as comments or in your notes.
