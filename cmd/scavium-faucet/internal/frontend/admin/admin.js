(function(){
  var bearer = sessionStorage.getItem('scaviumAdminToken') || '';
  var tokenInput = document.getElementById('token');
  var status = document.getElementById('authStatus');
  var out = document.getElementById('out');
  tokenInput.value = bearer;
  status.textContent = bearer ? 'token loaded for this tab' : 'no token set';
  function show(x){ out.textContent = typeof x === 'string' ? x : JSON.stringify(x, null, 2); }
  function headers(){ return {'Authorization':'Bearer '+bearer,'Content-Type':'application/json'}; }
  async function call(path, opts){
    opts = opts || {}; opts.headers = Object.assign(headers(), opts.headers || {});
    var res = await fetch(path, opts); var text = await res.text(); var body = text;
    try { body = text ? JSON.parse(text) : {}; } catch(e) {}
    show({status:res.status, ok:res.ok, body:body});
  }
  document.getElementById('saveToken').onclick = function(){ bearer = tokenInput.value.trim(); sessionStorage.setItem('scaviumAdminToken', bearer); status.textContent = bearer ? 'token loaded for this tab' : 'no token set'; };
  document.querySelectorAll('[data-load]').forEach(function(btn){ btn.onclick=function(){ call(btn.getAttribute('data-load')); }; });
  function tokenBody(){ return {id:tokId.value.trim(),symbol:tokSymbol.value.trim(),name:tokName.value.trim(),type:tokType.value,address:tokAddress.value.trim(),decimals:Number(tokDecimals.value||18),amount_wei:tokAmount.value.trim(),daily_budget_wei:tokBudget.value.trim(),enabled:true,owner_address:tokOwner.value.trim()}; }
  createToken.onclick=function(){ call('/api/v1/admin/tokens',{method:'POST',body:JSON.stringify(tokenBody())}); };
  updateToken.onclick=function(){ call('/api/v1/admin/tokens/'+encodeURIComponent(tokId.value.trim()),{method:'PUT',body:JSON.stringify(tokenBody())}); };
  createCampaign.onclick=function(){ call('/api/v1/admin/campaigns',{method:'POST',body:JSON.stringify({id:campId.value.trim(),name:campName.value.trim(),token_id:campToken.value.trim(),scope:campScope.value,budget_wei:campBudget.value.trim(),enabled:true})}); };
})();
