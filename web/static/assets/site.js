const searchInput = document.querySelector("#site-search");
const searchResults = document.querySelector("#search-results");
let searchIndex;

async function loadSearchIndex() {
  if (!searchIndex) {
    searchIndex = fetch("/search-index.json", { credentials: "omit" }).then((response) => {
      if (!response.ok) throw new Error("搜索索引暂时不可用");
      return response.json();
    });
  }
  return searchIndex;
}

function renderSearchResults(entries, query) {
  searchResults.replaceChildren();
  if (!query) return;
  if (!entries.length) {
    const empty = document.createElement("p");
    empty.className = "muted";
    empty.textContent = "没有找到匹配内容，试试更短的关键词。";
    searchResults.append(empty);
    return;
  }
  const list = document.createElement("div");
  list.className = "search-result-list";
  entries.slice(0, 20).forEach((entry) => {
    const link = document.createElement("a");
    link.href = entry.url;
    const kind = document.createElement("small");
    kind.textContent = entry.kind;
    const title = document.createElement("strong");
    title.textContent = entry.title;
    link.append(kind, title);
    list.append(link);
  });
  searchResults.append(list);
}

if (searchInput && searchResults) {
  searchInput.addEventListener("input", async () => {
    const query = searchInput.value.trim().toLocaleLowerCase("zh-CN").slice(0, 80);
    if (!query) {
      searchResults.replaceChildren();
      return;
    }
    try {
      const entries = await loadSearchIndex();
      const matches = entries.filter((entry) => `${entry.title}\n${entry.text}`.toLocaleLowerCase("zh-CN").includes(query));
      if (searchInput.value.trim().toLocaleLowerCase("zh-CN") === query) renderSearchResults(matches, query);
    } catch (error) {
      searchResults.replaceChildren();
      const message = document.createElement("p");
      message.className = "error";
      message.textContent = error.message;
      searchResults.append(message);
    }
  });
}

(() => {
  const params = new URLSearchParams(window.location.search);
  const safeDimension = (value, maximum) => /^[a-z0-9][a-z0-9_-]*$/.test(value || "") && value.length <= maximum;
  const readStored = (key) => {
    try { return sessionStorage.getItem(key) || ""; } catch (_) { return ""; }
  };
  const writeStored = (key, value) => {
    try {
      if (value) sessionStorage.setItem(key, value);
      else sessionStorage.removeItem(key);
    } catch (_) {}
  };
  const hasEntryParam = params.has("from");
  let entry = (hasEntryParam ? params.get("from") : readStored("tools_entry")) || (/MicroMessenger/i.test(navigator.userAgent) ? "wechat" : "direct");
  if (!safeDimension(entry, 32)) entry = "direct";
  let channel = hasEntryParam && !params.has("channel") ? "" : params.get("channel") || readStored("tools_channel");
  if (!safeDimension(channel, 64)) channel = "";
  writeStored("tools_entry", entry);
  writeStored("tools_channel", channel);

  window.toolsAttribution = () => ({ entry, channel });

  window.toolsTrack = (name, resource) => {
    const slug = resource || document.body.dataset.resource || "";
    if (!safeDimension(slug, 64)) return;
    fetch("/api/events", {
      method: "POST",
      credentials: "same-origin",
      keepalive: true,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ name, resource: slug, entry, channel }),
    }).catch(() => {});
  };

  const resource = document.body.dataset.resource || "";
  if (resource && window.location.pathname.startsWith("/resources/")) {
    const viewedKey = `tools_viewed_${resource}`;
    if (!readStored(viewedKey)) {
      writeStored(viewedKey, "1");
      window.toolsTrack("resource_view", resource);
    }
  }

  document.addEventListener("click", (event) => {
    const link = event.target.closest("a[href]");
    if (!link) return;
    const url = new URL(link.getAttribute("href"), window.location.origin);
    if (url.origin !== window.location.origin) return;
    const match = url.pathname.match(/^\/download\/([a-z0-9-]+)\/$/);
    const slug = match?.[1] || (url.pathname === "/life/download/" ? "life" : "");
    if (slug) window.toolsTrack("download_click", slug);
  });
})();
