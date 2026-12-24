// Run with Node and playwright-core. Set CHROMIUM_PATH for a system browser.
const { chromium } = require('playwright-core');
const assert = require('node:assert/strict');
const path = require('node:path');
const fs = require('node:fs');
const { test } = require('node:test');

const web = path.resolve(__dirname, '../web');
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=', 'base64');
const csp = "default-src 'none'; script-src 'self'; connect-src 'self'; img-src 'self'; style-src 'self'; base-uri 'none'; form-action 'self'";

test('Imgroost browser flows under strict CSP', async () => {
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
  try {
    const page = await browser.newPage({ permissions: ['clipboard-read', 'clipboard-write'], locale: 'zh-CN' });
    page.setDefaultTimeout(3500);
    const issues = [];
    page.on('pageerror', e => issues.push(e.message));
    page.on('console', msg => { if (msg.type() === 'error' && !msg.text().includes('Failed to load resource')) issues.push(msg.text()); });
    let authenticated = false, id = 0;
    const tokens = [], uploads = [], devices = [
      { id: 1, kind: 'session', agent: 'Chromium', current: true, expires: 2000000000 },
      { id: 2, kind: 'device', agent: 'Phone', current: false, expires: 2000000000 },
    ];
    const images = [], trash = [];
    const remove = (items, id) => items.splice(items.findIndex(item => item.id === id), 1)[0];
    await page.route('**/*', async route => {
      const request = route.request();
      const { pathname: url, searchParams } = new URL(request.url());
      const json = (body = {}, status = 200) => route.fulfill({ json: body, status });
      if (['/', '/app.js', '/logo.svg', '/app.css'].includes(url)) {
        return route.fulfill({ path: path.join(web, url === '/' ? 'index.html' : url), headers: { 'Content-Security-Policy': csp } });
      }
      if (url.endsWith('.png')) return route.fulfill({ body: png, contentType: 'image/png' });
      const post = request.method() === 'POST';
      if (post && url !== '/api/login' && request.headers()['x-csrf-token'] !== 'csrf') issues.push('Missing CSRF: ' + url);
      const body = post && url !== '/api/upload' ? request.postDataJSON() : {};
      switch (url) {
        case '/api/session': return json({ authenticated, user: 'admin', totp: true, maxBytes: 5000, version: 'test', csrf: authenticated ? 'csrf' : undefined });
        case '/api/login':
          if (body.password !== 'pass' || !body.remember) return json({ error: '登录失败' }, 401);
          if (!body.code) return json({ needCode: true }, 202);
          authenticated = body.code === '123456';
          return json();
        case '/api/upload': {
          uploads.push(request.postDataBuffer().toString());
          id++;
          const item = { id, url: `/i/${id}.png`, thumb: `/t/${id}.png`, name: `<test>${id}.png`, size: 120, width: 1, height: 1, created: 1700000000 + id * 86400 };
          images.unshift(item);
          return json(item);
        }
        case '/api/images': {
          const items = searchParams.get('trash') === '1' ? trash : images;
          const start = (Number(searchParams.get('page')) - 1) * 60;
          return json({ items: items.slice(start, start + 60), total: items.length });
        }
        case '/api/trash': trash.push(remove(images, body.id)); return json();
        case '/api/restore': images.unshift(remove(trash, body.id)); return json();
        case '/api/purge': remove(trash, body.id); return json();
        case '/api/tokens':
          if (!post) return json({ items: tokens });
          if (body.password !== 'pass') return json({ error: '密码错误' }, 403);
          tokens.push({ id: 1, name: body.name, created: 1700000000 });
          return json({ token: 'once-only' });
        case '/api/tokens/revoke': remove(tokens, body.id); return json();
        case '/api/devices': return json({ items: devices });
        case '/api/revoke': remove(devices, body.id); return json();
        case '/api/revoke-all':
        case '/api/logout': authenticated = false; return json();
        default: issues.push('Unexpected request: ' + url); return route.abort();
      }
    });
    const screenshot = async name => {
      if (process.env.SCREENSHOTS) await page.screenshot({ path: path.join(process.env.SCREENSHOTS, `${name}.png`) });
      assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'Horizontal overflow: ' + name);
    };
    const click = selector => page.locator(selector).first().click();
    const login = async () => {
      await page.fill('[name=user]', 'admin');
      await page.fill('[name=password]', 'pass');
      await page.check('[name=remember]');
      await click('#login button');
      await page.fill('[name=code]', '123456');
      await click('#login button');
      await page.waitForSelector('#choose');
    };
    await page.goto('https://admin.test/');
    await page.waitForSelector('#login');
    await screenshot('login');
    await login();
    await screenshot('home');
    await click('[value=webp]');
    await page.fill('#quality', '72');
    await page.setInputFiles('#files', ['a.png', 'b.png'].map(name => ({ name, mimeType: 'image/png', buffer: png })));
    await page.waitForSelector('#queue .done:nth-child(2)');
    assert.equal(uploads.length, 2);
    assert.match(uploads[0], /name="format"\r\n\r\nwebp/);
    assert.match(uploads[1], /name="quality"\r\n\r\n72/);
    await click('#queue .actions button');
    assert.match(await page.evaluate(() => navigator.clipboard.readText()), /^https:\/\/admin.test\/i\/[12].png$/);
    await click('#queue .actions button:nth-child(2)');
    assert.match(await page.evaluate(() => navigator.clipboard.readText()), /^!\[/);
    await page.evaluate(() => {
      const dt = new DataTransfer();
      dt.items.add(new File(['data'], 'sample.png', { type: 'image/png' }));
      document.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt }));
      document.dispatchEvent(new DragEvent('drop', { dataTransfer: dt }));
    });
    await page.waitForFunction(() => document.querySelectorAll('#queue .done').length === 4);
    assert.equal(uploads.length, 4);
    await click('[href="#gallery"]');
    await page.waitForSelector('.tile');
    assert.equal(await page.locator('.day').count(), 4);
    assert.equal(await page.locator('test').count(), 0);
    await click('.tile');
    await page.keyboard.press('ArrowRight');
    await click('#preview .danger');
    await click('#submit');
    await click('[href="#trash"]');
    await click('.tile');
    assert.equal(await page.locator('#preview .actions button').count(), 2);
    await click('#preview .actions button');
    await click('#submit');
    await page.waitForSelector('#groups .placeholder:text("回收站是空的")');
    assert.equal(trash.length, 0);
    trash.push(images.pop());
    await click('[href="#trash"]');
    await click('.tile');
    await click('#preview .danger');
    await click('#prompt .close');
    assert.equal(trash.length, 1);
    await click('#preview .danger');
    await click('#submit');
    await page.waitForSelector('#groups .placeholder:text("回收站是空的")');
    assert.equal(trash.length, 0);
    while (images.length < 61) images.push({ ...images[0], id: ++id });
    await click('[href="#gallery"]');
    await click('#pages button:last-child');
    await page.waitForSelector('.tile');
    assert.equal(await page.locator('.tile').count(), 1);
    await click('#theme');
    await page.setViewportSize({ width: 375, height: 810 });
    await click('nav [href="#home"]');
    await screenshot('mobile');
    await click('[href="#security"]');
    await page.waitForSelector('#devices .row');
    await screenshot('security');
    await click('#create');
    await page.fill('#fields [name=name]', 'My app');
    await page.fill('#fields [name=password]', 'wrong');
    await click('#submit');
    await page.getByText('密码错误').waitFor();
    await page.fill('#fields [name=password]', 'pass');
    await click('#submit');
    assert.equal(await page.inputValue('#fields [readonly]'), 'once-only');
    await click('#submit');
    await click('#tokens .danger');
    await click('#submit');
    await click('#devices .row:last-child button');
    await click('#submit');
    await page.waitForFunction(() => document.querySelectorAll('#devices .row').length === 1);
    assert.equal(tokens.length, 0);
    assert.equal(devices.length, 1);
    await click('#logout');
    await click('#submit');
    await page.waitForSelector('#login');
    await screenshot('mobile-login');
    await login();
    await click('[href="#security"]');
    await click('#revoke-all');
    await page.fill('#fields [name=password]', 'pass');
    await click('#submit');
    await page.waitForSelector('#login');
    assert.deepEqual(issues, []);
  } finally { await browser.close(); }
});
