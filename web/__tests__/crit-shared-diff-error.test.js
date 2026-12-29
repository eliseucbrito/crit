const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const fs = require('node:fs');

const src = fs.readFileSync(path.join(__dirname, '..', 'crit-shared.js'), 'utf8');
const win = {};
new Function('window', 'document', src + '\nreturn window;')(win, { cookie: '' });
const shared = win.crit.shared;

function res(status, body) {
  return { ok: status >= 200 && status < 300, status, text: async () => body, json: async () => JSON.parse(body) };
}

test('readDiffResponse returns the parsed body on success', async () => {
  const out = await shared.readDiffResponse(res(200, '{"hunks":[1]}'));
  assert.deepEqual(out, { hunks: [1] });
});

test('readDiffResponse keeps the empty fallback for 4xx', async () => {
  assert.deepEqual(await shared.readDiffResponse(res(404, 'File not found\n')), { hunks: [] });
});

test('readDiffResponse throws a clear error for 5xx so it is not read as an empty diff', async () => {
  await assert.rejects(
    shared.readDiffResponse(res(502, 'range diff for a.go: git diff: exit status 128\n')),
    function (err) {
      assert.equal(err.name, 'DiffLoadError');
      assert.equal(
        err.message,
        'Could not generate the diff for this file: range diff for a.go: git diff: exit status 128. Try reloading.'
      );
      return true;
    }
  );
});
