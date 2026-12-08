(() => {
  const link = document.querySelector("#cloud-link");
  if (!link) return;
  window.setTimeout(() => {
    try {
      window.location.replace(link.href);
    } catch (_) {
      document.querySelector(".muted").textContent = "自动跳转未完成，请点击“打开网盘”按钮。";
    }
  }, 300);
})();
