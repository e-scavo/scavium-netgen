'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const source = fs.readFileSync(path.join(__dirname, '../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'), 'utf8');

// Browser-shaped local fixture, no real provider requests or secrets.
function fixture(provider) {
  const elements = new Map(), events = {}, calls = [], scripts = [], widgets = [];
  let resetCount = 0;
  function node(id) {
    if (!elements.has(id)) elements.set(id, {
      id, value: '', checked: false, disabled: false, textContent: '', className: '', innerHTML: '', dataset: {},
      handlers: {}, classList: { add(){}, remove(){} },
      addEventListener(event, fn) { this.handlers[event] = fn; },
      appendChild(child) { if (!this.value) this.value = child.value; },
      setAttribute(){}, removeAttribute(){}, focus(){}
    });
    return elements.get(id);
  }
  const response = (data, status=200) => ({ok: status<400, status, json: async()=>data});
  const fetch = async (url, options={}) => {
    calls.push({url,options});
    if (url === '/api/v1/config') return response({chain_id:31337,captcha_provider:provider,captcha_site_key:'public-site-key'});
    if (url === '/api/v1/tokens') return response({tokens:[]});
    if (url === '/api/v1/status') return response({status:'active'});
    if (url === '/api/v1/claim') return response({id:'claim-6430',status:'queued'},202);
    throw Error('unexpected URL '+url);
  };
  const document = {
    getElementById(id) { return id === 'recaptcha-api' ? (scripts.find(s => s.id === id) || null) : node(id); },
    createElement(tag) { return {tagName:tag,id:'',src:'',onload:null,onerror:null}; },
    head: { appendChild(script) { scripts.push(script); queueMicrotask(() => script.onload()); } }
  };
  const window = {
    addEventListener(event, cb) { events[event] = cb; },
    crypto: {randomUUID(){return 'claim-idem-6430'}},
    grecaptcha: {
      render(target, opts) { widgets.push({target,opts}); return 0; },
      reset(id) { assert.equal(id,0); resetCount++; }
    }
  };
  node('address').value = '0x1111111111111111111111111111111111111111';
  const context = vm.createContext({window,document,fetch,URL,BigInt,setInterval(){return 1},clearInterval(){},console,queueMicrotask});
  vm.runInContext(source,context);
  return {node,events,calls,scripts,widgets,getResetCount(){return resetCount}};
}
(async () => {
  const f = fixture('recaptcha');
  await f.events.DOMContentLoaded();
  assert.equal(f.scripts.length,1);
  assert.equal(f.scripts[0].src,'https://www.google.com/recaptcha/api.js?render=explicit');
  assert.equal(f.widgets.length,1);
  assert.equal(f.widgets[0].opts.sitekey,'public-site-key');
  f.widgets[0].opts.callback('good-token');
  assert.equal(f.node('captcha-token').value, 'good-token');
  await f.node('claim-form').handlers.submit({preventDefault(){}});
  const request = f.calls.find(x => x.url==='/api/v1/claim');
  assert(request, 'captcha-backed claim reached existing API');
  assert.equal(JSON.parse(request.options.body).captcha_token,'good-token');
  assert.equal(f.getResetCount(),1,'widget reset after claim');
  assert.equal(f.node('captcha-token').value,'','token cleared on success');
  f.widgets[0].opts.callback('new-token');
  f.widgets[0].opts['expired-callback']();
  assert.equal(f.node('captcha-token').value,'','expiry cleared token');
  console.log('PX5.2 recaptcha v2 widget -> HTTP claim token -> reset/expiry PASS');
})().catch(err=>{ console.error(err); process.exitCode=1; });
