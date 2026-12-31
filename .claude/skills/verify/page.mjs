// Opens a page in headless Chrome with a throwaway profile, presses keys as a user would, and
// prints what the page shows after each step. Needs Node 22 and Chrome; no packages.
// usage: node page.mjs <url> [step...]
//   key:<k>  a letter, Enter, Escape, ArrowRight, ctrl+Enter and so on
//   type:<text>  text into the focused field, as if pasted
//   shot:<file.png>  a screenshot
//   js:<code>  runs in the page, to set up a case such as a browser that refuses to close the tab
// It says "tab closed" and stops when the page closes its tab.
import { spawn } from 'node:child_process';
import { existsSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const [url, ...steps] = process.argv.slice(2);
const bin = [process.env.CHROME, '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome', '/usr/bin/chromium'].find(p => p && existsSync(p));
if (!url || !bin) { console.error(url ? 'no Chrome found; set CHROME to its path' : 'usage: node page.mjs <url> [step...]'); process.exit(2); }

const profile = mkdtempSync(join(tmpdir(), 'docket-verify-chrome.'));
const chrome = spawn(bin, ['--headless=new', '--remote-debugging-port=0', `--user-data-dir=${profile}`,
  '--no-first-run', '--disable-extensions', '--disable-background-networking', '--window-size=1100,900', 'about:blank'],
  { stdio: ['ignore', 'ignore', 'pipe'] });
const exited = new Promise(r => chrome.on('exit', r));
const limit = setTimeout(() => { console.error('timed out after 60s'); chrome.kill(); process.exit(1); }, 60_000);
const sleep = ms => new Promise(r => setTimeout(r, ms));

let failed = false;
try {
  const port = await new Promise((ok, no) => {
    let err = '';
    chrome.stderr.on('data', d => { const m = /127\.0\.0\.1:(\d+)/.exec(err += d); if (m) ok(m[1]); });
    chrome.on('exit', () => no(new Error('Chrome exited: ' + err)));
  });
  const tab = await (await fetch(`http://127.0.0.1:${port}/json/new?${url}`, { method: 'PUT' })).json();
  const ws = new WebSocket(tab.webSocketDebuggerUrl);
  await new Promise((ok, no) => { ws.onopen = ok; ws.onerror = no; });
  let n = 0, closed = false; const calls = {};
  ws.onclose = () => { closed = true; for (const c of Object.values(calls)) c.no(new Error('tab closed')); };
  ws.onmessage = e => {
    const m = JSON.parse(e.data);
    if (m.id) return m.error ? calls[m.id].no(new Error(m.error.message)) : calls[m.id].ok(m.result);
    if (m.method === 'Runtime.exceptionThrown') { failed = true; console.log('PAGE ERROR:', m.params.exceptionDetails.exception?.description ?? m.params.exceptionDetails.text); }
    if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error') console.log('PAGE LOG:', m.params.entry.text);
  };
  const send = (method, params = {}) => new Promise((ok, no) => { if (closed) return no(new Error('tab closed')); calls[++n] = { ok, no }; ws.send(JSON.stringify({ id: n, method, params })); });
  const show = async label => {
    const { result } = await send('Runtime.evaluate', { expression:
      `document.body.innerText.trim().replace(/\\s*\\n\\s*/g, ' / ') + (document.activeElement.value ? '\\n    field: ' + JSON.stringify(document.activeElement.value) : '')` });
    console.log(`${label}\n    ${result.value}`);
  };
  await send('Runtime.enable'); await send('Log.enable'); await send('Page.enable');
  await sleep(600);
  const { result: at } = await send('Runtime.evaluate', { expression: 'location.protocol' });
  if (at.value === 'chrome-error:') throw new Error(`${url}: cannot be reached`);
  await show('open');
  for (const s of steps) try {
    const i = s.indexOf(':'), kind = s.slice(0, i), arg = s.slice(i + 1);
    if (kind === 'key') {
      const mod = arg.startsWith('ctrl+'), key = mod ? arg.slice(5) : arg;
      const letter = key.length === 1, text = key === 'Enter' ? '\r' : letter ? key : undefined;
      const code = letter ? key.toUpperCase().charCodeAt(0) : { Enter: 13, Escape: 27, ArrowLeft: 37, ArrowUp: 38, ArrowRight: 39, ArrowDown: 40 }[key];
      const ev = { key, modifiers: mod ? 2 : 0, windowsVirtualKeyCode: code };
      await send('Input.dispatchKeyEvent', { type: text && !mod ? 'keyDown' : 'rawKeyDown', ...ev, ...(mod ? {} : { text }) });
      await send('Input.dispatchKeyEvent', { type: 'keyUp', ...ev });
      await sleep(500); // the page posts the answer and slides the card out
    } else if (kind === 'type') {
      await send('Input.insertText', { text: arg });
    } else if (kind === 'shot') {
      writeFileSync(arg, Buffer.from((await send('Page.captureScreenshot')).data, 'base64'));
      console.log(s); continue;
    } else if (kind === 'js') {
      const { exceptionDetails: x } = await send('Runtime.evaluate', { expression: arg });
      if (x) throw new Error(`${s}: ${x.exception?.description ?? x.text}`);
    } else throw new Error(`unknown step ${s}`);
    await show(s);
  } catch (e) {
    if (!closed) throw e;
    console.log(`${s}\n    tab closed`); break;
  }
  ws.close();
} catch (e) { failed = true; console.error(e.message ?? e); }
clearTimeout(limit);
chrome.kill(); await exited;
rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
process.exit(failed ? 1 : 0);
