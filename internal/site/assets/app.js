(() => {
  'use strict';

  const THEME_KEY = 'rustatian-v2-theme';
  const STEP_MS = 4500;
  const liveStatus = document.getElementById('live-status');
  const reducedMotion =
    typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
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

  function setPipelineStep(fig, step) {
    fig.dataset.step = String(step);
    for (const btn of fig.querySelectorAll('[data-figure-step]')) {
      btn.setAttribute('aria-selected', btn.dataset.figureStep === String(step) ? 'true' : 'false');
    }
  }

  function setPinningMode(fig, mode) {
    fig.dataset.mode = mode;
    for (const btn of fig.querySelectorAll('[data-figure-mode]')) {
      btn.setAttribute('aria-selected', btn.dataset.figureMode === mode ? 'true' : 'false');
    }
    announce(`CPU benchmark mode set to ${mode}.`);
  }

  syncThemeControls(document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light');

  const pipelines = document.querySelectorAll('[data-figure="perf-pipeline"]');
  for (const fig of pipelines) {
    if (reducedMotion) {
      fig.dataset.paused = 'true';
      continue;
    }
    let hovering = false;
    fig.addEventListener('mouseenter', () => { hovering = true; });
    fig.addEventListener('mouseleave', () => { hovering = false; });
    fig.addEventListener('focusin', () => { hovering = true; });
    fig.addEventListener('focusout', () => { hovering = false; });
    setInterval(() => {
      if (hovering || fig.dataset.paused === 'true') return;
      const cur = Number.parseInt(fig.dataset.step || '1', 10);
      const next = cur >= 4 ? 1 : cur + 1;
      setPipelineStep(fig, next);
    }, STEP_MS);
  }

  document.addEventListener('click', (event) => {
    const stepBtn = event.target.closest('[data-figure-step]');
    if (stepBtn) {
      const fig = stepBtn.closest('[data-figure="perf-pipeline"]');
      if (fig) {
        fig.dataset.paused = 'true';
        setPipelineStep(fig, stepBtn.dataset.figureStep);
      }
      return;
    }

    const modeBtn = event.target.closest('[data-figure-mode]');
    if (modeBtn) {
      const fig = modeBtn.closest('[data-figure="core-pinning"]');
      if (fig) setPinningMode(fig, modeBtn.dataset.figureMode);
      return;
    }

    const trigger = event.target.closest('[data-action]');
    if (!trigger) return;
    if (trigger.dataset.action === 'toggle-theme') toggleTheme();
    if (trigger.dataset.action === 'copy-email') copyEmail(trigger);
  });
})();
