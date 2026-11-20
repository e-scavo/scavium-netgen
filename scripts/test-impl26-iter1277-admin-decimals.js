'use strict';
const fs = require('fs');
const vm = require('vm');
const assert = require('assert');
const source = fs.readFileSync('cmd/scavium-faucet/internal/frontend/admin/admin.js','utf8');
const elements = {};
for (const id of ['token','authStatus','out','saveToken','createToken','updateToken','createCampaign','tokId','tokSymbol','tokName','tokType','tokAddress','tokDecimals','tokAmount','tokBudget','tokOwner','campId','campName','campToken','campScope','campBudget']) {
 elements[id] = {value:'',textContent:'',onclick:null};
}
Object.assign(elements, {
 tokId:{value:'zero'},tokSymbol:{value:'ZERO'},tokName:{value:'Zero'},tokType:{value:'erc20'},
 tokAddress:{value:'0x1111111111111111111111111111111111111111'},tokDecimals:{value:'0'},
 tokAmount:{value:'1'},tokBudget:{value:'10'},tokOwner:{value:''}
});
let requests=[];
const context={
 sessionStorage:{getItem:()=>null,setItem:()=>{}},
 document:{getElementById:id=>elements[id],querySelectorAll:()=>[]},
 fetch:async (path,opts)=>{requests.push({path,body:JSON.parse(opts.body)});return {status:200,ok:true,text:async()=>'{"ok":true}'};},
 ...elements
};
vm.createContext(context);
vm.runInContext(source,context);
(async()=>{
 await elements.createToken.onclick();
 assert.strictEqual(requests[0].body.decimals,0,'create must preserve ERC20 zero decimals');
 await elements.updateToken.onclick();
 assert.strictEqual(requests[1].body.decimals,0,'update must preserve ERC20 zero decimals');
 elements.tokDecimals.value='';
 await elements.createToken.onclick();
 assert.strictEqual(requests[2].body.decimals,18,'blank keeps legacy default');
 elements.tokDecimals.value='6';
 await elements.createToken.onclick();
 assert.strictEqual(requests[3].body.decimals,6,'nonzero decimals remain unchanged');
 console.log('PASS: admin create/update 0, blank default, 6 decimals');
})().catch(e=>{console.error(e);process.exitCode=1});
