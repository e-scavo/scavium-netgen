'use strict';
const fs=require('fs'),vm=require('vm'),assert=require('assert');
const source=fs.readFileSync('cmd/scavium-faucet/internal/frontend/admin/admin.js','utf8');
const elements={};
for(const id of ['token','authStatus','out','saveToken','createToken','updateToken','createCampaign','tokId','tokSymbol','tokName','tokType','tokAddress','tokDecimals','tokAmount','tokBudget','tokOwner','campId','campName','campToken','campScope','campBudget']) elements[id]={value:'',textContent:'',onclick:null};
elements.tokType.value='erc20';
let requests=0;
const context={sessionStorage:{getItem:()=>null,setItem:()=>{}},document:{getElementById:id=>elements[id],querySelectorAll:()=>[]},fetch:async()=>{requests++;return {status:200,ok:true,text:async()=>'{}'}},...elements};
vm.createContext(context);vm.runInContext(source,context);
(async()=>{
  for(const value of ['abc','1.5','-1','256','Infinity','NaN','1e309','9007199254740992']){
    elements.tokDecimals.value=value;
    await elements.createToken.onclick();await elements.updateToken.onclick();
    assert.strictEqual(requests,0,'invalid decimals '+value+' must not reach API');
    assert.match(elements.out.textContent,/decimals/);
  }
  for(const value of ['0','255']){
    elements.tokDecimals.value=value;
    await elements.createToken.onclick();
  }
  assert.strictEqual(requests,2);
  console.log('PASS: invalid decimals fail closed before privileged requests; boundaries accepted');
})().catch(e=>{console.error(e);process.exitCode=1});
