const loginPanel = document.querySelector("#login-panel");
const dashboardPanel = document.querySelector("#dashboard-panel");
const loginForm = document.querySelector("#login-form");
const loginError = document.querySelector("#login-error");
const resourceForm = document.querySelector("#resource-form");
const deliveryPanel = document.querySelector("#delivery-panel");
const globalMessage = document.querySelector("#global-message");
const state = { resources: [], categories: [], tags: [], selected: null, importDraft: null, pendingCloudDrive: null };

function cookieValue(name) {
  const prefix = `${name}=`;
  const item = document.cookie.split("; ").find((value) => value.startsWith(prefix));
  return item ? decodeURIComponent(item.slice(prefix.length)) : "";
}

async function api(path, options = {}) {
  const headers = new Headers(options.headers || {});
  if (options.body && !(options.body instanceof FormData)) headers.set("Content-Type", "application/json");
  if (options.method && options.method !== "GET") headers.set("X-CSRF-Token", cookieValue("tools_admin_csrf"));
  const response = await fetch(path, { ...options, headers, credentials: "same-origin" });
  const payload = await response.json().catch(() => ({}));
  if (!response.ok) {
    const error = new Error(payload.error?.message || "请求失败");
    error.status = response.status;
    throw error;
  }
  return payload;
}

function showMessage(message, isError = false) {
  globalMessage.textContent = message;
  globalMessage.classList.toggle("error", isError);
}

function showLogin() {
  dashboardPanel.hidden = true;
  loginPanel.hidden = false;
}

async function showDashboard() {
  const session = await api("/api/admin/me");
  const [health, audit, resources, categories, tags, wechatSettings, wechatRules, analytics] = await Promise.all([
    api("/api/health/ready"),
    session.user.role === "admin" ? api("/api/admin/audit") : Promise.resolve({ entries: [] }),
    api("/api/admin/resources"),
    api("/api/admin/categories"),
    api("/api/admin/tags"),
    api("/api/admin/wechat/settings"),
    api("/api/admin/wechat/rules"),
    api("/api/admin/analytics"),
  ]);
  state.resources = resources.resources;
  state.categories = categories.categories;
  state.tags = tags.tags;
  document.querySelector("#current-username").textContent = session.user.username;
  document.querySelector("#current-role").textContent = session.user.role;
  document.querySelector("#session-expiry").textContent = new Date(session.expiresAt).toLocaleString("zh-CN");
  document.querySelector("#health-status").textContent = health.status === "ok" ? "数据库与服务正常" : "服务不可用";
  document.querySelector(".audit-panel").hidden = session.user.role !== "admin";
  renderAudit(audit.entries);
  renderTaxonomyOptions();
  renderResources();
  const settingsForm = document.querySelector("#wechat-settings-form");
  settingsForm.elements.namedItem("welcome").value = wechatSettings.welcome;
  settingsForm.elements.namedItem("default").value = wechatSettings.default;
  document.querySelector("#wechat-callback-status").textContent = wechatSettings.callbackEnabled ? "消息推送回调已启用" : "消息推送回调未启用；本地配对与交付接口仍可用于测试";
  renderWechatRules(wechatRules.rules);
  renderAnalytics(analytics);
  resetResourceForm();
  loginPanel.hidden = true;
  dashboardPanel.hidden = false;
}

function renderAnalytics(report) {
  const form = document.querySelector("#analytics-filter");
  ["from", "to", "resource", "entry", "channel"].forEach((name) => {
    form.elements.namedItem(name).value = report[name] || "";
  });
  const labels = {
    resource_view: "资源访问", download_click: "下载点击", auth_prompt_open: "验证提示",
    wechat_qr_view: "二维码展示", wechat_pair_start: "配对创建", wechat_pair_success: "配对成功",
    login: "网站登录", download_result: "文件开始交付", cloud_link_click: "网盘中转打开",
  };
  const cards = report.funnel.map((metric) => {
    const card = document.createElement("article");
    card.className = "metric-card";
    const title = document.createElement("strong");
    title.textContent = labels[metric.event] || metric.event;
    const count = document.createElement("span");
    count.textContent = String(metric.count);
    const visitors = document.createElement("small");
    visitors.textContent = `匿名去重 ${metric.visitors}`;
    card.append(title, count, visitors);
    return card;
  });
  document.querySelector("#analytics-funnel").replaceChildren(...cards);
  renderBreakdown("#analytics-daily", report.daily);
  renderBreakdown("#analytics-resources", report.resources);
  renderBreakdown("#analytics-entries", report.entries);
  renderBreakdown("#analytics-channels", report.channels);
}

function renderBreakdown(selector, entries) {
  const rows = entries.map((entry) => {
    const row = document.createElement("tr");
    [entry.value, entry.count, entry.visitors].forEach((value) => {
      const cell = document.createElement("td");
      cell.textContent = String(value);
      row.append(cell);
    });
    return row;
  });
  if (!rows.length) {
    const row = document.createElement("tr");
    const cell = document.createElement("td");
    cell.colSpan = 3;
    cell.textContent = "当前筛选条件下暂无数据";
    row.append(cell);
    rows.push(row);
  }
  document.querySelector(selector).replaceChildren(...rows);
}

function renderAudit(entries) {
  document.querySelector("#audit-rows").replaceChildren(...entries.map((entry) => {
    const row = document.createElement("tr");
    [entry.createdAt, entry.action, `${entry.objectType} ${entry.objectId}`.trim(), entry.requestId].forEach((value) => {
      const cell = document.createElement("td");
      cell.textContent = value;
      row.append(cell);
    });
    return row;
  }));
}

function renderResources() {
  const rows = state.resources.map((item) => {
    const row = document.createElement("tr");
    [item.title, item.keyword, item.status, new Date(item.updatedAt).toLocaleString("zh-CN")].forEach((value) => {
      const cell = document.createElement("td");
      cell.textContent = value;
      row.append(cell);
    });
    const actions = document.createElement("td");
    actions.className = "row-actions";
    const edit = document.createElement("button");
    edit.type = "button";
    edit.className = "small secondary";
    edit.textContent = "编辑与交付";
    edit.addEventListener("click", () => selectResource(item.id));
    actions.append(edit);
    row.append(actions);
    return row;
  });
  document.querySelector("#resource-rows").replaceChildren(...rows);
}

function renderTaxonomyOptions() {
  const render = (selector, items, kind) => {
    const selectedIDs = new Set(state.selected?.[kind] || []);
    const options = items.map((item) => {
      const label = document.createElement("label");
      const checkbox = document.createElement("input");
      checkbox.type = "checkbox";
      checkbox.value = item.id;
      checkbox.checked = selectedIDs.has(item.id);
      checkbox.dataset.taxonomy = kind;
      label.append(checkbox, document.createTextNode(item.name));
      return label;
    });
    document.querySelector(selector).replaceChildren(...options);
  };
  render("#category-options", state.categories, "categoryIds");
  render("#tag-options", state.tags, "tagIds");
}

function selectedTaxonomy(kind) {
  return [...document.querySelectorAll(`input[data-taxonomy="${kind}"]:checked`)].map((input) => Number(input.value));
}

function resetResourceForm() {
  state.selected = null;
  state.pendingCloudDrive = null;
  resourceForm.reset();
  resourceForm.elements.namedItem("versionLabel").value = "v1";
  resourceForm.elements.namedItem("coverUrl").value = "/assets/life-cover.svg";
  document.querySelector("#editor-title").textContent = "新建资源";
  document.querySelector("#selected-resource").textContent = "先保存资源，再配置交付";
  deliveryPanel.hidden = true;
  renderTaxonomyOptions();
}

async function selectResource(id, scroll = true) {
  try {
    const payload = await api(`/api/admin/resources/${id}`);
    state.selected = payload.resource;
    Object.entries(state.selected).forEach(([name, value]) => {
      const field = resourceForm.elements.namedItem(name);
      if (!field || name === "featured") return;
      field.value = value ?? "";
    });
    resourceForm.elements.namedItem("versionLabel").value = state.selected.currentVersion?.label || "v1";
    resourceForm.elements.namedItem("upstreamCommit").value = state.selected.currentVersion?.upstreamCommit || "";
    resourceForm.elements.namedItem("featured").checked = state.selected.featured;
    document.querySelector("#editor-title").textContent = `编辑：${state.selected.title}`;
    document.querySelector("#selected-resource").textContent = `ID ${state.selected.id} · ${state.selected.status}`;
    renderTaxonomyOptions();
    renderDeliveries();
    if (state.selected.currentVersion?.cloudDrive) {
      document.querySelector("#cloud-form").elements.namedItem("replyMode").value = state.selected.currentVersion.cloudDrive.replyMode || "redirect";
    }
    deliveryPanel.hidden = false;
    if (scroll) resourceForm.scrollIntoView({ behavior: "smooth", block: "start" });
  } catch (error) {
    showMessage(error.message, true);
  }
}

function resourceInput() {
  const value = (name) => resourceForm.elements.namedItem(name).value;
  return {
    slug: value("slug"), type: value("type"), title: value("title"), keyword: value("keyword"),
    summary: value("summary"), detail: value("detail"), coverUrl: value("coverUrl"),
    downloadPolicy: value("downloadPolicy"), versionLabel: value("versionLabel"),
    upstreamCommit: value("upstreamCommit"), changeNote: value("changeNote"),
    sourceName: value("sourceName"), sourceUrl: value("sourceUrl"),
    licenseName: value("licenseName"), licenseUrl: value("licenseUrl"),
    seoTitle: value("seoTitle"), seoDescription: value("seoDescription"),
    featured: resourceForm.elements.namedItem("featured").checked,
    categoryIds: selectedTaxonomy("categoryIds"), tagIds: selectedTaxonomy("tagIds"),
  };
}

async function refreshResources() {
  const payload = await api("/api/admin/resources");
  state.resources = payload.resources;
  renderResources();
}

resourceForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  try {
    const id = state.selected?.id;
    const pendingCloudDrive = id ? null : state.pendingCloudDrive;
    const payload = await api(id ? `/api/admin/resources/${id}` : "/api/admin/resources", {
      method: id ? "PUT" : "POST", body: JSON.stringify(resourceInput()),
    });
    let saved = payload.resource;
    if (pendingCloudDrive) {
      try {
        const cloudPayload = await api(`/api/admin/resources/${saved.id}/cloud-drive`, {
          method: "PUT", body: JSON.stringify(pendingCloudDrive),
        });
        saved = cloudPayload.resource;
        state.pendingCloudDrive = null;
      } catch (error) {
        await refreshResources();
        await selectResource(saved.id);
        showMessage(`资源草稿已保存，但网盘配置失败：${error.message}`, true);
        return;
      }
    }
    showMessage("资源已保存；修改已发布资源后，请点击“重新发布”更新静态页。");
    await refreshResources();
    await selectResource(saved.id);
  } catch (error) {
    showMessage(error.message, true);
  }
});

async function changeStatus(status) {
  if (!state.selected?.id) {
    showMessage("请先保存并选择一个资源。", true);
    return;
  }
  try {
    const action = status === "archived" ? "" : `/${status === "published" ? "publish" : "offline"}`;
    const payload = await api(`/api/admin/resources/${state.selected.id}${action}`, {
      method: status === "archived" ? "DELETE" : "POST",
    });
    state.selected = payload.resource;
    showMessage(status === "published" ? "发布完成，静态页面已更新。" : "资源状态已更新，静态页面已重新生成。");
    await refreshResources();
    await selectResource(state.selected.id);
  } catch (error) {
    showMessage(error.message, true);
  }
}

document.querySelector("#new-resource-button").addEventListener("click", resetResourceForm);
document.querySelector("#publish-button").addEventListener("click", () => changeStatus("published"));
document.querySelector("#offline-button").addEventListener("click", () => changeStatus("offline"));
document.querySelector("#archive-button").addEventListener("click", () => {
  if (state.selected?.id && window.confirm("归档后资源将从公开站点移除，确定继续吗？")) changeStatus("archived");
});

function renderDeliveries() {
  const container = document.querySelector("#current-deliveries");
  const version = state.selected?.currentVersion;
  const entries = (version?.files || []).map((file) => `${file.displayName}（${file.format}，${file.sizeBytes} 字节）`);
  if (version?.cloudDrive) entries.push(`${version.cloudDrive.platform}：${version.cloudDrive.shareUrlHost}${version.cloudDrive.hasExtractionCode ? "，已配置提取码" : ""}`);
  container.textContent = entries.length ? `当前交付：${entries.join("；")}` : "尚未配置文件或网盘交付。";
}

document.querySelector("#file-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!state.selected) return;
  const form = event.currentTarget;
  const data = new FormData();
  data.set("displayName", form.elements.namedItem("displayName").value);
  data.set("file", form.elements.namedItem("file").files[0]);
  try {
    await api(`/api/admin/resources/${state.selected.id}/files`, { method: "POST", body: data });
    form.reset();
    showMessage("文件上传完成。若资源已发布，请重新发布以更新公开文件清单。");
    await selectResource(state.selected.id);
  } catch (error) {
    showMessage(error.message, true);
  }
});

document.querySelector("#cloud-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  if (!state.selected) return;
  const form = event.currentTarget;
  const value = (name) => form.elements.namedItem(name).value;
  try {
    await api(`/api/admin/resources/${state.selected.id}/cloud-drive`, {
      method: "PUT", body: JSON.stringify({ platform: value("platform"), shareUrl: value("shareUrl"), extractionCode: value("extractionCode"), channel: value("channel"), replyMode: value("replyMode") }),
    });
    form.reset();
    showMessage("网盘配置已加密保存。若资源已发布，请重新发布。");
    await selectResource(state.selected.id);
  } catch (error) {
    showMessage(error.message, true);
  }
});

function syncShareImportEdits() {
  const draft = state.importDraft;
  if (!draft) return false;
  const title = document.querySelector("#share-import-title").value.trim();
  const keyword = document.querySelector("#share-import-keyword").value.trim();
  if (!title || !keyword) {
    showMessage("标题和公众号口令不能为空。", true);
    return false;
  }
  if (title !== draft.input.title) {
    draft.input.summary = draft.input.summary.split(draft.input.title).join(title);
    draft.input.detail = draft.input.detail.split(draft.input.title).join(title);
    draft.input.seoDescription = draft.input.summary;
  }
  draft.input.title = title;
  draft.input.keyword = keyword;
  draft.input.seoTitle = title;
  return true;
}

document.querySelector("#share-import-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  const button = form.querySelector("button");
  const preview = document.querySelector("#share-import-preview");
  button.disabled = true;
  try {
    const payload = await api("/api/admin/share-import/preview", {
      method: "POST", body: JSON.stringify({ shareText: form.elements.namedItem("shareText").value }),
    });
    state.importDraft = { input: payload.input, cloudDrive: payload.cloudDrive, createdID: null, configured: false };
    document.querySelector("#share-import-title").value = payload.input.title;
    document.querySelector("#share-import-title").readOnly = false;
    document.querySelector("#share-import-keyword").value = payload.input.keyword;
    document.querySelector("#share-import-keyword").readOnly = false;
    document.querySelector("#share-import-meta").textContent = `${payload.cloudDrive.platform} · ${payload.cloudDrive.shareUrl} · 提取码：${payload.cloudDrive.extractionCode || "无"} · 分类：${payload.categoryName}`;
    document.querySelector("#share-import-warnings").textContent = payload.warnings.join(" ");
    document.querySelector("#share-import-save").hidden = false;
    document.querySelector("#share-import-save").textContent = "确认并保存草稿";
    document.querySelector("#share-import-publish").hidden = true;
    document.querySelector("#share-import-publish").disabled = false;
    preview.hidden = false;
    showMessage("识别完成，请核对标题、口令和网盘信息。");
  } catch (error) {
    state.importDraft = null;
    preview.hidden = true;
    showMessage(error.message, true);
  } finally {
    button.disabled = false;
  }
});

document.querySelector("#share-import-save").addEventListener("click", async (event) => {
  if (!syncShareImportEdits()) return;
  const draft = state.importDraft;
  const button = event.currentTarget;
  button.disabled = true;
  try {
    if (!draft.createdID) {
      const created = await api("/api/admin/resources", { method: "POST", body: JSON.stringify(draft.input) });
      draft.createdID = created.resource.id;
      document.querySelector("#share-import-title").readOnly = true;
      document.querySelector("#share-import-keyword").readOnly = true;
    }
    if (!draft.configured) {
      await api(`/api/admin/resources/${draft.createdID}/cloud-drive`, { method: "PUT", body: JSON.stringify(draft.cloudDrive) });
      draft.configured = true;
    }
    await refreshResources();
    button.hidden = true;
    document.querySelector("#share-import-publish").hidden = false;
    showMessage("草稿和网盘配置已保存。确认内容、分发权利及网盘有效后，即可发布。");
  } catch (error) {
    button.textContent = draft.createdID ? "重试保存网盘配置" : "重试保存草稿";
    showMessage(error.message, true);
  } finally {
    button.disabled = false;
  }
});

document.querySelector("#share-import-publish").addEventListener("click", async (event) => {
  const draft = state.importDraft;
  if (!draft?.createdID || !draft.configured) return;
  if (!window.confirm("请确认你有权分享此资料，并已核对标题、口令和网盘内容。确定发布吗？")) return;
  const button = event.currentTarget;
  button.disabled = true;
  try {
    const payload = await api(`/api/admin/resources/${draft.createdID}/publish`, { method: "POST" });
    await refreshResources();
    showMessage(`发布完成：/download/${payload.resource.slug}/`);
  } catch (error) {
    button.disabled = false;
    showMessage(error.message, true);
  }
});

document.querySelector("#share-import-advanced").addEventListener("click", async () => {
  if (!syncShareImportEdits()) return;
  const draft = state.importDraft;
  if (draft.createdID) {
    await selectResource(draft.createdID);
    return;
  }
  state.pendingCloudDrive = { ...draft.cloudDrive };
  state.selected = { ...draft.input, currentVersion: null };
  resourceForm.reset();
  Object.entries(draft.input).forEach(([name, value]) => {
    const field = resourceForm.elements.namedItem(name);
    if (field && name !== "featured") field.value = value ?? "";
  });
  resourceForm.elements.namedItem("featured").checked = false;
  document.querySelector("#editor-title").textContent = "高级修改（尚未保存）";
  document.querySelector("#selected-resource").textContent = "保存资源时会同时加密保存网盘配置";
  deliveryPanel.hidden = true;
  renderTaxonomyOptions();
  resourceForm.scrollIntoView({ behavior: "smooth", block: "start" });
  showMessage("已填入全部字段，可只修改需要调整的内容，再点击“保存资源”。");
});

function bindTaxonomyForm(selector, path, kind) {
  document.querySelector(selector).addEventListener("submit", async (event) => {
    event.preventDefault();
    const form = event.currentTarget;
    try {
      await api(path, { method: "POST", body: JSON.stringify({ name: form.elements.namedItem("name").value, slug: form.elements.namedItem("slug").value }) });
      const payload = await api(path);
      state[kind] = payload[kind];
      form.reset();
      renderTaxonomyOptions();
      showMessage("分类或标签已新增。");
    } catch (error) {
      showMessage(error.message, true);
    }
  });
}

bindTaxonomyForm("#category-form", "/api/admin/categories", "categories");
bindTaxonomyForm("#tag-form", "/api/admin/tags", "tags");

function renderWechatRules(rules) {
  const rows = rules.map((rule) => {
    const row = document.createElement("tr");
    [rule.keyword, rule.ruleType, rule.replyText, rule.status].forEach((value) => {
      const cell = document.createElement("td");
      cell.textContent = value;
      row.append(cell);
    });
    const actions = document.createElement("td");
    if (rule.status === "active") {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "small danger";
      button.textContent = "停用";
      button.addEventListener("click", async () => {
        try {
          await api(`/api/admin/wechat/rules/${rule.id}`, { method: "DELETE" });
          await refreshWechatRules();
        } catch (error) { showMessage(error.message, true); }
      });
      actions.append(button);
    }
    row.append(actions);
    return row;
  });
  document.querySelector("#wechat-rule-rows").replaceChildren(...rows);
}

async function refreshWechatRules() {
  const payload = await api("/api/admin/wechat/rules");
  renderWechatRules(payload.rules);
}

document.querySelector("#wechat-settings-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  try {
    await api("/api/admin/wechat/settings", { method: "PUT", body: JSON.stringify({ welcome: form.elements.namedItem("welcome").value, default: form.elements.namedItem("default").value }) });
    showMessage("公众号全局回复已保存，后续消息立即使用新配置。");
  } catch (error) { showMessage(error.message, true); }
});

document.querySelector("#wechat-rule-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  try {
    await api("/api/admin/wechat/rules", { method: "POST", body: JSON.stringify({ keyword: form.elements.namedItem("keyword").value, replyText: form.elements.namedItem("replyText").value }) });
    form.reset();
    await refreshWechatRules();
    showMessage("兼容关键词已保存。");
  } catch (error) { showMessage(error.message, true); }
});

document.querySelector("#analytics-filter").addEventListener("submit", async (event) => {
  event.preventDefault();
  const form = event.currentTarget;
  const params = new URLSearchParams();
  ["from", "to", "resource", "entry", "channel"].forEach((name) => {
    const value = form.elements.namedItem(name).value.trim();
    if (value) params.set(name, value);
  });
  try {
    const report = await api(`/api/admin/analytics?${params.toString()}`);
    renderAnalytics(report);
    showMessage("报表已更新。");
  } catch (error) { showMessage(error.message, true); }
});

loginForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  loginError.textContent = "";
  const button = loginForm.querySelector("button");
  button.disabled = true;
  try {
    await api("/api/admin/login", { method: "POST", body: JSON.stringify({ username: loginForm.username.value, password: loginForm.password.value }) });
    loginForm.reset();
    await showDashboard();
  } catch (error) {
    loginError.textContent = error.message;
  } finally {
    button.disabled = false;
  }
});

document.querySelector("#logout-button").addEventListener("click", async () => {
  try { await api("/api/admin/logout", { method: "POST" }); } finally { showLogin(); }
});

showDashboard().catch((error) => {
  if (error.status !== 401) loginError.textContent = error.message;
  showLogin();
});
