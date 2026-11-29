(() => {
  if ("scrollRestoration" in history) history.scrollRestoration = "manual";

  const currentURL = new URL(window.location.href);
  if (!currentURL.searchParams.has("view") && currentURL.hash.toLowerCase() === "#faq") {
    currentURL.searchParams.set("view", "faq");
  }
  if (currentURL.hash) {
    currentURL.hash = "";
    history.replaceState(history.state, "", currentURL);
  }

  const scrollTop = () => window.scrollTo(0, 0);
  scrollTop();
  window.addEventListener("DOMContentLoaded", scrollTop, { once: true });
  window.addEventListener("pageshow", scrollTop);
})();
