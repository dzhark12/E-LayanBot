(() => {
  const currentURL = new URL(window.location.href);
  if (!currentURL.searchParams.has("view") && currentURL.hash.toLowerCase() === "#faq") {
    currentURL.searchParams.set("view", "faq");
  }
  if (currentURL.hash) {
    currentURL.hash = "";
    history.replaceState(history.state, "", currentURL);
  }

  const navigation = performance.getEntriesByType("navigation")[0];
  if (navigation?.type === "reload") {
    const previousScrollRestoration = history.scrollRestoration;
    history.scrollRestoration = "manual";
    window.addEventListener("pageshow", () => {
      window.scrollTo(0, 0);
      history.scrollRestoration = previousScrollRestoration;
    }, { once: true });
  }
})();
