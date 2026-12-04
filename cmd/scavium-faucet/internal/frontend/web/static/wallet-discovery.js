/* Optional EIP-6963 provider discovery. Only display labels are used; icon
 * data and remote metadata are never rendered as HTML or used as URLs. */
(function (root, factory) {
  var exported = factory();
  if (typeof module === 'object' && module.exports) module.exports = exported;
  if (root) root.ScaviumWalletDiscovery = exported;
})(typeof window !== 'undefined' ? window : null, function () {
  'use strict';
  var uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
  function create(options) {
    options = options || {};
    var target = options.target;
    var legacy = options.legacyProvider;
    var onChange = typeof options.onChange === 'function' ? options.onChange : function () {};
    var discovered = [];
    var stopped = false;
    var active = false;
    function announce(event) {
      if (stopped || !event || !event.detail) return;
      var info = event.detail.info, provider = event.detail.provider;
      if (!info || typeof info.uuid !== 'string' || !uuidPattern.test(info.uuid) ||
          typeof info.name !== 'string' || !info.name.trim() || info.name.length > 100 ||
          !provider || typeof provider.request !== 'function' || discovered.length >= 32) return;
      var id = info.uuid.toLowerCase();
      if (discovered.some(function (item) {return item.id === id || item.provider === provider;})) return;
      discovered.push({id:id, label:info.name.trim(), provider:provider});
      onChange();
    }
    function list() {
      var values = discovered.map(function (item) {return {id:item.id, label:item.label};});
      if (legacy && typeof legacy.request === 'function' &&
          !discovered.some(function (item) {return item.provider === legacy;})) {
        values.push({id:'injected',label:'Injected wallet'});
      }
      return values;
    }
    return {
      start:function () {
        if (stopped || active) return;
        active = true;
        if (target && typeof target.addEventListener === 'function') {
          target.addEventListener('eip6963:announceProvider', announce);
          if (typeof target.dispatchEvent === 'function' && typeof Event === 'function') {
            target.dispatchEvent(new Event('eip6963:requestProvider'));
          }
        }
        onChange();
      },
      list:list,
      provider:function (id) {
        if (id === 'injected') return legacy && typeof legacy.request === 'function' ? legacy : null;
        var entry = discovered.find(function (item) {return item.id === id;});
        return entry ? entry.provider : null;
      },
      stop:function () {
        if (stopped) return;
        stopped = true;
        if (active && target && typeof target.removeEventListener === 'function') {
          target.removeEventListener('eip6963:announceProvider',announce);
        }
      },
    };
  }
  return {create:create};
});
