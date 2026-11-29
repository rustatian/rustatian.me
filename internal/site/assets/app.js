/* Rustatian OS 95 client interactions.
   Zero frameworks, zero inline style mutations (CSP style-src safe). */

(() => {
  const THEME_KEY = 'rustatian-v2-theme';
  const LIGHT_QUERY = '(prefers-color-scheme: light)';

  const liveStatus = document.getElementById('live-status');
  const announce = msg => {
    if (liveStatus) liveStatus.textContent = msg;
  };

  /* --- Theme toggle (matches CSP-pinned bootstrap in <head>) --- */
  const readStoredTheme = () => {
    try {
      const v = localStorage.getItem(THEME_KEY);
      return v === 'light' || v === 'dark' ? v : null;
    } catch {
      return null;
    }
  };

  const applyTheme = theme => {
    document.documentElement.dataset.theme = theme;
    for (const el of document.querySelectorAll('[data-theme-label]')) {
      el.textContent = theme === 'dark' ? 'Theme: Classic 95' : 'Theme: Dark 95';
    }
  };

  const toggleTheme = () => {
    const next = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
    applyTheme(next);
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch {
      /* Ignore storage write blocks in private mode. */
    }
    announce(`Switched to ${next} theme`);
  };

  applyTheme(document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light');

  if (window.matchMedia) {
    const mq = window.matchMedia(LIGHT_QUERY);
    mq.addEventListener('change', event => {
      if (readStoredTheme() !== null) return;
      applyTheme(event.matches ? 'light' : 'dark');
    });
  }

  /* --- Live Europe/Warsaw clock (auto-handles CET / CEST) --- */
  const timeFmt = new Intl.DateTimeFormat('en-GB', {
    timeZone: 'Europe/Warsaw',
    hour: '2-digit',
    minute: '2-digit',
    timeZoneName: 'short',
  });

  const updateClocks = () => {
    const formatted = timeFmt.format(new Date());
    for (const el of document.querySelectorAll('[data-warsaw-time]')) {
      el.textContent = `Local time ${formatted}`;
    }
    for (const el of document.querySelectorAll('[data-warsaw-clock]')) {
      el.textContent = formatted;
    }
  };
  updateClocks();
  window.setInterval(updateClocks, 30_000);

  /* --- Start Menu --- */
  const startBtn = document.getElementById('start-btn');
  const startMenu = document.getElementById('start-menu');

  const setStartOpen = open => {
    if (!startBtn || !startMenu) return;
    startMenu.hidden = !open;
    startBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
    startBtn.dataset.active = open ? 'true' : 'false';
  };

  if (startBtn && startMenu) {
    startBtn.addEventListener('click', event => {
      event.stopPropagation();
      setStartOpen(startMenu.hidden);
    });
    document.addEventListener('click', event => {
      if (!startMenu.hidden && !startMenu.contains(event.target) && event.target !== startBtn) {
        setStartOpen(false);
      }
    });
    document.addEventListener('keydown', event => {
      if (event.key === 'Escape' && !startMenu.hidden) {
        setStartOpen(false);
        startBtn.focus();
      }
    });
  }

  /* --- Main Resume Window Minimize / Maximize / Restore --- */
  const resumeWin = document.getElementById('resume-window');
  const minimizedNotice = document.getElementById('minimized-notice');
  const taskResume = document.getElementById('task-resume');

  const setResumeMinimized = minimized => {
    if (!resumeWin) return;
    resumeWin.dataset.minimized = minimized ? 'true' : 'false';
    if (minimizedNotice) minimizedNotice.hidden = !minimized;
    if (taskResume) taskResume.dataset.active = minimized ? 'false' : 'true';
  };

  /* --- Heatmap Day Inspector --- */
  const inspector = document.getElementById('heatmap-inspector');
  const heatmapGrid = document.getElementById('heatmap-grid');
  if (inspector && heatmapGrid) {
    const inspect = target => {
      const cell = target.closest('.hm-cell');
      if (cell?.dataset.detail) {
        inspector.textContent = cell.dataset.detail;
      }
    };
    heatmapGrid.addEventListener('mouseover', e => inspect(e.target));
    heatmapGrid.addEventListener('focusin', e => inspect(e.target));
    heatmapGrid.addEventListener('click', e => inspect(e.target));
  }

  const reducedMotion = () =>
    Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches);

  /* --- Global Delegated Actions --- */
  document.addEventListener('click', async event => {
    const trigger = event.target.closest('[data-action]');
    if (!trigger) return;

    const action = trigger.dataset.action;
    if (action === 'toggle-theme') {
      toggleTheme();
      setStartOpen(false);
    } else if (action === 'print') {
      setStartOpen(false);
      setResumeMinimized(false);
      window.print();
    } else if (action === 'minimize-resume') {
      setResumeMinimized(true);
    } else if (action === 'restore-resume') {
      setResumeMinimized(false);
    } else if (action === 'toggle-resume') {
      setResumeMinimized(resumeWin?.dataset.minimized !== 'true');
    } else if (action === 'maximize-resume' && resumeWin) {
      resumeWin.dataset.maximized = resumeWin.dataset.maximized === 'true' ? 'false' : 'true';
    } else if (action === 'focus-resume') {
      setStartOpen(false);
      setResumeMinimized(false);
      const id = trigger.dataset.target;
      const target = id ? document.getElementById(id) : null;
      if (target) target.scrollIntoView({ behavior: reducedMotion() ? 'auto' : 'smooth' });
    } else if (action === 'open-dialog') {
      setStartOpen(false);
      const dialog = trigger.dataset.dialog ? document.getElementById(trigger.dataset.dialog) : null;
      if (dialog && typeof dialog.showModal === 'function' && !dialog.open) {
        dialog.showModal();
      }
    } else if (action === 'close-dialog') {
      const dialog = trigger.closest('dialog');
      if (dialog?.open) dialog.close();
    } else if (action === 'copy-email') {
      const email = trigger.dataset.email || '';
      try {
        await navigator.clipboard.writeText(email);
        const orig = trigger.textContent;
        trigger.textContent = 'Copied!';
        announce('Email address copied to clipboard');
        window.setTimeout(() => {
          trigger.textContent = orig;
        }, 2000);
      } catch {
        window.location.href = `mailto:${email}`;
      }
    }
  });
})();
