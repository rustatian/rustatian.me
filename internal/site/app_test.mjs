import assert from 'node:assert/strict';
import fs from 'node:fs';
import { describe, it } from 'node:test';
import vm from 'node:vm';

const appSrc = fs.readFileSync(new URL('./assets/app.js', import.meta.url), 'utf8');
const handlerSrc = fs.readFileSync(new URL('../httpserver/handler.go', import.meta.url), 'utf8');
const inlineThemeMatch = handlerSrc.match(/const InlineThemeScript = `([^`]+)`/);
assert.ok(inlineThemeMatch, 'could not extract InlineThemeScript from handler.go');
const inlineThemeScript = inlineThemeMatch[1];

function createMockAudioContext() {
  const stats = {
    created: 0,
    resumed: 0,
    oscillators: [],
    noiseSources: 0,
    filters: [],
    masterGains: [],
  };

  class MockAudioContext {
    constructor() {
      stats.created += 1;
      this.state = 'suspended';
      this.sampleRate = 48000;
      this.currentTime = 0;
      this.destination = {};
    }
    resume() {
      stats.resumed += 1;
      this.state = 'running';
      return Promise.resolve();
    }
    createGain() {
      const g = {
        gain: {
          value: 1,
          setValueAtTime() {},
          linearRampToValueAtTime() {},
          exponentialRampToValueAtTime() {},
        },
        connect() {},
      };
      stats.masterGains.push(g);
      return g;
    }
    createDynamicsCompressor() {
      return {
        threshold: { value: 0 },
        knee: { value: 0 },
        ratio: { value: 0 },
        attack: { value: 0 },
        release: { value: 0 },
        connect() {},
      };
    }
    createBuffer(channels, len) {
      const buf = new Float32Array(len);
      return { getChannelData() { return buf; } };
    }
    createBufferSource() {
      stats.noiseSources += 1;
      return { buffer: null, connect() {}, start() {}, stop() {} };
    }
    createBiquadFilter() {
      const f = { type: '', frequency: { value: 0 }, Q: { value: 0 }, connect() {} };
      stats.filters.push(f);
      return f;
    }
    createOscillator() {
      const osc = {
        type: '',
        freqs: [],
        frequency: {
          setValueAtTime(v) { osc.freqs.push(v); },
          exponentialRampToValueAtTime(v) { osc.freqs.push(v); },
        },
        connect() {},
        start() {},
        stop() {},
      };
      stats.oscillators.push(osc);
      return osc;
    }
  }

  return { MockAudioContext, stats };
}

function createHarness({
  initialTheme = 'light',
  clipboard = undefined,
  reducedMotion = false,
  systemDark = false,
  hidden = false,
  storageThrows = false,
  pipelines = [],
  initialStorage = {},
  audioContext = undefined,
  innerWidth = 1440,
  innerHeight = 900,
  startViewTransition = undefined,
  toggleRect = { x: 1200, y: 20, width: 36, height: 36 },
} = {}) {
  const docListeners = new Map();
  const winListeners = new Map();
  const darkListeners = [];
  const themeAttrs = new Map();
  const soundAttrs = new Map();
  const animations = [];
  const metaTag = { content: 'light dark' };
  let currentSystemDark = systemDark;
  let currentHidden = hidden;
  let nowMs = 1000;
  const toggleBtn = {
    dataset: { action: 'toggle-theme' },
    getBoundingClientRect() { return toggleRect; },
    setAttribute(k, v) { themeAttrs.set(k, v); },
    getAttribute(k) { return themeAttrs.get(k) ?? null; },
  };
  const soundBtn = {
    dataset: { action: 'toggle-sound' },
    setAttribute(k, v) { soundAttrs.set(k, v); },
    getAttribute(k) { return soundAttrs.get(k) ?? null; },
  };
  const liveStatus = { textContent: '' };
  const stored = new Map(Object.entries(initialStorage));
  const intervals = [];
  const timeouts = [];
  const clearedTimeouts = [];

  const dataset = initialTheme === null ? {} : { theme: initialTheme };
  const documentElement = {
    dataset,
    animate(keyframes, options) {
      animations.push({ keyframes, options });
    },
  };

  const document = {
    documentElement,
    get hidden() { return currentHidden; },
    addEventListener(type, fn) {
      if (!docListeners.has(type)) docListeners.set(type, []);
      docListeners.get(type).push(fn);
    },
    dispatch(type, event) {
      for (const fn of docListeners.get(type) || []) fn(event);
    },
    querySelector(sel) {
      if (sel === 'meta[name="color-scheme"]') return metaTag;
      return null;
    },
    querySelectorAll(sel) {
      if (sel === '[data-action="toggle-theme"]') return [toggleBtn];
      if (sel === '[data-action="toggle-sound"]') return [soundBtn];
      if (sel === '[data-figure="perf-pipeline"]' || sel === '[data-figure]') return pipelines;
      return [];
    },
    getElementById(id) {
      if (id === 'live-status') return liveStatus;
      return null;
    },
  };
  if (startViewTransition !== undefined) {
    document.startViewTransition = startViewTransition;
  }

  const localStorage = {
    getItem(k) {
      if (storageThrows) throw new Error('storage blocked');
      return stored.get(k) ?? null;
    },
    setItem(k, v) {
      if (storageThrows) throw new Error('storage blocked');
      stored.set(k, v);
    },
  };

  const navigator = clipboard === undefined ? {} : { clipboard };

  const sandbox = {
    document,
    navigator,
    localStorage,
    innerWidth,
    innerHeight,
    Date: { now: () => nowMs },
    addEventListener(type, fn) {
      if (!winListeners.has(type)) winListeners.set(type, []);
      winListeners.get(type).push(fn);
    },
    matchMedia(query) {
      if (query === '(prefers-color-scheme: dark)') {
        return {
          get matches() { return currentSystemDark; },
          addEventListener(type, fn) {
            if (type === 'change') darkListeners.push(fn);
          },
        };
      }
      return { matches: reducedMotion };
    },
    setTimeout(fn) { timeouts.push(fn); return timeouts.length; },
    clearTimeout(id) { clearedTimeouts.push(id); },
    setInterval(fn) { intervals.push(fn); return intervals.length; },
  };
  if (audioContext !== undefined) {
    sandbox.AudioContext = audioContext;
  }

  vm.runInNewContext(appSrc, sandbox);

  return {
    document,
    metaTag,
    toggleBtn,
    soundBtn,
    liveStatus,
    stored,
    timeouts,
    clearedTimeouts,
    intervals,
    animations,
    advanceNow(ms) { nowMs += ms; },
    setHidden(v) { currentHidden = v; },
    click(matches, eventExtra = {}) {
      document.dispatch('click', {
        ...eventExtra,
        target: {
          closest(sel) {
            return matches[sel] ?? null;
          },
        },
      });
    },
    dispatchStorage(key, newValue) {
      if (key === null) stored.clear();
      else if (newValue === null) stored.delete(key);
      else stored.set(key, newValue);
      for (const fn of winListeners.get('storage') || []) fn({ key, newValue });
    },
    dispatchSystemTheme(matches) {
      currentSystemDark = matches;
      for (const fn of darkListeners) fn({ matches });
    },
  };
}

function makeFigure(dataset, selectorKey, buttons, rect = { top: 100, bottom: 500 }) {
  const listeners = new Map();
  return {
    dataset,
    getBoundingClientRect() { return rect; },
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, []);
      listeners.get(type).push(fn);
    },
    dispatch(type) {
      for (const fn of listeners.get(type) || []) fn();
    },
    querySelectorAll(sel) {
      return sel === selectorKey ? buttons : [];
    },
  };
}

function makeTabButton(dataset) {
  const attrs = new Map();
  return {
    dataset,
    setAttribute(k, v) { attrs.set(k, v); },
    getAttribute(k) { return attrs.get(k) ?? null; },
  };
}

describe('app.js theme toggle', () => {
  it('syncs aria-label and title on load, toggles silently light <-> dark', () => {
    const mock = createMockAudioContext();
    const h = createHarness({ initialTheme: 'light', audioContext: mock.MockAudioContext });
    assert.equal(h.toggleBtn.getAttribute('aria-label'), 'Switch to dark mode');
    assert.equal(h.toggleBtn.getAttribute('title'), 'Light mode · click for dark');

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.metaTag.content, 'dark');
    assert.equal(h.toggleBtn.getAttribute('aria-label'), 'Switch to light mode');
    assert.equal(h.toggleBtn.getAttribute('title'), 'Dark mode · click for light');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'dark');
    assert.equal(h.liveStatus.textContent, 'Theme set to dark.');
    assert.equal(mock.stats.created, 0);

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'light');
    assert.equal(h.metaTag.content, 'light');
    assert.equal(h.toggleBtn.getAttribute('aria-label'), 'Switch to dark mode');
    assert.equal(h.toggleBtn.getAttribute('title'), 'Light mode · click for dark');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'light');
    assert.equal(h.liveStatus.textContent, 'Theme set to light.');
  });

  it('uses View Transitions circular wash from click coordinates and cleans up themeWash', async () => {
    let finishWash;
    let vtCalls = 0;
    const h = createHarness({
      initialTheme: 'light',
      innerWidth: 1440,
      innerHeight: 900,
      startViewTransition(cb) {
        vtCalls += 1;
        assert.equal(h.document.documentElement.dataset.themeWash, '');
        cb();
        return {
          ready: Promise.resolve(),
          finished: new Promise((resolve) => { finishWash = resolve; }),
        };
      },
    });

    h.click({ '[data-action]': h.toggleBtn }, { detail: 1, clientX: 1000, clientY: 30 });
    await Promise.resolve();
    await Promise.resolve();

    assert.equal(vtCalls, 1);
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.animations.length, 1);
    const radius = Math.hypot(Math.max(1000, 440), Math.max(30, 870));
    assert.deepEqual(Array.from(h.animations[0].keyframes.clipPath), [
      'circle(0px at 1000px 30px)',
      `circle(${radius}px at 1000px 30px)`,
    ]);
    assert.equal(h.animations[0].options.pseudoElement, '::view-transition-new(root)');
    assert.equal(h.animations[0].options.duration, 600);

    finishWash();
    await Promise.resolve();
    await Promise.resolve();
    assert.equal('themeWash' in h.document.documentElement.dataset, false);
  });

  it('centers wash on button for keyboard activation and skips wash on reduced motion', async () => {
    let vtCalls = 0;
    const hKey = createHarness({
      initialTheme: 'light',
      innerWidth: 1440,
      innerHeight: 900,
      toggleRect: { x: 1200, y: 20, width: 36, height: 36 },
      startViewTransition(cb) {
        vtCalls += 1;
        cb();
        return { ready: Promise.resolve(), finished: Promise.resolve() };
      },
    });
    hKey.click({ '[data-action]': hKey.toggleBtn }, { detail: 0 });
    await Promise.resolve();
    await Promise.resolve();
    assert.equal(vtCalls, 1);
    assert.equal(hKey.animations[0].keyframes.clipPath[0], 'circle(0px at 1218px 38px)');

    let rmCalls = 0;
    const hRM = createHarness({
      initialTheme: 'light',
      reducedMotion: true,
      startViewTransition(cb) { rmCalls += 1; cb(); return { ready: Promise.resolve(), finished: Promise.resolve() }; },
    });
    hRM.click({ '[data-action]': hRM.toggleBtn }, { detail: 1, clientX: 50, clientY: 50 });
    assert.equal(rmCalls, 0);
    assert.equal(hRM.document.documentElement.dataset.theme, 'dark');
  });

  it('syncs theme across tabs via storage and follows OS change when unset', () => {
    const h = createHarness({ initialTheme: 'light', systemDark: false });
    h.dispatchSystemTheme(true);
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.liveStatus.textContent, '');

    h.dispatchStorage('rustatian-v2-theme', 'light');
    assert.equal(h.document.documentElement.dataset.theme, 'light');
    assert.equal(h.liveStatus.textContent, '');

    // Once stored override exists, OS change must not overwrite it.
    h.dispatchSystemTheme(true);
    assert.equal(h.document.documentElement.dataset.theme, 'light');

    // Clearing a single key reverts to dark system preference.
    h.dispatchStorage('rustatian-v2-theme', null);
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.metaTag.content, 'dark');

    // Clearing all storage (key === null) also reverts to dark system preference.
    h.dispatchStorage('rustatian-v2-theme', 'light');
    assert.equal(h.document.documentElement.dataset.theme, 'light');
    h.dispatchStorage(null, null);
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.metaTag.content, 'dark');
  });

  it('resolves system dark preference when dataset.theme is unset and storage throws', () => {
    const h = createHarness({ initialTheme: null, systemDark: true, storageThrows: true });
    assert.equal(h.metaTag.content, 'dark');
    assert.equal(h.toggleBtn.getAttribute('aria-label'), 'Switch to light mode');

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'light');
    assert.equal(h.metaTag.content, 'light');
  });
});

describe('InlineThemeScript', () => {
  const cases = [
    { name: 'unset storage follows dark OS', stored: null, osDark: true, want: 'dark' },
    { name: 'unset storage follows light OS', stored: null, osDark: false, want: 'light' },
    { name: 'stored light overrides dark OS', stored: 'light', osDark: true, want: 'light' },
    { name: 'stored dark overrides light OS', stored: 'dark', osDark: false, want: 'dark' },
    { name: 'throwing storage falls back to dark OS', throws: true, osDark: true, want: 'dark' },
    { name: 'throwing storage falls back to light OS', throws: true, osDark: false, want: 'light' },
    { name: 'missing matchMedia defaults to light', stored: null, noMatchMedia: true, want: 'light' },
  ];

  for (const tc of cases) {
    it(tc.name, () => {
      const meta = { content: 'light dark' };
      const documentElement = { dataset: {} };
      const sandbox = {
        document: {
          documentElement,
          querySelector(sel) { return sel === 'meta[name="color-scheme"]' ? meta : null; },
        },
        localStorage: {
          getItem() {
            if (tc.throws) throw new Error('blocked');
            return tc.stored;
          },
        },
      };
      if (!tc.noMatchMedia) {
        sandbox.matchMedia = () => ({ matches: Boolean(tc.osDark) });
      }
      vm.runInNewContext(inlineThemeScript, sandbox);
      assert.equal(documentElement.dataset.theme, tc.want);
      assert.equal(meta.content, tc.want);
    });
  }
});

describe('app.js sound effects', () => {
  it('defaults enabled, persists mute/unmute, and plays release on unmute', () => {
    const mock = createMockAudioContext();
    const h = createHarness({ audioContext: mock.MockAudioContext });
    assert.equal(h.soundBtn.getAttribute('aria-pressed'), 'true');
    assert.equal(mock.stats.created, 0);

    // Mute
    h.click({ '[data-action]': h.soundBtn });
    assert.equal(h.soundBtn.getAttribute('aria-pressed'), 'false');
    assert.equal(h.stored.get('rustatian-sfx'), 'off');
    assert.equal(h.liveStatus.textContent, 'Sound effects muted.');
    assert.equal(mock.stats.created, 0);

    // Unmute triggers release sound (1 noise burst + 1 3200Hz sine)
    h.click({ '[data-action]': h.soundBtn });
    assert.equal(h.soundBtn.getAttribute('aria-pressed'), 'true');
    assert.equal(h.stored.get('rustatian-sfx'), 'on');
    assert.equal(h.liveStatus.textContent, 'Sound effects on.');
    assert.equal(mock.stats.created, 1);
    assert.equal(mock.stats.oscillators.length, 1);
    assert.deepEqual(mock.stats.oscillators[0].freqs, [3200]);
  });

  it('respects localStorage off and prefers-reduced-motion on load', () => {
    const mockOff = createMockAudioContext();
    const hOff = createHarness({ initialStorage: { 'rustatian-sfx': 'off' }, audioContext: mockOff.MockAudioContext });
    assert.equal(hOff.soundBtn.getAttribute('aria-pressed'), 'false');
    hOff.click({ 'a, button': {} });
    assert.equal(mockOff.stats.created, 0);

    const mockRM = createMockAudioContext();
    const hRM = createHarness({ reducedMotion: true, audioContext: mockRM.MockAudioContext });
    assert.equal(hRM.soundBtn.getAttribute('aria-pressed'), 'false');
    hRM.click({ 'a, button': {} });
    assert.equal(mockRM.stats.created, 0);
  });

  it('plays distinct cues for perf-pipeline steps 1 and 4 and stays resilient without AudioContext', () => {
    const tabs = ['1', '2', '3', '4'].map((s) => makeTabButton({ figureStep: s }));
    const fig = makeFigure({ figure: 'perf-pipeline', step: '2' }, '[data-figure-step]', tabs);
    tabs.forEach((b) => { b.closest = (sel) => (sel === '[data-figure]' ? fig : null); });

    const mock = createMockAudioContext();
    const h = createHarness({ pipelines: [fig], audioContext: mock.MockAudioContext });

    h.click({ '[data-figure-step]': tabs[0] });
    assert.deepEqual(mock.stats.oscillators[0].freqs, [250, 135]);

    h.click({ '[data-figure-step]': tabs[3] });
    assert.deepEqual(mock.stats.oscillators[1].freqs, [330, 520]);

    const noAudioTabs = ['1', '2', '3', '4'].map((s) => makeTabButton({ figureStep: s }));
    const noAudioFig = makeFigure({ figure: 'perf-pipeline', step: '2' }, '[data-figure-step]', noAudioTabs);
    noAudioTabs.forEach((b) => { b.closest = (sel) => (sel === '[data-figure]' ? noAudioFig : null); });
    const hNoAudio = createHarness({ pipelines: [noAudioFig], audioContext: undefined });
    assert.doesNotThrow(() => hNoAudio.click({ '[data-figure-step]': noAudioTabs[0] }));
    assert.equal(noAudioFig.dataset.step, '1');
    assert.doesNotThrow(() => hNoAudio.click({ '[data-action]': hNoAudio.toggleBtn }));
    assert.doesNotThrow(() => hNoAudio.click({ '[data-action]': hNoAudio.soundBtn }));
  });

  it('throttles tick sounds within 45ms and plays after cooldown', () => {
    const mock = createMockAudioContext();
    const h = createHarness({ audioContext: mock.MockAudioContext });

    h.click({ 'a, button': {} });
    assert.equal(mock.stats.oscillators.length, 1);

    h.advanceNow(44);
    h.click({ 'a, button': {} });
    assert.equal(mock.stats.oscillators.length, 1);

    h.advanceNow(1);
    h.click({ 'a, button': {} });
    assert.equal(mock.stats.oscillators.length, 2);
  });

  it('gates auto-advance sounds on running AudioContext, visibility, and document.hidden', () => {
    const tabs = ['1', '2', '3', '4'].map((s) => makeTabButton({ figureStep: s }));
    let rect = { top: 1200, bottom: 1600 };
    const fig = {
      dataset: { figure: 'perf-pipeline', step: '1' },
      getBoundingClientRect() { return rect; },
      addEventListener() {},
      querySelectorAll(sel) { return sel === '[data-figure-step]' ? tabs : []; },
    };
    const mock = createMockAudioContext();
    const h = createHarness({ pipelines: [fig], audioContext: mock.MockAudioContext, innerHeight: 900 });

    // Before user gesture (no AudioContext yet): silent even when visible
    rect = { top: 100, bottom: 500 };
    h.intervals[0]();
    assert.equal(mock.stats.created, 0);

    // Unlock via regular link click (state becomes 'running')
    h.click({ 'a, button': {} });
    const oscBefore = mock.stats.oscillators.length;

    // Advance past the 45ms tick cooldown so isElementVisible gates step 2 -> 3 ('tick').
    h.advanceNow(4500);
    rect = { top: 1200, bottom: 1600 };
    h.intervals[0]();
    assert.equal(mock.stats.oscillators.length, oscBefore);

    // Hidden tab with figure inside viewport (step 3 -> 4): silent
    rect = { top: 100, bottom: 500 };
    h.setHidden(true);
    h.intervals[0]();
    assert.equal(mock.stats.oscillators.length, oscBefore);

    // Visible tab and figure inside viewport (step 4 -> 1): plays drop [250, 135]
    h.setHidden(false);
    h.intervals[0]();
    assert.equal(mock.stats.oscillators.length, oscBefore + 1);
    assert.deepEqual(mock.stats.oscillators[oscBefore].freqs, [250, 135]);

    // Visible tab and figure inside viewport after cooldown (step 1 -> 2): plays tick [2600]
    h.advanceNow(4500);
    h.intervals[0]();
    assert.equal(mock.stats.oscillators.length, oscBefore + 2);
    assert.deepEqual(mock.stats.oscillators[oscBefore + 1].freqs, [2600]);
  });
});

describe('app.js copy email', () => {
  it('copies email via clipboard API, updates label and live region, then resets', async () => {
    let copied = null;
    const mock = createMockAudioContext();
    const h = createHarness({
      clipboard: { async writeText(val) { copied = val; } },
      audioContext: mock.MockAudioContext,
    });
    const btn = { dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' }, textContent: 'Copy email' };

    h.click({ '[data-action]': btn });
    await Promise.resolve();

    assert.equal(copied, 'piashchynski.valery@gmail.com');
    assert.equal(btn.textContent, 'Copied');
    assert.equal(h.liveStatus.textContent, 'Email address copied.');
    assert.equal(mock.stats.oscillators.length, 1);
    assert.deepEqual(mock.stats.oscillators[0].freqs, [3200]);
    assert.equal(h.timeouts.length, 1);

    // Second click clears the first reset timer.
    h.click({ '[data-action]': btn });
    await Promise.resolve();
    assert.equal(h.timeouts.length, 2);
    assert.deepEqual(h.clearedTimeouts, [1]);

    h.timeouts[1]();
    assert.equal(btn.textContent, 'Copy email');
  });

  it('handles missing clipboard API without throwing', () => {
    const h = createHarness({ clipboard: undefined });
    const btn = { dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' }, textContent: 'Copy email' };

    assert.doesNotThrow(() => h.click({ '[data-action]': btn }));
    assert.equal(btn.textContent, 'Copy email');
    assert.equal(h.liveStatus.textContent, 'Copy failed. Use the email link.');
  });

  it('handles rejected clipboard write without throwing', async () => {
    const h = createHarness({
      clipboard: { writeText() { return Promise.reject(new Error('denied')); } },
    });
    const btn = { dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' }, textContent: 'Copy email' };

    h.click({ '[data-action]': btn });
    await Promise.resolve();
    await Promise.resolve();

    assert.equal(btn.textContent, 'Copy email');
    assert.equal(h.liveStatus.textContent, 'Copy failed. Use the email link.');
  });
});

describe('app.js interactive figures', () => {
  it('auto-advances perf-pipeline and pauses on manual click', () => {
    const tabs = ['1', '2', '3', '4'].map((s) => makeTabButton({ figureStep: s }));
    const fig = makeFigure({ figure: 'perf-pipeline', step: '1' }, '[data-figure-step]', tabs);
    tabs.forEach((b) => { b.closest = (sel) => (sel === '[data-figure]' ? fig : null); });

    const h = createHarness({ pipelines: [fig] });
    assert.equal(h.intervals.length, 1);

    h.intervals[0]();
    assert.equal(fig.dataset.step, '2');
    assert.equal(tabs[1].getAttribute('aria-selected'), 'true');
    assert.equal(tabs[0].getAttribute('aria-selected'), 'false');

    h.click({ '[data-figure-step]': tabs[3] });
    assert.equal(fig.dataset.step, '4');
    assert.equal(fig.dataset.paused, 'true');
    assert.equal(tabs[3].getAttribute('aria-selected'), 'true');

    h.intervals[0]();
    assert.equal(fig.dataset.step, '4');
  });

  it('wraps 5-step bitwise-shift figure from 5 to 1 and plays rise on step 5', () => {
    const tabs = ['1', '2', '3', '4', '5'].map((s) => makeTabButton({ figureStep: s }));
    const fig = makeFigure({ figure: 'bitwise-shift', step: '4' }, '[data-figure-step]', tabs);
    tabs.forEach((b) => { b.closest = (sel) => (sel === '[data-figure]' ? fig : null); });

    const mock = createMockAudioContext();
    const h = createHarness({ pipelines: [fig], audioContext: mock.MockAudioContext });
    assert.equal(h.intervals.length, 1);

    h.intervals[0]();
    assert.equal(fig.dataset.step, '5');
    assert.equal(tabs[4].getAttribute('aria-selected'), 'true');

    h.intervals[0]();
    assert.equal(fig.dataset.step, '1');
    assert.equal(tabs[0].getAttribute('aria-selected'), 'true');

    h.click({ '[data-figure-step]': tabs[4] });
    assert.equal(fig.dataset.paused, 'true');
    assert.deepEqual(mock.stats.oscillators[0].freqs, [330, 520]);
  });

  it('pauses perf-pipeline immediately when prefers-reduced-motion matches', () => {
    const fig = makeFigure({ figure: 'perf-pipeline', step: '1' }, '[data-figure-step]', [makeTabButton({ figureStep: '1' })]);
    const h = createHarness({ pipelines: [fig], reducedMotion: true });
    assert.equal(fig.dataset.paused, 'true');
    assert.equal(h.intervals.length, 0);
  });

  it('switches mode tabs across core-pinning and elf-sections with toggle sound', () => {
    const unpinned = makeTabButton({ figureMode: 'unpinned' });
    const pinned = makeTabButton({ figureMode: 'pinned' });
    const pinFig = makeFigure({ figure: 'core-pinning', mode: 'unpinned' }, '[data-figure-mode]', [unpinned, pinned]);
    unpinned.closest = (sel) => (sel === '[data-figure]' ? pinFig : null);
    pinned.closest = (sel) => (sel === '[data-figure]' ? pinFig : null);

    const defBtn = makeTabButton({ figureMode: 'default' });
    const stripBtn = makeTabButton({ figureMode: 's' });
    const elfFig = makeFigure({ figure: 'elf-sections', mode: 'default' }, '[data-figure-mode]', [defBtn, stripBtn]);
    defBtn.closest = (sel) => (sel === '[data-figure]' ? elfFig : null);
    stripBtn.closest = (sel) => (sel === '[data-figure]' ? elfFig : null);

    const mock = createMockAudioContext();
    const h = createHarness({ audioContext: mock.MockAudioContext });
    h.click({ '[data-figure-mode]': pinned });
    assert.equal(pinFig.dataset.mode, 'pinned');
    assert.equal(pinned.getAttribute('aria-selected'), 'true');
    assert.equal(unpinned.getAttribute('aria-selected'), 'false');
    assert.equal(h.liveStatus.textContent, 'CPU benchmark mode set to pinned.');
    assert.equal(mock.stats.noiseSources, 2);

    h.click({ '[data-figure-mode]': stripBtn });
    assert.equal(elfFig.dataset.mode, 's');
    assert.equal(stripBtn.getAttribute('aria-selected'), 'true');
    assert.equal(defBtn.getAttribute('aria-selected'), 'false');
    assert.equal(h.liveStatus.textContent, 'Figure view set to s.');
    assert.equal(mock.stats.noiseSources, 4);
  });
});
