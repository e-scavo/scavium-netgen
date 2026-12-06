'use strict';
// Impl26 PX5.2: inspect a historical claim from a fresh browser session.
// This fixture has NO real network, wallet, CAPTCHA, SQLite or blockchain.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const html = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/index.html'), 'utf8');
const js = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');
const ADDRESS = '0x' + '1'.repeat(40);
const HISTORICAL = 'claim_e982cdf56e6c1377e70b66174e33d115';
const TX = '0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497';
const response = (data, code = 200) => ({ok: code >= 200 && code < 300, status: code, json: async () => data});

function browser() {
  const nodes = new Map(), events = {}, queries = [], memory = new Map();
  const timers = new Map(); let timerID = 0;
  function node(id) {
    if (!nodes.has(id)) nodes.set(id, {
      id, value: '', checked: false, disabled: false, textContent: '', className: 'hidden', innerHTML: '',
      dataset: {}, handlers: {}, classList: {add() {}, remove() {}},
      addEventListener(event, callback) {this.handlers[event] = callback;},
      appendChild(option) {if (!this.value) this.value = option.value;},
      setAttribute() {}, removeAttribute() {}, focus() {this.focused = true;},
      contains(candidate) {return candidate && candidate.parent === this;},
    });
    return nodes.get(id);
  }
  node('address').value = ADDRESS;
  async function fetch(url, opts = {}) {
    if (url === '/api/v1/config') return response({chain_id: 1987374788, captcha_provider: 'disabled', explorer_tx_url: 'https://explorer.testnet.scavium.network/tx/{txHash}'});
    if (url === '/api/v1/tokens') return response({tokens: []});
    if (url === '/api/v1/status') return response({status: 'active'});
    if (url === '/api/v1/claim') throw Error('unexpected POST: the reader must never create a claim');
    return new Promise((resolve, reject) => queries.push({
      url, opts,
      resolve(data, code=200) {resolve(response(data, code));},
      reject() {reject(Error('simulated outage'));},
    }));
  }
  const window = {
    sessionStorage: {
      getItem(key) {return memory.get(key) || null;},
      setItem(key, value) {memory.set(key, value);},
      removeItem(key) {memory.delete(key);},
    },
    crypto: {randomUUID() {throw Error('lookup must not generate an idempotency key');}},
    addEventListener(event, callback) {events[event] = callback;},
  };
  vm.runInNewContext(js, {
    window, document: {getElementById: node, createElement: () => node('dynamic')},
    fetch, URL, BigInt, console,
    setInterval(callback) {const id = ++timerID; timers.set(id, callback); return id;},
    clearInterval(id) {timers.delete(id);},
  });
  return {
    node, queries, memory, timers,
    async init() {await events.DOMContentLoaded();},
    lookup(id) {if (id !== undefined) node('existing-claim-id').value = id; return node('btn-existing-claim').handlers.click();},
    edit(id) {node('existing-claim-id').value = id; node('existing-claim-id').handlers.input();},
    changeAddress(addr) {node('address').value = addr; node('address').handlers.input();},
    history() {return node('btn-address-history').handlers.click();},
    historyClick(id) {
      const button = {parent: node('address-history-list'), getAttribute(name) {
        return name === 'data-existing-claim' ? id : null;
      }};
      return node('address-history-list').handlers.click({target: {closest() {return button;}}});
    },
  };
}
const historical = () => ({id: HISTORICAL, status: 'confirmed', address: ADDRESS, tx_hash: TX, amount_wei: '1000000000000000000'});
async function tick() {for (let i=0; i<12; ++i) await Promise.resolve();}

(async function main() {
  assert.match(html, /id="existing-claim-id"/, 'manual ID input must be visible');
  assert.match(html, /id="btn-existing-claim"/, 'read-only lookup must be accessible');
  assert.match(html, /id="claim-result"[^>]+tabindex="-1"/, 'result must be keyboard-focusable');

  // 6521: a new browser session can fetch the known confirmed payout by ID.
  const b = browser(); await b.init();
  assert.equal(b.queries.length, 0, 'page load must not automatically request a claim');
  assert.equal(b.memory.size, 0);
  b.lookup(HISTORICAL);
  assert.equal(b.queries.length, 1);
  assert.equal(b.queries[0].url, '/api/v1/claim/' + HISTORICAL);
  assert.equal(b.queries[0].opts.method, 'GET');
  assert.equal(b.queries[0].opts.cache, 'no-store');
  b.queries[0].resolve(historical()); await tick();
  assert.match(b.node('claim-kv').innerHTML, /claim_e982cdf/);
  assert.match(b.node('claim-kv').innerHTML, /542a38850eba2c82/);
  assert.match(b.node('msg').textContent, /read-only.*confirmed/i);
  assert.equal(b.node('claim-result').focused, true);
  assert.equal(b.memory.size, 0, 'manual lookup must not persist a last-claim or idempotency handle');
  assert.equal(b.timers.size, 0, 'one GET only, no automatic poll');

  // Unsafe/malformed ID is rejected locally before even attempting HTTP.
  for (const id of ['', '../admin', 'abc/def', 'x'.repeat(129), 'a%2fb', '<script>']) {
    const count = b.queries.length;
    await b.lookup(id);
    assert.equal(b.queries.length, count, `invalid ID must not touch HTTP: ${id}`);
  }

  // 6522: history opens the same read-only inspection flow, no extra POST.
  b.changeAddress(ADDRESS);
  b.history();
  assert.equal(b.queries.length, 2);
  b.queries[1].resolve({address: ADDRESS, claims: [historical()]}); await tick();
  assert.match(b.node('address-history-list').innerHTML, /data-existing-claim="claim_e982cdf/);
  b.historyClick(HISTORICAL);
  assert.equal(b.queries.length, 3);
  assert.equal(b.queries[2].url, '/api/v1/claim/' + HISTORICAL);
  b.queries[2].resolve(historical()); await tick();
  assert.equal(b.memory.size, 0);

  // The reader rejects forged response IDs and unknown life-cycle states.
  b.lookup(HISTORICAL); b.queries[3].resolve({...historical(), id: 'foreign-claim'}); await tick();
  assert.match(b.node('msg').textContent, /did not match/i);
  b.lookup(HISTORICAL); b.queries[4].resolve({...historical(), status: 'unexpected'}); await tick();
  assert.match(b.node('msg').textContent, /did not match/i);

  // HTTP 404 / temporary failure never converts into a payment request.
  b.lookup(HISTORICAL); b.queries[5].resolve({code: 'claim_not_found'}, 404); await tick();
  assert.match(b.node('msg').textContent, /not found/i);
  b.lookup(HISTORICAL); b.queries[6].reject(); await tick();
  assert.match(b.node('msg').textContent, /unavailable/i);

  // Overlapping lookups: the latest request wins, regardless of completion order.
  b.lookup('first-id'); b.lookup(HISTORICAL);
  b.queries[8].resolve(historical()); await tick();
  b.queries[7].resolve({id: 'first-id', status: 'failed'}); await tick();
  assert.match(b.node('claim-kv').innerHTML, /claim_e982cdf/);
  assert.doesNotMatch(b.node('claim-kv').innerHTML, /first-id/);

  // Editing the ID, switching recipients, and starting a new lookup invalidate stale reads.
  b.lookup(HISTORICAL); b.edit('updated'); b.queries[9].resolve(historical()); await tick();
  assert.doesNotMatch(b.node('msg').textContent, /read-only.*confirmed/);
  b.lookup(HISTORICAL); b.changeAddress('0x' + '2'.repeat(40));
  b.queries[10].resolve(historical()); await tick();
  assert.doesNotMatch(b.node('msg').textContent, /read-only.*confirmed/);

  // History may contain a malformed ID; it must not render an actionable control.
  const c = browser(); await c.init(); c.history();
  c.queries[0].resolve({address: ADDRESS, claims:[{id:'../bad', address: ADDRESS, status:'confirmed'}]}); await tick();
  assert.doesNotMatch(c.node('address-history-list').innerHTML, /data-existing-claim=/);
  c.historyClick('../bad');
  assert.equal(c.queries.length, 1);
  assert.equal(c.memory.size, 0);

  console.log('6521-6522: manual historical lookup, history inspection, malformed IDs, stale races, no POST/storage/poll PASS');
})().catch(err => {console.error(err); process.exitCode = 1;});
