import assert from 'node:assert/strict';
import fs from 'node:fs';
import { createRequire } from 'node:module';
import { describe, it } from 'node:test';
import vm from 'node:vm';

const require = createRequire(import.meta.url);
const appSrc = fs.readFileSync(new URL('./assets/app.js', import.meta.url), 'utf8');

function createEmitter() {
  const listeners = new Map();
  return {
    addEventListener(type, fn) {
      if (!listeners.has(type)) listeners.set(type, []);
      listeners.get(type).push(fn);
    },
    dispatch(type, event) {
      for (const fn of listeners.get(type) || []) {
        fn(event);
      }
    },
  };
}

function runApp({ standalone = false, icons = [], ieAddressValue = '' } = {}) {
  const docEmitter = createEmitter();
  const winEmitter = createEmitter();
  let printed = 0;
  let themeStored = null;
  let navigatedTo = null;

  const elements = new Map();
  const makeEl = (extra = {}) => ({
    ...createEmitter(),
    dataset: {},
    style: {},
    hidden: true,
    value: '',
    textContent: '',
    children: [],
    setAttribute() {},
    getAttribute() { return null; },
    appendChild(child) { this.children.push(child); },
    querySelector() { return null; },
    querySelectorAll() { return []; },
    getBoundingClientRect() { return { width: 1200, height: 800, left: 0, top: 0 }; },
    contains() { return false; },
    scrollTo() {},
    focus() {},
    ...extra,
  });

  if (!standalone) {
    elements.set('desktop', makeEl({
      querySelectorAll(sel) {
        return sel === '[data-desktop-icon]' ? icons : [];
      },
    }));
    elements.set('window-layer', makeEl({
      querySelectorAll() { return []; },
    }));
    elements.set('taskbar-tasks', makeEl());
    const form = makeEl();
    const addr = makeEl({ value: ieAddressValue });
    elements.set('ie-addr-form', form);
    elements.set('ie-address-input', addr);
  }

  const document = {
    ...docEmitter,
    documentElement: { dataset: { theme: 'light' } },
    body: { dataset: {} },
    getElementById(id) { return elements.get(id) || null; },
    querySelectorAll() { return []; },
    createElement() { return makeEl(); },
  };
  const window = {
    ...winEmitter,
    innerWidth: 1280,
    location: {
      get href() { return navigatedTo; },
      set href(v) { navigatedTo = v; },
    },
    print() { printed += 1; },
    setInterval() { return 1; },
    clearTimeout() {},
    setTimeout() { return 1; },
    matchMedia() { return { matches: false, addEventListener() {} }; },
    requestAnimationFrame(cb) { cb(); },
  };
  const localStorage = {
    getItem() { return themeStored; },
    setItem(_k, v) { themeStored = v; },
  };

  vm.runInNewContext(appSrc, {
    document,
    window,
    localStorage,
    Intl,
    setTimeout: window.setTimeout,
    clearTimeout: window.clearTimeout,
    setInterval: window.setInterval,
    console,
  });

  return {
    document,
    window,
    elements,
    getPrinted: () => printed,
    getTheme: () => document.documentElement.dataset.theme,
    getStoredTheme: () => themeStored,
    getNavigatedTo: () => navigatedTo,
  };
}

describe('resolveBlogPath', () => {
  const { resolveBlogPath } = require('./assets/app.js');

  const cases = [
    { name: 'bare blog', input: 'blog', want: '/blog/' },
    { name: 'bare blog with slash', input: 'blog/', want: '/blog/' },
    { name: 'root-relative index no slash', input: '/blog', want: '/blog' },
    { name: 'root-relative index with slash', input: '/blog/', want: '/blog/' },
    { name: 'root-relative slug no slash', input: '/blog/my-post', want: '/blog/my-post' },
    { name: 'root-relative slug with slash', input: '/blog/my-post/', want: '/blog/my-post/' },
    { name: 'https canonical index', input: 'https://rustatian.me/blog/', want: '/blog/' },
    { name: 'scheme-less host', input: 'rustatian.me/blog', want: '/blog' },
    { name: 'relative slug with fragment', input: '/blog/make-it-faster-the-correct-way/#checklist', want: '/blog/make-it-faster-the-correct-way/#checklist' },
    { name: 'full URL with fragment preserves case', input: 'https://rustatian.me/blog/make-it-faster-the-correct-way/#PGO', want: '/blog/make-it-faster-the-correct-way/#PGO' },
    { name: 'uppercase host and path lowercased while fragment keeps case', input: 'https://RUSTATIAN.ME/BLOG/My-Post/#PGO', want: '/blog/my-post/#PGO' },
    { name: 'rejects external origin', input: 'http://evil.com/blog/', want: null },
    { name: 'rejects spoofed subdomain prefix', input: 'https://rustatian.me.evil.com/blog/', want: null },
    { name: 'rejects multi-segment path', input: '/blog/a/b/c', want: null },
    { name: 'rejects query string', input: '/blog/my-post/?q=1', want: null },
    { name: 'rejects prefix collision', input: '/blogger', want: null },
    { name: 'rejects bare slug path', input: 'blog/my-post', want: null },
    { name: 'rejects resume hash containing blog', input: '#blog', want: null },
  ];

  for (const tc of cases) {
    it(tc.name, () => {
      assert.equal(resolveBlogPath(tc.input), tc.want);
    });
  }
});

describe('app.js DOM behaviors', () => {
  it('standalone page handles print and toggle-theme actions', () => {
    const env = runApp({ standalone: true });

    env.document.dispatch('click', {
      target: { closest(sel) { return sel === '[data-action]' ? { dataset: { action: 'print' } } : null; } },
    });
    assert.equal(env.getPrinted(), 1);

    env.document.dispatch('click', {
      target: { closest(sel) { return sel === '[data-action]' ? { dataset: { action: 'toggle-theme' } } : null; } },
    });
    assert.equal(env.getTheme(), 'dark');
    assert.equal(env.getStoredTheme(), 'dark');
  });

  it('desktop icon link without data-open-app does not call preventDefault', () => {
    const blogIcon = {
      ...createEmitter(),
      dataset: {},
    };
    runApp({ standalone: false, icons: [blogIcon] });

    let prevented = false;
    let stopped = false;
    blogIcon.dispatch('click', {
      preventDefault() { prevented = true; },
      stopPropagation() { stopped = true; },
    });
    assert.equal(prevented, false);
    assert.equal(stopped, true);
    assert.equal(blogIcon.dataset.selected, 'true');
  });

  it('IE address bar submits blog URL with fragment', () => {
    const env = runApp({
      standalone: false,
      ieAddressValue: 'https://rustatian.me/blog/make-it-faster-the-correct-way/#checklist',
    });
    let prevented = false;
    env.elements.get('ie-addr-form').dispatch('submit', {
      preventDefault() { prevented = true; },
    });
    assert.equal(prevented, true);
    assert.equal(env.getNavigatedTo(), '/blog/make-it-faster-the-correct-way/#checklist');
  });
});
