import assert from 'node:assert/strict';
import fs from 'node:fs';
import { describe, it } from 'node:test';
import vm from 'node:vm';

const appSrc = fs.readFileSync(new URL('./assets/app.js', import.meta.url), 'utf8');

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
  pipelines = [],
  initialStorage = {},
  audioContext = undefined,
  innerHeight = 900,
} = {}) {
  const docListeners = new Map();
  const themeAttrs = new Map();
  const soundAttrs = new Map();
  const metaTag = { content: 'light dark' };
  const toggleBtn = {
    dataset: { action: 'toggle-theme' },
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

  const document = {
    documentElement: { dataset: { theme: initialTheme } },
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
      if (sel === '[data-figure="perf-pipeline"]') return pipelines;
      return [];
    },
    getElementById(id) {
      if (id === 'live-status') return liveStatus;
      return null;
    },
  };

  const localStorage = {
    getItem(k) { return stored.get(k) ?? null; },
    setItem(k, v) { stored.set(k, v); },
  };

  const navigator = clipboard === undefined ? {} : { clipboard };

  const sandbox = {
    document,
    navigator,
    localStorage,
    innerHeight,
    Date: { now: () => 1000 },
    matchMedia() { return { matches: reducedMotion }; },
    setTimeout(fn) { timeouts.push(fn); return timeouts.length; },
    clearTimeout() {},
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
    intervals,
    click(matches) {
      document.dispatch('click', {
        target: {
          closest(sel) {
            return matches[sel] ?? null;
          },
        },
      });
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
  it('syncs aria-pressed on load and toggles light <-> dark', () => {
    const mock = createMockAudioContext();
    const h = createHarness({ initialTheme: 'light', audioContext: mock.MockAudioContext });
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'false');

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.metaTag.content, 'dark');
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'true');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'dark');
    assert.equal(h.liveStatus.textContent, 'Theme set to dark.');
    assert.equal(mock.stats.noiseSources, 2);

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'light');
    assert.equal(h.metaTag.content, 'light');
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'false');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'light');
    assert.equal(h.liveStatus.textContent, 'Theme set to light.');
  });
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
    hOff.click({ '[data-action]': hOff.toggleBtn });
    assert.equal(mockOff.stats.created, 0);

    const mockRM = createMockAudioContext();
    const hRM = createHarness({ reducedMotion: true, audioContext: mockRM.MockAudioContext });
    assert.equal(hRM.soundBtn.getAttribute('aria-pressed'), 'false');
    hRM.click({ '[data-action]': hRM.toggleBtn });
    assert.equal(mockRM.stats.created, 0);
  });

  it('plays distinct cues for perf-pipeline steps 1 and 4 and stays resilient without AudioContext', () => {
    const tabs = ['1', '2', '3', '4'].map((s) => makeTabButton({ figureStep: s }));
    const fig = makeFigure({ figure: 'perf-pipeline', step: '2' }, '[data-figure-step]', tabs);
    tabs.forEach((b) => { b.closest = (sel) => (sel === '[data-figure="perf-pipeline"]' ? fig : null); });

    const mock = createMockAudioContext();
    const h = createHarness({ pipelines: [fig], audioContext: mock.MockAudioContext });

    h.click({ '[data-figure-step]': tabs[0] });
    assert.deepEqual(mock.stats.oscillators[0].freqs, [250, 135]);

    h.click({ '[data-figure-step]': tabs[3] });
    assert.deepEqual(mock.stats.oscillators[1].freqs, [330, 520]);

    const hNoAudio = createHarness({ pipelines: [fig], audioContext: undefined });
    assert.doesNotThrow(() => hNoAudio.click({ '[data-action]': hNoAudio.soundBtn }));
    assert.doesNotThrow(() => hNoAudio.click({ '[data-action]': hNoAudio.toggleBtn }));
    assert.doesNotThrow(() => hNoAudio.click({ '[data-figure-step]': tabs[0] }));
  });

  it('gates auto-advance sounds on running AudioContext and viewport visibility', () => {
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

    // Unlock via theme toggle (state becomes 'running')
    h.click({ '[data-action]': h.toggleBtn });
    const oscBefore = mock.stats.oscillators.length;

    // Off-screen auto-advance (step 2 -> 3): silent
    rect = { top: 1200, bottom: 1600 };
    h.intervals[0]();
    assert.equal(mock.stats.oscillators.length, oscBefore);

    // Visible auto-advance (step 3 -> 4): plays rise [330, 520]
    rect = { top: 100, bottom: 500 };
    h.intervals[0]();
    assert.equal(mock.stats.oscillators.length, oscBefore + 1);
    assert.deepEqual(mock.stats.oscillators[oscBefore].freqs, [330, 520]);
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

    h.timeouts[0]();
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
    tabs.forEach((b) => { b.closest = (sel) => (sel === '[data-figure="perf-pipeline"]' ? fig : null); });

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

  it('pauses perf-pipeline immediately when prefers-reduced-motion matches', () => {
    const fig = makeFigure({ figure: 'perf-pipeline', step: '1' }, '[data-figure-step]', []);
    const h = createHarness({ pipelines: [fig], reducedMotion: true });
    assert.equal(fig.dataset.paused, 'true');
    assert.equal(h.intervals.length, 0);
  });

  it('switches core-pinning mode tabs, announces change, and plays toggle sound', () => {
    const unpinned = makeTabButton({ figureMode: 'unpinned' });
    const pinned = makeTabButton({ figureMode: 'pinned' });
    const fig = makeFigure({ figure: 'core-pinning', mode: 'unpinned' }, '[data-figure-mode]', [unpinned, pinned]);
    unpinned.closest = (sel) => (sel === '[data-figure="core-pinning"]' ? fig : null);
    pinned.closest = (sel) => (sel === '[data-figure="core-pinning"]' ? fig : null);

    const mock = createMockAudioContext();
    const h = createHarness({ audioContext: mock.MockAudioContext });
    h.click({ '[data-figure-mode]': pinned });
    assert.equal(fig.dataset.mode, 'pinned');
    assert.equal(pinned.getAttribute('aria-selected'), 'true');
    assert.equal(unpinned.getAttribute('aria-selected'), 'false');
    assert.equal(h.liveStatus.textContent, 'CPU benchmark mode set to pinned.');
    assert.equal(mock.stats.noiseSources, 2);
  });
});
