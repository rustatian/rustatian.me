import assert from 'node:assert/strict';
import fs from 'node:fs';
import { describe, it } from 'node:test';
import vm from 'node:vm';

const appSrc = fs.readFileSync(new URL('./assets/app.js', import.meta.url), 'utf8');

function createHarness({ initialTheme = 'light', clipboard = undefined } = {}) {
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
  const timeouts = [];

  vm.runInNewContext(appSrc, {
    document,
    navigator,
    localStorage,
    setTimeout(fn) { timeouts.push(fn); return timeouts.length; },
    clearTimeout() {},
  });

  return {
    document,
    metaTag,
    toggleBtn,
    liveStatus,
    stored,
    timeouts,
    clickTarget(el) {
      document.dispatch('click', {
        target: {
          closest(sel) {
            return sel === '[data-action]' ? el : null;
          },
        },
      });
    },
  };
}

describe('app.js theme toggle', () => {
  it('syncs aria-pressed on load and toggles light <-> dark', () => {
    const h = createHarness({ initialTheme: 'light' });
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'false');

    h.clickTarget(h.toggleBtn);
    assert.equal(h.document.documentElement.dataset.theme, 'dark');
    assert.equal(h.metaTag.content, 'dark');
    assert.equal(h.toggleBtn.getAttribute('aria-pressed'), 'true');
    assert.equal(h.stored.get('rustatian-v2-theme'), 'dark');
    assert.equal(h.liveStatus.textContent, 'Theme set to dark.');

    h.clickTarget(h.toggleBtn);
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
      clipboard: {
        async writeText(val) { copied = val; },
      },
    });
    const btn = {
      dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' },
      textContent: 'Copy email',
    };

    h.clickTarget(btn);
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
    const btn = {
      dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' },
      textContent: 'Copy email',
    };

    assert.doesNotThrow(() => h.clickTarget(btn));
    assert.equal(btn.textContent, 'Copy email');
    assert.equal(h.liveStatus.textContent, 'Copy failed. Use the email link.');
  });

  it('handles rejected clipboard write without throwing', async () => {
    const h = createHarness({
      clipboard: {
        writeText() { return Promise.reject(new Error('denied')); },
      },
    });
    const btn = {
      dataset: { action: 'copy-email', email: 'piashchynski.valery@gmail.com' },
      textContent: 'Copy email',
    };

    h.clickTarget(btn);
    await Promise.resolve();
    await Promise.resolve();

    assert.equal(btn.textContent, 'Copy email');
    assert.equal(h.liveStatus.textContent, 'Copy failed. Use the email link.');
  });
});
