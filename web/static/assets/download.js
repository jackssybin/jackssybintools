(() => {
  const page = document.querySelector("[data-download-page]");
  if (!page) return;
  const resource = page.dataset.resource;
  const policy = page.dataset.policy;
  const status = document.querySelector("#delivery-status");
  const startButton = document.querySelector("#start-delivery");
  const pairingPanel = document.querySelector("#pairing-panel");
  const pairingCode = document.querySelector("#pairing-code");
  const fallback = document.querySelector("#delivery-fallback");
  const storageKey = `tools_pairing_${resource}`;
  let selectedKind = "file";
  let selectedFileID = 0;
  let pollTimer;
  let pollGeneration = 0;

  const choices = [...document.querySelectorAll(".delivery-choice")];
  if (choices.length) {
    selectedKind = choices[0].dataset.kind;
    selectedFileID = Number(choices[0].dataset.fileId || 0);
    choices[0].classList.add("active");
  }
  choices.forEach((choice) => choice.addEventListener("click", () => {
    choices.forEach((item) => item.classList.remove("active"));
    choice.classList.add("active");
    selectedKind = choice.dataset.kind;
    selectedFileID = Number(choice.dataset.fileId || 0);
  }));

  async function api(path, options = {}) {
    const response = await fetch(path, {
      ...options,
      credentials: "same-origin",
      headers: options.body ? { "Content-Type": "application/json" } : undefined,
    });
    const payload = await response.json().catch(() => ({}));
    if (!response.ok) {
      const error = new Error(payload.error?.message || "请求失败，请稍后重试");
      error.status = response.status;
      throw error;
    }
    return payload;
  }

  async function hasSession() {
    if (policy === "public") return true;
    try {
      const session = await api("/api/auth/session");
      return session.authenticated === true;
    } catch (_) {
      return false;
    }
  }

  function track(name) {
    if (typeof window.toolsTrack === "function") window.toolsTrack(name, resource);
  }

  function attribution() {
    if (typeof window.toolsAttribution === "function") return window.toolsAttribution();
    return { entry: "direct", channel: "" };
  }

  function cancelPolling() {
    pollGeneration += 1;
    if (pollTimer) window.clearTimeout(pollTimer);
    pollTimer = undefined;
  }

  function showPairingPanel() {
    pairingPanel.hidden = false;
    if (pairingPanel.querySelector("[data-wechat-qr]")) track("wechat_qr_view");
  }

  function showFallback(url, kind) {
    fallback.replaceChildren();
    const link = document.createElement("a");
    link.className = "button secondary-light";
    link.href = url;
    link.textContent = kind === "cloud_drive" ? "如果没有自动打开，请点击打开网盘" : "如果没有自动下载，请点击打开文件";
    fallback.append(link);
  }

  async function issueDelivery() {
    status.textContent = "验证已通过，正在创建短时交付授权…";
    try {
      const payload = await api("/api/deliveries", {
        method: "POST",
        body: JSON.stringify({ resource, kind: selectedKind, fileId: selectedFileID, ...attribution() }),
      });
      const grant = payload.delivery;
      if (!grant?.url?.startsWith("/api/deliveries/")) throw new Error("交付地址不正确");
      showFallback(grant.url, grant.kind);
      status.textContent = grant.kind === "cloud_drive" ? "正在打开网盘交付页…" : "正在发起文件下载；部分微信版本会改为打开文件。";
      window.location.assign(grant.url);
    } catch (error) {
      if (error.status === 401) {
        status.textContent = "登录已失效，请重新验证。";
        startButton.disabled = false;
      } else {
        status.textContent = error.message;
        startButton.disabled = false;
      }
    }
  }

  async function poll(id, generation) {
    if (generation !== pollGeneration) return;
    try {
      const payload = await api(`/api/auth/pairings/${id}`);
      if (generation !== pollGeneration) return;
      const pairing = payload.pairing;
      if (pairing.status === "logged_in") {
        sessionStorage.removeItem(storageKey);
        await issueDelivery();
        return;
      }
      if (pairing.status === "expired" || pairing.status === "cancelled") {
        sessionStorage.removeItem(storageKey);
        status.textContent = "配对码已过期，请重新获取。";
        startButton.disabled = false;
        return;
      }
      status.textContent = "等待公众号确认配对…";
      pollTimer = window.setTimeout(() => poll(id, generation), 2000);
    } catch (error) {
      if (generation !== pollGeneration) return;
      status.textContent = error.message;
      startButton.disabled = false;
    }
  }

  async function start() {
    cancelPolling();
    track("download_click");
    startButton.disabled = true;
    fallback.replaceChildren();
    if (await hasSession()) {
      await issueDelivery();
      return;
    }
    if (/MicroMessenger/i.test(navigator.userAgent)) {
      track("auth_prompt_open");
      status.textContent = "请在公众号「日拱一卒」中发送本页资源口令，再打开收到的一次性链接；也可以发送“登录”获取手动验证码。";
      document.querySelector(".manual-login").open = true;
      startButton.disabled = false;
      return;
    }
    track("auth_prompt_open");
    try {
      const payload = await api("/api/auth/pairings", {
        method: "POST", body: JSON.stringify({ resource, ...attribution() }),
      });
      const pairing = payload.pairing;
      pairingCode.textContent = pairing.code;
      showPairingPanel();
      sessionStorage.setItem(storageKey, String(pairing.id));
      status.textContent = "请在公众号发送配对码；不要关闭本页面。";
      poll(pairing.id, pollGeneration);
    } catch (error) {
      status.textContent = error.message;
      startButton.disabled = false;
    }
  }

  startButton.addEventListener("click", start);
  document.querySelector("#copy-pairing-code").addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(pairingCode.textContent);
      status.textContent = "配对码已复制，请切换到微信发送。";
    } catch (_) {
      status.textContent = "请长按或选中配对码复制。";
    }
  });

  document.querySelector("#manual-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    const input = document.querySelector("#manual-code");
    cancelPolling();
    try {
      await api("/api/auth/manual", { method: "POST", body: JSON.stringify({ code: input.value.trim() }) });
      sessionStorage.removeItem(storageKey);
      pairingPanel.hidden = true;
      await issueDelivery();
    } catch (error) {
      status.textContent = error.message;
      const pending = sessionStorage.getItem(storageKey);
      if (pending) poll(Number(pending), pollGeneration);
    }
  });

  const params = new URLSearchParams(window.location.search);
  if (params.get("auth") === "success") {
    window.history.replaceState({}, "", window.location.pathname);
    start();
  } else {
    const pending = sessionStorage.getItem(storageKey);
    if (pending) {
      showPairingPanel();
      pairingCode.textContent = "请使用刚才获取的配对码";
      startButton.disabled = true;
      poll(Number(pending), pollGeneration);
    }
  }
})();
