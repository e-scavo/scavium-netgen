'use strict';
const assert = require('node:assert/strict');
const adapter = require('../../cmd/scavium-faucet/internal/frontend/web/static/wallet-adapter.js');
const a = '0x1111111111111111111111111111111111111111';
const b = '0x2222222222222222222222222222222222222222';
function provider(initial = a) {
  const listeners = new Map();
  let accounts = [initial];
  const calls = [];
  return {
    calls,
    on(event, fn) { listeners.set(event, fn); },
    removeListener(event, fn) { if (listeners.get(event) === fn) listeners.delete(event); },
    emit(event, value) { if (event === 'accountsChanged') accounts = value; listeners.get(event)?.(value); },
    async request({method, params}) {
      calls.push({method, params});
      if (method === 'eth_requestAccounts' || method === 'eth_accounts') return accounts;
      if (method === 'eth_chainId') return '0x7b';
      if (method === 'personal_sign') return '0x' + '11'.repeat(65);
      throw Error('method not supported');
    },
  };
}
(async () => {
  const p = provider(), events = [];
  const w = adapter.create({provider: p, onChange: addr => events.push(addr)});
  assert.equal(await w.connect(), a);
  assert.equal(w.account(), a);
  assert.equal(await w.chainID(), 123n);
  assert.equal(await w.sign('challenge', a), '0x' + '11'.repeat(65));
  assert.equal(p.calls.at(-2).method, 'personal_sign');
  assert.deepEqual(p.calls.at(-2).params, ['challenge', a]);
  p.emit('accountsChanged', [b]);
  assert.equal(w.account(), b);
  await assert.rejects(() => w.sign('challenge', a), /account/i);
  p.emit('accountsChanged', []);
  assert.equal(w.account(), '');
  assert.equal(events.at(-1), '');
  w.dispose();
  assert.equal(w.account(), '');
  await assert.rejects(() => w.connect(), /disposed/i);
  // EIP-1193 providers often emit accountsChanged while fulfilling
  // eth_requestAccounts for the very first connection.
  const firstGrant = provider();
  const originalRequest = firstGrant.request.bind(firstGrant);
  firstGrant.request = async function (request) {
    if (request.method === 'eth_requestAccounts') firstGrant.emit('accountsChanged', [a]);
    return originalRequest(request);
  };
  const firstAdapter = adapter.create({provider:firstGrant});
  assert.equal(await firstAdapter.connect(), a);
  firstAdapter.dispose();
  const absent = adapter.create({provider: null});
  await assert.rejects(() => absent.connect(), /unavailable/i);
  const malicious = provider('not-a-wallet');
  await assert.rejects(() => adapter.create({provider: malicious}).connect(), /address/i);
  const slow = provider();
  let complete;
  slow.request = ({method}) => method === 'personal_sign' ? new Promise(resolve => {complete = resolve}) : Promise.resolve([a]);
  const pending = adapter.create({provider:slow});
  await pending.connect();
  const signing = pending.sign('hello', a);
  await Promise.resolve();
  pending.disconnect();
  complete('0x'+'22'.repeat(65));
  await assert.rejects(() => signing, /changed/i);
  console.log('wallet adapter: 9 behavioral checks PASS');
})().catch(err => {console.error(err); process.exitCode = 1;});
