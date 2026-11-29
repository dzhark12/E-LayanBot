(() => {
  'use strict';

  const regionSelector = '[data-dashboard-region]';
  const root = document.querySelector('[data-request-version]');
  let currentVersion = root?.dataset.requestVersion || '';
  let inFlight = null;

  const reduceMotion = () =>
    window.matchMedia('(prefers-reduced-motion: reduce)').matches;

  const statsKey = 'e-layan-dashboard-stats-open';

  const saveStats = (open) => {
    try {
      localStorage.setItem(statsKey, open ? 'open' : 'closed');
    } catch {}
  };

  // details.stats-disclosure ikut diganti saat partial refresh, jadi state dan
  // listener-nya harus dipasang ulang setiap kali region baru dipasang.
  const bindStats = () => {
    const details = document.querySelector('.stats-disclosure');
    if (!details) return;
    try {
      const saved = localStorage.getItem(statsKey);
      if (saved === 'open') details.open = true;
      if (saved === 'closed') details.open = false;
    } catch {}
    details.querySelector('summary')?.addEventListener('click', () => {
      queueMicrotask(() => saveStats(details.open));
    });
    details.addEventListener('toggle', () => saveStats(details.open));
  };

  const updateSidebar = (region) => {
    const count = region?.dataset.menunggu;
    const target = document.querySelector('.nav-link.active .nav-count');
    if (count != null && target) target.textContent = count;
  };

  const swapRegion = (fresh) => {
    const current = document.querySelector(regionSelector);
    if (!current || !fresh) return false;
    current.replaceWith(document.importNode(fresh, true));
    return true;
  };

  const scrollAfterNav = (hash) => {
    const behavior = reduceMotion() ? 'auto' : 'smooth';
    if (hash === '#request-list-title') {
      document
        .getElementById('request-list-title')
        ?.scrollIntoView({ behavior, block: 'start' });
      return;
    }
    window.scrollTo({ top: 0, behavior });
  };

  const loadPartial = async (url, { push = true, scroll = false } = {}) => {
    const target = new URL(url, location.href);
    const fetchURL = target.pathname + target.search;

    if (inFlight) inFlight.abort();
    const controller = new AbortController();
    inFlight = controller;

    try {
      const response = await fetch(fetchURL, {
        headers: { 'X-Partial': '1' },
        cache: 'no-store',
        credentials: 'same-origin',
        signal: controller.signal,
      });
      if (!response.ok) throw new Error('partial request failed');

      const html = await response.text();
      const doc = new DOMParser().parseFromString(html, 'text/html');
      const fresh = doc.querySelector(regionSelector);
      if (!swapRegion(fresh)) {
        location.href = target.href;
        return;
      }

      const region = document.querySelector(regionSelector);
      updateSidebar(region);
      bindStats();

      const version = response.headers.get('X-Request-Version');
      if (version) {
        currentVersion = version;
        if (root) root.dataset.requestVersion = version;
      }

      if (push) {
        history.pushState(
          { dashboard: true },
          '',
          target.pathname + target.search + target.hash,
        );
      }
      if (scroll) scrollAfterNav(target.hash);
    } catch (error) {
      if (error.name !== 'AbortError') location.href = target.href;
    } finally {
      if (inFlight === controller) inFlight = null;
    }
  };

  // Navigasi di dalam region (tab status, pagination, kartu ringkasan) memakai
  // partial refresh agar komponen luar (sidebar, dekorasi) tidak ikut dirender ulang.
  document.addEventListener('click', (event) => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    const link = event.target.closest?.(`${regionSelector} a[href]`);
    if (!link) return;
    const url = new URL(link.href, location.href);
    if (url.origin !== location.origin || url.pathname !== '/') return;
    event.preventDefault();
    loadPartial(url.href, { push: true, scroll: true });
  });

  document.addEventListener('submit', (event) => {
    const form = event.target.closest?.(`${regionSelector} form.search-form`);
    if (!form) return;
    event.preventDefault();
    const params = new URLSearchParams();
    for (const [key, value] of new FormData(form)) {
      if (String(value).trim() !== '') params.set(key, value);
    }
    params.delete('page');
    const query = params.toString();
    loadPartial('/' + (query ? '?' + query : ''), {
      push: true,
      scroll: true,
    });
  });

  document.addEventListener('search', (event) => {
    const input = event.target;
    if (!(input instanceof HTMLInputElement)) return;
    if (!input.matches(`${regionSelector} .search-form input[type='search']`)) return;
    if (input.value.trim() === '') input.form?.requestSubmit();
  });

  window.addEventListener('popstate', () => {
    if (location.pathname !== '/') return;
    loadPartial(location.href, { push: false, scroll: true });
  });

  window.addEventListener('pagehide', () => {
    const details = document.querySelector('.stats-disclosure');
    if (details) saveStats(details.open);
  });

  bindStats();

  // Jangan ganti region saat petugas sedang mengetik pencarian; input yang belum
  // disubmit akan hilang kalau region ditukar.
  const searchIsBusy = () => {
    const input = document.querySelector(
      `${regionSelector} .search-form input[type='search']`,
    );
    if (!input) return false;
    if (document.activeElement === input) return true;
    const urlQuery = new URL(location.href).searchParams.get('q') || '';
    return input.value !== urlQuery;
  };

  // Polling versi: hanya region yang diganti, posisi scroll dipertahankan.
  if (root) {
    setInterval(async () => {
      if (document.hidden || inFlight || searchIsBusy()) return;
      try {
        const response = await fetch('/admin/requests/version', { cache: 'no-store' });
        if (!response.ok) return;
        const { version } = await response.json();
        if (version && version !== currentVersion) {
          loadPartial(location.href, { push: false, scroll: false });
        }
      } catch {}
    }, 5000);
  }

  const sidebar = document.querySelector('[data-sidebar]');
  const navToggle = document.querySelector('[data-nav-toggle]');
  if (sidebar && navToggle) {
    const setOpen = (open) => {
      sidebar.classList.toggle('nav-open', open);
      navToggle.setAttribute('aria-expanded', open ? 'true' : 'false');
      navToggle.setAttribute('aria-label', open ? 'Tutup menu' : 'Buka menu');
    };
    navToggle.addEventListener('click', () => {
      setOpen(!sidebar.classList.contains('nav-open'));
    });
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && sidebar.classList.contains('nav-open')) {
        setOpen(false);
        navToggle.focus();
      }
    });
  }
})();
