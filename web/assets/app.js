async function setMode(m) {
  mode = m;
  try { localStorage.setItem('spl-ticketing.mode.v1', m); } catch (e) { /* keep in-memory only */ }
  document.querySelectorAll('[data-mode]').forEach(btn => btn.classList.toggle('active', btn.dataset.mode === m));
  $('assignTools').style.display = m === 'assignments' ? '' : 'none';
  $('reportsTools').style.display = m === 'reports' ? '' : 'none';
  $('searchTools').style.display = m === 'ctf' ? 'none' : '';
  $('assignFilter').style.display = m === 'ctf' ? 'none' : '';
  $('ctfScore').style.display = m === 'ctf' ? '' : 'none';
  $('ctfTools').style.display = m === 'ctf' ? '' : 'none';
  $('search').placeholder = m === 'ctf' ? 'Find question...' : m === 'reports' ? 'Find report...' : 'Find assignment...';
  $('search').setAttribute('aria-label', m === 'reports' ? 'Search reports' : 'Search assignments');
  $('search').value = '';
  currentKey = null;
  currentTicket = null;
  ctfCurrent = null;
  locked = false;
  clearGitWarning();
  showEmpty();
  applyCTFReportVisibility();
  if (m === 'ctf') await loadCTF();
  else renderList();
}
function renderReportsList() {
  updateCounts();
  const q = $('search').value.trim().toLowerCase();
  const rows = sortTicketRows(reports
    .filter(r => activeTab === 'all' ? true : activeTab === 'open' ? (r.status || 'open') === 'open' : r.status === activeTab)
    .filter(r => !q || [r.id, r.title].join(' ').toLowerCase().includes(q)));
  if (!rows.length) {
    const emptyText = reports.length
      ? ({ all:'No reports match this filter.', open:'No open reports.', closed:'No closed reports yet. Close a report to see it here.' }[activeTab] || 'No reports match this filter.')
      : 'No reports yet. Click New report to create a standalone incident report.';
    $('list').innerHTML = `<div class="empty-list">${emptyText}</div>`;
    return;
  }
  let html = '<div class="group-items">';
  rows.forEach(r => {
    const meta = [r.status === 'closed' ? `Closed${r.submitted ? ` · ${fmtDate(r.submitted)}` : ''}` : statusLabel(r.status || 'open')].filter(Boolean).join(' · ');
    html += `
      <button type="button" class="nav-item ${r.key === currentKey ? 'selected' : ''}" data-key="${esc(r.key)}" title="${esc((r.id || 'Report') + ' — ' + (r.title || 'Untitled report'))}">
        <div class="nav-main">
          <span class="nav-id">${esc(r.id || 'Report')}</span>
          <span class="nav-rail">${esc(r.id || 'R')}</span>
          <span class="nav-title" title="${esc(r.title || 'Untitled report')}">${esc(r.title || 'Untitled report')}</span>
          <span class="nav-meta">${esc(meta)}</span>
        </div>
      </button>`;
  });
  html += '</div>';
  $('list').innerHTML = html;
  $('list').querySelectorAll('[data-key]').forEach(btn => btn.addEventListener('click', async () => {
    const key = btn.dataset.key;
    if (key === currentKey) { await closeTicket(); return; }
    await openTicket(key);
  }));
}
function renderList() {
  if (mode === 'ctf') { renderCTFList(); return; }
  if (mode === 'reports') { renderReportsList(); return; }
  updateCounts();
  const rows = filteredTickets();
  if (!rows.length) {
    const emptyText = tickets.length
      ? ({ all:'No assignments match this filter.', open:'No open tickets. Import an assignment (Part 1) to start.', closed:'No closed tickets. Submit a ticket to see it here.' }[activeTab] || 'No assignments match this filter.')
      : 'No assignments yet. Import an assignment (Part 1) markdown file to begin.';
    $('list').innerHTML = `<div class="empty-list">${emptyText}</div>`;
    return;
  }
  const groups = [];
  const byLevel = new Map();
  rows.forEach(t => {
    const level = t.level || 'Uncategorized';
    if (!byLevel.has(level)) { const g = { level, items: [] }; byLevel.set(level, g); groups.push(g); }
    byLevel.get(level).items.push(t);
  });
  groups.sort((a, b) => String(a.level).localeCompare(String(b.level), undefined, { numeric: true, sensitivity: 'base' }));
  let html = '';
  groups.forEach(g => {
    const collapsed = collapsedLevels.has(g.level);
    const panelId = 'group-' + g.level.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
    html += `<div class="group">
      <button type="button" class="group-toggle" data-level-toggle="${esc(g.level)}" aria-expanded="${collapsed ? 'false' : 'true'}" aria-controls="${esc(panelId)}" title="${esc(g.level)}">
        <span class="group-chevron" aria-hidden="true">${collapsed ? '▸' : '▾'}</span>
        <span class="group-name">${esc(g.level)}</span>
        <span class="group-count">${g.items.length}</span>
      </button>
      <div class="group-items" id="${esc(panelId)}" ${collapsed ? 'hidden' : ''}>`;
    g.items.forEach(t => {
      const meta = [t.status === 'closed' ? `Closed${t.submitted ? ` · ${fmtDate(t.submitted)}` : ''}` : t.category].filter(Boolean).join(' · ');
      html += `
        <button type="button" class="nav-item ${t.key === currentKey ? 'selected' : ''}" data-key="${esc(t.key)}" title="${esc((t.id || 'Assignment') + ' — ' + (t.title || 'Untitled assignment'))}">
          <div class="nav-main">
            <span class="nav-id">${esc(t.id || 'Assignment')}</span>
            <span class="nav-rail">${esc(t.id || 'Assignment')}</span>
            <span class="nav-title" title="${esc(t.title || 'Untitled assignment')}">${esc(t.title || 'Untitled assignment')}</span>
            <span class="nav-meta">${esc(meta || statusLabel(t.status))}</span>
          </div>
        </button>`;
    });
    html += `</div></div>`;
  });
  $('list').innerHTML = html;
  $('list').querySelectorAll('[data-level-toggle]').forEach(btn => btn.addEventListener('click', () => {
    const level = btn.dataset.levelToggle;
    const collapsed = collapsedLevels.has(level);
    setLevelCollapsed(level, !collapsed);
    renderList();
  }));
  $('list').querySelectorAll('[data-key]').forEach(btn => btn.addEventListener('click', async () => {
    const key = btn.dataset.key;
    if (key === currentKey) { await closeTicket(); return; }
    if (mode === 'ctf') await openCTFQuestion(key.replace(/^ctf\/q/, ''));
    else await openTicket(key);
  }));
}
function setTab(tab) {
  activeTab = tab;
  document.querySelectorAll('[data-tab]').forEach(btn => btn.classList.toggle('active', btn.dataset.tab === tab));
  renderList();
}
async function refresh(selectKey) {
  const [ticketList, reportList] = await Promise.all([api('/api/tickets'), api('/api/reports')]);
  tickets = ticketList;
  reports = reportList;
  renderList();
  if (selectKey) await openTicket(selectKey);
  else if (currentKey) {
    const list = mode === 'reports' ? reports : tickets;
    const exists = list.find(t => t.key === currentKey);
    if (!exists) { currentKey = null; currentTicket = null; showEmpty(); }
    else renderList();
  }
}
$('sidebarToggle').addEventListener('click', () => {
  const collapsed = document.querySelector('.app').classList.toggle('sidebar-collapsed');
  const btn = $('sidebarToggle');
  btn.textContent = collapsed ? '›' : '‹';
  btn.setAttribute('aria-label', collapsed ? 'Expand sidebar' : 'Minimize sidebar');
  btn.setAttribute('aria-expanded', collapsed ? 'false' : 'true');
  btn.title = collapsed ? 'Expand sidebar' : 'Minimize sidebar';
});

function newReportDialog() {
  return new Promise(resolve => {
    const modal = $('newReportModal');
    const idInput = $('newReportId');
    const titleInput = $('newReportTitle');
    const errorEl = $('newReportError');
    const cancelBtn = $('newReportCancelBtn');
    const createBtn = $('newReportCreateBtn');
    idInput.value = '';
    titleInput.value = '';
    errorEl.textContent = '';
    modal.classList.add('show');
    modal.setAttribute('aria-hidden', 'false');
    const cleanup = (value) => {
      modal.classList.remove('show');
      modal.setAttribute('aria-hidden', 'true');
      cancelBtn.onclick = null;
      createBtn.onclick = null;
      modal.onclick = null;
      document.removeEventListener('keydown', onKey);
      resolve(value);
    };
    const submit = () => {
      const id = idInput.value.trim();
      const title = titleInput.value.trim();
      if (!id || !title) {
        errorEl.textContent = 'Enter both an incident ID and a title.';
        (!id ? idInput : titleInput).focus();
        return;
      }
      cleanup({ id, title });
    };
    const onKey = (e) => {
      if (e.key === 'Escape') cleanup(null);
      if (e.key === 'Enter' && (document.activeElement === idInput || document.activeElement === titleInput)) {
        e.preventDefault();
        submit();
      }
    };
    cancelBtn.onclick = () => cleanup(null);
    createBtn.onclick = submit;
    modal.onclick = (e) => { if (e.target === modal) cleanup(null); };
    document.addEventListener('keydown', onKey);
    setTimeout(() => idInput.focus(), 0);
  });
}

$('newReportBtn').addEventListener('click', async () => {
  const input = await newReportDialog();
  if (!input) return;
  setButtonLoading($('newReportBtn'), true, 'Creating…');
  try {
    const result = await api('/api/reports/create', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input)
    });
    await refresh();
    setTab('all');
    await openTicket(result.key);
    if (result.git_warning) showGitWarning(result.git_warning);
    toast(result.existed ? 'Report already existed; opened it.' : 'Report created.', 'ok');
  } catch (e) {
    showError(e.message || 'Could not create report.');
  } finally {
    setButtonLoading($('newReportBtn'), false);
  }
});

$('importBtn').addEventListener('click', () => $('file').click());
$('file').addEventListener('change', async (e) => {
  const file = e.target.files && e.target.files[0];
  e.target.value = '';
  if (!file) return;
  setButtonLoading($('importBtn'), true, 'Importing…');
  try {
    const result = await api('/api/import', {
      method: 'POST',
      headers: { 'Content-Type': 'text/plain' },
      body: await file.text()
    });
    await refresh();
    setTab('open');
    await openTicket(result.key);
    if (result.git_warning) showGitWarning(result.git_warning);
    toast(result.existed ? 'Assignment already existed; opened it.' : 'Assignment imported.', 'ok');
  } catch (err) {
    showError(err.message || 'Import failed.');
  } finally {
    setButtonLoading($('importBtn'), false);
  }
});

function syncSortBtn() {
  const s = LIST_SORTS.find(x => x.id === listSort) || LIST_SORTS[0];
  const btn = $('sortBtn');
  const label = `Sort: ${s.hint}. Click to change.`;
  btn.textContent = s.label;
  btn.title = label;
  btn.setAttribute('aria-label', label);
}
$('sortBtn').addEventListener('click', () => {
  const i = LIST_SORTS.findIndex(s => s.id === listSort);
  setListSort(LIST_SORTS[(i + 1) % LIST_SORTS.length].id);
  syncSortBtn();
  renderList();
});
syncSortBtn();

$('search').addEventListener('input', renderList);
document.querySelectorAll('[data-tab]').forEach(btn => btn.addEventListener('click', () => setTab(btn.dataset.tab)));
document.querySelectorAll('[data-ctf-tab]').forEach(btn => btn.addEventListener('click', () => setCTFTab(btn.dataset.ctfTab)));
document.querySelectorAll('[data-mode]').forEach(btn => btn.addEventListener('click', () => setMode(btn.dataset.mode)));
$('submitBtn').addEventListener('click', submitTicket);
$('reopenBtn').addEventListener('click', reopenTicket);
$('copyBtn').addEventListener('click', copyReport);
$('downloadBtn').addEventListener('click', downloadReport);
$('deleteBtn').addEventListener('click', deleteTicket);
$('writeupsBtn').addEventListener('click', () => openWriteups());
$('writeupsCloseBtn').addEventListener('click', closeWriteups);
$('writeupsModal').addEventListener('click', (e) => { if (e.target === $('writeupsModal')) closeWriteups(); });
$('imageLightbox').addEventListener('click', (e) => {
  if (e.target === $('imageLightbox') || e.target === $('imageLightboxClose')) closeImageLightbox();
});
document.querySelectorAll('[data-writeup-tab]').forEach(btn => btn.addEventListener('click', () => switchWriteup(btn.dataset.writeupTab)));
$('writeupCopyBtn').addEventListener('click', copyCurrentWriteup);
$('writeupDownloadBtn').addEventListener('click', downloadCurrentWriteup);
$('writeupBody').addEventListener('click', handleWriteupContentClick);
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && $('imageLightbox').classList.contains('show')) {
    e.preventDefault();
    closeImageLightbox();
    return;
  }
  if (e.key === 'Escape' && $('writeupsModal').classList.contains('show')) {
    e.preventDefault();
    closeWriteups();
    return;
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault();
    $('search').focus();
    $('search').select();
  }
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
    const tag = (document.activeElement?.tagName || '').toLowerCase();
    if (tag === 'textarea' || tag === 'input') {
      e.preventDefault();
      clearTimeout(saveTimer);
      saveTimer = null;
      saveNow().then(ok => { if (ok) toast('Saved.', 'ok'); });
    }
  }
});

window.addEventListener('beforeunload', (e) => {
  if (saveTimer) {
    flushSave();
    e.preventDefault();
    e.returnValue = '';
  }
});

refresh().then(() => setMode(mode)).then(() => {
  if (mode === 'assignments') setTab('all');
}).catch(e => showError(e.message));
