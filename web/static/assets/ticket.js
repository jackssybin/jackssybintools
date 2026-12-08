(async () => {
  const status = document.querySelector("#ticket-status");
  const parts = window.location.pathname.split("/").filter(Boolean);
  const token = parts[parts.length - 1] || "";
  try {
    const response = await fetch("/api/auth/ticket", {
      method: "POST",
      credentials: "same-origin",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ token }),
    });
    const payload = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(payload.error?.message || "票据验证失败");
    status.textContent = "验证成功，正在返回资料页…";
    const returnPath = typeof payload.returnPath === "string" && payload.returnPath.startsWith("/download/") ? payload.returnPath : "/resources/";
    window.location.replace(`${returnPath}?auth=success`);
  } catch (error) {
    status.textContent = `${error.message}。请回到公众号重新发送资源口令。`;
  }
})();
