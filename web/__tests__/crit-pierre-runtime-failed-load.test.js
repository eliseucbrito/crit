'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { createLoader } = require('../crit-pierre-runtime.js');

function failingLoader() {
  const file = { path: 'a.go', lazy: true };
  const state = { calls: 0, fail: true };
  const loader = createLoader({
    getFile: () => file,
    load: () => {
      state.calls++;
      return state.fail ? Promise.reject(new Error('boom')) : Promise.resolve({ content: 'ok' });
    },
  });
  return { file, state, loader };
}

test('a failed lazy load rejects once, then resolves null without hitting the server again', async () => {
  const { state, loader } = failingLoader();
  await assert.rejects(loader.load('a.go'), /boom/);
  assert.equal(await loader.load('a.go'), null);
  assert.equal(await loader.load('a.go'), null);
  assert.equal(state.calls, 1);
});

test('invalidate clears failed files so the next load retries', async () => {
  const { file, state, loader } = failingLoader();
  await assert.rejects(loader.load('a.go'), /boom/);
  loader.invalidate();
  state.fail = false;
  assert.equal(await loader.load('a.go'), file);
  assert.equal(state.calls, 2);
});

test('a refreshed file object for the same path is not blocked by an earlier failure', async () => {
  const state = { calls: 0 };
  let file = { path: 'a.go', lazy: true };
  const loader = createLoader({
    getFile: () => file,
    load: () => { state.calls++; return state.calls === 1 ? Promise.reject(new Error('boom')) : Promise.resolve({ content: 'ok' }); },
  });
  await assert.rejects(loader.load('a.go'), /boom/);
  assert.equal(await loader.load('a.go'), null);
  assert.equal(state.calls, 1);
  file = { path: 'a.go', lazy: true }; // placeholder built by a reload
  assert.equal(await loader.load('a.go'), file);
  assert.equal(state.calls, 2);
});
