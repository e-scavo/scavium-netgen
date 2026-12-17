(function () {
  'use strict';
  const el = id => document.getElementById(id);
  const kind = el('managedKind'), id = el('managedId'), reason = el('managedReason');
  const read = el('managedRead'), hold = el('managedHold'), release = el('managedRelease');
  const resolve = el('managedResolve'), output = el('managedState');
  const pendingKey = 'scaviumManagedAdminPending6573';
  let snapshot = null, busy = false, pending = null, storageFailed = false;
  try {
    const saved = sessionStorage.getItem(pendingKey);
    if (saved !== null) {
      pending = JSON.parse(saved);
      if (!pending || !['token', 'campaign', 'publication'].includes(pending.kind) || typeof pending.id !== 'string' || (pending.kind === 'publication' ? typeof pending.local_operation_id !== 'string' : typeof pending.request_key !== 'string')) throw new Error('Invalid recovery record');
    }
  } catch (_) { storageFailed = true; }
  const bearer = () => { try { return sessionStorage.getItem('scaviumAdminToken') || ''; } catch (_) { storageFailed = true; return ''; } };
  const selected = () => ({kind: kind.value, id: id.value.trim()});
  const path = (s, method) => s.kind === 'publication' ? '/api/v1/admin/publication' + (method === 'GET' ? '?token_id=' + encodeURIComponent(s.id) : '') : '/api/v1/admin/owner-lifecycle/' + s.kind + '/' + encodeURIComponent(s.id);
  const valid = s => ['token', 'campaign', 'publication'].includes(s.kind) && /^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$/.test(s.id);
  const show = message => { output.textContent = message; };
  const pendingText = () => pending ? '\nUnresolved operation: ' + JSON.stringify(pending) + '\nInspect the administrative audit and current resource before acknowledging.' : '';
  function update() {
    const s = selected();
    const fresh = snapshot && snapshot.kind === s.kind && snapshot.id === s.id && snapshot.auth === bearer();
    const canWrite = !busy && !pending && !storageFailed && fresh;
    const publication = s.kind === 'publication';
    hold.textContent = publication ? 'Curate / restore publication' : 'Place hold';
    release.textContent = publication ? 'Suspend publication' : 'Release hold';
    // Campaign held is effective/inherited, not necessarily its own hold.
    // Let the server decide the explicit campaign-hold transition.
    hold.disabled = !canWrite || (publication ? snapshot.curation_status === 'curated' : snapshot.held && s.kind !== 'campaign');
    release.disabled = !canWrite || (publication ? snapshot.distribution_enabled || snapshot.curation_status === 'suspended' : !snapshot.held);
    read.disabled = busy;
    resolve.hidden = !pending;
    resolve.disabled = busy || !pending || !fresh || pending.kind !== s.kind || pending.id !== s.id || storageFailed;
    kind.disabled = id.disabled = busy;
    reason.disabled = busy || publication;
  }
  function invalidate() { snapshot = null; show('Load the current resource before any change.' + pendingText()); update(); }
  kind.onchange = id.oninput = invalidate;
  el('saveToken').addEventListener('click', invalidate);
  async function call(s, auth, method, body) {
    const options = {method, cache:'no-store', redirect:'error', credentials:'omit', headers:{Authorization:'Bearer ' + auth, 'Content-Type':'application/json'}};
    if (body) options.body = JSON.stringify(body);
    const response = await fetch(path(s, method), options);
    const result = await response.json();
    return {ok:response.ok, status:response.status, result};
  }
  function validState(result, s) {
    if (s.kind === 'publication') return result && result.id === s.id && typeof result.published === 'boolean' &&
      typeof result.distribution_enabled === 'boolean' && ['legacy','provisional','curated','suspended'].includes(result.curation_status) &&
      typeof result.updated_at === 'string' && result.updated_at.length > 0;
    return result && result.kind === s.kind && result.id === s.id && typeof result.held === 'boolean' &&
      typeof result.requires_reactivation === 'boolean' && /^sha256:[0-9a-f]{64}$/.test(result.resource_version);
  }
  read.onclick = async function () {
    if (busy) return;
    snapshot = null;
    const s = selected(), auth = bearer();
    if (!valid(s) || !auth) { show('Enter a valid resource ID and load an admin bearer token.' + pendingText()); update(); return; }
    busy = true; update();
    try {
      const r = await call(s, auth, 'GET');
      if (!r.ok || !validState(r.result, s)) { show('State not verified. HTTP ' + r.status + pendingText()); return; }
      if (auth !== bearer()) { show('Authorization changed; reload state.' + pendingText()); return; }
      snapshot = Object.assign({}, r.result, {kind:s.kind, auth});
      show(JSON.stringify(r.result, null, 2) + pendingText());
    } catch (_) { show('State not verified; reload before any change.' + pendingText()); }
    finally { busy = false; update(); }
  };
  async function write(action) {
    if (busy || pending || storageFailed || !snapshot) return;
    const s = selected(), auth = bearer(), why = reason.value.trim();
    if (!valid(s) || snapshot.kind !== s.kind || snapshot.id !== s.id || snapshot.auth !== auth || !auth) { invalidate(); return; }
    const publication = s.kind === 'publication';
    if (publication) {
      if (action === 'curate' && snapshot.curation_status === 'curated' || action === 'suspend' && (snapshot.distribution_enabled || snapshot.curation_status === 'suspended')) return;
    } else if ((action === 'hold' && snapshot.held && s.kind !== 'campaign') || (action === 'release' && !snapshot.held)) return;
    if (!publication && (!why || new TextEncoder().encode(why).length > 2000 || /[\u0000-\u001f\u007f-\u009f]/.test(why))) { show('Enter a valid audit reason.'); return; }
    const warning = publication ? '\nThis changes catalog moderation only. It does not authorize distribution. Suspension requires raw distribution authorization to be disabled.' : '\nReason: ' + why + '\nRelease never reactivates distribution.';
    if (!window.confirm(action + ' ' + s.kind + ' ' + s.id + '?' + warning)) return;
    const version = publication ? snapshot.updated_at : snapshot.resource_version;
    snapshot = null; busy = true;
    try {
      const key = 'admin-web-' + crypto.randomUUID();
      const body = publication ? {token_id:s.id, action, expected_updated_at:version} : {action, reason:why, request_key:key, expected_version:version};
      // Persist before the single write; no automatic replay even after reload.
      const record = Object.assign({}, s, body, publication ? {local_operation_id:key} : {});
      sessionStorage.setItem(pendingKey, JSON.stringify(record));
      pending = record; update();
      const r = await call(s, auth, 'PUT', body);
      const confirmed = r.ok && validState(r.result, s) && (publication ?
        r.result.updated_at !== version && r.result.curation_status === (action === 'curate' ? 'curated' : 'suspended') &&
          (action !== 'suspend' || !r.result.published && !r.result.distribution_enabled) :
        r.result.request_key === key && /^[1-9][0-9]*$/.test(r.result.audit_id) && r.result.requires_reactivation && (action !== 'hold' || r.result.held));
      if (confirmed) {
        sessionStorage.removeItem(pendingKey); pending = null;
        show((publication ? 'Moderation response received; verify current state and audit.' : 'Administrative receipt received. Reload current state.') + '\n' + JSON.stringify(r.result, null, 2));
      } else {
        const code = r.result && typeof r.result.code === 'string' && /^[a-z0-9_]{1,100}$/.test(r.result.code) ? ' (' + r.result.code + ')' : '';
        show('Operation not confirmed. HTTP ' + r.status + code + pendingText());
      }
    } catch (_) { show((pending ? 'Operation not confirmed. No automatic replay.' : 'No operation sent: could not prepare the recovery record.') + pendingText()); }
    finally { busy = false; update(); }
  }
  hold.onclick = () => write(kind.value === 'publication' ? 'curate' : 'hold');
  release.onclick = () => write(kind.value === 'publication' ? 'suspend' : 'release');
  resolve.onclick = function () {
    if (resolve.disabled || !pending || !snapshot) return;
    if (!window.confirm('Have you independently reconciled the saved operation with the administrative audit and current state? This only clears the browser recovery marker.')) return;
    try { sessionStorage.removeItem(pendingKey); pending = null; invalidate(); }
    catch (_) { show('Recovery marker could not be cleared.' + pendingText()); }
  };
  invalidate();
  if (storageFailed) show('Browser recovery storage unavailable; managed writes disabled.');
})();
