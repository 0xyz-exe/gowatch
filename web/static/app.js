const $ = (selector) => document.querySelector(selector);
let editingID = null;
const text = (tag, value, className = '') => { const node = document.createElement(tag); node.textContent = value ?? ''; if (className) node.className = className; return node; };
let monitors = [];
async function request(path, options = {}) {
  const csrf = document.cookie.split('; ').find(item => item.startsWith('gowatch_csrf='))?.split('=').slice(1).join('=');
  const response = await fetch(path, { ...options, headers: { 'Content-Type': 'application/json', ...(options.method && options.method !== 'GET' ? { 'X-CSRF-Token': decodeURIComponent(csrf || '') } : {}), ...options.headers } });
  if (!response.ok) { const body = await response.json().catch(() => ({})); throw new Error(body.error || `Request failed (${response.status})`); }
  return response.status === 204 ? null : response.json();
}
function render() {
  const q = $('#search').value.trim().toLowerCase();
  const filtered = monitors.filter((m) => `${m.name} ${m.target} ${m.type} ${m.status}`.toLowerCase().includes(q));
  $('#total').textContent = monitors.length;
  $('#up').textContent = monitors.filter((m) => m.status === 'UP').length;
  $('#down').textContent = monitors.filter((m) => m.status === 'DOWN').length;
  $('#pending').textContent = monitors.filter((m) => m.status === 'PENDING' || m.status === 'PAUSED').length;
  const tbody = $('#monitors'); tbody.replaceChildren();
  if (!filtered.length) { const row = document.createElement('tr'); const cell = text('td', monitors.length ? 'No monitors match your search.' : 'No monitors yet. Add an endpoint to begin.', 'empty'); cell.colSpan = 5; row.append(cell); tbody.append(row); }
  for (const m of filtered) {
    const row = document.createElement('tr'); const identity = document.createElement('th'); identity.scope = 'row'; identity.append(text('span', m.name, 'name'), text('span', m.target, 'target'));
    row.append(identity, text('td', m.type.toUpperCase())); const state = document.createElement('td'); const badge = text('span', m.status, `status status-${m.status.toLowerCase()}`); badge.prepend(text('i', '', '')); state.append(badge); row.append(state, text('td', `${m.interval_seconds}s`));
    const actions = text('td', '', 'actions'); for (const [action, label] of [['check','Check'], ['edit','Edit'], [m.enabled?'pause':'resume',m.enabled?'Pause':'Resume'], ['delete','Delete']]) { const b=text('button',label,`small${action==='delete'?' danger':''}`); b.type='button';b.dataset.action=action;b.dataset.id=m.id;actions.append(b); } row.append(actions); tbody.append(row);
  }
  $('#updated').textContent = `Updated ${new Date().toLocaleTimeString()} · based on persisted checks`;
}
async function refresh() { $('#load-error').textContent = ''; try { monitors = await request('/api/v1/monitors'); render(); } catch (e) { $('#load-error').textContent = e.message; const row=document.createElement('tr'),cell=text('td','Could not load monitor data.','empty');cell.colSpan=5;row.append(cell);$('#monitors').replaceChildren(row); } }
$('#add-toggle').addEventListener('click', () => { editingID = null; $('#monitor-form').reset(); $('#form-title').textContent = 'Add monitor'; $('#monitor-form button[type="submit"]').textContent = 'Create monitor'; $('#form-wrap').hidden = false; $('#monitor-form').elements.name.focus(); });
$('#close-form').addEventListener('click', () => { $('#form-wrap').hidden = true; $('#form-error').textContent = ''; });
$('#refresh').addEventListener('click', refresh);
$('#search').addEventListener('input', render);
$('#monitor-form').addEventListener('submit', async (event) => { event.preventDefault(); const form = new FormData(event.currentTarget); const body = Object.fromEntries(form); body.interval_seconds = Number(body.interval_seconds); body.timeout_seconds = Number(body.timeout_seconds); $('#form-error').textContent = ''; try { await request(editingID ? `/api/v1/monitors/${editingID}` : '/api/v1/monitors', { method: editingID ? 'PUT' : 'POST', body: JSON.stringify(body) }); editingID = null; $('#monitor-form').reset(); $('#form-wrap').hidden = true; await refresh(); } catch (e) { $('#form-error').textContent = e.message; } });
$('#monitors').addEventListener('click', async (event) => { const button = event.target.closest('button[data-action]'); if (!button) return; const { action, id } = button.dataset; try { if (action === 'delete' && !window.confirm('Delete this monitor and its check history?')) return; if (action === 'edit') { const monitor = await request(`/api/v1/monitors/${id}`); editingID = monitor.id; $('#monitor-form').elements.name.value = monitor.name; $('#monitor-form').elements.type.value = monitor.type; $('#monitor-form').elements.target.value = monitor.target; $('#monitor-form').elements.interval_seconds.value = monitor.interval_seconds; $('#monitor-form').elements.timeout_seconds.value = monitor.timeout_seconds; $('#form-title').textContent = 'Edit monitor'; $('#monitor-form button[type="submit"]').textContent = 'Save changes'; $('#form-wrap').hidden = false; $('#monitor-form').elements.name.focus(); return; } if (action === 'delete') await request(`/api/v1/monitors/${id}`, { method: 'DELETE' }); else await request(`/api/v1/monitors/${id}/${action}`, { method: 'POST' }); await refresh(); } catch (e) { $('#load-error').textContent = e.message; } });
await refresh();
window.setInterval(refresh, 15000);
$('#logout').addEventListener('click', async () => { try { await request('/api/v1/auth/logout', { method: 'POST' }); location.assign('/login'); } catch (e) { $('#load-error').textContent = e.message; } });
