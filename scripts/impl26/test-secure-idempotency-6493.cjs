'use strict';
const assert = require('node:assert/strict');
const fs=require('node:fs'),vm=require('node:vm'),path=require('node:path');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const address='0x'+'1'.repeat(40);
function fixture(crypto){
  const nodes=new Map(),events={},keys=[];let counter=0;
  function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
    innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
    appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){},focus(){}});return nodes.get(id);}
  node('address').value=address;
  const fetch=async (url, opts={})=>{
    const response=(data,code=200)=>({ok:code<400,status:code,json:async()=>data});
    if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
    if(url==='/api/v1/status')return response({status:'active'});
    if(url==='/api/v1/tokens')return response({tokens:[]});
    if(url==='/api/v1/claim'){keys.push(opts.headers['Idempotency-Key']);return response({id:'claim-'+(++counter),status:'confirmed'},201);}
    if(url.startsWith('/api/v1/claim/')) return response({id:url.slice(-1),status:'confirmed'});
    throw Error('unexpected GET '+url);
  };
  const window={crypto,addEventListener(e,fn){events[e]=fn}};
  vm.runInNewContext(src,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,Uint8Array,console,
    setInterval(){return 1},clearInterval(){}});
  return {node,keys,async init(){await events.DOMContentLoaded()},
    async submit(){await node('claim-form').handlers.submit({preventDefault(){}})}};
}
(async()=>{
  let seed=0;
  const old=fixture({getRandomValues(bytes){for(let i=0;i<bytes.length;i++)bytes[i]=(seed++*11)&255;return bytes;}});
  await old.init();await old.submit();await old.submit();
  assert.equal(old.keys.length,2);
  assert.notEqual(old.keys[0],old.keys[1]);
  for(const key of old.keys)assert.match(key,/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
  const no=fixture(undefined);await no.init();await no.submit();
  assert.equal(no.keys.length,0);
  assert.match(no.node('msg').textContent,/Secure browser randomness is unavailable/);
  assert.equal(no.node('btn-send').disabled,false);
  const modern=fixture({randomUUID(){return 'native-uuid-1'}});await modern.init();await modern.submit();
  assert.equal(modern.keys[0],'native-uuid-1');
  console.log('6493 secure idempotency: native UUID, CSPRNG fallback, fail-closed no POST PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
