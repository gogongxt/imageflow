const { chromium } = require('playwright-core');
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { spawn, execFileSync } = require('node:child_process');
const { mkdtempSync, rmSync } = require('node:fs');
const { randomBytes, createHmac } = require('node:crypto');
const { once } = require('node:events');
const { tmpdir } = require('node:os');
const { join } = require('node:path');
const { setTimeout: wait } = require('node:timers/promises');

function authenticator(secret) {
  const bits = [...secret].map(c => 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567'.indexOf(c).toString(2).padStart(5, '0')).join('');
  const key = Buffer.from(bits.match(/.{8}/g).map(byte => parseInt(byte, 2)));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000)));
  const mac = createHmac('sha1', key).update(counter).digest();
  const code = (mac.readUInt32BE(mac.at(-1) & 15) & 0x7fffffff) % 1000000;
  return String(code).padStart(6, '0');
}

for (const locale of ['en-US', 'zh-CN']) test(`${locale}: first-run setup, TOTP, recovery, WebP, trash and restore`, async () => {
  const bin = process.env.IMAGEFLOW_BIN || './dist/amd64/imageflow';
  const data = mkdtempSync(join(tmpdir(), 'imageflow-e2e-'));
  const port = '38791';
  const base = `http://127.0.0.1:${port}`;
  const env = { IMAGEFLOW_PORT: port, IMAGEFLOW_DATA_DIR: data, PATH: process.env.PATH };
  const password = randomBytes(24).toString('hex');
  const server = spawn(bin, ['serve'], { env, stdio: 'inherit' });
  const exited = once(server, 'exit');
  let browser;
  try {
    for (let i=0; i<50; i++) {
      if (server.exitCode !== null) throw Error('server exited');
      if (await fetch(base+'/healthz').then(r=>r.ok,()=>false)) break;
      await wait(100);
    }
    execFileSync(bin,['healthcheck'],{env});
    browser = await chromium.launch({executablePath:process.env.CHROMIUM_PATH});
    const page = await browser.newPage({locale, viewport:{width:1280,height:860}});
    page.setDefaultTimeout(8000);
    const errors = [];
    page.on('pageerror', e=>errors.push(e.message));
    page.on('console', m=>{if(m.type()==='error') errors.push(m.text())});
    const shot = async name=>{if(process.env.SHOTS && locale === 'en-US') await page.screenshot({fullPage:true, animations:'disabled', path:join(process.env.SHOTS, name+'.png')})};
    await page.goto(base);
    await page.waitForSelector('#setup');
    await shot('setup');
    const setup = execFileSync(bin,['setup-code'],{env,encoding:'utf8'}).trim();
    assert.match(setup,/^[a-f0-9]{24}$/);
    await page.fill('#setup [name=setupCode]',setup);
    await page.fill('#setup [name=user]','admin');
    await page.fill('#setup [name=password]',password);
    await page.fill('#setup [name=confirmPassword]',password);
    await page.click('#setup-next');
    if (locale === 'zh-CN') {
      await page.click('#setup-enable');
      const key = await page.textContent('#setup .secret');
      await page.fill('#setup [name=code]',authenticator(key));
      await page.click('#setup-finish');
    } else {
      await page.click('#setup-skip');
      await page.waitForSelector('#choose');
      await shot('upload');
      await page.click('[href="#security"]');
      await page.click('#toggle-totp');
      await page.fill('#fields [name=password]',password);
      await page.click('#submit');
      const key = await page.textContent('#fields .secret');
      await page.fill('#fields [name=code]',authenticator(key));
      await page.click('#submit');
    }
    await page.waitForSelector('#recovery-codes code');
    const recovery = await page.locator('#recovery-codes code').allTextContents();
    assert.equal(recovery.length,8);
    await page.click('#recovery-done');
    await page.click('#logout');
    await page.click('#submit');
    await page.waitForSelector('#login');
    await shot('login');
    await page.fill('#login [name=user]','admin');
    await page.fill('#login [name=password]',password);
    await page.click('#login button');
    await page.fill('#login [name=code]',recovery[0]);
    await page.check('#login [name=remember]');
    await page.click('#login button');
    await page.waitForSelector('#choose');
    await page.click('#logout');
    await page.check('#fields [name=forget]');
    await page.click('#prompt .close');
    await page.click('[href="#security"]');
    await page.waitForSelector('#codes-left');
    assert.match(await page.textContent('#codes-left'), /7/);
    await shot('security');
    await page.click('#renew-codes');
    await page.fill('#fields [name=password]', password);
    await page.fill('#fields [name=code]', recovery[1]);
    await page.click('#submit');
    await page.waitForSelector('#recovery-codes code');
    const replacement = await page.locator('#recovery-codes code').allTextContents();
    assert.equal(replacement.length, 8);
    assert.ok(replacement.every(code => !recovery.includes(code)));
    await page.click('#recovery-done');
    await page.waitForSelector('#codes-left:text("8")');
    await page.click('nav [href="#home"]');
    await page.click('[value=webp]');
    const res = page.waitForResponse(r=>r.url()===base+'/api/upload');
    await page.setInputFiles('#files',{name:'sample.png',mimeType:'image/png',buffer:Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=','base64')});
    const item = await (await res).json();
    assert.match(item.url,/\.webp$/);
    assert.equal((await fetch(item.url)).headers.get('content-type'),'image/webp');
    assert.equal((await fetch(base+item.thumb)).status,401);
    assert.equal((await fetch(base+'/api/preview/'+item.id)).status,401);
    await page.click('[href="#gallery"]');
    await page.waitForFunction(()=>document.querySelector('.tile img')?.naturalWidth>0);
    for (const query of ['Sample.PNG', item.url]) {
      const search = page.waitForResponse(r=>r.url().includes('/api/images/search?'));
      await page.fill('#search',query);
      const found = await search;
      assert.equal(found.request().method(),'POST');
      assert.ok(!found.url().includes(query));
      assert.equal((await found.json()).items[0].id,item.id);
    }
    await page.click('.tile');
    await page.waitForFunction(()=>document.querySelector('#preview img').naturalWidth>0);
    assert.equal(await page.getAttribute('#preview img','src'),'/api/preview/'+item.id);
    await page.click('#preview .danger');
    await page.click('#submit');
    await page.waitForSelector('#groups .placeholder');
    assert.equal((await fetch(item.url)).status,404);
    await page.click('[href="#trash"]');
    await page.click('.tile');
    await page.locator('#preview .actions button').first().click();
    await page.click('#submit');
    await page.waitForSelector('#groups .placeholder');
    assert.equal((await fetch(item.url)).status,200);
    await page.click('#logout');
    await page.click('#submit');
    await page.waitForSelector('#login');
    assert.deepEqual(errors,[]);
  } finally {
    if(browser) await browser.close();
    server.kill('SIGTERM');
    await exited;
    rmSync(data,{recursive:true});
  }
});
