import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import path from 'node:path';
import { describe, it } from 'node:test';

// Extracts and runs the CloudFront FunctionCode block from infra/template.yaml with zero npm dependencies.
const template = readFileSync(path.resolve(import.meta.dirname, 'template.yaml'), 'utf8');
const code = template.match(/FunctionCode: \|\n((?: {8}.*\n)+)/)?.[1];
assert.ok(code, 'infra/template.yaml has no FunctionCode block');
const handler = new Function(`${code}return handler;`)();

const cases = [
  { name: 'home page', uri: '/', want: '/index.html' },
  { name: 'path without a slash', uri: '/about', want: '/about/index.html' },
  { name: 'path with a slash', uri: '/about/', want: '/about/index.html' },
  { name: 'explicit file', uri: '/index.html', want: '/index.html' },
  { name: 'api prefix stays untouched', uri: '/api/v1/github/user', want: '/api/v1/github/user' },
  { name: 'unknown page', uri: '/nope', want: '/nope/index.html' },
  { name: 'hashed asset', uri: '/assets/win95-abc123.css', want: '/assets/win95-abc123.css' },
  { name: 'sitemap', uri: '/sitemap.xml', want: '/sitemap.xml' },
  { name: 'direct 404 path', uri: '/404', want: '/404/index.html' },
];

describe('CloudFront IndexFunction', () => {
  for (const tc of cases) {
    it(tc.name, async () => {
      const res = await handler({ request: { uri: tc.uri } });
      assert.equal(res.uri, tc.want);
    });
  }
});
