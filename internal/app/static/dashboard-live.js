const dashboard = document.querySelector("[data-request-version]");
if (dashboard) {
  const current = dashboard.dataset.requestVersion;
  setInterval(async () => {
    try {
      const response = await fetch("/admin/requests/version", { cache: "no-store" });
      if (!response.ok) return;
      const { version } = await response.json();
      if (version !== current) window.location.reload();
    } catch {}
  }, 10000);
}

const sidebar = document.querySelector("[data-sidebar]");
const navToggle = document.querySelector("[data-nav-toggle]");
if (sidebar && navToggle) {
  const setOpen = (open) => {
    sidebar.classList.toggle("nav-open", open);
    navToggle.setAttribute("aria-expanded", open ? "true" : "false");
    navToggle.setAttribute("aria-label", open ? "Tutup menu" : "Buka menu");
  };
  navToggle.addEventListener("click", () => {
    setOpen(!sidebar.classList.contains("nav-open"));
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && sidebar.classList.contains("nav-open")) {
      setOpen(false);
      navToggle.focus();
    }
  });
}

const searchInput = document.querySelector(".dashboard-emerald .search-form input[type='search']");
if (searchInput && searchInput.form) {
  const hadQuery = searchInput.value.trim() !== "";
  searchInput.addEventListener("search", () => {
    if (hadQuery && searchInput.value.trim() === "") {
      searchInput.form.submit();
    }
  });
}
