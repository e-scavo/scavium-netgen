/* Optional EIP-1193 wallet adapter; no secret storage or automatic transactions. */
(function (root, factory) {
  var exported = factory();
  if (typeof module === 'object' && module.exports) module.exports = exported;
  if (root) root.ScaviumWalletAdapter = exported;
})(typeof window !== 'undefined' ? window : null, function () {
  'use strict';
  function validAccount(v) { return typeof v === 'string' && /^0x[0-9a-fA-F]{40}$/.test(v); }
  function create(options) {
    options = options || {};
    var provider = options.provider;
    var onChange = typeof options.onChange === 'function' ? options.onChange : function () {};
    var onNetworkChange = typeof options.onNetworkChange === 'function' ? options.onNetworkChange : function () {};
    var current = '';
    var generation = 0;
    var disposed = false;
    function update(value) {
      var next = validAccount(value) ? value : '';
      if (next !== current) { current = next; onChange(next); }
    }
    function changed(accounts) {
      // Initial authorization commonly emits accountsChanged before
      // eth_requestAccounts resolves. It must not invalidate that handshake.
      // Never silently connect solely from an unsolicited event.
      if (!current) return;
      generation++;
      update(Array.isArray(accounts) ? accounts[0] : '');
    }
    function disconnected() { generation++; update(''); }
    function changedChain() { generation++; onNetworkChange(); } // Invalidate any outstanding signature on network changes.
    if (provider && typeof provider.on === 'function') {
      provider.on('accountsChanged', changed);
      provider.on('disconnect', disconnected);
      provider.on('chainChanged', changedChain);
    }
    function requireProvider() {
      if (disposed) throw Error('wallet adapter disposed');
      if (!provider || typeof provider.request !== 'function') throw Error('wallet provider unavailable');
    }
    return {
      account: function () { return current; },
      connect: async function () {
        requireProvider();
        var epoch = ++generation;
        var accounts = await provider.request({method: 'eth_requestAccounts'});
        if (epoch !== generation || disposed) throw Error('wallet changed during connection');
        if (!Array.isArray(accounts) || !validAccount(accounts[0])) throw Error('wallet returned invalid address');
        update(accounts[0]);
        return current;
      },
      switchChain: async function (expected, optionsForChain) {
        requireProvider();
        if (!current) throw Error('connect a wallet account before switching chain');
        if (typeof expected !== 'bigint' || expected <= 0n) throw Error('invalid expected chain ID');
        var account = current;
        var chainHex = '0x'+expected.toString(16);
        try {
          await provider.request({method:'wallet_switchEthereumChain', params:[{chainId:chainHex}]});
        } catch (error) {
          // Iter6463: add the chain ONLY after the provider reports "unknown
          // chain" (EIP-1193 4902) and the operator explicitly published a
          // browser-safe RPC. Never copy the sender RPC from server config.
          var unknown = error && (error.code === 4902 ||
            (error.data && error.data.originalError && error.data.originalError.code === 4902));
          if (!unknown || !optionsForChain || !optionsForChain.rpcURL) throw error;
          var details = optionsForChain;
          var rpc;
          try { rpc = new URL(details.rpcURL); } catch (_) { throw Error('invalid public wallet RPC URL'); }
          if (rpc.protocol !== 'https:' || !rpc.hostname || rpc.username || rpc.password || rpc.search || rpc.hash ||
              typeof details.chainName !== 'string' || !details.chainName.trim() ||
              typeof details.symbol !== 'string' || !/^[A-Za-z0-9]{2,12}$/.test(details.symbol)) {
            throw Error('invalid public wallet chain metadata');
          }
          if (disposed || !current || current.toLowerCase() !== account.toLowerCase()) throw Error('wallet account changed during network setup');
          await provider.request({method:'wallet_addEthereumChain',params:[{
            chainId:chainHex, chainName:details.chainName,
            nativeCurrency:{name:details.symbol, symbol:details.symbol, decimals:18},
            rpcUrls:[rpc.href],
          }]});
          if (disposed || !current || current.toLowerCase() !== account.toLowerCase()) throw Error('wallet account changed during network setup');
          // Adding need not select the newly added chain; verify afterwards.
          await provider.request({method:'wallet_switchEthereumChain',params:[{chainId:chainHex}]});
        }
        if (disposed || !current || current.toLowerCase() !== account.toLowerCase()) throw Error('wallet account changed during network switch');
        var observed = await provider.request({method:'eth_chainId'});
        if (typeof observed !== 'string' || !/^0x[0-9a-fA-F]+$/.test(observed) || BigInt(observed) !== expected) {
          throw Error('wallet network did not switch to the faucet chain');
        }
        return expected;
      },
      chainID: async function () {
        requireProvider();
        var raw = await provider.request({method: 'eth_chainId'});
        if (typeof raw !== 'string' || !/^0x[0-9a-fA-F]+$/.test(raw)) throw Error('wallet returned invalid chain ID');
        return BigInt(raw);
      },
      sign: async function (message, address) {
        requireProvider();
        if (!current || !validAccount(address) || current.toLowerCase() !== address.toLowerCase()) throw Error('wallet account mismatch');
        if (typeof message !== 'string' || !message) throw Error('wallet challenge message missing');
        var epoch = generation;
        var signedAccount = current;
        var signature = await provider.request({method:'personal_sign', params:[message, signedAccount]});
        if (disposed || generation !== epoch || current.toLowerCase() !== signedAccount.toLowerCase()) throw Error('wallet changed during signing');
        // eth_accounts is read-only and checks that a nonconforming provider did
        // not silently switch accounts without emitting accountsChanged.
        var accounts = await provider.request({method:'eth_accounts'});
        if (disposed || generation !== epoch || !Array.isArray(accounts) || !validAccount(accounts[0]) || accounts[0].toLowerCase() !== signedAccount.toLowerCase()) {
          throw Error('wallet account changed during signing');
        }
        if (typeof signature !== 'string' || !/^0x[0-9a-fA-F]{130}$/.test(signature)) throw Error('wallet returned invalid signature');
        return signature;
      },
      disconnect: disconnected,
      dispose: function () {
        if (disposed) return;
        disconnected(); disposed = true;
        if (provider && typeof provider.removeListener === 'function') {
          provider.removeListener('accountsChanged', changed);
          provider.removeListener('disconnect', disconnected);
          provider.removeListener('chainChanged', changedChain);
        }
      },
    };
  }
  return {create: create};
});
