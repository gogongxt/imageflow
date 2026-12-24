"use strict";
const $ = (selector, root = document) => root.querySelector(selector);
function el(tag, cls = '', text = '') {
    const node = document.createElement(tag);
    if (cls)
        node.className = cls;
    if (text)
        node.textContent = text;
    return node;
}
function icon(name) {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('class', 'icon');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('aria-hidden', 'true');
    const use = document.createElementNS(ns, 'use');
    use.setAttribute('href', `#${name}`);
    svg.append(use);
    return svg;
}
function button(text, click, glyph = '', cls = '') {
    const node = el('button', cls, text);
    node.type = 'button';
    node.onclick = click;
    if (glyph)
        node.prepend(icon(glyph));
    return node;
}
function size(bytes) {
    if (bytes < 1024)
        return bytes + ' B';
    const unit = bytes >= 1048576 ? 1048576 : 1024;
    return Number((bytes / unit).toFixed(1)) + (unit === 1024 ? ' KB' : ' MB');
}
function date(seconds, time = false) {
    return new Date(seconds * 1000).toLocaleString('zh-CN', {
        dateStyle: 'long', timeStyle: time ? 'short' : undefined,
    });
}
function errorText(err) {
    return err instanceof Error ? err.message : '请求失败，请稍后重试';
}
function retry(node, err, callback) {
    const message = el('div', 'placeholder', errorText(err));
    message.append(button('重试', callback, 'undo'));
    node.replaceChildren(message);
}
let noticeTimer = 0;
function toast(text) {
    const notice = $('#notice');
    notice.textContent = text;
    notice.showPopover?.();
    clearTimeout(noticeTimer);
    noticeTimer = window.setTimeout(() => {
        notice.hidePopover?.();
        notice.textContent = '';
    }, 2400);
}
const theme = $('#theme');
function setTheme(dark) {
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    theme.replaceChildren(icon(dark ? 'sun' : 'moon'));
    theme.ariaLabel = theme.title = dark ? '切换浅色模式' : '切换深色模式';
}
let preference = null;
try {
    preference = localStorage.getItem('theme');
}
catch { /* storage blocked */ }
setTheme(preference ? preference === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches);
theme.onclick = () => {
    const dark = document.documentElement.dataset.theme !== 'dark';
    setTheme(dark);
    try {
        localStorage.setItem('theme', dark ? 'dark' : 'light');
    }
    catch { /* not persistent */ }
};
// Keep the session and all private data in memory only.
let session;
async function api(path, body) {
    const init = { cache: 'no-store', mode: 'same-origin' };
    if (body) {
        init.method = 'POST';
        init.headers = { 'Content-Type': 'application/json',
            ...(path === 'login' ? {} : { 'X-CSRF-Token': session.csrf }) };
        init.body = JSON.stringify(body);
    }
    const response = await fetch('/api/' + path, init);
    if (!response.ok) {
        if (response.status === 401 && session?.authenticated && path !== 'session')
            checkSession();
        const data = await response.json().catch(() => null);
        throw new Error(data?.error || `请求失败 (${response.status})`);
    }
    return response.json();
}
async function checkSession() {
    try {
        const current = await api('session');
        if (current.csrf !== session.csrf || !current.authenticated)
            location.reload();
    }
    catch { /* A network failure doesn't mean the session expired. */ }
}
window.addEventListener('pageshow', event => { if (event.persisted)
    location.reload(); });
const login = $('#login');
function fieldError(form, text = '') {
    const alert = $('[role=alert]', form);
    alert.hidden = !text;
    alert.textContent = text;
}
async function start() {
    try {
        session = await api('session');
        $('#loading').hidden = true;
        $('#version').textContent = session.version;
        $('#auth').hidden = session.authenticated;
        for (const control of document.querySelectorAll('#nav, #account, #logout')) {
            control.hidden = !session.authenticated;
        }
        if (session.authenticated) {
            login.reset();
            $('#account').textContent = session.user;
            $('#limit').textContent = `单张不超过 ${size(session.maxBytes)}`;
            $('#factor').textContent = `两步验证${session.totp ? '已开启' : '未开启'}`;
            navigate();
        }
        else {
            $('#trust').hidden = !session.totp;
            $('input', login).focus();
        }
    }
    catch (err) {
        if (!$('#auth').hidden)
            fieldError(login, errorText(err));
        else
            retry($('#loading'), err, start);
    }
}
login.onsubmit = async (event) => {
    event.preventDefault();
    const submit = $('button', login);
    if (submit.disabled)
        return;
    submit.disabled = true;
    fieldError(login);
    const fields = new FormData(login);
    try {
        const result = await api('login', {
            user: fields.get('user'), password: fields.get('password'),
            code: String(fields.get('code')).trim(), remember: fields.has('remember'),
        });
        if (result.needCode) {
            $('#otp').hidden = $('#trust').hidden = false;
            const code = $('#otp input');
            code.required = true;
            code.focus();
            submit.textContent = '验证并登录';
        }
        else
            await start();
    }
    catch (err) {
        fieldError(login, errorText(err));
    }
    finally {
        submit.disabled = false;
    }
};
// Native modal dialogs keep keyboard focus inside the active interaction.
const modal = $('#prompt');
const confirmForm = $('#confirm');
const submit = $('#submit');
for (const close of document.querySelectorAll('.close')) {
    close.onclick = () => close.closest('dialog').close();
}
function input(name, label, password = false) {
    const wrapper = el('label', '', label);
    const field = el('input');
    field.name = name;
    field.required = true;
    field.type = password ? 'password' : 'text';
    field.autocomplete = password ? 'current-password' : 'off';
    wrapper.append(field);
    return wrapper;
}
function ask(question) {
    $('#question').textContent = question.title;
    $('#message').textContent = question.message;
    $('#fields').replaceChildren(...(question.fields ?? []));
    submit.className = question.danger ? 'destroy' : 'primary';
    submit.textContent = question.action;
    const cancel = $('.close', modal);
    fieldError(confirmForm);
    const busy = (value) => { submit.disabled = cancel.disabled = value; };
    modal.oncancel = event => { if (submit.disabled)
        event.preventDefault(); };
    confirmForm.onsubmit = async (event) => {
        event.preventDefault();
        if (submit.disabled)
            return;
        busy(true);
        fieldError(confirmForm);
        try {
            await question.run(new FormData(confirmForm));
            if (modal.open)
                modal.close();
        }
        catch (err) {
            fieldError(confirmForm, errorText(err));
        }
        finally {
            busy(false);
        }
    };
    modal.showModal();
}
modal.onclose = () => {
    if (modal.open)
        return;
    $('#fields').replaceChildren();
    confirmForm.onsubmit = null;
};
function displayValue(text, token = false) {
    const value = input('value', token ? 'API 令牌' : '复制内容');
    const field = $('input', value);
    field.readOnly = true;
    field.value = text;
    ask({ title: token ? '令牌已创建' : '手动复制', action: '复制', fields: [value],
        message: token ? '此令牌仅显示一次，请立即复制并妥善保管。' : '浏览器不允许自动复制，请选中内容后手动复制。',
        run: async () => {
            field.select();
            if (!navigator.clipboard)
                throw new Error('请使用系统复制快捷键或长按复制');
            await navigator.clipboard.writeText(text);
            toast('已复制');
        },
    });
    field.select();
}
async function copy(text) {
    try {
        await navigator.clipboard.writeText(text);
        toast('已复制到剪贴板');
    }
    catch {
        displayValue(text);
    }
}
function copyActions(image) {
    const url = new URL(image.url, session.publicURL || location.origin).href;
    const alt = image.name.replace(/[\r\n]/g, ' ').replace(/[\\[\]<>]/g, '\\$&');
    return [button('复制链接', () => copy(url), 'chain'),
        button('Markdown', () => copy(`![${alt}](<${url}>)`), 'code')];
}
$('#logout').onclick = () => ask({
    title: '退出登录？', message: '将结束当前会话，未完成的上传会中断。', action: '退出登录',
    run: async () => { await api('logout', {}); location.replace('/'); },
});
// Browser back/forward restores the selected page without retaining stale results.
let view = '';
let revision = 0;
const preview = $('#preview');
function navigate() {
    if (!session?.authenticated)
        return;
    preview.close();
    if (!submit.disabled)
        modal.close();
    revision++;
    const [path, page] = location.hash.slice(1).split('/');
    view = ['gallery', 'trash', 'security'].includes(path) ? path : 'home';
    const library = view === 'gallery' || view === 'trash';
    $('#home').hidden = view !== 'home';
    $('#library').hidden = !library;
    $('#security').hidden = view !== 'security';
    for (const link of document.querySelectorAll('nav a')) {
        if (link.hash === '#' + view) {
            link.setAttribute('aria-current', 'page');
            document.title = link.textContent + ' · ImgRoost';
        }
        else
            link.removeAttribute('aria-current');
    }
    if (library)
        loadImages(/^\d{1,8}$/.test(page) ? Math.max(1, Number(page)) : 1);
    if (view === 'security') {
        loadTokens();
        loadDevices();
    }
    window.scrollTo(0, 0);
}
function go(hash) {
    if (location.hash !== hash)
        history.pushState(null, '', hash);
    navigate();
}
for (const link of document.querySelectorAll('header a')) {
    link.onclick = event => {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey)
            return;
        event.preventDefault();
        go(link.hash);
    };
}
window.addEventListener('hashchange', navigate);
// Snapshot conversion settings per batch and bound concurrent requests.
const picker = $('#files');
const drop = $('#drop');
const queue = $('#queue');
const quality = $('#quality');
const format = () => $('[name=format]:checked').value;
function updateFormat() {
    $('#quality-line').hidden = !['webp', 'jpeg'].includes(format());
    $('output').textContent = quality.value;
}
$('.segments').onchange = quality.oninput = updateFormat;
updateFormat();
if (/Mac|iPhone|iPad/.test(navigator.platform))
    $('#shortcut').textContent = '⌘ + V';
drop.onclick = event => { if (event.target !== picker)
    picker.click(); };
picker.onchange = () => {
    enqueue([...picker.files]);
    picker.value = '';
};
function canUpload() { return view === 'home' && !modal.open && !preview.open; }
document.ondragover = event => {
    event.preventDefault();
    if (canUpload())
        drop.classList.add('over');
};
document.ondragleave = event => { if (!event.relatedTarget)
    drop.classList.remove('over'); };
document.ondrop = event => {
    event.preventDefault();
    drop.classList.remove('over');
    if (canUpload() && event.dataTransfer)
        enqueue([...event.dataTransfer.files]);
};
document.onpaste = event => {
    if (!canUpload() || !event.clipboardData?.files.length)
        return;
    event.preventDefault();
    enqueue([...event.clipboardData.files]);
};
function updateQueue() {
    const count = queue.childElementCount;
    $('#count').textContent = count ? String(count) : '';
    $('#empty-queue').hidden = !!count;
    $('#clear').hidden = !queue.querySelector('.done');
}
$('#clear').onclick = () => {
    for (const row of queue.querySelectorAll('.done'))
        row.remove();
    updateQueue();
};
const pending = [];
let active = 0;
function pump() {
    while (active < 3 && pending.length) {
        active++;
        pending.shift()().finally(() => { active--; pump(); });
    }
}
function send(file, type, q, bar, status) {
    return new Promise((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open('POST', '/api/upload');
        xhr.setRequestHeader('X-CSRF-Token', session.csrf);
        xhr.responseType = 'json';
        xhr.upload.onprogress = event => {
            if (!event.lengthComputable)
                return;
            bar.value = event.loaded / event.total;
            status.textContent = bar.value === 1 ? '处理中…' : `上传中 ${Math.floor(bar.value * 100)}%`;
        };
        xhr.onerror = xhr.onabort = () => reject(new Error('连接中断，请重新上传'));
        xhr.onload = () => {
            if (xhr.status === 200 && xhr.response?.url)
                resolve(xhr.response);
            else {
                if (xhr.status === 401)
                    checkSession();
                reject(new Error(xhr.response?.error || `上传失败 (${xhr.status})`));
            }
        };
        const data = new FormData();
        data.append('format', type);
        data.append('quality', q);
        data.append('file', file);
        xhr.send(data);
    });
}
function metadata(image) {
    return `${image.width} × ${image.height} · ${size(image.size)}`;
}
function enqueue(files) {
    const type = format(), q = quality.value;
    const batch = document.createDocumentFragment();
    for (const file of files) {
        const row = el('div', 'row');
        const details = el('div', 'details');
        const status = el('small', '', `等待上传 · ${size(file.size)}`);
        const bar = el('progress');
        bar.ariaLabel = file.name;
        bar.value = 0;
        details.append(el('strong', '', file.name), status, bar);
        row.append(details);
        batch.append(row);
        pending.push(async () => {
            try {
                if (file.size > session.maxBytes)
                    throw new Error(`超过单张上限 ${size(session.maxBytes)}`);
                if (file.type && !file.type.startsWith('image/'))
                    throw new Error('请选择图片文件');
                status.textContent = '上传中…';
                const image = await send(file, type, q, bar, status);
                status.textContent = `上传完成 · ${metadata(image)}`;
                const thumb = button('', () => openPreview([image], 0, false), '', 'thumb');
                thumb.ariaLabel = `预览 ${image.name}`;
                const img = el('img');
                img.alt = '';
                img.src = image.thumb;
                thumb.append(img);
                const actions = el('div', 'actions');
                actions.append(...copyActions(image));
                row.dataset.id = String(image.id);
                row.prepend(thumb);
                row.append(actions);
            }
            catch (err) {
                status.className = 'error';
                status.textContent = errorText(err);
            }
            finally {
                bar.remove();
                row.classList.add('done');
                updateQueue();
            }
        });
    }
    queue.prepend(batch);
    updateQueue();
    pump();
}
// Group each page in local time; a mutation can remove the last page.
let currentPage = 1;
const month = $('#month');
month.onchange = () => {
    history.replaceState(null, '', `#${view}`);
    void loadImages(1);
};
$('#all-months').onclick = () => { month.value = ''; month.dispatchEvent(new Event('change')); };
async function loadImages(page) {
    const trash = view === 'trash';
    const request = ++revision;
    currentPage = page;
    const groups = $('#groups');
    const pages = $('#pages');
    $('#library h1').textContent = trash ? '回收站' : '图库';
    $('#total').textContent = '';
    pages.replaceChildren();
    groups.replaceChildren(el('div', 'placeholder', '正在加载…'));
    try {
        let range = '';
        if (month.value) {
            const [y, m] = month.value.split('-').map(Number);
            range = `&start=${new Date(y, m - 1, 1).getTime() / 1000}&end=${new Date(y, m, 1).getTime() / 1000}`;
        }
        const result = await api(`images?trash=${trash ? 1 : 0}&page=${page}${range}`);
        if (request !== revision)
            return;
        const last = Math.max(1, Math.ceil(result.total / 60));
        if (page > last) {
            history.replaceState(null, '', `#${view}/${last}`);
            return void loadImages(last);
        }
        $('#total').textContent = `共 ${result.total} 张图片`;
        groups.replaceChildren();
        if (!result.total) {
            const empty = el('div', 'placeholder', month.value ? '该月份没有图片' : trash ? '回收站是空的' : '图库里还没有图片');
            empty.prepend(icon(trash ? 'bin' : 'photos'));
            if (!trash)
                empty.append(button('上传图片', () => go('#home'), 'upload', 'primary'));
            groups.append(empty);
            return;
        }
        const days = new Map();
        result.items.forEach((image, index) => {
            const day = date(image.created);
            let grid = days.get(day);
            if (!grid) {
                grid = el('div', 'grid');
                days.set(day, grid);
                groups.append(el('h3', 'day', day), grid);
            }
            const tile = button('', () => openPreview(result.items, index, trash), '', 'tile');
            const img = el('img');
            img.alt = '';
            img.loading = 'lazy';
            img.src = image.thumb;
            tile.append(img, el('span', '', image.name));
            grid.append(tile);
        });
        if (last > 1) {
            const prev = button('上一页', () => go(`#${view}/${page - 1}`));
            const next = button('下一页', () => go(`#${view}/${page + 1}`));
            prev.disabled = page === 1;
            next.disabled = page === last;
            pages.append(prev, `${page} / ${last}`, next);
        }
    }
    catch (err) {
        if (request === revision)
            retry(groups, err, () => loadImages(page));
    }
}
function openPreview(images, index, trash) {
    const prev = $('#prev');
    const next = $('#next-image');
    prev.hidden = next.hidden = images.length === 1;
    const render = (i) => {
        index = (i + images.length) % images.length;
        const image = images[index];
        const img = $('img', preview);
        img.alt = image.name;
        img.src = image.url;
        $('#caption').textContent = image.name;
        $('small', preview).textContent = `${metadata(image)} · ${date(image.created, true)}`;
        const actions = $('.actions', preview);
        if (trash)
            actions.replaceChildren(button('恢复', () => changeImage(image, 'restore'), 'undo'), button('永久删除', () => changeImage(image, 'purge'), 'bin', 'danger'));
        else
            actions.replaceChildren(...copyActions(image), button('移入回收站', () => changeImage(image, 'trash'), 'bin', 'danger'));
    };
    prev.onclick = () => render(index - 1);
    next.onclick = () => render(index + 1);
    preview.onkeydown = event => {
        if (event.key === 'ArrowLeft')
            render(index - 1);
        if (event.key === 'ArrowRight')
            render(index + 1);
    };
    preview.onclose = () => {
        $('img', preview).removeAttribute('src');
        $('.actions', preview).replaceChildren();
        prev.onclick = next.onclick = preview.onkeydown = null;
    };
    render(index);
    preview.showModal();
}
function changeImage(image, command) {
    const [action, description] = {
        trash: ['移入回收站', '原链接将失效，可在回收站中恢复。'],
        restore: ['恢复图片', '恢复后原链接将可再次访问。'],
        purge: ['永久删除', '此操作无法撤销。'],
    }[command];
    ask({ title: `${action}？`, message: `「${image.name}」${description}`, action, danger: command !== 'restore',
        run: async () => {
            await api(command, { id: image.id });
            preview.close();
            if (command === 'trash') {
                for (const item of queue.querySelectorAll('.done')) {
                    if (item.dataset.id === String(image.id))
                        item.remove();
                }
                updateQueue();
            }
            if (view === 'gallery' || view === 'trash')
                loadImages(currentPage);
            toast(`${action}成功`);
        },
    });
}
// Security settings
function settingRow(title, detail, action) {
    const row = el('div', 'row');
    const info = el('div', 'details');
    info.append(el('strong', '', title), el('small', '', detail));
    row.append(info);
    if (action)
        row.append(action);
    return row;
}
async function list(name, empty, row) {
    const container = $('#' + name);
    const loading = el('div', 'placeholder', '正在加载…');
    container.replaceChildren(loading);
    try {
        const { items } = await api(name);
        if (!loading.isConnected)
            return;
        container.replaceChildren(...(items?.length ? items.map(row) : [el('div', 'placeholder', empty)]));
    }
    catch (err) {
        if (loading.isConnected)
            retry(container, err, () => list(name, empty, row));
    }
}
function loadTokens() {
    return list('tokens', '尚未创建 API 令牌', token => settingRow(token.name, `创建于 ${date(token.created, true)}`, button('撤销', () => ask({
        title: '撤销令牌？', message: `使用「${token.name}」的工具将无法再上传图片。`, action: '撤销', danger: true,
        run: async () => { await api('tokens/revoke', { id: token.id }); loadTokens(); },
    }), '', 'danger')));
}
$('#create').onclick = () => ask({
    title: '创建 API 令牌', message: '输入登录密码以确认身份。', action: '创建',
    fields: [input('name', '令牌名称'), input('password', '登录密码', true)],
    run: async (fields) => {
        const { token } = await api('tokens', Object.fromEntries(fields));
        loadTokens();
        modal.addEventListener('close', () => displayValue(token, true), { once: true });
    },
});
function loadDevices() {
    return list('devices', '没有活跃会话或受信任设备', device => {
        const kind = device.kind === 'device' ? '受信任设备' : '登录会话';
        const current = device.current && device.kind === 'session';
        const title = `${kind}${device.current ? ' · 当前' : ''}`;
        return settingRow(title, `${device.agent} · ${date(device.expires, true)} 到期`, button('撤销', () => ask({
            title: `撤销${kind}？`, message: current ? '将退出当前登录。' : device.agent, action: '撤销', danger: true,
            run: async () => {
                await api('revoke', { id: device.id });
                if (current)
                    location.replace('/');
                else
                    loadDevices();
            },
        }), '', 'danger'));
    });
}
$('#revoke-all').onclick = () => ask({
    title: '撤销所有会话和设备？', message: '包括当前会话在内的所有登录都将退出，所有设备需重新验证。',
    fields: [input('password', '登录密码', true)], action: '全部撤销', danger: true,
    run: async (fields) => { await api('revoke-all', Object.fromEntries(fields)); location.replace('/'); },
});
start();
