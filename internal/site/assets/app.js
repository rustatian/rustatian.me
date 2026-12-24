(() => {
  'use strict';

  const THEME_KEY = 'rustatian-v2-theme';
  const SFX_KEY = 'rustatian-sfx';
  const STEP_MS = 4500;
  const TICK_COOLDOWN_MS = 45;
  const MASTER_GAIN = 0.45;
  const WASH_ANIM = { duration: 600, easing: 'cubic-bezier(0.3, 0.5, 0.3, 1)', fill: 'forwards' };
  const liveStatus = document.getElementById('live-status');
  const darkQuery = typeof matchMedia === 'function' ? matchMedia('(prefers-color-scheme: dark)') : null;
  const reducedMotion =
    typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches;
  const AudioCtx =
    typeof AudioContext === 'function'
      ? AudioContext
      : typeof webkitAudioContext === 'function'
        ? webkitAudioContext
        : null;

  let copyTimer = null;
  let latestWash = null;
  let audioCtx = null;
  let masterGain = null;
  let noiseBuffer = null;
  let lastTickMs = 0;
  let soundEnabled = readInitialSound();

  function readInitialSound() {
    try {
      const saved = localStorage.getItem(SFX_KEY);
      if (saved === 'off') return false;
      if (saved === 'on') return true;
    } catch {
      // Ignore storage errors in restricted browsing contexts.
    }
    return !reducedMotion;
  }

  function announce(msg) {
    if (liveStatus) liveStatus.textContent = msg;
  }

  function ensureAudio() {
    if (audioCtx || !AudioCtx) return audioCtx;
    try {
      audioCtx = new AudioCtx();
      const rate = audioCtx.sampleRate || 44100;
      masterGain = audioCtx.createGain();
      masterGain.gain.value = soundEnabled ? MASTER_GAIN : 0;
      const comp = audioCtx.createDynamicsCompressor();
      comp.threshold.value = -8;
      comp.knee.value = 6;
      comp.ratio.value = 12;
      comp.attack.value = 0.002;
      comp.release.value = 0.08;
      masterGain.connect(comp);
      comp.connect(audioCtx.destination);
      const len = Math.max(1, Math.floor(rate * 0.12));
      noiseBuffer = audioCtx.createBuffer(1, len, rate);
      const data = noiseBuffer.getChannelData(0);
      for (let i = 0; i < len; i += 1) {
        data[i] = Math.random() * 2 - 1;
      }
    } catch {
      audioCtx = null;
      masterGain = null;
      noiseBuffer = null;
    }
    return audioCtx;
  }

  function unlockAudio() {
    if (!soundEnabled) return;
    const ctx = ensureAudio();
    if (ctx && ctx.state === 'suspended' && typeof ctx.resume === 'function') {
      try {
        const res = ctx.resume();
        if (res && typeof res.catch === 'function') res.catch(() => {});
      } catch {
        // Ignore autoplay resume errors.
      }
    }
  }

  function playNoiseBurst(t, freq, q, dur, peakGain, filterType = 'bandpass') {
    const src = audioCtx.createBufferSource();
    src.buffer = noiseBuffer;
    const filter = audioCtx.createBiquadFilter();
    filter.type = filterType;
    filter.frequency.value = freq;
    filter.Q.value = q;
    const gain = audioCtx.createGain();
    gain.gain.setValueAtTime(peakGain, t);
    gain.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    src.connect(filter);
    filter.connect(gain);
    gain.connect(masterGain);
    src.start(t);
    src.stop(t + dur + 0.005);
  }

  function playSineSweep(t, startFreq, endFreq, dur, peakGain) {
    const osc = audioCtx.createOscillator();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(startFreq, t);
    if (endFreq !== startFreq) {
      osc.frequency.exponentialRampToValueAtTime(endFreq, t + dur);
    }
    const gain = audioCtx.createGain();
    gain.gain.setValueAtTime(0.0001, t);
    gain.gain.linearRampToValueAtTime(peakGain, t + 0.004);
    gain.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    osc.connect(gain);
    gain.connect(masterGain);
    osc.start(t);
    osc.stop(t + dur + 0.005);
  }

  function playSound(name, { isAuto = false } = {}) {
    if (!soundEnabled) return;
    if (isAuto) {
      if (!audioCtx || audioCtx.state !== 'running') return;
    } else {
      unlockAudio();
      if (!audioCtx) return;
    }
    if (!masterGain || !noiseBuffer) return;

    if (name === 'tick') {
      const nowMs = Date.now();
      if (nowMs - lastTickMs < TICK_COOLDOWN_MS) return;
      lastTickMs = nowMs;
    }

    const t = audioCtx.currentTime || 0;
    try {
      switch (name) {
        case 'release':
          playNoiseBurst(t, 4600, 1.8, 0.016, 0.22);
          playSineSweep(t, 3200, 3200, 0.045, 0.14);
          break;
        case 'toggle':
          playNoiseBurst(t, 2200, 1.6, 0.016, 0.22);
          playNoiseBurst(t + 0.024, 3800, 1.6, 0.02, 0.18);
          break;
        case 'tick':
          playNoiseBurst(t, 5400, 1.8, 0.016, 0.14);
          playSineSweep(t, 2600, 2600, 0.012, 0.08);
          break;
        case 'drop':
          playSineSweep(t, 250, 135, 0.085, 0.22);
          playNoiseBurst(t, 650, 0.9, 0.04, 0.16, 'lowpass');
          break;
        case 'rise':
          playSineSweep(t, 330, 520, 0.09, 0.18);
          playNoiseBurst(t + 0.02, 5200, 1.8, 0.014, 0.12);
          break;
        default:
          break;
      }
    } catch {
      // Ignore Web Audio scheduling errors in partial implementations.
    }
  }

  function stepSound(figId, step, totalSteps) {
    const s = String(step);
    if (figId === 'perf-pipeline' && s === '1') return 'drop';
    if (s === String(totalSteps)) return 'rise';
    return 'tick';
  }

  function isElementVisible(el) {
    if (document.hidden) return false;
    if (!el || typeof el.getBoundingClientRect !== 'function') return false;
    const rect = el.getBoundingClientRect();
    const vh = typeof innerHeight === 'number' ? innerHeight : 0;
    return rect.bottom > 0 && rect.top < vh;
  }

  function syncSoundControls() {
    for (const btn of document.querySelectorAll('[data-action="toggle-sound"]')) {
      btn.setAttribute('aria-pressed', soundEnabled ? 'true' : 'false');
      btn.setAttribute('title', soundEnabled ? 'Sound on' : 'Sound off');
    }
    if (masterGain) {
      masterGain.gain.value = soundEnabled ? MASTER_GAIN : 0;
    }
  }

  function toggleSound() {
    soundEnabled = !soundEnabled;
    try {
      localStorage.setItem(SFX_KEY, soundEnabled ? 'on' : 'off');
    } catch {
      // Ignore storage errors in restricted browsing contexts.
    }
    syncSoundControls();
    announce(soundEnabled ? 'Sound effects on.' : 'Sound effects muted.');
    if (soundEnabled) playSound('release');
  }

  function readStoredTheme() {
    try {
      const saved = localStorage.getItem(THEME_KEY);
      if (saved === 'light' || saved === 'dark') return saved;
    } catch {
      // Ignore storage errors in restricted browsing contexts.
    }
    return null;
  }

  function resolveStoredOrSystemTheme() {
    return readStoredTheme() || (darkQuery && darkQuery.matches ? 'dark' : 'light');
  }

  function resolveCurrentTheme() {
    const attr = document.documentElement.dataset.theme;
    if (attr === 'dark' || attr === 'light') return attr;
    return resolveStoredOrSystemTheme();
  }

  function syncThemeControls(theme) {
    const isDark = theme === 'dark';
    for (const btn of document.querySelectorAll('[data-action="toggle-theme"]')) {
      btn.setAttribute('aria-label', isDark ? 'Switch to light mode' : 'Switch to dark mode');
      btn.setAttribute('title', isDark ? 'Dark mode · click for light' : 'Light mode · click for dark');
    }
    const meta = document.querySelector('meta[name="color-scheme"]');
    if (meta) meta.content = theme;
  }

  function applyTheme(next, { persist = true, shouldAnnounce = true } = {}) {
    document.documentElement.dataset.theme = next;
    if (persist) {
      try {
        localStorage.setItem(THEME_KEY, next);
      } catch {
        // Ignore storage errors in restricted browsing contexts.
      }
    }
    syncThemeControls(next);
    if (shouldAnnounce) announce(`Theme set to ${next}.`);
  }

  function toggleTheme(event, trigger) {
    const current = resolveCurrentTheme();
    const next = current === 'dark' ? 'light' : 'dark';
    if (typeof document.startViewTransition !== 'function' || reducedMotion) {
      applyTheme(next);
      return;
    }

    let x = 0;
    let y = 0;
    if (event && event.detail !== 0 && typeof event.clientX === 'number' && typeof event.clientY === 'number') {
      x = event.clientX;
      y = event.clientY;
    } else if (trigger && typeof trigger.getBoundingClientRect === 'function') {
      const rect = trigger.getBoundingClientRect();
      const left = typeof rect.x === 'number' ? rect.x : rect.left || 0;
      const top = typeof rect.y === 'number' ? rect.y : rect.top || 0;
      x = left + (rect.width || 0) / 2;
      y = top + (rect.height || 0) / 2;
    }

    const vw = typeof innerWidth === 'number' ? innerWidth : 0;
    const vh = typeof innerHeight === 'number' ? innerHeight : 0;
    const radius = Math.hypot(Math.max(x, vw - x), Math.max(y, vh - y));
    const root = document.documentElement;
    root.dataset.themeWash = '';
    const token = {};
    latestWash = token;

    const vt = document.startViewTransition(() => {
      applyTheme(next);
    });
    if (vt && vt.ready && typeof vt.ready.then === 'function') {
      vt.ready.then(() => {
        if (typeof root.animate === 'function') {
          root.animate(
            { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`] },
            { ...WASH_ANIM, pseudoElement: '::view-transition-new(root)' },
          );
        }
      }, () => {});
    }
    if (vt && vt.finished && typeof vt.finished.finally === 'function') {
      vt.finished.finally(() => {
        if (latestWash === token) delete root.dataset.themeWash;
      });
    }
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
        playSound('release');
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

  function setStepperStep(fig, step, { isAuto = false } = {}) {
    const buttons = fig.querySelectorAll('[data-figure-step]');
    const total = buttons.length || 4;
    fig.dataset.step = String(step);
    for (const btn of buttons) {
      btn.setAttribute('aria-selected', btn.dataset.figureStep === String(step) ? 'true' : 'false');
    }
    if (!isAuto || isElementVisible(fig)) {
      playSound(stepSound(fig.dataset.figure, step, total), { isAuto });
    }
  }

  function setFigureMode(fig, mode) {
    fig.dataset.mode = mode;
    for (const btn of fig.querySelectorAll('[data-figure-mode]')) {
      btn.setAttribute('aria-selected', btn.dataset.figureMode === mode ? 'true' : 'false');
    }
    if (fig.dataset.figure === 'core-pinning') {
      announce(`CPU benchmark mode set to ${mode}.`);
    } else {
      announce(`Figure view set to ${mode}.`);
    }
    playSound('toggle');
  }

  syncThemeControls(resolveCurrentTheme());
  syncSoundControls();

  document.addEventListener('pointerdown', unlockAudio, { passive: true });
  document.addEventListener('keydown', unlockAudio, { passive: true });
  if (typeof addEventListener === 'function') {
    addEventListener('storage', (event) => {
      if (event.key === THEME_KEY || event.key === null) {
        applyTheme(resolveStoredOrSystemTheme(), { persist: false, shouldAnnounce: false });
      }
    });
  }
  if (darkQuery && typeof darkQuery.addEventListener === 'function') {
    darkQuery.addEventListener('change', (event) => {
      if (!readStoredTheme()) {
        applyTheme(event.matches ? 'dark' : 'light', { persist: false, shouldAnnounce: false });
      }
    });
  }

  const stepperFigures = [];
  for (const fig of document.querySelectorAll('[data-figure]')) {
    if (fig.querySelectorAll('[data-figure-step]').length > 0) {
      stepperFigures.push(fig);
    }
  }
  for (const fig of stepperFigures) {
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
      const total = fig.querySelectorAll('[data-figure-step]').length || 4;
      const cur = Number.parseInt(fig.dataset.step || '1', 10);
      const next = cur >= total ? 1 : cur + 1;
      setStepperStep(fig, next, { isAuto: true });
    }, STEP_MS);
  }

  document.addEventListener('click', (event) => {
    const stepBtn = event.target.closest('[data-figure-step]');
    if (stepBtn) {
      const fig = stepBtn.closest('[data-figure]');
      if (fig) {
        fig.dataset.paused = 'true';
        setStepperStep(fig, stepBtn.dataset.figureStep);
      }
      return;
    }

    const modeBtn = event.target.closest('[data-figure-mode]');
    if (modeBtn) {
      const fig = modeBtn.closest('[data-figure]');
      if (fig) setFigureMode(fig, modeBtn.dataset.figureMode);
      return;
    }

    const trigger = event.target.closest('[data-action]');
    if (trigger) {
      if (trigger.dataset.action === 'toggle-sound') toggleSound();
      if (trigger.dataset.action === 'toggle-theme') toggleTheme(event, trigger);
      if (trigger.dataset.action === 'copy-email') copyEmail(trigger);
      return;
    }

    if (event.target.closest('a, button')) {
      playSound('tick');
    }
  });
})();
