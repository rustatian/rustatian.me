(() => {
  'use strict';

  const THEME_KEY = 'rustatian-v2-theme';
  const liveStatus = document.getElementById('live-status');
  let copyTimer = null;

  function announce(msg) {
    if (liveStatus) liveStatus.textContent = msg;
  }

  function syncThemeControls(theme) {
    const isDark = theme === 'dark';
    for (const btn of document.querySelectorAll('[data-action="toggle-theme"]')) {
      btn.setAttribute('aria-pressed', isDark ? 'true' : 'false');
    }
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) meta.content = theme;
  }

  function toggleTheme() {
    const current = document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light';
    const next = current === 'dark' ? 'light' : 'dark';
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      // Ignore storage errors in restricted browsing contexts.
    }
    syncThemeControls(next);
    announce(`Theme set to ${next}.`);
  }

  function copyEmail(btn) {
    const email = btn.dataset.email;
    if (!email || !navigator.clipboard || typeof navigator.clipboard.writeText !== 'function') {
      announce('Copy failed. Use the email link.');
      return;
    }
    navigator.clipboard.writeText(email).then(
      () => {
        btn.textContent = 'Copied';
        announce('Email address copied.');
        if (copyTimer) clearTimeout(copyTimer);
        copyTimer = setTimeout(() => {
          btn.textContent = 'Copy email';
          copyTimer = null;
        }, 2000);
      },
      () => {
        announce('Copy failed. Use the email link.');
      },
    );
  }

  syncThemeControls(document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light');

  document.addEventListener('click', (event) => {
    const trigger = event.target.closest('[data-action]');
    if (!trigger) return;
    if (trigger.dataset.action === 'toggle-theme') toggleTheme();
    if (trigger.dataset.action === 'copy-email') copyEmail(trigger);
  });
})();
