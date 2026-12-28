// Run with Node and playwright-core. Set CHROMIUM_PATH for a system browser.
const { chromium } = require('playwright-core');
const assert = require('node:assert/strict');
const path = require('node:path');
const fs = require('node:fs');
const { test } = require('node:test');

const web = path.resolve(__dirname, '../web');
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=', 'base64');
const csp = "default-src 'none'; script-src 'self'; connect-src 'self'; img-src 'self' data:; style-src 'self'; base-uri 'none'; form-action 'self'";
const setupCode = '0123456789abcdef01234567';
const enrollment = { enrollment: 'ticket', secret: 'TESTSECRET', qr: 'data:image/png;base64,' + png.toString('base64') };
const recovery = Array.from({ length: 8 }, (_, i) => `abcd-efgh-000${i}`);

for (const locale of ['zh-CN', 'en-US']) {
  test(`ImageFlow onboarding, uploads and security under strict CSP (${locale})`, () => exercise(locale));
}

async function exercise(locale) {
  const english = locale === 'en-US';
  const text = (zh, en) => english ? en : zh;
  let expectedLanguage = text('zh-CN', 'en');
  const browser = await chromium.launch({ executablePath: process.env.CHROMIUM_PATH });
  try {
    const page = await browser.newPage({ permissions: ['clipboard-read', 'clipboard-write'], locale, timezoneId: 'America/New_York' });
    page.setDefaultTimeout(4000);
    const issues = [];
    page.on('pageerror', e => issues.push(e.message));
    page.on('console', msg => { if (msg.type() === 'error' && !msg.text().includes('Failed to load resource')) issues.push(msg.text()); });
    let authenticated = false, setupRequired = true, totp = false, id = 0, generation = 0;
    let user = 'admin', password = 'test password 123';
    const uploads = [], devices = [
      { id: 1, kind: 'session', agent: 'Chromium', current: true, expires: 2000000000 },
      { id: 2, kind: 'device', agent: 'Phone', current: false, expires: 2000000000 },
    ];
    const images = [], trash = [];
    const busyResponse = Promise.withResolvers();
    const remove = (items, id) => items.splice(items.findIndex(item => item.id === id), 1)[0];
    await page.route('**/*', async route => {
      const request = route.request();
      const { pathname: url, searchParams } = new URL(request.url());
      const json = (body = {}, status = 200) => route.fulfill({ json: body, status });
      if (['/', '/app.js', '/logo.svg', '/app.css'].includes(url)) {
        return route.fulfill({ path: path.join(web, url === '/' ? 'index.html' : url), headers: { 'Content-Security-Policy': csp } });
      }
      if (url.endsWith('.png') || url.startsWith('/api/preview/')) return route.fulfill({ body: png, contentType: 'image/png' });
      if (request.headers()['accept-language'] !== expectedLanguage) issues.push('Wrong Accept-Language: ' + url);
      const post = request.method() === 'POST';
      const csrf = authenticated ? `csrf-${generation}` : undefined;
      if (post && request.headers()['x-csrf-token'] !== csrf) issues.push('Unexpected CSRF: ' + url);
      const body = post && url !== '/api/upload' ? request.postDataJSON() : {};
      if (url.startsWith('/api/setup') && (body.setupCode !== setupCode || body.user !== user)) return json({ error: text('设置码错误', 'Invalid setup code') }, 400);
      if (url.startsWith('/api/security/') && !url.endsWith('/enable') && body.password !== password) return json({ error: text('凭证无效', 'Invalid credentials') }, 401);
      switch (url) {
        case '/api/session': return json({ authenticated, setupRequired, ...(authenticated ? { user, totp, csrf } : {}), maxBytes: 16777216, version: 'v0.2' });
        case '/api/setup/totp':
        case '/api/security/totp/start': return json(enrollment);
        case '/api/setup':
          if (body.password !== password) return json({ error: text('密码错误', 'Wrong password') }, 400);
          if (body.enrollment && (body.enrollment !== enrollment.enrollment || body.code !== '123456')) return json({ error: text('验证码错误', 'Invalid verification code') }, 400);
          setupRequired = false; authenticated = true; totp = !!body.enrollment; generation++;
          return json({ recovery: totp ? recovery : [] });
        case '/api/login':
          if (body.password !== password || body.user !== user || body.remember !== Boolean(totp && body.code)) return json({ error: text('登录失败', 'Sign in failed') }, 401);
          if (totp && !body.code) return json({ needCode: true }, 202);
          authenticated = !totp || body.code === recovery[0];
          return json();
        case '/api/security/account':
          if (totp && body.code !== recovery[2]) return json({ error: 'Missing factor' }, 400);
          user = body.user; password = body.newPassword || password; generation++; return json();
        case '/api/security/totp/enable':
          if (body.password || body.enrollment !== enrollment.enrollment || body.code !== '123456') return json({ error: text('验证码错误', 'Invalid verification code') }, 400);
          totp = true; generation++; return json({ recovery });
        case '/api/security/totp/disable':
          if (body.code !== recovery[1]) return json({ error: text('验证码错误', 'Invalid verification code') }, 400);
          totp = false; generation++; return json();
        case '/api/upload': {
          const data = request.postDataBuffer().toString();
          const busy = /filename="busy\.png"/;
          const firstAttempt = busy.test(data) && !uploads.some(item => busy.test(item));
          uploads.push(data);
          if (firstAttempt) {
            await busyResponse.promise;
            return json({ error: 'Upload queue busy' }, 429);
          }
          id++;
          const item = { id, url: `https://images.test/i/${id}.png`, thumb: `/t/${id}.png`, name: `<test>${id}.png`, size: 120, width: 1, height: 1, created: 1700000000 + id * 86400 };
          images.unshift(item);
          return json(item);
        }
        case '/api/images/search':
        case '/api/images': {
          let items = searchParams.get('trash') === '1' ? trash : images;
          if (body.query) items = items.filter(x => x.name.toLowerCase().includes(body.query.toLowerCase()));
          let dates;
          if (searchParams.has('dates')) {
            dates = {};
            const local = new Intl.DateTimeFormat('sv-SE', { timeZone: searchParams.get('dates') });
            for (const { created } of items) {
              const day = local.format(created * 1000);
              dates[day] = (dates[day] || 0) + 1;
            }
          }
          if (searchParams.has('start')) items = items.filter(x => x.created >= +searchParams.get('start') && x.created < +searchParams.get('end'));
          if (searchParams.get('sort') === 'oldest') items = [...items].reverse();
          const start = (Number(searchParams.get('page')) - 1) * 60;
          return json({ items: items.slice(start, start + 60), total: items.length, dates });
        }
        case '/api/trash': trash.push(remove(images, body.id)); return json();
        case '/api/restore': images.unshift(remove(trash, body.id)); return json();
        case '/api/purge': remove(trash, body.id); return json();
        case '/api/devices': return json({ items: devices, recoveryRemaining: totp ? 6 : 0 });
        case '/api/revoke': remove(devices, body.id); return json();
        case '/api/revoke-all':
        case '/api/logout': authenticated = false; return json();
        default: issues.push('Unexpected request: ' + url); return route.abort();
      }
    });
    const screenshot = async name => {
      if (process.env.SCREENSHOTS) await page.screenshot({ path: path.join(process.env.SCREENSHOTS, `${locale}-${name}.png`), fullPage: true, animations: 'disabled' });
      assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'Horizontal overflow: ' + name);
    };
    const click = selector => page.locator(selector).first().click();
    const fill = (form, key, text) => page.fill(`${form} [name=${key}]`, text);
    const login = async () => {
      await fill('#login', 'user', user);
      await fill('#login', 'password', password);
      assert.equal(await page.isVisible('#trust'), false);
      await click('#login button');
      if (totp) {
        await fill('#login', 'code', recovery[0]);
        await page.check('#login [name=remember]');
        await click('#login button');
      }
      await page.waitForSelector('#choose');
    };
    const onboard = async () => {
      await page.goto('https://admin.test/');
      await page.waitForSelector('#setup');
      await screenshot(setupRequired && generation === 0 ? 'setup' : 'mobile-setup');
      await fill('#setup', 'setupCode', setupCode);
      await fill('#setup', 'user', user);
      await fill('#setup', 'password', password);
      await fill('#setup', 'confirmPassword', 'wrong');
      await click('#setup-next');
      await page.waitForSelector('#setup [role=alert]');
      await fill('#setup', 'confirmPassword', password);
      await click('#setup-next');
    };
    await page.goto('https://admin.test/');
    await page.waitForSelector('#setup');
    assert.equal(await page.getAttribute('html', 'lang'), expectedLanguage);
    assert.equal(await page.textContent('#credentials h2'), text('开始使用 ImageFlow', 'Set up ImageFlow'));
    expectedLanguage = text('en', 'zh-CN');
    await click('#language');
    await page.reload();
    await page.waitForSelector('#setup');
    assert.equal(await page.getAttribute('html', 'lang'), expectedLanguage);
    assert.equal(await page.textContent('#setup-next'), text('Next', '下一步'));
    expectedLanguage = text('zh-CN', 'en');
    await click('#language');
    await onboard();
    await click('#setup-enable');
    assert.equal(await page.textContent('#setup .secret'), enrollment.secret);
    await fill('#setup', 'code', '000000');
    await click('#setup-finish');
    await page.getByText(text('验证码错误', 'Invalid verification code')).waitFor();
    await fill('#setup', 'code', '123456');
    await click('#setup-finish');
    await page.waitForSelector('#recovery');
    await screenshot('recovery');
    assert.deepEqual(await page.locator('#recovery-codes code').allTextContents(), recovery);
    await click('#copy-recovery');
    assert.equal(await page.evaluate(() => navigator.clipboard.readText()), recovery.join('\n'));
    const [download] = await Promise.all([page.waitForEvent('download'), click('#download-recovery')]);
    assert.equal(fs.readFileSync(await download.path(), 'utf8').trim(), recovery.join('\n'));
    await click('#recovery-done');
    await page.waitForSelector('#choose');
    await screenshot('home');
    await click('[value=webp]');
    await page.fill('#quality', '72');
    await page.setInputFiles('#files', ['a.png', 'b.png'].map(name => ({ name, mimeType: 'image/png', buffer: png })));
    await page.waitForSelector('#batch-copy summary');
    assert.equal(uploads.length, 2);
    assert.match(uploads[0], /name="format"\r\n\r\nwebp/);
    assert.match(uploads[1], /name="quality"\r\n\r\n72/);
    await screenshot('uploads');
    const clipboard = () => page.evaluate(() => navigator.clipboard.readText());
    const displayed = () => page.locator('#queue .thumb img').evaluateAll(thumbs => thumbs.map(img => Number(img.src.match(/(\d+)\.png$/)[1])));
    const link = id => `https://images.test/i/${id}.png`;
    const markdown = id => `![\\<test\\>${id}.png](<${link(id)}>)`;
    const first = (await displayed())[0];
    await click('#queue .actions button');
    assert.equal(await clipboard(), link(first));
    await click('#queue .actions button:nth-child(2)');
    assert.equal(await clipboard(), markdown(first));
    await click('#batch-copy summary');
    await page.keyboard.press('Escape');
    assert.equal(await page.isVisible('#copy-links'), false);
    await page.evaluate(() => {
      const dt = new DataTransfer();
      dt.items.add(new File(['data'], 'sample.png', { type: 'image/png' }));
      document.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt }));
      document.dispatchEvent(new DragEvent('drop', { dataTransfer: dt }));
    });
    await page.waitForFunction(() => document.querySelectorAll('#queue .done').length === 4);
    assert.equal(uploads.length, 4);
    await page.setViewportSize({ width: 320, height: 740 });
    await click('#batch-copy summary');
    await page.waitForFunction(() => {
      const menu = document.querySelector('.copy-options').getBoundingClientRect();
      return menu.top >= 0 && menu.bottom <= document.querySelector('nav').getBoundingClientRect().top && !document.querySelector('#notice').textContent;
    });
    await screenshot('mobile-uploads');
    assert.equal(await page.locator('#queue').getByRole('button', { name: text('复制链接', 'Copy link') }).count(), 4);
    await click('#copy-links');
    await page.setViewportSize({ width: 1280, height: 780 });
    const order = await displayed();
    assert.equal(await clipboard(), order.map(link).join('\n'));
    await page.setInputFiles('#files', [
      { name: 'busy.png', mimeType: 'image/png', buffer: png },
      { name: 'notes.txt', mimeType: 'text/plain', buffer: Buffer.from('not an image') },
    ]);
    await page.waitForSelector('#queue progress');
    assert.equal(await page.isVisible('#batch-copy'), false);
    busyResponse.resolve();
    await page.waitForFunction(() => document.querySelectorAll('#queue .error').length === 2);
    assert.equal(uploads.length, 5);
    assert.equal(await page.locator('#queue .row:has(.error) button').count(), 1);
    await click('#queue .thumb');
    assert.equal(await page.textContent('#caption'), `<test>${order[0]}.png`);
    await page.keyboard.press('ArrowLeft');
    assert.equal(await page.textContent('#caption'), `<test>${order.at(-1)}.png`);
    await click('#preview .close');
    await click('#batch-copy summary');
    await click('#copy-markdown');
    const lines = order.map(markdown).join('\n');
    assert.equal(await clipboard(), lines);
    await page.evaluate(() => Object.defineProperty(navigator, 'clipboard', { configurable: true, value: undefined }));
    await click('#batch-copy summary');
    await click('#copy-markdown');
    const fallback = page.locator('#fields textarea');
    assert.equal(await fallback.inputValue(), lines);
    assert.deepEqual(await fallback.evaluate(f => [f.readOnly, f.selectionStart, f.selectionEnd]), [true, 0, lines.length]);
    await click('#prompt .close');
    await page.evaluate(() => { delete navigator.clipboard; });
    await click('#language');
    assert.equal(await page.textContent('#queue .actions button:first-child'), text('Copy link', '复制链接'));
    assert.match(await page.textContent('#queue .row:has(.thumb) small'), text(/Uploaded/, /上传完成/));
    await click('#language');
    assert.equal(await page.textContent('#queue .actions button:first-child'), text('复制链接', 'Copy link'));
    await click('[href="#gallery"]');
    await page.waitForSelector('.tile');
    assert.equal(await page.locator('.day').count(), 4);
    assert.equal(await page.locator('test').count(), 0);
    const waitForGallery = () => page.waitForSelector('#groups[aria-busy=false]');
    assert.equal(await page.textContent('#all-dates .date-count'), '4');
    assert.equal(await page.locator('.calendar-day').count(), 4);
    await page.fill('#search', '2.PNG');
    await page.waitForFunction(() => document.querySelectorAll('.tile').length === 1);
    assert.equal(await page.locator('.day').count(), 0);
    assert.equal(await page.locator('.tile').textContent(), '<test>2.png');
    assert.ok(!page.url().includes('2.PNG'));
    assert.equal(await page.textContent('#all-dates .date-count'), '1');
    await click('.calendar-day');
    await waitForGallery();
    const selected = await page.getAttribute('.calendar-day[aria-pressed=true]', 'data-period');
    await click('[href="#trash"]');
    await waitForGallery();
    assert.equal(await page.inputValue('#search'), '');
    assert.equal(await page.isVisible('#clear-date'), false);
    assert.equal(await page.isVisible('#date-panel'), false);
    await click('[href="#gallery"]');
    await waitForGallery();
    assert.equal(await page.getAttribute('.calendar-day[aria-pressed=true]', 'data-period'), selected);
    await click('#clear-date');
    await waitForGallery();
    assert.equal(await page.inputValue('#search'), '2.PNG');
    await page.fill('#search', 'not here');
    await page.getByText(text('没有找到匹配的图片', 'No matching images')).waitFor();
    await click('#groups button');
    assert.equal(await page.inputValue('#search'), '');
    await click('#filters');
    await page.selectOption('#sort', 'oldest');
    await page.locator('.tile').first().filter({ hasText: '1.png' }).waitFor();
    await page.fill('#month', '2001-01');
    await page.getByText(text('该月份没有图片', 'No images this month')).waitFor();
    await page.selectOption('#sort', 'largest');
    await page.fill('#month', '2023-11');
    await page.waitForSelector('.tile small');
    assert.equal(await page.locator('.day').count(), 0);
    assert.equal(await page.locator('.tile small').first().textContent(), '120 B');
    await page.setViewportSize({ width: 320, height: 740 });
    await screenshot('mobile-gallery');
    await click('#date-open');
    await screenshot('mobile-dates');
    await click('#date-sheet .calendar-day');
    await waitForGallery();
    assert.equal(await page.isVisible('#date-sheet'), false);
    assert.equal(await page.inputValue('#sort'), 'largest');
    assert.equal(await page.locator('.tile small').count(), 1);
    await click('.tile');
    const preview = page.locator('#preview');
    assert.equal(await preview.locator('.actions button').count(), 3);
    for (const [width, height] of [[320, 568], [390, 844], [568, 320]]) {
      await page.setViewportSize({ width, height });
      assert.ok(await preview.locator('#caption').evaluate(el => el.clientWidth > 0 && el.scrollWidth <= el.clientWidth),
        `Filename clipped at ${width}px`);
      assert.ok(await preview.evaluate(el => el.scrollWidth <= el.clientWidth && el.scrollHeight <= el.clientHeight),
        `Preview requires scrolling at ${width}px`);
      await screenshot(`mobile-preview-${width}`);
    }
    await click('#preview .close');
    await page.setViewportSize({ width: 1280, height: 820 });
    await page.waitForSelector('#library-layout .calendar-day[aria-pressed=true]');
    await click('#reset-filters');
    await page.waitForSelector('.day');
    assert.equal(await page.inputValue('#sort'), 'newest');
    assert.equal(await page.inputValue('#month'), '');
    await click('#filters');
    await screenshot('gallery');
    await click('.tile');
    assert.match(await page.getAttribute('#preview img', 'src'), /^\/api\/preview\/\d+$/);
    await page.keyboard.press('ArrowRight');
    await click('#preview .danger');
    await click('#submit');
    await click('nav [href="#home"]');
    await click('#batch-copy summary');
    await click('#copy-links');
    assert.equal(await clipboard(), order.filter(id => id !== trash[0].id).map(link).join('\n'));
    await click('[value=jpeg]');
    await page.fill('#quality', '43');
    await click('#queue .row:has(.error) button');
    await page.waitForSelector('#queue .row:first-child .thumb');
    assert.equal(uploads.length, 6);
    assert.match(uploads.at(-1), /name="format"\r\n\r\nwebp/);
    assert.match(uploads.at(-1), /name="quality"\r\n\r\n72/);
    assert.equal(await page.locator('#queue .error').count(), 1);
    await click('#clear');
    assert.equal(await page.isVisible('#uploads'), false);
    await click('[href="#trash"]');
    await click('.tile');
    assert.equal(await page.locator('#preview .actions button').count(), 2);
    await click('#preview .actions button');
    await click('#submit');
    await page.locator('#groups .placeholder').filter({ hasText: text('回收站是空的', 'Trash is empty') }).waitFor();
    assert.equal(trash.length, 0);
    trash.push(images.pop());
    await click('[href="#trash"]');
    await click('.tile');
    await click('#preview .danger');
    await click('#prompt .close');
    assert.equal(trash.length, 1);
    await click('#preview .danger');
    await click('#submit');
    await page.locator('#groups .placeholder').filter({ hasText: text('回收站是空的', 'Trash is empty') }).waitFor();
    assert.equal(trash.length, 0);
    const addImage = timestamp => images.unshift({ ...images[0], id: ++id, created: Date.parse(timestamp) / 1000 });
    while (images.length < 58) addImage('2024-01-01T04:59:59Z');
    addImage('2024-03-10T05:00:00Z');
    addImage('2024-03-11T03:59:59Z');
    addImage('2024-03-11T04:00:00Z');
    await click('[href="#gallery"]');
    await click('#pages button:last-child');
    await waitForGallery();
    assert.equal(await page.locator('.tile').count(), 1);
    assert.equal(await page.textContent('#all-dates .date-count'), '61');
    assert.equal(await page.textContent('[data-period="2023"] .date-count'), '58');
    await click('[data-period="2024"]');
    await waitForGallery();
    assert.ok(page.url().endsWith('#gallery'));
    assert.equal(await page.locator('.tile').count(), 3);
    await click('[data-period="2024-03-10"]');
    await waitForGallery();
    assert.equal(await page.locator('.tile').count(), 2);
    await click('#earlier');
    await waitForGallery();
    assert.equal(await page.inputValue('#month'), '2023-12');
    assert.equal(await page.locator('.calendar-day').count(), 1);
    await click('[aria-controls="months-2023"]');
    assert.equal(await page.isVisible('#months-2023'), false);
    await click('[aria-controls="months-2023"]');
    await click('#months-2023 [data-period="2023-11"]');
    await waitForGallery();
    assert.equal(await page.inputValue('#month'), '2023-11');
    await click('#all-dates');
    await waitForGallery();
    assert.equal(await page.locator('.tile').count(), 60);
    images.pop();
    await click('[data-period="2023"]');
    await page.waitForFunction(() => document.querySelector('#all-dates .date-count').textContent === '60');
    assert.equal(await page.locator('.tile').count(), 57);
    await click('#logout'); await click('#submit');
    await page.waitForSelector('#login');
    await screenshot('login');
    assert.equal(await page.getAttribute('#login [name=user]', 'placeholder'), text('请输入用户名', 'Enter your username'));
    assert.equal(await page.getAttribute('#theme', 'aria-label'), text('切换深色模式', 'Switch to dark mode'));
    await login();
    await click('#theme');
    await page.setViewportSize({ width: 375, height: 810 });
    await click('nav [href="#home"]');
    await screenshot('mobile');
    await click('[href="#security"]');
    await page.waitForSelector('#devices .row');
    await screenshot('security');
    await click('#devices .row:last-child button');
    await click('#submit');
    await page.waitForFunction(() => document.querySelectorAll('#devices .row').length === 1);
    assert.equal(devices.length, 1);
    await click('#edit-account');
    await fill('#fields', 'user', 'alice');
    await fill('#fields', 'code', recovery[2]);
    await fill('#fields', 'password', 'wrong');
    await click('#submit');
    await page.getByText(text('凭证无效', 'Invalid credentials')).waitFor();
    await fill('#fields', 'password', password);
    await click('#submit');
    await page.waitForSelector('#username:text("alice")');
    await click('#toggle-totp');
    await fill('#fields', 'password', password);
    await fill('#fields', 'code', recovery[1]);
    await click('#submit');
    await page.locator('#factor').filter({ hasText: text('未开启', 'Not enabled') }).waitFor();
    await click('#logout'); await click('#submit');
    await page.waitForSelector('#login');
    await screenshot('mobile-login');
    await login();
    await click('[href="#security"]');
    await click('#toggle-totp');
    await fill('#fields', 'password', password);
    await click('#submit');
    await fill('#fields', 'code', '123456');
    await screenshot('bind');
    await click('#submit');
    await click('#recovery-done');
    await page.locator('#factor').filter({ hasText: text('已开启', 'Enabled') }).waitFor();
    await click('#revoke-all');
    await fill('#fields', 'password', password);
    await click('#submit');
    await page.waitForSelector('#login');
    setupRequired = true; totp = false;
    await onboard();
    await click('#setup-skip');
    await page.waitForSelector('#choose');
    assert.equal(totp, false);
    assert.deepEqual(issues, []);
  } finally { await browser.close(); }
}
