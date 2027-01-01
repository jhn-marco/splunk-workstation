function updateCounts() {
  const rows = mode === 'reports' ? reports : tickets;
  $('count-all').textContent = rows.length;
  $('count-open').textContent = rows.filter(t => (t.status || 'open') === 'open').length;
  $('count-closed').textContent = rows.filter(t => t.status === 'closed').length;
}
function filteredTickets() {
  const q = $('search').value.trim().toLowerCase();
  return sortTicketRows(tickets
    .filter(t => activeTab === 'all' ? true : activeTab === 'open' ? (t.status || 'open') === 'open' : t.status === activeTab)
    .filter(t => !q || [t.id, t.title, t.level, t.category].join(' ').toLowerCase().includes(q)));
}
function showEmpty() {
  $('emptyState').style.display = 'flex';
  $('workspace').style.display = 'none';
  $('ctfBar').style.display = 'none';
  $('breadcrumb').textContent = mode === 'ctf' ? 'Capture the Flag' : mode === 'reports' ? 'Reports' : 'Assignments';
  $('pageTitle').textContent = mode === 'ctf' ? 'BOTSv3 CTF' : mode === 'reports' ? 'No report selected' : 'No assignment selected';
  $('statusPill').style.display = 'none';
  $('submitBtn').style.display = 'none';
  $('reopenBtn').style.display = 'none';
  $('copyBtn').style.display = 'none';
  $('downloadBtn').style.display = 'none';
  $('deleteBtn').style.display = 'none';
  if (mode === 'ctf') {
    $('emptyCard').innerHTML = `<h2>BOTSv3 Capture the Flag</h2>
      <p>Select a question from the sidebar and enter the exact flag below it. A report is optional — use Add report to document your SPL query or technique for bonus points below the answer. Hints are free and revealed one at a time.</p>`;
  } else if (mode === 'reports') {
    $('emptyCard').innerHTML = `<h2>No incident report selected</h2>
      <p>Create a standalone incident report that is not tied to an assignment ticket or CTF question. Reports reuse the block editor, screenshots, markdown rendering, and export flow.</p>
      <div class="empty-steps">
        <div class="empty-step"><span class="step-num">1</span><span>Click <strong>New report</strong> and enter an Incident ID and title.</span></div>
        <div class="empty-step"><span class="step-num">2</span><span>Add incident sections such as Overview, Detection &amp; Query Analysis, IOCs, and Containment &amp; Remediation.</span></div>
        <div class="empty-step"><span class="step-num">3</span><span>Close the report when it is ready to publish to the portfolio.</span></div>
      </div>`;
  } else {
    $('emptyCard').innerHTML = `<h2>No assignment selected</h2>
      <p>Import an assignment brief (Part 1) to create a local ticket. The app creates a separate report template (Part 2) automatically.</p>
      <div class="empty-steps">
        <div class="empty-step"><span class="step-num">1</span><span>Import assignment Part 1 markdown.</span></div>
        <div class="empty-step"><span class="step-num">2</span><span>Add report sections and document your investigation.</span></div>
        <div class="empty-step"><span class="step-num">3</span><span>Submit when the report and evidence are ready.</span></div>
      </div>`;
  }
  setSaveState('Ready', '');
  clearBanner();
}

async function closeTicket() {
  await flushSave();
  currentKey = null;
  currentTicket = null;
  locked = false;
  showEmpty();
  renderList();
}
async function openTicket(key) {
  await flushSave();
  let ticket;
  try {
    ticket = await api('/api/ticket?key=' + encodeURIComponent(key));
  } catch (e) {
    showError(e.message);
    return;
  }

  currentKey = key;
  currentTicket = ticket;
  locked = ticket.status?.status === 'closed';
  expandLevelForKey(key);
  clearBanner();

  $('emptyState').style.display = 'none';
  $('workspace').style.display = '';
  $('ctfBar').style.display = 'none';
  applyCTFReportVisibility();
  const isReport = key.startsWith('reports/');
  $('briefTitle').textContent = isReport ? 'Incident metadata' : 'Assignment brief';
  $('briefSub').textContent = isReport ? 'Standalone incident metadata.' : 'Source assignment and investigation instructions.';
  $('reportTitle').textContent = isReport ? 'Incident report' : 'Investigation report';
  $('reportSub').textContent = isReport
    ? 'Document your incident findings. Changes are saved automatically.'
    : 'Document your findings. Changes are saved automatically.';

  const rawMeta = ticket.meta || {};
  const meta = {
    id: rawMeta.id || rawMeta.ID || '',
    title: rawMeta.title || rawMeta.Title || (isReport ? 'Untitled incident report' : 'Untitled assignment'),
    level: rawMeta.level || rawMeta.Level || '',
    category: rawMeta.category || rawMeta.Category || '',
    query: rawMeta.query || rawMeta.Query || ''
  };
  const status = ticket.status || { status: 'open' };
  $('breadcrumb').textContent = isReport
    ? 'Reports'
    : [meta.level || 'Assignments', meta.category || null].filter(Boolean).join(' / ');
  $('pageTitle').textContent = (meta.id ? meta.id + ' · ' : '') + meta.title;
  $('statusPill').style.display = 'inline-flex';
  $('statusPill').className = 'status-pill ' + (status.status || 'open');
  $('statusPill').textContent = statusLabel(status.status || 'open');

  renderMeta(meta, status);
  $('assignmentDoc').innerHTML = md(ticket.part1 || '');
  renderReport(ticket);
  clearGitWarning();
  snapshotShotNames();

  $('submitBtn').style.display = locked ? 'none' : 'inline-flex';
  $('reopenBtn').style.display = locked ? 'inline-flex' : 'none';
  $('copyBtn').style.display = 'inline-flex';
  $('downloadBtn').style.display = 'inline-flex';
  $('deleteBtn').style.display = 'inline-flex';

  $('footerNote').textContent = locked
    ? `Closed${status.submitted ? ` on ${fmtDateTime(status.submitted)}` : ''}. Reopen to make changes.`
    : isReport
      ? 'Required to close the report: report content and at least one screenshot.'
      : 'Required for submission: report content and at least one screenshot.';
  $('submitBtn').textContent = isReport ? 'Close report' : 'Submit';

  setSaveState(locked ? 'Locked' : 'Ready', '');
  renderList();
}
function scheduleSave() {
  if (mode === 'ctf' && ctfCurrent) updateCTFBarNote();
  if (locked || !currentKey) return;
  setSaveState('Unsaved changes…', 'saving');
  clearTimeout(saveTimer);
  saveTimer = setTimeout(flushSave, 700);
}
async function flushSave() {
  if (!saveTimer) return false;
  clearTimeout(saveTimer);
  saveTimer = null;
  return saveNow();
}
// Wait for an in-flight save, then save pending changes. Returns true when the
// report on disk matches the form.
async function saveBeforeSubmit() {
  while (saving) await new Promise(r => setTimeout(r, 25));
  if (!saveTimer) return true;
  return saveNow();
}
async function saveNow() {
  if (!currentKey || locked) return false;
  if (saving) { queuedSave = true; return false; }
  saving = true;
  setSaveState('Saving…', 'saving');
  try {
    const result = await api('/api/save?key=' + encodeURIComponent(currentKey), {
      method: 'POST',
      body: JSON.stringify(collectData())
    });
    if (result.status && currentTicket?.status) {
      currentTicket.status.status = result.status;
      $('statusPill').className = 'status-pill ' + result.status;
      $('statusPill').textContent = statusLabel(result.status);
    }
    const t = new Date();
    setSaveState('Saved ' + t.toLocaleTimeString([], { hour:'2-digit', minute:'2-digit' }), 'saved');
    clearBanner();
    if (result.git_warning) showGitWarning(result.git_warning); else clearGitWarning();
    saving = false;
    if (queuedSave) { queuedSave = false; return saveNow(); }
    Promise.all([api('/api/tickets'), api('/api/reports')]).then(([ticketList, reportList]) => {
      tickets = ticketList;
      reports = reportList;
      renderList();
    }).catch(() => {});
    return true;
  } catch (e) {
    saving = false;
    setSaveState('Save failed', 'error');
    showError(e.message || 'Could not save changes.');
    return false;
  }
}
async function submitTicket() {
  if (!currentKey || locked) return;
  const missing = validateForSubmit();
  if (missing.length) {
    showError('Cannot submit yet. Missing: ' + missingLabels(missing).join(', ') + '.');
    let first = null;
    if (missing[0] === 'evid') {
      first = [...document.querySelectorAll('textarea[data-evidence-index]')].find(el => !hasScreenshot(el.value))
        || document.getElementById('addBlockType');
    } else {
      first = document.querySelector('#reportForm textarea:not([disabled])') || document.getElementById('addBlockType');
    }
    if (first) {
      first.focus();
      first.scrollIntoView({ behavior:'smooth', block:'center' });
    }
    return;
  }
  const isReport = currentKey.startsWith('reports/');
  const ok = await confirmDialog({
    title: isReport ? 'Close this incident report?' : 'Submit this assignment?',
    message: isReport
      ? 'Closing locks the report and publishes it to the portfolio and generated write-up. You can reopen it later if changes are needed.'
      : 'Submitting locks the report for review. You can reopen it later if changes are needed.',
    okText: isReport ? 'Close report' : 'Submit'
  });
  if (!ok) return;
  setButtonLoading($('submitBtn'), true, 'Submitting…');
  try {
    if (!(await saveBeforeSubmit())) {
      showError('Cannot submit: the report did not save. Try again.');
      return;
    }
    await setStatus('closed');
  } finally {
    setButtonLoading($('submitBtn'), false);
  }
}

async function reopenTicket() {
  if (!currentKey || !locked) return;
  const isReport = currentKey.startsWith('reports/');
  const ok = await confirmDialog({
    title: isReport ? 'Reopen this incident report?' : 'Reopen this assignment?',
    message: 'Reopening makes the report editable again and clears the closed date.',
    okText: 'Reopen',
    danger: true
  });
  if (!ok) return;
  setButtonLoading($('reopenBtn'), true, 'Reopening…');
  try {
    await setStatus('open');
  } finally {
    setButtonLoading($('reopenBtn'), false);
  }
}

async function setStatus(status) {
  await flushSave();
  try {
    const result = await api('/api/status?key=' + encodeURIComponent(currentKey), {
      method: 'POST',
      body: JSON.stringify({ status })
    });
    if (result && result.git_warning) showGitWarning(result.git_warning); else clearGitWarning();
    const isReport = currentKey.startsWith('reports/');
    toast(status === 'closed' ? (isReport ? 'Report closed.' : 'Assignment closed.') : (isReport ? 'Report reopened.' : 'Assignment reopened.'), 'ok');
    activeTab = status === 'closed' ? 'closed' : 'open';
    setTab(activeTab);
    await refresh(currentKey);
    if (result && result.git_warning) showGitWarning(result.git_warning);
  } catch (e) {
    showError(e.message || 'Could not update status.');
  }
}
function saveBlob(name, content, type='text/markdown;charset=utf-8') {
  const blob = new Blob([content || ''], { type });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url; a.download = name || 'download.md';
  document.body.appendChild(a); a.click(); a.remove();
  URL.revokeObjectURL(url);
}

function exportChoice(action='download') {
  return new Promise(resolve => {
    const modal = $('downloadModal');
    const cancel = $('downloadCancelBtn');
    const ticketBtn = $('downloadTicketBtn');
    const reportBtn = $('downloadReportBtn');
    const isReport = String(currentKey || '').startsWith('reports/');
    $('downloadModalTitle').textContent = action === 'copy' ? 'Copy markdown' : 'Download';
    $('downloadModalMsg').textContent = action === 'copy' ? 'Choose what to copy to the clipboard.' : 'Choose what to download.';
    $('downloadTicketLabel').textContent = isReport ? 'Incident report (metadata + report)' : 'Ticket (assignment + report)';
    $('downloadTicketDesc').textContent = isReport
      ? 'Full markdown including the incident ID, title, and report.'
      : 'Full markdown including the assignment brief.';
    $('downloadReportLabel').textContent = isReport ? 'Report only' : 'Report only';
    $('downloadReportDesc').textContent = isReport
      ? 'Only the investigation report blocks.'
      : 'Only the investigation report (Part 2).';
    modal.classList.add('show');
    modal.setAttribute('aria-hidden', 'false');
    const cleanup = (value) => {
      modal.classList.remove('show');
      modal.setAttribute('aria-hidden', 'true');
      cancel.onclick = null;
      ticketBtn.onclick = null;
      reportBtn.onclick = null;
      modal.onclick = null;
      document.removeEventListener('keydown', onKey);
      $('downloadModalTitle').textContent = 'Download';
      $('downloadModalMsg').textContent = 'Choose what to download.';
      resolve(value);
    };
    const onKey = (e) => { if (e.key === 'Escape') cleanup(null); };
    cancel.onclick = () => cleanup(null);
    ticketBtn.onclick = () => cleanup('ticket');
    reportBtn.onclick = () => cleanup('report');
    modal.onclick = (e) => { if (e.target === modal) cleanup(null); };
    document.addEventListener('keydown', onKey);
    setTimeout(() => ticketBtn.focus(), 0);
  });
}

async function copyReport() {
  if (!currentKey) return;
  const kind = await exportChoice('copy');
  if (!kind) return;
  try {
    const r = await api('/api/report?key=' + encodeURIComponent(currentKey) + '&kind=' + encodeURIComponent(kind));
    await navigator.clipboard.writeText(r.content || '');
    toast(kind === 'report' ? 'Report copied to clipboard.' : 'Ticket copied to clipboard.', 'ok');
  } catch (e) {
    showError('Could not copy: ' + (e.message || 'unknown error'));
  }
}

async function downloadReport() {
  if (!currentKey) return;
  const kind = await exportChoice('download');
  if (!kind) return;
  try {
    const r = await api('/api/report?key=' + encodeURIComponent(currentKey) + '&kind=' + encodeURIComponent(kind));
    saveBlob(r.name || (kind === 'report' ? 'report.md' : 'ticket.md'), r.content || '');
    toast(kind === 'report' ? 'Report downloaded.' : 'Ticket downloaded.', 'ok');
  } catch (e) {
    showError('Could not download: ' + (e.message || 'unknown error'));
  }
}
async function deleteTicket() {
  if (!currentKey || !currentTicket) return;
  const isReport = currentKey.startsWith('reports/');
  const rawMeta = currentTicket.meta || {};
  const title = (rawMeta.id || rawMeta.ID || (isReport ? 'Report' : 'Assignment')) + ' — ' + (rawMeta.title || rawMeta.Title || (isReport ? 'Untitled incident report' : 'Untitled assignment'));
  const ok = await confirmDialog({
    title: isReport ? 'Delete this incident report?' : 'Delete this ticket?',
    message: `This will permanently delete "${title}" and its local files (report and screenshots). This cannot be undone.`,
    okText: isReport ? 'Delete report' : 'Delete ticket',
    danger: true
  });
  if (!ok) return;
  setButtonLoading($('deleteBtn'), true, 'Deleting…');
  try {
    clearTimeout(saveTimer);
    saveTimer = null;
    const result = await api('/api/delete?key=' + encodeURIComponent(currentKey), { method: 'POST', body: '{}' });
    toast(isReport ? 'Report deleted.' : 'Ticket deleted.', 'ok');
    currentKey = null;
    currentTicket = null;
    await refresh();
    showEmpty();
    if (result && result.git_warning) showGitWarning(result.git_warning); else clearGitWarning();
  } catch (e) {
    showError(e.message || 'Could not delete ticket.');
  } finally {
    setButtonLoading($('deleteBtn'), false);
  }
}
