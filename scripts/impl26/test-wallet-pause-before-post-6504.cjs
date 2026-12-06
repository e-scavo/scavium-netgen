'use strict';
// Iter6504: maintenance/pause after the wallet dialog began must stop before
// any payment POST, even if the user later approves the old signature.
const assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),vm=require('node:vm');
const src=fs.readFileSync(path.join(__dirname,'../../cmd/scavium-faucet/internal/frontend/web/static/faucet.js'),'utf8');
const A='0x'+'1'.repeat(40);
function deferred(){let resolve;const promise=new Promise(r=>resolve=r);return {resolve,promise};}
const response=(data,status=200)=>({ok:status<400,status,json:async()=>data});
function browser(){
 const nodes=new Map(),events={},signatures=[],posts=[],statuses=[response({status:'active'}),response({status:'paused'}),response({status:'active'})];let onWalletChange;
 function node(id){if(!nodes.has(id))nodes.set(id,{id,value:'',checked:false,disabled:false,textContent:'',className:'hidden',
 innerHTML:'',dataset:{},handlers:{},classList:{add(){},remove(){}},addEventListener(e,fn){this.handlers[e]=fn},
 appendChild(o){if(!this.value)this.value=o.value},setAttribute(){},removeAttribute(){}});return nodes.get(id);}
 node('address').value=A;node('wallet-proof-enabled').checked=true;
 const adapter={account(){return A},async chainID(){return 123n},async connect(){onWalletChange(A)},
 async sign(){const call=deferred();signatures.push(call);return call.promise},dispose(){},disconnect(){}};
 const fetch=async (url,opts={})=>{
 if(url==='/api/v1/config')return response({chain_id:123,captcha_provider:'disabled'});
 if(url==='/api/v1/status')return statuses.shift();
 if(url==='/api/v1/tokens')return response({tokens:[]});
 if(url==='/api/v1/wallet/challenge')return response({id:'c',message:'sign me',address:A});
 if(url==='/api/v1/claim'){posts.push(opts);return response({id:'claim-test',address:A,status:'confirmed'},201);}
 if(url.startsWith('/api/v1/claim/'))return response({id:'claim-test',status:'confirmed',address:A});
 throw Error('unexpected URL '+url);
 };
 const window={crypto:{randomUUID(){return 'key-6504'}},ethereum:{},
 ScaviumWalletAdapter:{create(o){onWalletChange=o.onChange;return adapter}},addEventListener(e,fn){events[e]=fn}};
 vm.runInNewContext(src,{window,document:{getElementById:node,createElement:()=>node('dynamic')},fetch,URL,BigInt,console,
 setInterval(){return 1},clearInterval(){}});
 return{node,signatures,posts,async init(){await events.DOMContentLoaded();await node('btn-wallet-connect').handlers.click()},
 submit(){return node('claim-form').handlers.submit({preventDefault(){}})},refresh(){node('btn-refresh').handlers.click()}};
}
async function tick(){for(let i=0;i<15;i++)await Promise.resolve();}
(async()=>{
 const b=browser();await b.init();const pending=b.submit();await tick();
 assert.equal(b.signatures.length,1);
 b.refresh();await tick();assert.equal(b.node('btn-send').disabled,true);
 b.signatures[0].resolve('0x'+'a'.repeat(130));await pending;
 assert.equal(b.posts.length,0,'wallet signature outliving a pause must not send');
 assert.equal(b.node('btn-send').disabled,true);
 b.refresh();await tick();assert.equal(b.node('btn-send').disabled,false,'fresh active status should restore availability');
 const fresh=b.submit();await tick();b.signatures[1].resolve('0x'+'b'.repeat(130));await fresh;
 assert.equal(b.posts.length,1,'fresh proof after resuming may send once');
 console.log('6504 wallet pause: delayed proof blocked before POST, fresh active proof allowed PASS');
})().catch(err=>{console.error(err);process.exitCode=1;});
