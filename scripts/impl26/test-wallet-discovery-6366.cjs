'use strict';
const assert = require('node:assert/strict');
const discovery = require('../../cmd/scavium-faucet/internal/frontend/web/static/wallet-discovery.js');
function target() {
 const events = new Map(), emitted=[];
 return {emitted, addEventListener(name,fn){events.set(name,fn)}, removeEventListener(name){events.delete(name)},
  dispatchEvent(event){emitted.push(event.type);if(events.has(event.type)) events.get(event.type)(event);},
  announce(detail){events.get('eip6963:announceProvider')?.({detail});}, listeners:events};
}
const uuidA = '123e4567-e89b-42d3-a456-426614174000';
const uuidB = '123e4567-e89b-42d3-a456-426614174001';
function provider(){return {request: async ()=>['0x1111111111111111111111111111111111111111']};}
const t=target(), p1=provider(), p2=provider(), changes=[];
const d=discovery.create({target:t, onChange:()=>changes.push(d.list().length)});
d.start();
assert.ok(t.emitted.includes('eip6963:requestProvider'), 'request providers');
t.announce({info:{uuid:uuidA,name:'Wallet A'},provider:p1});
t.announce({info:{uuid:uuidB,name:'Wallet B'},provider:p2});
assert.equal(d.list().length,2);
assert.equal(d.provider(uuidA),p1);
assert.equal(d.provider(uuidB),p2);
t.announce({info:{uuid:uuidA,name:'Spoof'},provider:p2});
assert.equal(d.provider(uuidA),p1,'duplicate UUID must not replace selected provider');
t.announce({info:{uuid:'INVALID',name:'X'},provider:p2});
t.announce({info:{uuid:'123e4567-e89b-42d3-a456-426614174003',name:'<img src=x onerror=alert(1)>'},provider:{}});
assert.equal(d.list().length,2);
const prev=changes.length;d.stop();assert.equal(t.listeners.has('eip6963:announceProvider'),false);
t.announce({info:{uuid:'123e4567-e89b-42d3-a456-426614174002',name:'C'},provider:provider()});
assert.equal(changes.length,prev);
const fallback = discovery.create({target:target(),legacyProvider:p1});
fallback.start();assert.equal(fallback.list().length,1);assert.equal(fallback.list()[0].id,'injected');assert.equal(fallback.provider('injected'),p1);
console.log('6366 EIP-6963 discovery provider selection and legacy fallback PASS');
