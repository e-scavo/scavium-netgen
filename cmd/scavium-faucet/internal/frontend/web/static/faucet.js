(function () {
  var state = {
    explorerTxURL: "",
    pollTimer: null,
    currentClaimID: "",
    pollGeneration: 0,
    pollInFlight: false,
    addressStatusGeneration: 0,
    addressHistoryGeneration: 0,
    existingClaimGeneration: 0,
    submissionInFlight: false,
    submissionContextGeneration: 0,
    // Iter6501: public availability is unknown until both trusted reads succeed.
    publicConfigReady: false,
    publicStatusReady: false,
    publicStatusMode: "",
    publicStatusGeneration: 0,
    statusStopSet: { confirmed: true, failed: true, rejected: true },
    captchaProvider: "disabled",
    captchaSiteKey: "",
    captchaToken: "",
    captchaWidgetID: null,
    tokens: [],
    selectedTokenID: "",
    tokenCatalogStatus: "loading",
    // Iter6508: a failed catalog refresh must not silently replace a user's
    // selected asset with the backend default token.
    tokenCatalogSelectionBlocked: false,
    tokenCatalogGeneration: 0,
    explorerURLSafe: false,
    chainID: null,
    networkName: "",
    nativeSymbol: "",
    walletPublicRPCURL: "",
    wallet: null,
    walletDiscovery: null,
    walletProviderID: "",
    pendingClaimAttempt: null,
  };

  function el(id) {
    return document.getElementById(id);
  }

  function setHidden(node, hidden) {
    if (!node) {
      return;
    }
    if (hidden) {
      node.classList.add("hidden");
    } else {
      node.classList.remove("hidden");
    }
  }

  function setStatus(node, text, kind) {
    if (!node) {
      return;
    }
    if (!text) {
      node.className = "status";
      node.textContent = "";
      node.setAttribute("aria-hidden", "true");
      return;
    }
    node.className = "status visible " + (kind || "info");
    node.textContent = text;
    node.removeAttribute("aria-hidden");
  }

  function setBusy(button, busy, text) {
    if (!button) {
      return;
    }
    if (busy) {
      button.dataset.defaultText = button.dataset.defaultText || button.textContent;
      button.textContent = text || "Working...";
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
      return;
    }
    button.textContent = button.dataset.defaultText || button.textContent;
    button.disabled = button === el("btn-send") ? !claimSubmissionAvailable() : false;
    button.removeAttribute("aria-busy");
  }

  // Iter6501: the server remains the final authority; the browser must not
  // offer or initiate a POST when its public status/config is missing, invalid
  // or in a non-active mode. A stale refresh cannot reopen the gate.
  function claimPubliclyAvailable() {
    return state.publicConfigReady && state.publicStatusReady && state.publicStatusMode === "active";
  }

  function claimSubmissionAvailable() {
    return claimPubliclyAvailable() && !state.submissionInFlight &&
      !state.tokenCatalogSelectionBlocked;
  }

  function syncClaimSubmissionAvailability() {
    var button = el("btn-send");
    if (button) button.disabled = !claimSubmissionAvailable();
  }

  function isAbsoluteHTTPURLTemplate(template) {
    return /^https?:\/\//i.test(String(template || ""));
  }

  function validExplorerTemplate(template) {
    if (!template || template.indexOf("{txHash}") === -1 || !isAbsoluteHTTPURLTemplate(template)) {
      return false;
    }
    try {
      var probe = new URL(template.replace("{txHash}", "0x" + "0".repeat(64)));
      return probe.protocol === "https:" || probe.protocol === "http:";
    } catch (_) {
      return false;
    }
  }

  function txExplorerHref(txHash) {
    var hash = String(txHash || "");
    if (!/^0x[0-9a-fA-F]{64}$/.test(hash) || !state.explorerURLSafe) {
      return "";
    }
    try {
      var href = state.explorerTxURL.replace("{txHash}", encodeURIComponent(hash));
      var url = new URL(href);
      if ((url.protocol !== "https:" && url.protocol !== "http:") || !isAbsoluteHTTPURLTemplate(href)) {
        return "";
      }
      return url.href;
    } catch (_) {
      return "";
    }
  }

  function currentAddress() {
    return (el("address") && el("address").value ? el("address").value.trim() : "");
  }

  // Iter6496: a wallet signature must authorize the *current* form, not a
  // former account, token or proof mode selected while awaiting wallet UI.
  function invalidateSubmissionContext() {
    state.submissionContextGeneration++;
  }

  function submissionContext(address, tokenID, proofEnabled) {
    return { generation: state.submissionContextGeneration, address: address.toLowerCase(),
      tokenID: tokenID || "", proofEnabled: proofEnabled,
      wallet: proofEnabled ? state.wallet : null,
      walletProviderID: proofEnabled ? state.walletProviderID : "" };
  }

  function isCurrentSubmissionContext(context) {
    return context.generation === state.submissionContextGeneration &&
      currentAddress().toLowerCase() === context.address &&
      selectedTokenID() === context.tokenID &&
      !!(el("wallet-proof-enabled") && el("wallet-proof-enabled").checked) === context.proofEnabled &&
      (!context.proofEnabled || (state.wallet === context.wallet &&
        state.walletProviderID === context.walletProviderID));
  }

  function resetCaptchaToken() {
    state.captchaToken = "";
    var tokenInput = el("captcha-token");
    if (tokenInput) {
      tokenInput.value = "";
    }
  }

  function loadScriptOnce(id, src) {
    return new Promise(function (resolve, reject) {
      if (document.getElementById(id)) {
        resolve();
        return;
      }
      var script = document.createElement("script");
      script.id = id;
      script.src = src;
      script.async = true;
      script.defer = true;
      script.onload = function () { resolve(); };
      script.onerror = function () { reject(new Error("captcha script load failed")); };
      document.head.appendChild(script);
    });
  }

  function setCaptchaToken(token) {
    state.captchaToken = token || "";
    var tokenInput = el("captcha-token");
    if (tokenInput) {
      tokenInput.value = state.captchaToken;
    }
  }

  async function setupCaptcha(provider, siteKey) {
    state.captchaProvider = String(provider || "disabled").toLowerCase();
    state.captchaSiteKey = siteKey || "";
    resetCaptchaToken();

    var row = el("captcha-row");
    var widget = el("captcha-widget");
    var manual = el("captcha-manual");
    setHidden(row, !(state.captchaProvider && state.captchaProvider !== "disabled"));
    setHidden(manual, true);
    if (!widget) {
      return;
    }
    widget.innerHTML = "";

    if (!state.captchaProvider || state.captchaProvider === "disabled") {
      return;
    }
    if (state.captchaProvider === "dev") {
      setHidden(manual, false);
      setCaptchaToken("dev-bypass");
      return;
    }
    if (!state.captchaSiteKey) {
      setHidden(manual, false);
      setStatus(el("msg"), "Captcha is enabled but no public site key was provided.", "warn");
      return;
    }

    try {
      if (state.captchaProvider === "turnstile") {
        await loadScriptOnce("turnstile-api", "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit");
        if (window.turnstile && typeof window.turnstile.render === "function") {
          state.captchaWidgetID = window.turnstile.render(widget, {
            sitekey: state.captchaSiteKey,
            callback: setCaptchaToken,
            "expired-callback": resetCaptchaToken,
            "error-callback": resetCaptchaToken,
          });
          return;
        }
      }
      // Iter6430: the backend already supports reCAPTCHA site verification.
      // Supply the corresponding v2 checkbox widget, using the same single-use
      // token and expiry/reset contract as hCaptcha and Turnstile.
      if (state.captchaProvider === "recaptcha") {
        await loadScriptOnce("recaptcha-api", "https://www.google.com/recaptcha/api.js?render=explicit");
        if (window.grecaptcha && typeof window.grecaptcha.render === "function") {
          state.captchaWidgetID = window.grecaptcha.render(widget, {
            sitekey: state.captchaSiteKey,
            callback: setCaptchaToken,
            "expired-callback": resetCaptchaToken,
            "error-callback": resetCaptchaToken,
          });
          return;
        }
      }
      if (state.captchaProvider === "hcaptcha") {
        await loadScriptOnce("hcaptcha-api", "https://js.hcaptcha.com/1/api.js?render=explicit");
        if (window.hcaptcha && typeof window.hcaptcha.render === "function") {
          state.captchaWidgetID = window.hcaptcha.render(widget, {
            sitekey: state.captchaSiteKey,
            callback: setCaptchaToken,
            "expired-callback": resetCaptchaToken,
            "error-callback": resetCaptchaToken,
          });
          return;
        }
      }
      setHidden(manual, false);
    } catch (_) {
      setHidden(manual, false);
      setStatus(el("msg"), "Captcha widget could not be loaded. Retry or use a supported browser.", "warn");
    }
  }

  function refreshCaptcha() {
    resetCaptchaToken();
    // Iter6503: dev mode is an explicit backend test mode, not a third-party
    // widget. Preserve its defined test token after consuming a request.
    if (state.captchaProvider === "dev") {
      setCaptchaToken("dev-bypass");
      return;
    }
    if (state.captchaProvider === "turnstile" && window.turnstile && state.captchaWidgetID != null) {
      window.turnstile.reset(state.captchaWidgetID);
    }
    if (state.captchaProvider === "hcaptcha" && window.hcaptcha && state.captchaWidgetID != null) {
      window.hcaptcha.reset(state.captchaWidgetID);
    }
    if (state.captchaProvider === "recaptcha" && window.grecaptcha && state.captchaWidgetID != null) {
      window.grecaptcha.reset(state.captchaWidgetID);
    }
  }

  function isValidAddress(v) {
    return /^0x[0-9a-fA-F]{40}$/.test(v || "");
  }

  // Iter6493: a payment idempotency key must be unpredictable even in older
  // secure browsers without randomUUID(). Never fall back to Math.random():
  // if secure randomness is unavailable, do not submit a payment request.
  function newIdempotencyKey() {
    if (window.crypto && typeof window.crypto.randomUUID === "function") {
      return window.crypto.randomUUID();
    }
    if (!window.crypto || typeof window.crypto.getRandomValues !== "function") {
      throw Error("Secure browser randomness is unavailable");
    }
    var bytes = new Uint8Array(16);
    window.crypto.getRandomValues(bytes);
    bytes[6] = (bytes[6] & 15) | 64;
    bytes[8] = (bytes[8] & 63) | 128;
    var h = Array.prototype.map.call(bytes, function (n) {
      return n.toString(16).padStart(2, "0");
    }).join("");
    return h.slice(0, 8) + "-" + h.slice(8, 12) + "-" + h.slice(12, 16) + "-" +
      h.slice(16, 20) + "-" + h.slice(20);
  }

  function formatClaimState(status) {
    var s = String(status || "").toLowerCase();
    if (s === "received" || s === "validated") return ["Claim accepted; waiting for processing.", "info"];
    if (s === "queued") return ["Queued for processing.", "info"];
    if (s === "sending") return ["Transaction is being sent.", "info"];
    if (s === "sent") return ["Transaction sent; waiting for confirmations.", "info"];
    if (s === "confirmed") return ["Claim confirmed on-chain.", "success"];
    if (s === "failed") return ["Claim failed.", "error"];
    if (s === "rejected") return ["Claim rejected.", "warn"];
    if (s === "paused") return ["Claim paused for operator review. No automatic retry or resend is authorized.", "warn"];
    return ["Claim status: " + (status || "unknown"), "info"];
  }

  function esc(s) {
    return String(s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  async function readJSON(response) {
    try {
      return await response.json();
    } catch (_) {
      return {};
    }
  }


  function formatDecimalAmount(amountWei, decimals) {
    var raw = String(amountWei || "").trim();
    if (!/^\d+$/.test(raw)) {
      return "";
    }
    var places = Number(decimals || 0);
    if (!Number.isFinite(places) || places < 0) {
      places = 0;
    }
    if (places === 0) {
      return raw;
    }
    while (raw.length <= places) {
      raw = "0" + raw;
    }
    var whole = raw.slice(0, raw.length - places) || "0";
    var frac = raw.slice(raw.length - places).replace(/0+$/, "");
    return frac ? whole + "." + frac : whole;
  }

  function formatTokenAmount(token) {
    if (!token || !token.amount_wei) {
      return "";
    }
    var display = formatDecimalAmount(token.amount_wei, token.decimals);
    if (!display) {
      display = token.amount_wei + " base units";
    }
    return token.symbol ? display + " " + token.symbol : display;
  }

  function tokenOptionLabel(token) {
    var label = token.symbol || token.id || "Token";
    if (token.id && token.id !== label) {
      label += " (" + token.id + ")";
    }
    if (token.type) {
      label += " · " + token.type;
    }
    return label;
  }

  function selectedTokenID() {
    var select = el("token-id");
    if (!select || select.disabled || !select.value) {
      return "";
    }
    return select.value;
  }

  function selectedToken() {
    var id = selectedTokenID();
    for (var i = 0; i < state.tokens.length; i += 1) {
      if (state.tokens[i].id === id) {
        return state.tokens[i];
      }
    }
    return null;
  }

  function updateTokenStatus(text, kind) {
    var status = el("token-status");
    if (!status) {
      return;
    }
    status.textContent = text || "";
    status.className = "token-status " + (kind || "info") + (text ? "" : " hidden");
  }

  function renderTokenDetails(token) {
    var details = el("token-details");
    if (!details) {
      return;
    }
    if (!token) {
      details.innerHTML = "";
      setHidden(details, true);
      return;
    }
    var rows = [
      ["Amount", formatTokenAmount(token) || "Configured"],
      ["Type", token.type ? String(token.type).toUpperCase() : "Token"],
      ["Decimals", token.decimals != null ? String(token.decimals) : "n/a"],
    ];
    details.innerHTML = rows.map(function (r) {
      return '<div class="token-pill"><span>' + esc(r[0]) + '</span><strong>' + esc(r[1]) + '</strong></div>';
    }).join("");
    setHidden(details, false);
  }

  function updateTokenNote() {
    var note = el("token-note");
    var token = selectedToken();
    if (!note) {
      return;
    }
    if (!token) {
      note.textContent = "Default faucet token will be requested.";
      setHidden(note, true);
      renderTokenDetails(null);
      return;
    }
    var parts = [];
    parts.push("Selected " + (token.symbol || token.id));
    if (token.id) {
      parts.push("id " + token.id);
    }
    note.textContent = parts.join(" · ");
    setHidden(note, false);
    renderTokenDetails(token);
  }

  function renderTokens(tokens) {
    var row = el("token-row");
    var select = el("token-id");
    if (!row || !select) {
      return;
    }

    var previousTokenID = state.selectedTokenID;
    state.tokens = Array.isArray(tokens) ? tokens.filter(function (token) {
      return token && token.id;
    }) : [];
    // A user-selected token disappearing from the catalog is not consent to
    // send an entirely different asset. Require an explicit selection.
    var vanished = !!previousTokenID && !state.tokens.some(function (token) {
      return token.id === previousTokenID;
    });
    // Once a previously selected token disappears, another refresh may not
    // silently clear the user's explicit re-selection requirement.
    var needsSelection = vanished || (state.tokenCatalogSelectionBlocked && !previousTokenID);
    state.tokenCatalogSelectionBlocked = needsSelection;
    select.innerHTML = "";
    if (state.tokens.length === 0) {
      state.selectedTokenID = "";
      select.disabled = true;
      setHidden(row, true);
      updateTokenStatus("", "info");
      updateTokenNote();
      syncClaimSubmissionAvailability();
      return;
    }

    if (needsSelection) {
      var choose = document.createElement("option");
      choose.value = "";
      choose.textContent = "Select token again";
      select.appendChild(choose);
    }
    state.tokens.forEach(function (token) {
      var option = document.createElement("option");
      option.value = token.id;
      option.textContent = tokenOptionLabel(token);
      select.appendChild(option);
    });

    if (needsSelection) {
      select.value = "";
    } else if (state.selectedTokenID) {
      select.value = state.selectedTokenID;
    }
    if (!needsSelection && !select.value && state.tokens[0]) {
      select.value = state.tokens[0].id;
    }
    state.selectedTokenID = select.value || "";
    select.disabled = false;
    setHidden(row, false);
    updateTokenStatus(needsSelection
      ? "Your previous token is no longer available. Select a token again before requesting funds."
      : "Token catalog loaded. Select the asset to request.", needsSelection ? "warn" : "info");
    updateTokenNote();
    syncClaimSubmissionAvailability();
  }

  function renderTokenFallback(message) {
    var row = el("token-row");
    var select = el("token-id");
    var hadSelection = !!state.selectedTokenID;
    state.tokenCatalogSelectionBlocked = hadSelection || state.tokenCatalogSelectionBlocked;
    state.tokens = [];
    if (!hadSelection) state.selectedTokenID = "";
    if (select) {
      select.innerHTML = "";
      select.disabled = true;
    }
    setHidden(row, false);
    updateTokenStatus(state.tokenCatalogSelectionBlocked
      ? "Cannot verify your selected token. Refresh the catalog before submitting a claim."
      : (message || "Token catalog unavailable. Default faucet token will be requested."), "warn");
    updateTokenNote();
    syncClaimSubmissionAvailability();
  }

  async function loadTokens() {
    // Iter6516: a stale rejected FETCH or invalid JSON also belongs to its
    // original generation. Handle failures inside this scope: a caller's
    // unconditional catch must not erase a newer, healthy token catalog.
    var generation = ++state.tokenCatalogGeneration;
    var row = el("token-row");
    var select = el("token-id");
    if (select) select.disabled = true;
    setHidden(row, false);
    updateTokenStatus("Loading token catalog...", "info");
    try {
      var response = await fetch("/api/v1/tokens", { headers: { Accept: "application/json" } });
      var data = await readJSON(response);
      if (generation !== state.tokenCatalogGeneration) return;
      if (!response.ok || !data || !Array.isArray(data.tokens)) {
        throw new Error("token catalog unavailable");
      }
      renderTokens(data.tokens);
    } catch (error) {
      if (generation !== state.tokenCatalogGeneration) return;
      renderTokenFallback("Token catalog unavailable. Default faucet token will be requested.");
      throw error;
    }
  }

  async function loadConfig() {
    state.publicConfigReady = false;
    syncClaimSubmissionAvailability();
    var response = await fetch("/api/v1/config", { headers: { Accept: "application/json" } });
    var data = await readJSON(response);
    if (!response.ok || !data || typeof data !== "object" || Array.isArray(data) ||
        !Number.isSafeInteger(data.chain_id) || data.chain_id <= 0 ||
        ["disabled", "dev", "turnstile", "recaptcha", "hcaptcha"].indexOf(String(data.captcha_provider || "")) === -1) {
      throw Error("faucet configuration unavailable or invalid");
    }

    state.chainID = Number.isSafeInteger(data.chain_id) ? data.chain_id : null;
    state.networkName = typeof data.network_name === "string" ? data.network_name : "";
    state.nativeSymbol = typeof data.symbol === "string" ? data.symbol : "";
    state.walletPublicRPCURL = typeof data.wallet_public_rpc_url === "string" ? data.wallet_public_rpc_url : "";
    state.explorerTxURL = data.explorer_tx_url || "";
    state.explorerURLSafe = validExplorerTemplate(state.explorerTxURL);

    var banner = el("network-banner");
    if (data.network_name) {
      banner.textContent = "Network: " + data.network_name + (data.symbol ? " | " + data.symbol : "");
      banner.className = "network-banner visible";
    } else {
      banner.className = "network-banner";
    }

    var rows = [];
    if (data.network_name) rows.push(["Network", data.network_name]);
    if (data.symbol) rows.push(["Symbol", data.symbol]);
    if (data.amount_wei) rows.push(["Amount", data.amount_wei + (data.symbol ? " base units of " + data.symbol : " base units")]);
    if (data.cooldown_seconds != null) rows.push(["Cooldown", String(data.cooldown_seconds) + "s"]);
    if (data.dry_run != null) rows.push(["Dry Run", data.dry_run ? "yes" : "no"]);

    var configCard = el("config-card");
    var configKV = el("config-kv");
    if (rows.length > 0) {
      configKV.innerHTML = rows
        .map(function (r) {
          return '<div class="kv"><span class="key">' + esc(r[0]) + '</span><span class="val">' + esc(r[1]) + "</span></div>";
        })
        .join("");
      setHidden(configCard, false);
    } else {
      setHidden(configCard, true);
    }

    await setupCaptcha(data.captcha_provider || "disabled", data.captcha_site_key || "");
    state.publicConfigReady = true;
    syncClaimSubmissionAvailability();
  }

  async function loadPublicStatus() {
    var generation = ++state.publicStatusGeneration;
    state.publicStatusReady = false;
    syncClaimSubmissionAvailability();
    try {
      var response = await fetch("/api/v1/status", { headers: { Accept: "application/json" } });
      var data = await readJSON(response);
      if (generation !== state.publicStatusGeneration) return;
      var mode = data && typeof data.status === "string" ? data.status.toLowerCase() : "";
      if (!response.ok || ["active", "paused", "maintenance", "no_funds"].indexOf(mode) === -1) {
        throw Error("faucet status unavailable or invalid");
      }
      state.publicStatusMode = mode;
      state.publicStatusReady = true;
      var msg = "";
      if (mode === "paused") msg = "Faucet is currently paused.";
      if (mode === "maintenance") msg = "Faucet is under maintenance.";
      if (mode === "no_funds") msg = "Faucet currently has no funds.";
      setStatus(el("pause-banner"), msg, "warn");
      syncClaimSubmissionAvailability();
    } catch (err) {
      if (generation !== state.publicStatusGeneration) return;
      state.publicStatusMode = "";
      state.publicStatusReady = false;
      setStatus(el("pause-banner"), "Faucet availability cannot be verified. Refresh status before requesting funds.", "warn");
      syncClaimSubmissionAvailability();
      throw err;
    }
  }


  function claimTokenLabel(data) {
    if (!data) {
      return "Default token";
    }
    var symbol = data.token_symbol || data.symbol || "";
    var id = data.token_id || "";
    if (symbol && id && symbol !== id) {
      return symbol + " (" + id + ")";
    }
    return symbol || id || "Default token";
  }

  function claimAmountDisplay(data) {
    if (!data || !data.amount_wei) {
      return "";
    }
    var decimals = data.token_decimals;
    var symbol = data.token_symbol || data.symbol || "";
    var display = formatDecimalAmount(data.amount_wei, decimals);
    if (!display) {
      return data.amount_wei + " base units";
    }
    if (symbol) {
      display += " " + symbol;
    }
    return display + " (" + data.amount_wei + " base units)";
  }

  function renderClaimSummary(data) {
    var summary = el("claim-summary");
    if (!summary || !data) {
      return;
    }
    var status = String(data.status || "unknown");
    var tokenLabel = claimTokenLabel(data);
    var amount = claimAmountDisplay(data) || "Configured faucet amount";
    var type = data.token_type ? String(data.token_type).toUpperCase() : "DEFAULT";
    summary.innerHTML =
      '<div class="claim-summary-main">' +
        '<span class="claim-badge">' + esc(status) + '</span>' +
        '<strong>' + esc(amount) + '</strong>' +
        '<span>' + esc(tokenLabel + " · " + type) + '</span>' +
      '</div>';
    setHidden(summary, false);
  }

  function renderRows(target, rows) {
    if (!target) {
      return;
    }
    target.innerHTML = rows
      .map(function (r) {
        return '<div class="kv"><span class="key">' + esc(r[0]) + '</span><span class="val">' + esc(r[1]) + "</span></div>";
      })
      .join("");
  }

  function budgetLabel(budget) {
    if (!budget) {
      return "";
    }
    var remaining = budget.remaining_wei != null ? String(budget.remaining_wei) : "";
    var total = budget.budget_wei != null ? String(budget.budget_wei) : "";
    if (remaining && total) {
      return remaining + " of " + total + " wei remaining";
    }
    return remaining || total;
  }

  function renderAddressStatus(data) {
    var card = el("address-status-card");
    var summary = el("address-status-summary");
    var kv = el("address-status-kv");
    if (!card || !summary || !kv || !data) {
      return;
    }
    var eligible = !!data.eligible;
    var reason = data.reason || (eligible ? "eligible" : "not eligible");
    summary.innerHTML =
      '<strong>' + esc(eligible ? "Eligible to claim" : "Not eligible now") + '</strong>' +
      '<span>' + esc(reason) + '</span>';
    var rows = [];
    if (data.address) rows.push(["Address", data.address]);
    rows.push(["Eligible", eligible ? "yes" : "no"]);
    if (data.reason) rows.push(["Reason", data.reason]);
    if (data.cooldown_remaining_seconds != null) rows.push(["Cooldown Remaining", String(data.cooldown_remaining_seconds) + "s"]);
    if (data.next_eligible_time) rows.push(["Next Eligible", data.next_eligible_time]);
    if (data.default_token_id) rows.push(["Default Token", data.default_token_id]);
    if (data.daily_budget) rows.push(["Daily Budget", budgetLabel(data.daily_budget)]);
    if (Array.isArray(data.tokens) && data.tokens.length) {
      rows.push(["Tokens", data.tokens.map(function (token) {
        var label = token.symbol || token.token_id || "token";
        return label + ": " + (token.eligible ? "eligible" : (token.reason || "not eligible"));
      }).join(" | ")]);
    }
    renderRows(kv, rows);
    setHidden(card, false);
    card.focus && card.focus();
  }

  function renderHistory(data) {
    var card = el("address-history-card");
    var list = el("address-history-list");
    var status = el("address-history-status");
    if (!card || !list || !data) {
      return;
    }
    var claims = Array.isArray(data.claims) ? data.claims : [];
    if (claims.length === 0) {
      list.innerHTML = "";
      setStatus(status, "No public claims found for this address.", "info");
      setHidden(card, false);
      card.focus && card.focus();
      return;
    }
    setStatus(status, "Showing latest " + claims.length + " public claim" + (claims.length === 1 ? "" : "s") + ".", "info");
    list.innerHTML = claims.map(function (claim) {
      var href = txExplorerHref(claim.tx_hash);
      var tx = href ? '<a href="' + esc(href) + '" target="_blank" rel="noopener noreferrer">Explorer</a>' : esc(claim.tx_hash || "No transaction yet");
      // Iter6522: history entries can be inspected without re-submitting a
      // claim. Only canonical opaque IDs become active buttons, never URLs.
      var action = validLastClaimID6408(claim.id) ?
        '<button type="button" class="secondary history-inspect" data-existing-claim="' +
          esc(claim.id) + '">Check this claim</button>' : '';
      return '<article class="history-item">' +
        '<div class="history-item-header"><strong>' + esc(claim.id || "claim") + '</strong><span class="claim-badge">' + esc(claim.status || "unknown") + '</span></div>' +
        '<div class="history-meta">Token: ' + esc(claimTokenLabel(claim)) + '</div>' +
        '<div class="history-meta">Amount: ' + esc(claimAmountDisplay(claim) || claim.amount_wei || "configured") + '</div>' +
        '<div class="history-meta">Created: ' + esc(claim.created_at || "n/a") + '</div>' +
        '<div class="history-meta">Tx: ' + tx + '</div>' +
        action +
      '</article>';
    }).join("");
    setHidden(card, false);
    card.focus && card.focus();
  }

  function renderClaim(data) {
    renderClaimSummary(data);
    var rows = [];
    if (data.id) rows.push(["Claim ID", data.id]);
    if (data.status) rows.push(["Status", data.status]);
    if (data.token_id || data.token_symbol) rows.push(["Token", claimTokenLabel(data)]);
    if (data.token_type) rows.push(["Token Type", String(data.token_type).toUpperCase()]);
    if (data.address) rows.push(["Address", data.address]);
    if (data.amount_wei) rows.push(["Amount", claimAmountDisplay(data) || data.amount_wei + " base units"]);
    if (data.tx_hash) rows.push(["Tx Hash", data.tx_hash]);
    if (data.created_at) rows.push(["Created", data.created_at]);
    if (data.updated_at) rows.push(["Updated", data.updated_at]);

    renderRows(el("claim-kv"), rows);
    setHidden(el("claim-result"), false);

    var link = el("explorer-link");
    var href = txExplorerHref(data.tx_hash);
    if (href) {
      link.className = "status visible info";
      link.innerHTML = '<a href="' + esc(href) + '" target="_blank" rel="noopener noreferrer">View transaction on explorer</a>';
      return;
    }
    link.className = "status hidden";
    link.innerHTML = "";
  }

  function renderClaimError(data) {
    var code = String((data && data.code) || "claim_unavailable");
    var details = (data && data.details) || {};

    if (code === "rate_limited") {
      var retry = details.retry_after_seconds;
      var suffix = retry != null ? " Retry in " + retry + "s." : "";
      setStatus(el("msg"), "Rate limited." + suffix, "warn");
      return;
    }
    if (code === "captcha_failed") {
      setStatus(el("msg"), "Captcha verification failed. Please refresh token and retry.", "error");
      return;
    }
    if (code === "claim_rejected") {
      if (details.reason === "idempotency_key_conflict") {
        setStatus(el("msg"), "An earlier request may already use this key. Do not start a new payment request. Review the last claim or contact the operator.", "warn");
        return;
      }
      if (details.reason === "invalid_token") {
        setStatus(el("msg"), "Selected token is not available. Refresh the page and retry.", "warn");
        return;
      }
      setStatus(el("msg"), "Claim rejected by risk checks.", "warn");
      return;
    }
    if (code === "faucet_unavailable") {
      setStatus(el("msg"), "Faucet is currently unavailable.", "warn");
      return;
    }
    if (code === "claim_unavailable") {
      setStatus(el("msg"), "Claim service unavailable. Please retry shortly.", "error");
      return;
    }

    var message = (data && data.message) || "Request failed.";
    setStatus(el("msg"), message + " (" + code + ")", "error");
  }

  // Iter6488.26: only the current claim may update UI or stop polling.
  // Assign the timer before issuing the first GET: an immediate terminal
  // response must be able to cancel it, including in fast local deployments.
  function stopPolling(generation) {
    if (generation !== state.pollGeneration) return;
    if (state.pollTimer !== null) clearInterval(state.pollTimer);
    state.pollTimer = null;
    state.currentClaimID = "";
    state.pollInFlight = false;
    state.pollGeneration++;
  }

  async function pollClaim(claimID, generation) {
    if (!claimID || state.currentClaimID !== claimID || generation !== state.pollGeneration ||
        state.pollInFlight) return;
    state.pollInFlight = true;
    try {
      var response = await fetch("/api/v1/claim/" + encodeURIComponent(claimID), { headers: { Accept: "application/json" } });
      var data = await readJSON(response);
      if (state.currentClaimID !== claimID || generation !== state.pollGeneration) return;
      if (!response.ok) {
        if (response.status === 404) {
          clearLastClaim6408();
          stopPolling(generation);
        }
        return;
      }

      // Iter6502: a valid HTTP response can still be for a different claim
      // (proxy mixup, stale cache, corrupted handler output). Never replace a
      // known claim with a mismatched handle or an unrecognized status.
      var s = String(data && data.status || "").toLowerCase();
      if (!data || !validLastClaimID6408(data.id) || data.id !== claimID ||
          ["received", "validated", "queued", "sending", "sent", "confirmed", "failed", "rejected", "paused"].indexOf(s) === -1) {
        setStatus(el("msg"), "Claim status response did not match the requested claim. Retrying safely.", "warn");
        return;
      }
      renderClaim(data);
      var stateText = formatClaimState(s);
      setStatus(el("msg"), stateText[0], stateText[1]);

      if (state.statusStopSet[s]) {
        clearLastClaim6408();
        stopPolling(generation);
      } else if (s === "paused") {
        // Quarantined claims must not be polled indefinitely. Preserve their
        // handle for an explicit, read-only status check after operator review.
        stopPolling(generation);
      }
    } catch (_) {
      // Keep polling on transient errors, never on a stale claim session.
    } finally {
      if (generation === state.pollGeneration && state.currentClaimID === claimID) {
        state.pollInFlight = false;
      }
    }
  }

  function startPolling(claimID) {
    // Any newly accepted/resumed claim supersedes an in-flight manual lookup.
    state.existingClaimGeneration++;
    setBusy(el("btn-existing-claim"), false);
    stopPolling(state.pollGeneration);
    state.currentClaimID = claimID;
    var generation = state.pollGeneration;
    state.pollTimer = setInterval(function () {
      pollClaim(claimID, generation);
    }, 3000);
    pollClaim(claimID, generation);
  }

  // Iter6492: address-dependent reads are observational only. A slower response
  // for a previous address must never repaint eligibility or payment history
  // after manual edits, wallet changes or a newer lookup.
  function invalidateAddressLookups() {
    state.addressStatusGeneration++;
    state.addressHistoryGeneration++;
    setBusy(el("btn-address-status"), false);
    setBusy(el("btn-address-history"), false);
    setHidden(el("address-status-card"), true);
    setHidden(el("address-history-card"), true);
    if (el("address-history-list")) el("address-history-list").innerHTML = "";
  }

  // Iter6498: an address switch must not leave the prior recipient's claim
  // status or explorer link visible. The accepted claim handle is retained in
  // sessionStorage for explicit user-initiated resume (no automatic POST).
  function hidePriorClaimView() {
    state.existingClaimGeneration++;
    setBusy(el("btn-existing-claim"), false);
    stopPolling(state.pollGeneration);
    setHidden(el("claim-result"), true);
    var link = el("explorer-link");
    if (link) {
      link.innerHTML = "";
      setHidden(link, true);
    }
  }

  function walletChanged(address) {
    invalidateSubmissionContext();
    if (address && currentAddress().toLowerCase() !== address.toLowerCase()) {
      invalidateAddressLookups();
      hidePriorClaimView();
    }
    var connect = el("btn-wallet-connect");
    var disconnect = el("btn-wallet-disconnect");
    if (!address) setHidden(el("btn-wallet-switch-network"), true);
    if (address) {
      el("address").value = address;
      if (connect) connect.textContent = "Change Wallet Account";
      setHidden(disconnect, false);
      if (el("wallet-status")) el("wallet-status").textContent = "Connected: " + address;
    } else {
      if (connect) connect.textContent = "Connect Wallet";
      setHidden(disconnect, true);
      if (el("wallet-status")) el("wallet-status").textContent = "Manual address mode. Wallet proof requires reconnecting.";
    }
  }

  function refreshWalletProviders() {
    var select = el("wallet-provider");
    if (!select || !state.walletDiscovery) return;
    var providers = state.walletDiscovery.list();
    var selected = select.value;
    var present = providers.some(function (item) {return item.id === selected;});
    select.innerHTML = "";
    providers.forEach(function (item) {
      var option = document.createElement("option");
      option.value = item.id;
      option.textContent = item.label; // Never inject untrusted wallet metadata as markup.
      select.appendChild(option);
    });
    if (present) select.value = selected;
    else if (providers.length) select.value = providers[0].id;
    setHidden(el("wallet-provider-row"), providers.length === 0);
  }

  function setupWalletProviders() {
    if (!window.ScaviumWalletDiscovery) return;
    state.walletDiscovery = window.ScaviumWalletDiscovery.create({
      target: window, legacyProvider: window.ethereum, onChange: refreshWalletProviders,
    });
    state.walletDiscovery.start();
  }

  function resetSelectedWallet() {
    invalidateSubmissionContext();
    if (state.wallet) state.wallet.dispose();
    state.wallet = null;
    state.walletProviderID = "";
  }

  async function refreshWalletChainControl() {
    var connected = state.wallet;
    var btn = el("btn-wallet-switch-network");
    if (!connected || !connected.account() || !Number.isSafeInteger(state.chainID) || state.chainID <= 0) {
      setHidden(btn, true);
      return;
    }
    try {
      var actual = await connected.chainID();
      // A stale event from a previously selected wallet must not change this UI.
      if (state.wallet !== connected) return;
      setHidden(btn, actual === BigInt(state.chainID));
    } catch (_) {
      if (state.wallet === connected) setHidden(btn, true);
    }
  }

  async function connectWallet() {
    if (!window.ScaviumWalletAdapter) {
      setStatus(el("msg"), "Wallet adapter unavailable. Enter an address manually.", "warn");
      return;
    }
    var selected = el("wallet-provider") ? el("wallet-provider").value : "";
    var provider = state.walletDiscovery ? state.walletDiscovery.provider(selected) : window.ethereum;
    if (!state.wallet || state.walletProviderID !== selected) {
      resetSelectedWallet();
      state.walletProviderID = selected;
      state.wallet = window.ScaviumWalletAdapter.create({
        provider: provider,
        onChange: walletChanged,
        onNetworkChange: function () {
          invalidateSubmissionContext();
          refreshWalletChainControl();
        },
      });
    }
    var btn = el("btn-wallet-connect");
    setBusy(btn, true, "Connecting...");
    try {
      await state.wallet.connect();
      // Do not change networks without an explicit user action.
      await refreshWalletChainControl();
      setStatus(el("msg"), "Wallet connected. You may sign an optional ownership challenge.", "success");
    } catch (_) {
      setStatus(el("msg"), "Wallet connection failed or was declined. Manual address entry remains available.", "warn");
    } finally {
      setBusy(btn, false);
      if (btn) btn.textContent = state.wallet && state.wallet.account()
        ? "Change Wallet Account" : "Connect Wallet";
    }
  }

  async function switchWalletNetwork() {
    var btn = el("btn-wallet-switch-network");
    if (!state.wallet || !state.wallet.account() || !Number.isSafeInteger(state.chainID) || state.chainID <= 0) {
      setStatus(el("msg"), "Connect a wallet and load the faucet network before switching.", "warn");
      return;
    }
    setBusy(btn, true, "Switching...");
    try {
      await state.wallet.switchChain(BigInt(state.chainID), {
        rpcURL: state.walletPublicRPCURL, chainName: state.networkName, symbol: state.nativeSymbol,
      });
      await refreshWalletChainControl();
      setStatus(el("msg"), "Wallet network matches the faucet. You may sign the ownership challenge.", "success");
    } catch (_) {
      setStatus(el("msg"), "Wallet network switch was declined or unavailable. You can switch manually in your wallet.", "warn");
    } finally { setBusy(btn, false); }
  }

  async function signWalletClaimProof(address) {
    var wallet = state.wallet;
    if (!wallet || !wallet.account() || wallet.account().toLowerCase() !== address.toLowerCase()) {
      throw Error("Connect the wallet for this address before signing.");
    }
    if (!Number.isSafeInteger(state.chainID) || state.chainID <= 0) {
      throw Error("Faucet network chain ID unavailable. Ownership proof cannot be signed.");
    }
    var chainID = await wallet.chainID();
    if (state.wallet !== wallet || chainID !== BigInt(state.chainID)) {
      throw Error("Wallet network does not match the faucet chain. Select the correct network in your wallet.");
    }
    var response = await fetch("/api/v1/wallet/challenge", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({address: address}),
    });
    var challenge = await readJSON(response);
    if (!response.ok || !challenge || typeof challenge.id !== "string" || !challenge.id ||
        typeof challenge.message !== "string" || !challenge.message ||
        String(challenge.address || "").toLowerCase() !== address.toLowerCase()) {
      throw Error("Unable to obtain a valid faucet wallet challenge.");
    }
    if (state.wallet !== wallet) throw Error("Wallet provider changed. Please retry.");
    var signature = await wallet.sign(challenge.message, address);
    if (state.wallet !== wallet || !wallet.account() || wallet.account().toLowerCase() !== address.toLowerCase()) {
      throw Error("Wallet account changed. Please retry.");
    }
    return {wallet_challenge_id: challenge.id, wallet_signature: signature};
  }

  // Iter6403: only the *non-secret* idempotency handle survives a reload in
  // this tab after an ambiguous POST. No captcha token, challenge or signature
  // is persisted. Browsers blocking sessionStorage keep the in-memory behavior.
  var claimAttemptSessionKey6403 = "scavium-faucet-claim-attempt-v1";
  var claimAttemptLedgerKey6505 = "scavium-faucet-claim-attempts-v2";
  var claimAttemptLifetime6403 = 30 * 60 * 1000;
  var claimAttemptLedgerMax6505 = 8;

  function claimAttemptStorage6403() {
    try { return window.sessionStorage || null; } catch (_) { return null; }
  }

  // Iter6505: A single ambiguous POST must not be forgotten when the user
  // switches wallet/address and makes a separate request. Keep a bounded,
  // expiring ledger of NON-SECRET identity/idempotency handles in this tab.
  // No challenge, signature, captcha, or private RPC material is recorded.
  function validClaimAttempt6505(item) {
    return item && typeof item === "object" && typeof item.identity === "string" &&
      item.identity.length <= 256 && /^0x[0-9a-f]{40}\|/.test(item.identity) &&
      typeof item.key === "string" && /^[a-zA-Z0-9_-]{1,128}$/.test(item.key) &&
      Number.isFinite(item.at) && item.at <= Date.now() &&
      Date.now() - item.at <= claimAttemptLifetime6403;
  }

  function readClaimAttemptLedger6505() {
    var storage = claimAttemptStorage6403();
    if (!storage) return [];
    var items = [];
    try {
      var parsed = JSON.parse(storage.getItem(claimAttemptLedgerKey6505) || "[]");
      if (Array.isArray(parsed)) items = parsed;
    } catch (_) {}
    // Migrate old single-attempt storage without sacrificing other identities.
    try {
      var legacy = JSON.parse(storage.getItem(claimAttemptSessionKey6403) || "null");
      if (legacy) items.push(legacy);
    } catch (_) {}
    var seen = {};
    return items.filter(validClaimAttempt6505).sort(function (a, b) { return b.at - a.at; })
      .filter(function (item) {
        if (Object.prototype.hasOwnProperty.call(seen, item.identity)) return false;
        seen[item.identity] = true;
        return true;
      }).slice(0, claimAttemptLedgerMax6505);
  }

  function writeClaimAttemptLedger6505(items) {
    var storage = claimAttemptStorage6403();
    if (!storage) return;
    try {
      storage.setItem(claimAttemptLedgerKey6505, JSON.stringify(items));
      // The upgraded ledger is now authoritative; a stale v1 entry must not
      // resurrect an already reconciled attempt after page reload.
      storage.removeItem(claimAttemptSessionKey6403);
    } catch (_) {}
  }

  // Iter6506: only the completed identity + key may be retired. A delayed
  // response can arrive after a different address has been selected.
  function clearClaimAttempt6403(identity, key) {
    if (!identity || !key) return;
    if (state.pendingClaimAttempt && state.pendingClaimAttempt.identity === identity &&
        state.pendingClaimAttempt.key === key) state.pendingClaimAttempt = null;
    writeClaimAttemptLedger6505(readClaimAttemptLedger6505().filter(function (item) {
      return !(item.identity === identity && item.key === key);
    }));
  }

  function recoverClaimAttempt6403(identity) {
    if (state.pendingClaimAttempt && state.pendingClaimAttempt.identity === identity &&
        validClaimAttempt6505(state.pendingClaimAttempt)) return state.pendingClaimAttempt;
    var matches = readClaimAttemptLedger6505().filter(function (item) {return item.identity === identity;});
    return matches.length ? matches[0] : null;
  }

  function persistClaimAttempt6403(attempt) {
    if (!validClaimAttempt6505(attempt)) return;
    var ledger = readClaimAttemptLedger6505().filter(function (item) {
      return item.identity !== attempt.identity;
    });
    ledger.unshift({identity: attempt.identity, key: attempt.key, at: attempt.at});
    writeClaimAttemptLedger6505(ledger.slice(0, claimAttemptLedgerMax6505));
  }

  // Iter6507: surface a safely recoverable, ambiguous previous request only
  // when its exact address/token/proof identity is selected again. Do not
  // display the key or automatically submit anything on form changes.
  function remindAmbiguousAttempt6507() {
    var address = currentAddress().toLowerCase();
    if (!isValidAddress(address)) return;
    var proofEnabled = !!(el("wallet-proof-enabled") && el("wallet-proof-enabled").checked);
    var identity = address + "|" + (selectedTokenID() || "") + "|" + String(proofEnabled);
    if (recoverClaimAttempt6403(identity)) {
      setStatus(el("msg"), "An earlier request for these details may have been accepted. Submit again only with the same details to reconcile safely; no automatic retry was made.", "warn");
    }
  }

  // Iter6408: a completed POST returns a non-secret claim handle. Keep only
  // that opaque handle within the current tab so users can explicitly resume
  // status polling after reload. Never persist proof material or auto-submit.
  var lastClaimStorageKey6408 = "scavium-faucet-last-claim-v1";
  var lastClaimLifetime6408 = 24 * 60 * 60 * 1000;

  function validLastClaimID6408(value) {
    return typeof value === "string" && /^[A-Za-z0-9_-]{1,128}$/.test(value);
  }

  function loadLastClaim6408() {
    var storage = claimAttemptStorage6403();
    if (!storage) return null;
    try {
      var item = JSON.parse(storage.getItem(lastClaimStorageKey6408) || "null");
      if (item && validLastClaimID6408(item.id) && Number.isFinite(item.at) &&
          item.at <= Date.now() && Date.now() - item.at <= lastClaimLifetime6408) {
        return item;
      }
    } catch (_) {}
    return null;
  }

  function refreshResumeClaim6408() {
    setHidden(el("btn-resume-claim"), !loadLastClaim6408());
  }

  function clearLastClaim6408() {
    var storage = claimAttemptStorage6403();
    if (storage) { try { storage.removeItem(lastClaimStorageKey6408); } catch (_) {} }
    refreshResumeClaim6408();
  }

  function saveLastClaim6408(id) {
    if (!validLastClaimID6408(id)) return;
    var storage = claimAttemptStorage6403();
    if (storage) {
      try { storage.setItem(lastClaimStorageKey6408, JSON.stringify({id: id, at: Date.now()})); } catch (_) {}
    }
    refreshResumeClaim6408();
  }

  function resumeLastClaim6408() {
    var item = loadLastClaim6408();
    if (!item) {
      clearLastClaim6408();
      return;
    }
    setStatus(el("msg"), "Checking last accepted claim without submitting another request...", "info");
    startPolling(item.id);
  }

  async function submitClaim(ev) {
    ev.preventDefault();
    if (!claimSubmissionAvailable()) {
      setStatus(el("msg"), "Faucet availability is not confirmed. Refresh status before requesting funds.", "warn");
      return;
    }
    // Iter6494: blocking the button is not a mutual-exclusion mechanism.
    // Enter, wallet callbacks or duplicate events may still submit a second
    // claim while a proof/signature/POST remains outstanding.
    if (state.submissionInFlight) return;

    var addr = el("address").value.trim();
    if (!addr) {
      setStatus(el("msg"), "Please enter an address.", "error");
      return;
    }
    if (!isValidAddress(addr)) {
      setStatus(el("msg"), "Invalid Ethereum address format.", "error");
      return;
    }

    var body = { address: addr };
    var tokenID = selectedTokenID();
    if (tokenID) {
      body.token_id = tokenID;
    }
    var captchaToken = state.captchaToken || el("captcha-token").value.trim();
    if (state.captchaProvider && state.captchaProvider !== "disabled" && !captchaToken) {
      setStatus(el("msg"), "Please complete the captcha challenge.", "error");
      return;
    }
    if (captchaToken) {
      body.captcha_token = captchaToken;
    }

    // Iter6393: an HTTP transport failure may occur AFTER the server created
    // the claim. Reuse its idempotency key on the next explicit user retry,
    // but never across a different address, token, or proof mode.
    var proofEnabled = !!(el("wallet-proof-enabled") && el("wallet-proof-enabled").checked);
    var identity = addr.toLowerCase() + "|" + (tokenID || "") + "|" + String(proofEnabled);
    var context = submissionContext(addr, tokenID, proofEnabled);
    if (!state.pendingClaimAttempt || state.pendingClaimAttempt.identity !== identity) {
      var recoveredAttempt = recoverClaimAttempt6403(identity);
      if (recoveredAttempt) {
        state.pendingClaimAttempt = recoveredAttempt;
      } else {
        try {
          state.pendingClaimAttempt = { identity: identity, key: newIdempotencyKey(), at: Date.now() };
        } catch (_) {
          // Fail locally before wallet signing, captcha consumption or HTTP POST.
          setStatus(el("msg"), "Secure browser randomness is unavailable. Use a secure browser to request funds.", "error");
          return;
        }
      }
    }
    var attemptKey = state.pendingClaimAttempt.key;
    var requestStarted = false;

    var submitBtn = el("btn-send");
    state.submissionInFlight = true;
    setBusy(submitBtn, true, "Submitting...");
    setStatus(el("msg"), "Submitting claim...", "info");

    try {
      if (el("wallet-proof-enabled") && el("wallet-proof-enabled").checked) {
        setStatus(el("msg"), "Requesting a one-time wallet signature...", "info");
        var proof = await signWalletClaimProof(addr);
        body.wallet_challenge_id = proof.wallet_challenge_id;
        body.wallet_signature = proof.wallet_signature;
      }
      // A pending wallet challenge or sign operation may outlive a form edit.
      // Stop before POST; no request was sent and no key was persisted.
      if (!isCurrentSubmissionContext(context)) {
        throw Error("Claim details or wallet changed while signing. Please review and retry.");
      }
      // Iter6504: public maintenance/pause can begin while a wallet signature
      // dialog is open. Recheck availability after every awaited proof step,
      // before any durable POST or idempotency-handle persistence.
      if (!claimPubliclyAvailable()) {
        throw Error("Faucet availability changed while signing. Refresh status and retry.");
      }
      requestStarted = true;
      persistClaimAttempt6403(state.pendingClaimAttempt);
      var response = await fetch("/api/v1/claim", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": attemptKey,
        },
        body: JSON.stringify(body),
      });
      var data = await readJSON(response);
      setBusy(submitBtn, false);

      if (!response.ok) {
        // A 5xx response does not prove that the server failed to persist the
        // claim. Preserve the retry key; 4xx responses are definitive rejects.
        // Iter6506: idempotency_key_conflict can mean a previously accepted
        // request exists under this key. Do not mint a different key while
        // the prior outcome is unresolved; that could authorize a new claim.
        var keyConflict = data && data.code === "claim_rejected" && data.details &&
          data.details.reason === "idempotency_key_conflict";
        if (response.status < 500 && !keyConflict) clearClaimAttempt6403(identity, attemptKey);
        if (isCurrentSubmissionContext(context)) {
          renderClaimError(data);
        } else {
          setStatus(el("msg"), "Previous claim finished after details changed. Review the current form before retrying.", "warn");
        }
        return;
      }

      // Iter6497: an HTTP 2xx with missing/malformed claim handle (or a
      // different recipient) is ambiguous: do NOT destroy the retry key.
      // A repeated POST with that same key is the only safe way to reconcile.
      var claimID = data && (data.id || data.claim_id);
      // Iter6517: an accepted HTTP status alone does not establish a durable
      // claim result. If the returned lifecycle status is missing or unknown,
      // retain the original idempotency key for explicit reconciliation.
      var acceptedStatus = data && typeof data.status === "string" ? data.status.toLowerCase() : "";
      if (!validLastClaimID6408(claimID) ||
          ["received", "validated", "queued", "sending", "sent", "confirmed", "failed", "rejected", "paused"].indexOf(acceptedStatus) === -1 ||
          (data.address && String(data.address).toLowerCase() !== addr.toLowerCase())) {
        setStatus(el("msg"), "Claim response has no matching claim ID. The request may have been accepted. Retry unchanged details to reconcile safely.", "warn");
        return;
      }

      clearClaimAttempt6403(identity, attemptKey);
      saveLastClaim6408(claimID);
      // Iter6498: a valid POST can complete after the user switched to
      // another address. Retain the accepted claim for explicit resume, but
      // never paint the old recipient's result over the new form.
      if (!isCurrentSubmissionContext(context)) {
        setStatus(el("msg"), "Previous claim accepted. Use Resume Last Claim to view its status without a new payment request.", "info");
        return;
      }
      renderClaim(data);
      var stateText = formatClaimState(acceptedStatus);
      setStatus(el("msg"), stateText[0], stateText[1]);
      startPolling(claimID);
    } catch (err) {
      setBusy(submitBtn, false);
      // A pre-POST signing failure must not discard an older ambiguous
      // attempt recovered from this tab. The key is safe to reuse unchanged.
      if (proofEnabled) {
        var msg = requestStarted
          ? "Claim response unavailable after signing. Retry the same address and token to check safely."
          : err && err.message && /wallet|chain|challenge|network|changed/i.test(err.message)
            ? err.message : "Unable to sign wallet proof or submit claim. Retry the one-time challenge.";
        setStatus(el("msg"), msg, "error");
      } else {
        setStatus(el("msg"), requestStarted
          ? "Claim response unavailable. Retry the same address and token to safely check the result."
          : "Network error while submitting claim.", "error");
      }
    } finally {
      // Iter6503: a POST may consume a single-use captcha even if the HTTP
      // answer is malformed or lost. A retry must obtain a fresh human token
      // while keeping the original idempotency key (never blindly resubmit).
      try {
        if (requestStarted) refreshCaptcha();
      } catch (_) {
        // A broken third-party widget must not strand the singleflight guard
        // or silently reuse a potentially consumed CAPTCHA token.
        resetCaptchaToken();
      } finally {
        state.submissionInFlight = false;
        setBusy(submitBtn, false);
      }
    }
  }

  // Iter6521: inspect an EXISTING claim from a fresh browser session. This
  // path is independent of payment availability, CAPTCHA and wallet proof.
  // It performs exactly one public GET: never POST, persist, or start polling.
  async function inspectExistingClaim6521(claimID) {
    var input = el("existing-claim-id");
    var id = String(claimID == null ? (input ? input.value : "") : claimID).trim();
    if (!validLastClaimID6408(id)) {
      setStatus(el("msg"), "Enter a valid existing claim ID (letters, digits, _ or -).", "error");
      return;
    }
    if (input) input.value = id;
    // Supersede any earlier request and the old automatic poll. A late reply
    // must not repaint another claim or a different form state.
    hidePriorClaimView();
    var generation = state.existingClaimGeneration;
    var btn = el("btn-existing-claim");
    setBusy(btn, true, "Checking...");
    setStatus(el("msg"), "Checking an existing claim. No new payment is requested.", "info");
    function current() {
      return generation === state.existingClaimGeneration &&
        (!input || input.value.trim() === id);
    }
    try {
      var response = await fetch("/api/v1/claim/" + encodeURIComponent(id), {
        method: "GET", cache: "no-store", headers: { Accept: "application/json" },
      });
      var data = await readJSON(response);
      if (!current()) return;
      if (!response.ok) {
        setStatus(el("msg"), response.status === 404 ?
          "Existing claim not found. Check the ID." : "Existing claim status unavailable. Retry the lookup.", "warn");
        return;
      }
      var status = data && typeof data.status === "string" ? data.status.toLowerCase() : "";
      if (!data || data.id !== id ||
          ["received", "validated", "queued", "sending", "sent", "confirmed", "failed", "rejected", "paused"].indexOf(status) === -1 ||
          (data.address && !isValidAddress(data.address))) {
        setStatus(el("msg"), "Existing claim response did not match the requested ID. Nothing was changed.", "error");
        return;
      }
      renderClaim(data);
      var stateText = formatClaimState(status);
      setStatus(el("msg"), "Existing claim (read-only): " + stateText[0], stateText[1]);
      var card = el("claim-result");
      if (card && card.focus) card.focus();
    } catch (_) {
      if (current()) setStatus(el("msg"), "Existing claim lookup unavailable. Retry without submitting a payment.", "warn");
    } finally {
      if (current()) setBusy(btn, false);
    }
  }

  async function loadAddressStatus() {
    var addr = currentAddress();
    if (!addr || !isValidAddress(addr)) {
      invalidateAddressLookups();
      setStatus(el("msg"), "Enter a valid address before checking eligibility.", "error");
      return;
    }
    var generation = ++state.addressStatusGeneration;
    var btn = el("btn-address-status");
    setBusy(btn, true, "Checking...");
    setHidden(el("address-status-card"), true);
    setStatus(el("msg"), "Checking address eligibility...", "info");
    function current() {
      return generation === state.addressStatusGeneration &&
        currentAddress().toLowerCase() === addr.toLowerCase();
    }
    try {
      var response = await fetch("/api/v1/address/" + encodeURIComponent(addr) + "/status", { headers: { Accept: "application/json" } });
      var data = await readJSON(response);
      if (!current()) return;
      if (!response.ok) {
        renderClaimError(data);
        return;
      }
      if (data.address && String(data.address).toLowerCase() !== addr.toLowerCase()) {
        setStatus(el("msg"), "Eligibility response address mismatch. Retry.", "error");
        return;
      }
      renderAddressStatus(data);
      setStatus(el("msg"), "Eligibility updated.", "success");
    } catch (_) {
      if (current()) setStatus(el("msg"), "Unable to load address eligibility.", "error");
    } finally {
      if (generation === state.addressStatusGeneration) setBusy(btn, false);
    }
  }

  async function loadAddressHistory() {
    var addr = currentAddress();
    if (!addr || !isValidAddress(addr)) {
      invalidateAddressLookups();
      setStatus(el("msg"), "Enter a valid address before viewing history.", "error");
      return;
    }
    var generation = ++state.addressHistoryGeneration;
    var btn = el("btn-address-history");
    setBusy(btn, true, "Loading...");
    if (el("address-history-list")) el("address-history-list").innerHTML = "";
    setStatus(el("address-history-status"), "Loading address history...", "info");
    setHidden(el("address-history-card"), false);
    setStatus(el("msg"), "Loading address history...", "info");
    function current() {
      return generation === state.addressHistoryGeneration &&
        currentAddress().toLowerCase() === addr.toLowerCase();
    }
    try {
      var response = await fetch("/api/v1/address/" + encodeURIComponent(addr) + "/history?limit=10&offset=0", { headers: { Accept: "application/json" } });
      var data = await readJSON(response);
      if (!current()) return;
      if (!response.ok) {
        setStatus(el("address-history-status"), "Address history unavailable. Please retry shortly.", "error");
        renderClaimError(data);
        return;
      }
      // Iter6502: reject an entire cross-recipient history, not just its
      // envelope. No item from another address should ever be rendered.
      var claims = data && data.claims;
      if ((data.address && String(data.address).toLowerCase() !== addr.toLowerCase()) ||
          !Array.isArray(claims) || claims.some(function (claim) {
            return !claim || typeof claim !== "object" ||
              (claim.address && String(claim.address).toLowerCase() !== addr.toLowerCase());
          })) {
        setStatus(el("address-history-status"), "Address history response mismatch. Retry.", "error");
        setStatus(el("msg"), "Address history response mismatch.", "error");
        return;
      }
      renderHistory(data);
      setStatus(el("msg"), "Address history loaded.", "success");
    } catch (_) {
      if (current()) {
        setStatus(el("address-history-status"), "Address history unavailable. Please retry shortly.", "error");
        setStatus(el("msg"), "Unable to load address history.", "error");
      }
    } finally {
      if (generation === state.addressHistoryGeneration) setBusy(btn, false);
    }
  }

  function bindEvents() {
    el("address").addEventListener("input", function () {
      invalidateAddressLookups();
      invalidateSubmissionContext();
      hidePriorClaimView();
      remindAmbiguousAttempt6507();
    });
    var proofBox = el("wallet-proof-enabled");
    if (proofBox) proofBox.addEventListener("change", function () {
      invalidateSubmissionContext();
      remindAmbiguousAttempt6507();
    });
    el("claim-form").addEventListener("submit", submitClaim);
    el("btn-resume-claim").addEventListener("click", resumeLastClaim6408);
    el("btn-existing-claim").addEventListener("click", function () {
      inspectExistingClaim6521();
    });
    el("existing-claim-id").addEventListener("input", function () {
      state.existingClaimGeneration++;
      setBusy(el("btn-existing-claim"), false);
      hidePriorClaimView();
    });
    el("btn-wallet-connect").addEventListener("click", connectWallet);
    el("btn-wallet-switch-network").addEventListener("click", switchWalletNetwork);
    var walletProvider = el("wallet-provider");
    if (walletProvider) walletProvider.addEventListener("change", function () {
      resetSelectedWallet(); // Switching provider invalidates any pending signature.
      walletChanged("");
    });
    el("btn-wallet-disconnect").addEventListener("click", function () {
      if (state.wallet) state.wallet.disconnect();
      setStatus(el("msg"), "Manual address mode. You can enter any valid address.", "info");
    });
    el("btn-refresh").addEventListener("click", function () {
      loadPublicStatus().catch(function () {
        setStatus(el("msg"), "Unable to refresh status.", "warn");
      });
      loadTokens().catch(function () {
        setStatus(el("msg"), "Token catalog refresh failed. Please retry.", "warn");
      });
      if (state.currentClaimID) {
        pollClaim(state.currentClaimID, state.pollGeneration);
      }
    });
    el("btn-address-status").addEventListener("click", function () {
      loadAddressStatus();
    });
    el("btn-address-history").addEventListener("click", function () {
      loadAddressHistory();
    });
    // Delegated event: history is rendered asynchronously using escaped IDs.
    // Clicking never calls the claim submission handler or persists a key.
    el("address-history-list").addEventListener("click", function (event) {
      var target = event && event.target;
      var button = target && typeof target.closest === "function" ?
        target.closest("button[data-existing-claim]") : null;
      if (!button || !el("address-history-list").contains(button)) return;
      var id = button.getAttribute("data-existing-claim");
      if (validLastClaimID6408(id)) inspectExistingClaim6521(id);
    });
    var tokenSelect = el("token-id");
    if (tokenSelect) {
      tokenSelect.addEventListener("change", function () {
        state.selectedTokenID = tokenSelect.value || "";
        state.tokenCatalogSelectionBlocked = !state.selectedTokenID;
        syncClaimSubmissionAvailability();
        invalidateSubmissionContext();
        updateTokenNote();
        remindAmbiguousAttempt6507();
      });
    }
  }

  async function init() {
    syncClaimSubmissionAvailability();
    bindEvents();
    refreshResumeClaim6408();
    setupWalletProviders();
    try {
      await loadConfig();
    } catch (_) {
      setStatus(el("msg"), "Unable to load faucet config.", "warn");
    }
    try {
      await loadTokens();
    } catch (_) {
      setStatus(el("msg"), "Token catalog unavailable. Please retry.", "warn");
    }
    try {
      await loadPublicStatus();
    } catch (_) {
      setStatus(el("msg"), "Unable to load faucet status.", "warn");
    }
  }

  window.addEventListener("DOMContentLoaded", init);
})();
