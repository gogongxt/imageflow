const { chromium } = require('playwright-core');
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { spawn, execFileSync } = require('node:child_process');
const { mkdtempSync, rmSync } = require('node:fs');
const { randomBytes } = require('node:crypto');
const { once } = require('node:events');
const { tmpdir } = require('node:os');
const { join } = require('node:path');
const { setTimeout: wait } = require('node:timers/promises');

test('compiled server, CLI enrollment, real cookies, WebP, trash and restore', async () => {
  const bin = process.env.IMGROOST_BIN || './dist/amd64/imgroost';
  const data = mkdtempSync(join(tmpdir(), 'imgroost-e2e-'));
  const port = '38791';
  const base = `http://127.0.0.1:${port}`;
  const env = { IMGROOST_PORT: port, IMGROOST_DATA_DIR: data, PATH: process.env.PATH };
  const password = randomBytes(24).toString('hex');
  const setup = execFileSync(bin, ['setup','--password-stdin'], {env, input: password+'\n', encoding:'utf8'});
  const recovery = setup.split('\n')[3];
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
    const page = await browser.newPage({locale:'zh-CN'});
    page.setDefaultTimeout(8000);
    const errors = [];
    page.on('pageerror', e=>errors.push(e.message));
    page.on('console', m=>{if(m.type()==='error') errors.push(m.text())});
    const shot = async name=>{if(process.env.SHOTS) await page.screenshot({path:join(process.env.SHOTS, name+'.png')})};
    await page.goto(base);
    await page.waitForSelector('#login');
    await shot('login');
    await page.fill('[name=user]','admin');
    await page.fill('[name=password]',password);
    await page.click('#login button');
    await page.fill('[name=code]',recovery);
    await page.click('#login button');
    await page.waitForSelector('#choose');
    await shot('upload');
    await page.click('[value=webp]');
    const res = page.waitForResponse(r=>r.url()===base+'/api/upload');
    await page.setInputFiles('#files',{name:'sample.png',mimeType:'image/png',buffer:Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=','base64')});
    const item = await (await res).json();
    assert.match(item.url,/\.webp$/);
    assert.equal((await fetch(item.url)).headers.get('content-type'),'image/webp');
    assert.equal((await fetch(base+item.thumb)).status,401);
    await page.click('[href="#gallery"]');
    await page.waitForFunction(()=>document.querySelector('.tile img')?.naturalWidth>0);
    await page.click('.tile');
    await page.click('#preview .danger');
    await page.click('#submit');
    await page.waitForSelector('#groups .placeholder:text("图库里还没有图片")');
    assert.equal((await fetch(item.url)).status,404);
    await page.click('[href="#trash"]');
    await page.click('.tile');
    await page.locator('#preview .actions button').first().click();
    await page.click('#submit');
    await page.waitForSelector('#groups .placeholder:text("回收站是空的")');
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
