/* Rustatian OS 95 desktop shell, window manager, classic apps, and lazy game loader.
   Zero frameworks. Zero HTML inline style attributes (CSP style-src safe). */

(() => {
  const resolveBlogPath = input => {
    const trimmed = String(input || '').trim();
    if (/^blog\/?$/i.test(trimmed)) return '/blog/';
    const m = trimmed.match(/^(?:(?:https?:\/\/)?rustatian\.me)?(\/blog(?:\/[a-z0-9-]+)?\/?(?:#[A-Za-z0-9_-]+)?)$/i);
    if (!m) return null;
    const [pathPart, hashPart] = m[1].split('#');
    const normalized = pathPart.toLowerCase();
    return hashPart ? `${normalized}#${hashPart}` : normalized;
  };

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = { resolveBlogPath };
  }
  if (typeof document === 'undefined') return;

  const THEME_KEY = 'rustatian-v2-theme';
  const LIGHT_QUERY = '(prefers-color-scheme: light)';
  const MOBILE_BREAKPOINT = 768;

  const liveStatus = document.getElementById('live-status');
  const announce = msg => {
    if (liveStatus) liveStatus.textContent = msg;
  };

  const reducedMotion = () =>
    Boolean(window.matchMedia?.('(prefers-reduced-motion: reduce)').matches);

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
      el.textContent = theme === 'dark' ? 'View: Classic 95' : 'View: Dark 95';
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

  /* --- Start Menu & Submenus --- */
  const startBtn = document.getElementById('start-btn');
  const startMenu = document.getElementById('start-menu');

  const closeSubmenus = () => {
    if (!startMenu) return;
    for (const sub of startMenu.querySelectorAll('.start-submenu')) {
      sub.hidden = true;
    }
    for (const btn of startMenu.querySelectorAll('[data-submenu-toggle]')) {
      btn.setAttribute('aria-expanded', 'false');
    }
  };

  const setStartOpen = open => {
    if (!startBtn || !startMenu) return;
    startMenu.hidden = !open;
    startBtn.setAttribute('aria-expanded', open ? 'true' : 'false');
    startBtn.dataset.active = open ? 'true' : 'false';
    if (!open) closeSubmenus();
  };

  if (startBtn && startMenu) {
    startBtn.addEventListener('click', event => {
      event.stopPropagation();
      setStartOpen(startMenu.hidden);
    });

    for (const toggle of startMenu.querySelectorAll('[data-submenu-toggle]')) {
      const subId = toggle.dataset.submenuToggle;
      const sub = subId ? document.getElementById(subId) : null;
      if (!sub) continue;

      const openSub = () => {
        for (const sibling of toggle.closest('.start-items, .start-submenu')?.querySelectorAll(':scope > .start-submenu-wrap > .start-submenu') || []) {
          if (sibling !== sub) sibling.hidden = true;
        }
        sub.hidden = false;
        toggle.setAttribute('aria-expanded', 'true');
      };

      toggle.addEventListener('click', event => {
        event.stopPropagation();
        if (sub.hidden) {
          openSub();
        } else {
          sub.hidden = true;
          toggle.setAttribute('aria-expanded', 'false');
        }
      });

      const wrap = toggle.closest('.start-submenu-wrap');
      if (wrap) {
        wrap.addEventListener('mouseenter', openSub);
        wrap.addEventListener('mouseleave', () => {
          sub.hidden = true;
          toggle.setAttribute('aria-expanded', 'false');
        });
      }
    }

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

  /* --- Desktop Window Manager (skipped on standalone 404 page) --- */
  const desktop = document.getElementById('desktop');
  const windowLayer = document.getElementById('window-layer');
  const taskbarTasks = document.getElementById('taskbar-tasks');

  if (!desktop || !windowLayer) {
    /* Standalone pages (404, blog) only need theme toggle, print, and clock. */
    document.addEventListener('click', event => {
      const trigger = event.target.closest('[data-action]');
      if (!trigger) return;
      if (trigger.dataset.action === 'toggle-theme') toggleTheme();
      else if (trigger.dataset.action === 'print') window.print();
    });
    return;
  }

  window.RustatianGames = window.RustatianGames || {};

  const windows = [...windowLayer.querySelectorAll('.w95-window')];
  const openOrder = [];
  const visibilityListeners = new Map();
  const scriptPromises = new Map();
  let topZ = 10;
  let cascadeStep = 0;

  const isCompactViewport = () => window.innerWidth <= MOBILE_BREAKPOINT;

  const desktopBounds = () => {
    const rect = windowLayer.getBoundingClientRect();
    return {
      width: Math.max(320, Math.floor(rect.width)),
      height: Math.max(240, Math.floor(rect.height)),
    };
  };

  const notifyVisibility = (win, visible) => {
    const list = visibilityListeners.get(win.id);
    if (!list) return;
    for (const cb of list) {
      try {
        cb(visible);
      } catch {
        /* Ignore individual game callback errors. */
      }
    }
  };

  const isWindowVisible = win =>
    win.dataset.open === 'true' && win.dataset.minimized !== 'true';

  const clampWindow = win => {
    if (win.dataset.open !== 'true' || win.dataset.maximized === 'true') return;
    const { width: dw, height: dh } = desktopBounds();
    const minW = Number(win.dataset.minW) || 260;
    const minH = Number(win.dataset.minH) || 180;

    let w = win.offsetWidth || minW;
    let h = win.offsetHeight || minH;
    if (w > dw - 8) {
      w = Math.max(240, dw - 8);
      win.style.width = `${w}px`;
    }
    if (h > dh - 8) {
      h = Math.max(180, dh - 8);
      win.style.height = `${h}px`;
    }

    let left = Number.parseInt(win.style.left, 10);
    let top = Number.parseInt(win.style.top, 10);
    if (Number.isNaN(left)) left = Math.max(4, Math.floor((dw - w) / 2));
    if (Number.isNaN(top)) top = Math.max(4, Math.floor((dh - h) / 2));

    const maxLeft = Math.max(4, dw - Math.min(w, 120));
    const maxTop = Math.max(4, dh - 36);
    left = Math.min(Math.max(0, left), maxLeft);
    top = Math.min(Math.max(0, top), maxTop);

    win.style.left = `${left}px`;
    win.style.top = `${top}px`;
  };

  const positionWindowInitial = win => {
    const { width: dw, height: dh } = desktopBounds();

    if (isCompactViewport() && win.dataset.resizable === 'true') {
      win.dataset.maximized = 'true';
      win.dataset.positioned = 'true';
      return;
    }

    if (win.id === 'win-ie') {
      const iconReserve = dw > 900 ? 122 : 12;
      const w = Math.min(1080, Math.max(340, dw - iconReserve - 16));
      const h = Math.max(300, dh - 24);
      win.style.width = `${w}px`;
      win.style.height = `${h}px`;
      win.style.left = `${iconReserve}px`;
      win.style.top = '12px';
      win.dataset.positioned = 'true';
      return;
    }

    const defaultW = Number(win.dataset.defaultW) || (win.id === 'win-wordpad' ? 780 : win.id === 'win-notepad' ? 660 : win.id === 'win-games' ? 500 : 0);
    const defaultH = Number(win.dataset.defaultH) || (win.id === 'win-wordpad' ? 560 : win.id === 'win-notepad' ? 480 : win.id === 'win-games' ? 360 : 0);

    if (defaultW > 0) {
      win.style.width = `${Math.min(defaultW, dw - 20)}px`;
    }
    if (defaultH > 0) {
      win.style.height = `${Math.min(defaultH, dh - 20)}px`;
    }

    const rectW = win.offsetWidth || defaultW || 440;
    const rectH = win.offsetHeight || defaultH || 320;
    const step = (cascadeStep % 6) * 26;
    cascadeStep += 1;

    const baseLeft = dw > 900 ? 124 : 16;
    const left = Math.min(baseLeft + step, Math.max(8, dw - rectW - 8));
    const top = Math.min(20 + step, Math.max(8, dh - rectH - 8));
    win.style.left = `${Math.max(4, left)}px`;
    win.style.top = `${Math.max(4, top)}px`;
    win.dataset.positioned = 'true';
  };

  const renderTaskbar = () => {
    if (!taskbarTasks) return;
    taskbarTasks.textContent = '';

    for (const id of openOrder) {
      const win = document.getElementById(id);
      if (!win || win.dataset.open !== 'true') continue;

      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'w95-btn task-btn';
      btn.dataset.taskWindow = id;
      const active = win.dataset.active === 'true' && win.dataset.minimized !== 'true';
      btn.dataset.active = active ? 'true' : 'false';
      btn.setAttribute('aria-pressed', active ? 'true' : 'false');

      const titleIcon = win.querySelector('.w95-title-left svg, .w95-title-left img');
      if (titleIcon) {
        const clone = titleIcon.cloneNode(true);
        clone.setAttribute('width', '14');
        clone.setAttribute('height', '14');
        clone.setAttribute('aria-hidden', 'true');
        btn.appendChild(clone);
      }

      const label = document.createElement('span');
      label.className = 'task-label';
      label.textContent = win.dataset.taskTitle || win.querySelector('.w95-title-text')?.textContent || id;
      btn.appendChild(label);

      btn.addEventListener('click', () => {
        if (win.dataset.minimized === 'true') {
          focusWindow(win);
        } else if (win.dataset.active === 'true') {
          minimizeWindow(win);
        } else {
          focusWindow(win);
        }
      });

      taskbarTasks.appendChild(btn);
    }
  };

  const focusTopVisibleWindow = () => {
    let best = null;
    let bestZ = -1;
    for (const win of windows) {
      if (!isWindowVisible(win)) continue;
      const z = Number.parseInt(win.style.zIndex, 10) || 0;
      if (z > bestZ) {
        bestZ = z;
        best = win;
      }
    }
    for (const win of windows) {
      win.dataset.active = win === best ? 'true' : 'false';
    }
    renderTaskbar();
  };

  const loadScriptOnce = src => {
    if (scriptPromises.has(src)) return scriptPromises.get(src);
    const promise = new Promise((resolve, reject) => {
      const script = document.createElement('script');
      script.src = src;
      script.async = true;
      script.addEventListener('load', resolve, { once: true });
      script.addEventListener('error', () => reject(new Error(`Failed to load ${src}`)), { once: true });
      document.head.appendChild(script);
    });
    scriptPromises.set(src, promise);
    return promise;
  };

  const ensureGameMounted = async win => {
    const gameId = win.dataset.game;
    const gameSrc = win.dataset.gameSrc;
    if (!gameId || !gameSrc || win.dataset.gameLoaded === 'true' || win.dataset.gameLoading === 'true') {
      return;
    }

    const mountEl = win.querySelector('[data-game-mount]');
    if (!mountEl) return;

    win.dataset.gameLoading = 'true';
    const statusEl = win.querySelector('[data-game-status]');
    if (statusEl) statusEl.textContent = `Loading ${gameId}...`;

    try {
      await loadScriptOnce(gameSrc);
      const plugin = window.RustatianGames?.[gameId];
      if (!plugin || typeof plugin.mount !== 'function') {
        throw new Error(`Game module ${gameId} did not register mount()`);
      }

      const api = {
        setStatus: text => {
          if (statusEl) statusEl.textContent = text;
        },
        setTitle: text => {
          const titleEl = win.querySelector('.w95-title-text');
          if (titleEl) titleEl.textContent = text;
        },
        fitWindow: () => {
          window.requestAnimationFrame(() => clampWindow(win));
        },
        onVisibilityChange: cb => {
          if (!visibilityListeners.has(win.id)) {
            visibilityListeners.set(win.id, new Set());
          }
          visibilityListeners.get(win.id).add(cb);
        },
        isVisible: () => isWindowVisible(win),
        isActive: () => win.dataset.active === 'true' && isWindowVisible(win),
        announce,
      };

      mountEl.textContent = '';
      plugin.mount(mountEl, api);
      win.dataset.gameLoaded = 'true';
      clampWindow(win);
      notifyVisibility(win, isWindowVisible(win));
    } catch (err) {
      mountEl.textContent = `Could not load ${gameId}.`;
      if (statusEl) statusEl.textContent = 'Load error';
      announce(`Failed to load ${gameId}`);
    } finally {
      win.dataset.gameLoading = 'false';
    }
  };

  const focusWindow = win => {
    if (!win) return;
    const wasVisible = isWindowVisible(win);
    win.dataset.open = 'true';
    win.dataset.minimized = 'false';

    if (!openOrder.includes(win.id)) {
      openOrder.push(win.id);
    }

    topZ += 1;
    win.style.zIndex = String(topZ);

    for (const other of windows) {
      other.dataset.active = other === win ? 'true' : 'false';
    }

    if (win.dataset.positioned !== 'true') {
      positionWindowInitial(win);
    } else {
      clampWindow(win);
    }

    renderTaskbar();
    if (!wasVisible) {
      notifyVisibility(win, true);
    }
    if (win.dataset.game) {
      void ensureGameMounted(win);
    }
  };

  const minimizeWindow = win => {
    if (!win) return;
    win.dataset.minimized = 'true';
    win.dataset.active = 'false';
    notifyVisibility(win, false);
    focusTopVisibleWindow();
  };

  const closeWindow = win => {
    if (!win) return;
    win.dataset.open = 'false';
    win.dataset.minimized = 'false';
    win.dataset.active = 'false';
    const idx = openOrder.indexOf(win.id);
    if (idx !== -1) openOrder.splice(idx, 1);
    notifyVisibility(win, false);
    focusTopVisibleWindow();
  };

  const toggleMaximizeWindow = win => {
    if (!win || win.dataset.resizable !== 'true') return;
    const next = win.dataset.maximized === 'true' ? 'false' : 'true';
    win.dataset.maximized = next;
    if (next === 'false') {
      clampWindow(win);
    }
    focusWindow(win);
  };

  const openAppById = appId => {
    const win = appId ? document.getElementById(appId) : null;
    if (!win) return null;
    setStartOpen(false);
    focusWindow(win);
    return win;
  };

  /* Initialize default open window (Internet Explorer) */
  for (const win of windows) {
    if (win.dataset.open === 'true') {
      openOrder.push(win.id);
      topZ += 1;
      win.style.zIndex = String(topZ);
      positionWindowInitial(win);
    }
  }
  renderTaskbar();

  /* Focus on pointerdown inside any window */
  for (const win of windows) {
    win.addEventListener('pointerdown', () => {
      if (win.dataset.active !== 'true') {
        focusWindow(win);
      }
    });

    /* Titlebar drag */
    const dragHandle = win.querySelector('[data-drag-handle]');
    if (dragHandle) {
      let dragState = null;

      dragHandle.addEventListener('dblclick', event => {
        if (event.target.closest('.w95-win-controls')) return;
        toggleMaximizeWindow(win);
      });

      dragHandle.addEventListener('pointerdown', event => {
        if (event.button !== 0) return;
        if (event.target.closest('.w95-win-controls')) return;
        if (win.dataset.maximized === 'true') return;

        focusWindow(win);
        document.body.dataset.dragging = 'true';
        window.getSelection?.()?.removeAllRanges();
        const rect = win.getBoundingClientRect();
        const layerRect = windowLayer.getBoundingClientRect();
        dragState = {
          pointerId: event.pointerId,
          startX: event.clientX,
          startY: event.clientY,
          origLeft: rect.left - layerRect.left,
          origTop: rect.top - layerRect.top,
          width: rect.width,
        };
        dragHandle.setPointerCapture(event.pointerId);
      });

      dragHandle.addEventListener('pointermove', event => {
        if (!dragState || event.pointerId !== dragState.pointerId) return;
        const { width: dw, height: dh } = desktopBounds();
        const rawLeft = dragState.origLeft + (event.clientX - dragState.startX);
        const rawTop = dragState.origTop + (event.clientY - dragState.startY);
        const minVisible = Math.min(dragState.width, 96);
        const clampedLeft = Math.min(Math.max(rawLeft, -(dragState.width - minVisible)), dw - minVisible);
        const clampedTop = Math.min(Math.max(rawTop, 0), dh - 32);
        win.style.left = `${Math.round(clampedLeft)}px`;
        win.style.top = `${Math.round(clampedTop)}px`;
      });

      const endDrag = event => {
        if (!dragState || event.pointerId !== dragState.pointerId) return;
        if (dragHandle.hasPointerCapture(event.pointerId)) {
          dragHandle.releasePointerCapture(event.pointerId);
        }
        delete document.body.dataset.dragging;
        dragState = null;
      };
      dragHandle.addEventListener('pointerup', endDrag);
      dragHandle.addEventListener('pointercancel', endDrag);
    }

    /* Corner resize handle */
    const resizeHandle = win.querySelector('[data-resize-handle]');
    if (resizeHandle && win.dataset.resizable === 'true') {
      let resizeState = null;

      resizeHandle.addEventListener('pointerdown', event => {
        if (event.button !== 0 || win.dataset.maximized === 'true') return;
        event.stopPropagation();
        focusWindow(win);
        document.body.dataset.dragging = 'true';
        window.getSelection?.()?.removeAllRanges();
        const rect = win.getBoundingClientRect();
        const layerRect = windowLayer.getBoundingClientRect();
        resizeState = {
          pointerId: event.pointerId,
          startX: event.clientX,
          startY: event.clientY,
          origW: rect.width,
          origH: rect.height,
          left: rect.left - layerRect.left,
          top: rect.top - layerRect.top,
        };
        resizeHandle.setPointerCapture(event.pointerId);
      });

      resizeHandle.addEventListener('pointermove', event => {
        if (!resizeState || event.pointerId !== resizeState.pointerId) return;
        const { width: dw, height: dh } = desktopBounds();
        const minW = Number(win.dataset.minW) || 320;
        const minH = Number(win.dataset.minH) || 240;
        const maxW = Math.max(minW, dw - resizeState.left);
        const maxH = Math.max(minH, dh - resizeState.top);
        const nextW = Math.min(Math.max(minW, resizeState.origW + (event.clientX - resizeState.startX)), maxW);
        const nextH = Math.min(Math.max(minH, resizeState.origH + (event.clientY - resizeState.startY)), maxH);
        win.style.width = `${Math.round(nextW)}px`;
        win.style.height = `${Math.round(nextH)}px`;
      });

      const endResize = event => {
        if (!resizeState || event.pointerId !== resizeState.pointerId) return;
        if (resizeHandle.hasPointerCapture(event.pointerId)) {
          resizeHandle.releasePointerCapture(event.pointerId);
        }
        delete document.body.dataset.dragging;
        resizeState = null;
      };
      resizeHandle.addEventListener('pointerup', endResize);
      resizeHandle.addEventListener('pointercancel', endResize);
    }
  }

  window.addEventListener('resize', () => {
    for (const win of windows) {
      clampWindow(win);
    }
  });

  /* --- Desktop & Folder Icon Selection / Launch --- */
  const clearDesktopSelection = () => {
    for (const icon of desktop.querySelectorAll('[data-desktop-icon]')) {
      icon.dataset.selected = 'false';
    }
  };

  desktop.addEventListener('click', event => {
    if (!event.target.closest('[data-desktop-icon]') && !event.target.closest('.w95-window')) {
      clearDesktopSelection();
    }
  });

  for (const icon of desktop.querySelectorAll('[data-desktop-icon]')) {
    icon.addEventListener('click', event => {
      event.stopPropagation();
      clearDesktopSelection();
      icon.dataset.selected = 'true';
      openAppById(icon.dataset.openApp);
    });
  }

  /* Games folder icons (also dynamically updated by icon count) */
  const gamesGrid = document.getElementById('games-folder-grid');
  const gamesCount = document.getElementById('games-count');
  const gamesStatus = document.getElementById('games-status');

  const syncGamesFolder = () => {
    if (!gamesGrid) return;
    const items = [...gamesGrid.querySelectorAll('[data-folder-icon]')];
    if (gamesCount) {
      gamesCount.textContent = `${items.length} object(s)`;
    }
    const defaultStatus = gamesStatus ? gamesStatus.textContent : '';
    const resetDesc = () => {
      if (gamesStatus) gamesStatus.textContent = defaultStatus;
    };
    for (const item of items) {
      const showDesc = () => {
        if (gamesStatus && item.dataset.desc) {
          gamesStatus.textContent = item.dataset.desc;
        }
      };
      item.addEventListener('mouseenter', showDesc);
      item.addEventListener('focus', showDesc);
      item.addEventListener('mouseleave', resetDesc);
      item.addEventListener('blur', resetDesc);
      item.addEventListener('click', () => {
        for (const other of items) other.dataset.selected = 'false';
        item.dataset.selected = 'true';
        showDesc();
        openAppById(item.dataset.openApp);
      });
    }
  };
  syncGamesFolder();

  /* --- Internet Explorer Navigation & Address Bar --- */
  const ieViewport = document.getElementById('resume-body');
  const ieAddress = document.getElementById('ie-address-input');
  const ieAddrForm = document.getElementById('ie-addr-form');
  const ieBackBtn = document.getElementById('ie-back');
  const ieForwardBtn = document.getElementById('ie-forward');
  const ieThrobber = document.getElementById('ie-throbber');
  const ieStatus = document.getElementById('ie-status');

  const ieHistory = ['overview'];
  let ieHistoryIndex = 0;
  let throbTimer = 0;

  const pulseThrobber = statusText => {
    if (ieStatus && statusText) ieStatus.textContent = statusText;
    if (!ieThrobber) return;
    ieThrobber.dataset.loading = 'true';
    window.clearTimeout(throbTimer);
    throbTimer = window.setTimeout(() => {
      ieThrobber.dataset.loading = 'false';
      if (ieStatus) ieStatus.textContent = 'Done';
    }, 320);
  };

  const syncIEButtons = () => {
    if (ieBackBtn) ieBackBtn.disabled = ieHistoryIndex <= 0;
    if (ieForwardBtn) ieForwardBtn.disabled = ieHistoryIndex >= ieHistory.length - 1;
  };

  const scrollIEToSection = (sectionId, pushHistory) => {
    if (!ieViewport) return;
    const cleanId = sectionId || 'overview';
    const target = cleanId === 'overview' ? null : document.getElementById(cleanId);

    if (target && ieViewport.contains(target)) {
      const topOffset = target.offsetTop - 16;
      ieViewport.scrollTo({
        top: Math.max(0, topOffset),
        behavior: reducedMotion() ? 'auto' : 'smooth',
      });
    } else {
      ieViewport.scrollTo({
        top: 0,
        behavior: reducedMotion() ? 'auto' : 'smooth',
      });
    }

    if (ieAddress) {
      ieAddress.value =
        cleanId === 'overview'
          ? 'https://rustatian.me/resume.htm'
          : `https://rustatian.me/resume.htm#${cleanId}`;
    }

    if (pushHistory && ieHistory[ieHistoryIndex] !== cleanId) {
      ieHistory.splice(ieHistoryIndex + 1);
      ieHistory.push(cleanId);
      ieHistoryIndex = ieHistory.length - 1;
    }

    syncIEButtons();
    pulseThrobber(`Opening https://rustatian.me/resume.htm${cleanId === 'overview' ? '' : `#${cleanId}`}...`);
  };

  if (ieViewport) {
    ieViewport.addEventListener('click', event => {
      const link = event.target.closest('a[data-ie-section]');
      if (!link) return;
      event.preventDefault();
      scrollIEToSection(link.dataset.ieSection, true);
    });
  }

  if (ieAddrForm && ieAddress) {
    ieAddrForm.addEventListener('submit', event => {
      event.preventDefault();
      const blogPath = resolveBlogPath(ieAddress.value);
      if (blogPath) {
        window.location.href = blogPath;
        return;
      }
      const raw = ieAddress.value.trim().toLowerCase();
      if (raw.includes('minesweeper') || raw.includes('winmine')) {
        openAppById('win-minesweeper');
        return;
      }
      if (raw.includes('solitaire') || raw.includes('sol.exe')) {
        openAppById('win-solitaire');
        return;
      }
      if (raw.includes('skifree') || raw.includes('ski32')) {
        openAppById('win-skifree');
        return;
      }
      if (raw.includes('games')) {
        openAppById('win-games');
        return;
      }
      if (raw.includes('projects')) {
        openAppById('win-wordpad');
        return;
      }
      if (raw.includes('github.log') || raw.includes('notepad')) {
        openAppById('win-notepad');
        return;
      }
      if (raw.includes('mail')) {
        openAppById('win-mail');
        return;
      }

      const hashIdx = raw.indexOf('#');
      const sec = hashIdx >= 0 ? raw.slice(hashIdx + 1) : 'overview';
      scrollIEToSection(sec, true);
    });
  }
  syncIEButtons();

  /* --- WordPad Formatting Controls --- */
  const wpDoc = document.getElementById('wordpad-doc');
  const wpFont = document.getElementById('wp-font');
  const wpSize = document.getElementById('wp-size');
  if (wpDoc && wpFont) {
    wpFont.addEventListener('change', () => {
      wpDoc.dataset.font = wpFont.value;
    });
  }
  if (wpDoc && wpSize) {
    wpSize.addEventListener('change', () => {
      wpDoc.dataset.size = wpSize.value;
    });
  }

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

  /* --- Global Delegated Actions --- */
  document.addEventListener('click', async event => {
    const winBtn = event.target.closest('[data-win-action]');
    if (winBtn) {
      const win = winBtn.closest('.w95-window');
      const wa = winBtn.dataset.winAction;
      if (wa === 'minimize') minimizeWindow(win);
      else if (wa === 'maximize') toggleMaximizeWindow(win);
      else if (wa === 'close') closeWindow(win);
      return;
    }

    const trigger = event.target.closest('[data-action]');
    if (!trigger) return;

    const action = trigger.dataset.action;
    if (action === 'toggle-theme') {
      toggleTheme();
      setStartOpen(false);
    } else if (action === 'print') {
      setStartOpen(false);
      window.print();
    } else if (action === 'open-app') {
      openAppById(trigger.dataset.appId);
    } else if (action === 'ie-home') {
      scrollIEToSection('overview', true);
    } else if (action === 'ie-refresh') {
      pulseThrobber('Refreshing page...');
    } else if (action === 'ie-back' && ieHistoryIndex > 0) {
      ieHistoryIndex -= 1;
      scrollIEToSection(ieHistory[ieHistoryIndex], false);
    } else if (action === 'ie-forward' && ieHistoryIndex < ieHistory.length - 1) {
      ieHistoryIndex += 1;
      scrollIEToSection(ieHistory[ieHistoryIndex], false);
    } else if (action === 'notepad-wrap') {
      const pre = document.getElementById('notepad-pre');
      if (pre) {
        const next = pre.dataset.wrap === 'true' ? 'false' : 'true';
        pre.dataset.wrap = next;
        trigger.setAttribute('aria-pressed', next);
      }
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
