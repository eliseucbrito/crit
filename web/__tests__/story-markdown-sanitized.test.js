'use strict';
// Story summaries, overview and bullets are LLM/branch-controlled text rendered
// as markdown-it HTML (html: true). They are safe only because commentMd.render
// and commentMd.renderInline are wrapped with commentHtml.sanitize (DOMPurify).
// DOM-free guard: fail if that wrapping or the story render paths change.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const markdownit = require('markdown-it');

const app = fs.readFileSync(path.join(__dirname, '..', 'app.js'), 'utf8');

test('markdown-it with html: true passes raw HTML through, so the sanitizer is load-bearing', () => {
  const md = markdownit({ html: true });
  assert.match(md.render('<img src=x onerror=alert(1)>'), /onerror/);
  assert.match(md.renderInline('`x` <img src=x onerror=alert(1)>'), /onerror/);
});

test('commentMd.render and renderInline are wrapped with commentHtml.sanitize', () => {
  assert.match(app, /commentMd\.render = function[^]*?commentHtml\.sanitize\(renderCommentMarkdown\(/);
  assert.match(app, /commentMd\.renderInline = function[^]*?commentHtml\.sanitize\(renderInlineCommentMarkdown\(/);
});

test('every story markdown render goes through the sanitized commentMd', () => {
  const start = app.indexOf('function renderStoryRail(');
  const end = app.indexOf('function storySupportReasonForFile(');
  assert.ok(start > 0 && end > start);
  const story = app.slice(start, end);
  assert.doesNotMatch(story, /documentMd|markdownit\(/);
  assert.match(story, /summaryHtml = [^;]*commentMd\.renderInline\(page\.summary\)/);
  const sinks = story.match(/innerHTML = [^;]*(?:\.render|\.renderInline)\(/g) || [];
  assert.ok(sinks.length >= 3, 'expected overview, bullets and chapter summary sinks');
  for (const sink of sinks) assert.match(sink, /commentMd\.(render|renderInline)\(/);
});
