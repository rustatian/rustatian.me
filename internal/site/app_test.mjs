import assert from 'node:assert/strict';
import fs from 'node:fs';
import { describe, it } from 'node:test';
import vm from 'node:vm';

const appSrc = fs.readFileSync(new URL('./assets/app.js', import.meta.url), 'utf8');

function createHarness({ initialTheme = 'light', clipboard = undefined, reducedMotion = false, pipelines = [] } = {}) {
  const docListeners = new Map();
  const attrs = new Map();
  const metaTag = { content: 'light dark' };
  const toggleBtn = {
    dataset: { action: 'toggle-theme' },
    setAttribute(k, v) { attrs.set(k, v); },
    getAttribute(k) { return attrs.get(k) ?? null; },
  };
  const liveStatus = { textContent: '' };
  const stored = new Map();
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

  vm.runInNewContext(appSrc, {
    document,
    navigator,
    localStorage,
    matchMedia() { return { matches: reducedMotion }; },
    setTimeout(fn) { timeouts.push(fn); return timeouts.length; },
    clearTimeout() {},
    setInterval(fn) { intervals.push(fn); return intervals.length; },
  });

  return {
    document,
    metaTag,
    toggleBtn,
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

function makeFigure(dataset, selectorKey, buttons) {
  const listeners = new Map();
  return {
    dataset,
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
    const h = createHarness({ initialTheme: 'light' });
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'false');

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.metaTag.content, 'dark');
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'true');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'dark');
    assert.equal(h.liveStatus.textContent, 'Theme set to dark.');

    h.click({ '[data-action]': h.toggleBtn });
    assert.equal(h.document.documentElement.dataset.theme, 'light');
    assert.equal(h.metaTag.content, 'light');
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'false');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'light');
    assert.equal(h.liveStatus.textContent, 'Theme set to light.');
  });
});

describe('app.js copy email', () => {
  it('copies email via clipboard API, updates label and live region, then resets', async () => {
    let copied = null;
    const h = createHarness({
      clipboard: { async writeText(val) { copied = val; } },
    });
    const btn = { dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' }, textContent: 'Copy email' };

    h.click({ '[data-action]': btn });
    await Promise.resolve();

    assert.equal(copied, 'piashchynski.valery@gmail.com');
    assert.equal(btn.textContent, 'Copied');
    assert.equal(h.liveStatus.textContent, 'Email address copied.');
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

  it('switches core-pinning mode tabs and announces change', () => {
    const unpinned = makeTabButton({ figureMode: 'unpinned' });
    const pinned = makeTabButton({ figureMode: 'pinned' });
    const fig = makeFigure({ figure: 'core-pinning', mode: 'unpinned' }, '[data-figure-mode]', [unpinned, pinned]);
    unpinned.closest = (sel) => (sel === '[data-figure="core-pinning"]' ? fig : null);
    pinned.closest = (sel) => (sel === '[data-figure="core-pinning"]' ? fig : null);

    const h = createHarness();
    h.click({ '[data-figure-mode]': pinned });
    assert.equal(fig.dataset.mode, 'pinned');
    assert.equal(pinned.getAttribute('aria-selected'), 'true');
    assert.equal(unpinned.getAttribute('aria-selected'), 'false');
    assert.equal(h.liveStatus.textContent, 'CPU benchmark mode set to pinned.');
  });
});
