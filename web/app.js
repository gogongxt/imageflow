"use strict";
const $ = (selector, root = document) => root.querySelector(selector);
// The same catalogue supplies text nodes, accessible labels and dynamic messages.
const messages = {
    // Navigation and common controls
    nav: ["主要导航", "Main navigation"],
    upload: ["上传", "Upload"],
    gallery: ["图库", "Gallery"],
    trash: ["回收站", "Trash"],
    settings: ["设置", "Settings"],
    language: ["切换语言", "Change language"],
    light: ["切换浅色模式", "Switch to light mode"],
    dark: ["切换深色模式", "Switch to dark mode"],
    signOut: ["退出登录", "Sign out"],
    connecting: ["正在连接…", "Connecting…"],
    loading: ["正在加载…", "Loading…"],
    retry: ["重试", "Try again"],
    error: ["请求失败，请稍后重试", "Request failed. Please try again."],
    requestError: ["请求失败 ({0})", "Request failed ({0})"],
    close: ["关闭", "Close"],
    cancel: ["取消", "Cancel"],
    confirm: ["确定", "Confirm"],
    next: ["下一步", "Next"],
    back: ["上一步", "Back"],
    docs: ["使用文档", "Docs"],
    source: ["源代码", "Source"],
    // Sign in and first run
    welcome: ["登录 ImageFlow", "Sign in to ImageFlow"],
    user: ["用户名", "Username"],
    enterUser: ["请输入用户名", "Enter your username"],
    password: ["密码", "Password"],
    enterPassword: ["请输入密码", "Enter your password"],
    code: ["动态验证码或一次性恢复码", "Authenticator or recovery code"],
    remember: ["在此设备上信任 24 小时", "Trust this device for 24 hours"],
    signIn: ["登录", "Sign in"],
    verifyLogin: ["验证并登录", "Verify and sign in"],
    setup: ["首次设置", "Setup"],
    steps: ["首次设置进度", "Setup progress"],
    createAccount: ["创建账户", "Account"],
    totp: ["两步验证", "Two-factor authentication"],
    welcomeSetup: ["开始使用 ImageFlow", "Set up ImageFlow"],
    setupInfo: ["在服务器上运行以下命令，获取 15 分钟内有效的一次性设置码。", "Run this command on the server to get a one-time setup code. It expires in 15 minutes."],
    copyCommand: ["复制设置命令", "Copy setup command"],
    setupCode: ["设置码", "Setup code"],
    pasteCode: ["粘贴服务器生成的设置码", "Paste the code from your server"],
    newUser: ["输入登录用户名", "Choose a username"],
    length: ["12–512 字节", "12–512 bytes"],
    confirmPassword: ["确认密码", "Confirm password"],
    repeatPassword: ["再次输入密码", "Re-enter"],
    moreSecurity: ["为账户多加一道保护", "Protect your account"],
    chooseInfo: ["启用两步验证后，在新设备登录时还需输入验证器生成的动态码。也可以稍后在「设置」中开启。", "Require a code from your authenticator app when signing in on a new device. You can also enable this later in Settings."],
    recommend: ["设置两步验证（推荐）", "Set up 2FA (recommended)"],
    skip: ["暂不开启，完成设置", "Finish without 2FA"],
    bind: ["绑定验证器", "Connect an authenticator"],
    bindInfo: ["用验证器应用扫描二维码，或手动输入下方密钥。", "Scan the QR code with your authenticator app or enter the key below manually."],
    finish: ["验证并完成设置", "Verify and finish"],
    userRule: ["用户名最多 64 字节，首尾不能有空格。", "Use up to 64 bytes for your username, with no leading or trailing spaces."],
    passwordRule: ["密码长度应为 12–512 字节。建议使用至少 12 个字符。", "Your password must be 12–512 bytes. We recommend at least 12 characters."],
    mismatch: ["两次输入的密码不一致。", "Passwords do not match."],
    noChange: ["请修改用户名或输入新密码。", "Change your username or enter a new password."],
    requiredCode: ["请输入设置码。", "Enter your setup code."],
    qr: ["验证器二维码", "Authenticator QR code"],
    copyKey: ["复制密钥", "Copy setup key"],
    otp: ["6 位动态验证码", "6-digit authenticator code"],
    saveCodes: ["保存一次性恢复码", "Save your recovery codes"],
    recoveryInfo: ["两步验证已开启。无法使用验证器时，可用任一恢复码登录，每个仅限一次。恢复码只显示一次，请存放在安全的地方。", "Two-factor authentication is on. If you lose access to your authenticator, use one of these codes to sign in. Each works once. Save them somewhere safe now — they won’t be shown again."],
    copyAll: ["全部复制", "Copy all"],
    download: ["下载文本", "Download"],
    saved: ["我已保存恢复码", "I’ve saved my codes"],
    signOutQuestion: ["退出登录？", "Sign out?"],
    signOutInfo: ["将结束当前会话，未完成的上传会中断。", "This ends your session and interrupts any uploads still in progress."],
    forget: ["取消信任此浏览器，下次登录需再次验证", "Forget this browser and require a code next time"],
    // Uploads and clipboard
    uploadImages: ["上传图片", "Upload images"],
    limit: ["单张不超过 {0}", "Up to {0} per image"],
    drop: ["拖放图片到这里", "Drop images here"],
    paste: ["或从剪贴板粘贴", "Or paste from your clipboard"],
    choose: ["选择图片", "Choose images"],
    format: ["输出格式", "Format"],
    original: ["原图", "Original"],
    quality: ["画质", "Quality"],
    locationData: ["原图可能包含位置信息。", "Originals may include location data."],
    history: ["上传记录", "Uploads"],
    clear: ["清除已完成", "Clear finished"],
    processing: ["处理中…", "Processing…"],
    progress: ["上传中 {0}%", "Uploading {0}%"],
    interrupted: ["连接中断，重试前请先在图库确认是否已上传", "Connection lost. Check Gallery before retrying."],
    uploadFailed: ["上传失败 ({0})", "Upload failed ({0})"],
    queued: ["等待上传 · {0}", "Queued · {0}"],
    tooLarge: ["超过单张上限 {0}", "Exceeds the {0} limit"],
    notImage: ["请选择图片文件", "Choose an image file."],
    uploading: ["上传中…", "Uploading…"],
    uploaded: ["上传完成 · {0}", "Uploaded · {0}"],
    preview: ["预览 {0}", "Preview {0}"],
    copyLink: ["复制链接", "Copy link"],
    copyLinks: ["图片链接", "Direct links"],
    markdown: ["Markdown", "Markdown"],
    copied: ["已复制到剪贴板", "Copied to clipboard"],
    selected: ["已选中，请使用系统复制功能", "Text selected. Use your device’s copy command."],
    content: ["复制内容", "Text to copy"],
    copyManually: ["手动复制", "Copy manually"],
    copy: ["复制", "Copy"],
    copyInfo: ["浏览器不允许自动复制，请选中内容后手动复制。", "Clipboard access is unavailable. Select and copy the text manually."],
    copyHelp: ["请使用系统复制快捷键或长按复制", "Use the copy shortcut or press and hold to copy."],
    copyDone: ["已复制", "Copied"],
    // Gallery and trash
    search: ["搜索文件名、路径或链接", "Search name, path or link"],
    filters: ["筛选", "Filters"],
    dates: ["日期总览", "Dates"],
    allDates: ["全部日期", "All dates"],
    clearDate: ["清除日期筛选", "Clear date filter"],
    earlierMonth: ["上一个有图片的月份", "Previous month with images"],
    laterMonth: ["下一个有图片的月份", "Next month with images"],
    toggleYear: ["展开或收起 {0} 的月份", "Toggle months for {0}"],
    done: ["完成", "Done"],
    month: ["月份", "Month"],
    sort: ["排序", "Sort by"],
    newest: ["最新优先", "Newest first"],
    oldest: ["最早优先", "Oldest first"],
    largest: ["最大优先", "Largest first"],
    smallest: ["最小优先", "Smallest first"],
    resetFilters: ["重置筛选", "Reset filters"],
    noMatches: ["没有找到匹配的图片", "No matching images"],
    clearSearch: ["清空搜索", "Clear search"],
    count: ["共 {0} 张图片", "{0} images"],
    single: ["共 1 张图片", "1 image"],
    emptyMonth: ["该月份没有图片", "No images this month"],
    emptyPeriod: ["所选日期没有图片", "No images for these dates"],
    emptyTrash: ["回收站是空的", "Trash is empty"],
    emptyGallery: ["图库里还没有图片", "Your gallery is empty"],
    prev: ["上一页", "Previous"],
    nextPage: ["下一页", "Next"],
    prevImage: ["上一张", "Previous image"],
    nextImage: ["下一张", "Next image"],
    select: ["选择", "Select"],
    selectPage: ["全选本页", "Select page"],
    selectedCount: ["已选 {0} 张", "{0} selected"],
    trashMany: ["将 {0} 张图片移入回收站？", "Move {0} images to trash?"],
    restoreMany: ["恢复 {0} 张图片？", "Restore {0} images?"],
    purgeMany: ["永久删除 {0} 张图片？", "Permanently delete {0} images?"],
    batchFailed: ["{1} 张图片中有 {0} 张未处理，请检查图片状态。", "{0} of {1} images could not be updated. Check the remaining images."],
    restore: ["恢复", "Restore"],
    purge: ["永久删除", "Delete permanently"],
    move: ["移入回收站", "Move to trash"],
    restoreImage: ["恢复图片", "Restore image"],
    trashInfo: ["原链接将失效，可在回收站中恢复。", "The link will stop working. You can restore this image from Trash."],
    trashManyInfo: ["原链接将失效，可在回收站中恢复。", "The links will stop working. You can restore these images from Trash."],
    restoreInfo: ["恢复后原链接将可再次访问。", "The original link will work again."],
    restoreManyInfo: ["恢复后原链接将可再次访问。", "The original links will work again."],
    purgeInfo: ["此操作无法撤销。", "This cannot be undone."],
    question: ["{0}？", "{0}?"],
    imageAction: ["「{0}」{1}", "“{0}” — {1}"],
    trashed: ["已移入回收站", "Moved to trash"],
    restored: ["已恢复", "Restored"],
    purged: ["已永久删除", "Permanently deleted"],
    // Settings
    defaultFormat: ["默认上传格式", "Default upload format"],
    formatHelp: ["仅在此浏览器生效，上传时仍可临时更改。", "Saved in this browser. You can override it when uploading."],
    formatSaved: ["默认格式已更新", "Default format updated"],
    formatTemporary: ["无法保存偏好，仅在当前标签页生效。", "Storage unavailable. This change only applies to this tab."],
    accountSecurity: ["账户与安全", "Account security"],
    account: ["登录账户", "Account"],
    edit: ["修改账户", "Edit account"],
    enabled: ["已开启", "Enabled"],
    disabled: ["未开启", "Not enabled"],
    codesLeft: [" · 剩余 {0} 个恢复码", " · Recovery codes left: {0}"],
    renewCodes: ["更换恢复码", "Replace codes"],
    renewQuestion: ["更换恢复码？", "Replace recovery codes?"],
    renewInfo: ["旧恢复码将全部失效，请保存新生成的 8 个恢复码。无需重新绑定验证器。", "All old codes will stop working. Save the eight new codes when they appear. Your authenticator stays connected."],
    turnOff: ["关闭两步验证", "Disable 2FA"],
    turnOn: ["开启两步验证", "Enable 2FA"],
    devices: ["会话与设备", "Sessions & devices"],
    revokeAll: ["全部撤销", "Revoke all"],
    deviceInfo: ["撤销不认识的会话或受信任设备。", "Revoke sessions or trusted devices you don’t recognize."],
    rotation: ["保存后，其他会话和受信任设备将全部撤销。", "Saving ends all other sessions and revokes all trusted devices."],
    newPassword: ["新密码（留空则不修改）", "New password (leave blank to keep yours)"],
    confirmNew: ["确认新密码", "Confirm new password"],
    currentPassword: ["当前密码", "Current password"],
    save: ["保存修改", "Save changes"],
    updated: ["账户已更新", "Account updated"],
    enable: ["验证并开启", "Verify and enable"],
    bindShort: ["请用验证器应用扫描二维码或输入密钥。", "Scan the QR code or enter the key in your authenticator app."],
    disableQuestion: ["关闭两步验证？", "Disable two-factor authentication?"],
    disableInfo: ["此后只需密码即可登录，现有恢复码将失效。", "Only a password will be required. Existing recovery codes will stop working."],
    disable: ["确认关闭", "Disable 2FA"],
    disabledDone: ["两步验证已关闭", "Two-factor authentication disabled"],
    verifyIdentity: ["请先验证身份，再使用验证器应用绑定账户。", "Confirm your password to connect an authenticator app."],
    noDevices: ["没有活跃会话或受信任设备", "No active sessions or trusted devices"],
    trusted: ["受信任设备", "Trusted device"],
    session: ["登录会话", "Session"],
    current: [" · 当前", " · Current"],
    expiry: ["{0} · {1} 到期", "{0} · Expires {1}"],
    revoke: ["撤销", "Revoke"],
    revokeDevice: ["撤销受信任设备？", "Revoke trusted device?"],
    revokeSession: ["撤销登录会话？", "Revoke session?"],
    endCurrent: ["将退出当前登录。", "You will be signed out of this session."],
    revokeAllQuestion: ["撤销所有会话和设备？", "Revoke all sessions and devices?"],
    revokeAllInfo: ["包括当前会话在内的所有登录都将退出，所有设备需重新验证。", "All sessions, including this one, will be signed out. Every device must verify again."],
    loginPassword: ["登录密码", "Password"],
    secondStep: ["两步验证", "2FA"],
};
function initialLocale() {
    try {
        const saved = localStorage.getItem('language');
        if (saved === 'zh-CN' || saved === 'en')
            return saved;
    }
    catch { /* Storage may be blocked. */ }
    return /^zh(?:-|$)/i.test(navigator.language) ? 'zh-CN' : 'en';
}
let locale = initialLocale();
function t(key, ...values) {
    const text = messages[key][locale === 'zh-CN' ? 0 : 1];
    return text.replace(/\{(\d+)\}/g, (_, index) => {
        const value = values[Number(index)];
        return typeof value === 'function' ? value() : String(value);
    });
}
// Keep values on their own nodes: filenames, secrets and server errors are never translated.
const params = new WeakMap();
function translated(node, key, ...values) {
    node.dataset.i18n = key;
    if (values.length)
        params.set(node, values);
    node.textContent = t(key, ...values);
    return node;
}
const languages = $('#languages');
const languageOptions = languages.querySelectorAll('button');
function renderLocale() {
    document.documentElement.lang = locale;
    for (const option of languageOptions)
        option.ariaPressed = String(option.lang === locale);
    for (const node of document.querySelectorAll('[data-i18n], [data-label], [data-title], [data-placeholder], [data-alt]')) {
        const { i18n, label, title, placeholder, alt } = node.dataset;
        const values = params.get(node) ?? [];
        if (i18n)
            node.textContent = t(i18n, ...values);
        if (label)
            node.ariaLabel = t(label, ...values);
        if (title)
            node.title = t(title);
        if (placeholder)
            node.setAttribute('placeholder', t(placeholder));
        if (alt)
            node.setAttribute('alt', t(alt));
    }
}
renderLocale();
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
    const node = el('button', cls);
    if (text)
        node.append(translated(el('span'), text));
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
    return new Date(seconds * 1000).toLocaleString(locale, {
        dateStyle: 'long', timeStyle: time ? 'short' : undefined,
    });
}
function errorText(err) {
    return err instanceof Error ? err.message : t('error');
}
function retry(node, err, callback) {
    const message = el('div', 'placeholder', errorText(err));
    message.append(button('retry', callback, 'undo'));
    node.replaceChildren(message);
}
const notice = $('#notice');
let noticeTimer = 0;
function hideNotice() {
    clearTimeout(noticeTimer);
    notice.hidePopover?.();
    notice.textContent = '';
}
function toast(text) {
    notice.textContent = text;
    notice.showPopover?.();
    clearTimeout(noticeTimer);
    noticeTimer = window.setTimeout(hideNotice, 2400);
}
const theme = $('#theme');
function setTheme(dark) {
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    theme.replaceChildren(icon(dark ? 'sun' : 'moon'));
    theme.ariaLabel = theme.title = dark ? t('light') : t('dark');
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
async function api(path, body, signal) {
    const headers = new Headers({ 'Accept-Language': locale });
    const init = { cache: 'no-store', mode: 'same-origin', headers, signal };
    if (body) {
        init.method = 'POST';
        headers.set('Content-Type', 'application/json');
        if (!['login', 'setup', 'setup/totp'].includes(path))
            headers.set('X-CSRF-Token', session.csrf);
        init.body = JSON.stringify(body);
    }
    const response = await fetch('/api/' + path, init);
    if (!response.ok) {
        if (response.status === 401 && session?.authenticated && path !== 'session')
            checkSession();
        const data = await response.json().catch(() => null);
        throw new Error(data?.error || t('requestError', response.status));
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
const setup = $('#setup');
const recovery = $('#recovery');
const toggleTotp = $('#toggle-totp');
async function start() {
    try {
        session = await api('session');
    }
    catch (err) {
        // A preceding write may already have succeeded. Retry only the session read.
        for (const node of document.querySelectorAll('#nav, #account, #logout, main > section'))
            node.hidden = true;
        $('#loading').hidden = false;
        retry($('#loading'), err, start);
        return;
    }
    $('#loading').hidden = true;
    $('#version').textContent = session.version;
    $('#auth').hidden = session.authenticated;
    login.hidden = session.setupRequired || session.authenticated;
    setup.hidden = !session.setupRequired;
    for (const control of document.querySelectorAll('#nav, #account, #logout')) {
        control.hidden = !session.authenticated;
    }
    if (session.authenticated) {
        login.reset();
        $('#account').textContent = $('#username').textContent = session.user;
        translated($('#limit'), 'limit', size(session.maxBytes));
        translated($('#factor'), session.totp ? 'enabled' : 'disabled');
        $('#renew-codes').hidden = !session.totp;
        $('#codes-left').hidden = true;
        translated(toggleTotp, session.totp ? 'turnOff' : 'turnOn');
        toggleTotp.className = session.totp ? 'danger' : 'primary';
        navigate();
    }
    else {
        view = '';
        for (const node of document.querySelectorAll('#home, #library, #settings'))
            node.hidden = true;
        $('#otp').hidden = $('#trust').hidden = true;
        $('#otp input').required = false;
        translated($('button', login), 'signIn');
        document.title = (session.setupRequired ? t('setup') : t('signIn')) + ' · ImageFlow';
        if (!session.setupRequired && !matchMedia('(pointer: coarse)').matches)
            $('input', login).focus();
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
            translated(submit, 'verifyLogin');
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
// Account rules are measured in UTF-8 bytes, not UTF-16 code units.
function validateAccount(fields, editing = false) {
    const user = String(fields.get('user'));
    const password = String(fields.get(editing ? 'newPassword' : 'password'));
    const bytes = (value) => new TextEncoder().encode(value).length;
    if (!user || user.trim() !== user || bytes(user) > 64) {
        throw new Error(t('userRule'));
    }
    if ((!editing || password) && (bytes(password) < 12 || bytes(password) > 512)) {
        throw new Error(t('passwordRule'));
    }
    if (password !== fields.get('confirmPassword'))
        throw new Error(t('mismatch'));
    if (editing && !password && user === session.user)
        throw new Error(t('noChange'));
    return { user, password };
}
// Sensitive text stays in this tab until the user explicitly copies or saves it.
async function copyBlock(node, text) {
    try {
        await navigator.clipboard.writeText(text);
        toast(t('copied'));
    }
    catch {
        window.getSelection()?.selectAllChildren(node);
        toast(t('selected'));
    }
}
function enrollmentFields(data) {
    const wrapper = el('div', 'enrollment');
    const qr = el('img');
    qr.dataset.alt = 'qr';
    qr.alt = t('qr');
    qr.src = data.qr;
    const manual = el('div', 'command');
    const secret = el('code', 'secret', data.secret);
    const copyKey = button('', () => copyBlock(secret, data.secret), 'copy', 'quiet square');
    copyKey.dataset.label = copyKey.dataset.title = 'copyKey';
    copyKey.ariaLabel = copyKey.title = t('copyKey');
    manual.append(secret, copyKey);
    const label = input('code', '');
    label.prepend(translated(el('span'), 'otp'));
    const code = $('input', label);
    code.autocomplete = 'one-time-code';
    code.inputMode = 'numeric';
    code.pattern = '[0-9]{6}';
    code.maxLength = 6;
    code.placeholder = '000000';
    wrapper.append(qr, manual, label);
    return wrapper;
}
function showRecovery(codes) {
    const block = $('#recovery-codes');
    block.replaceChildren(...codes.map(code => el('code', '', code)));
    const text = codes.join('\n');
    $('#copy-recovery').onclick = () => copyBlock(block, text);
    $('#download-recovery').onclick = () => {
        const link = el('a');
        link.href = URL.createObjectURL(new Blob([text + '\n'], { type: 'text/plain;charset=utf-8' }));
        link.download = 'ImageFlow-recovery.txt';
        link.click();
        window.setTimeout(() => URL.revokeObjectURL(link.href), 1000);
    };
    recovery.showModal();
}
recovery.oncancel = event => event.preventDefault();
$('#recovery-done').onclick = () => {
    recovery.close();
    $('#recovery-codes').replaceChildren();
    $('#copy-recovery').onclick = $('#download-recovery').onclick = null;
    (view === 'settings' ? toggleTotp : $('#choose')).focus();
};
// The first step is local. Only the explicit skip or verify action creates an account.
let setupStage = 'credentials';
let enrollment = '';
const setupBusy = (value) => {
    for (const btn of setup.querySelectorAll('button'))
        btn.disabled = value;
};
function setupStep(step, data) {
    setupStage = step;
    fieldError(setup);
    const first = step === 'credentials';
    $('#credentials').hidden = !first;
    $('#setup-choice').hidden = step !== 'choice';
    $('#setup-verify').hidden = step !== 'verify';
    $('#setup-back').hidden = first;
    $('.steps [aria-current]').removeAttribute('aria-current');
    $(first ? '.steps li:first-child' : '.steps li:last-child').setAttribute('aria-current', 'step');
    $('#setup-enrollment').replaceChildren(...(data ? [enrollmentFields(data)] : []));
    enrollment = data?.enrollment ?? '';
    $(first ? '#credentials input' : step === 'choice' ? '#setup-choice h2' : '#setup-verify h2').focus();
}
$('#copy-command').onclick = () => {
    const command = $('.command code', setup);
    copyBlock(command, command.textContent);
};
$('#setup-back').onclick = () => setupStep(setupStage === 'verify' ? 'choice' : 'credentials');
$('#setup-enable').onclick = () => configure('enroll');
$('#setup-skip').onclick = () => configure('skip');
setup.onsubmit = event => {
    event.preventDefault();
    if (setupStage !== 'choice')
        configure(setupStage === 'verify' ? 'verify' : 'next');
};
async function configure(action) {
    if ($('#setup-next').disabled)
        return;
    setupBusy(true);
    fieldError(setup);
    try {
        const fields = new FormData(setup);
        const { user, password } = validateAccount(fields);
        const setupCode = String(fields.get('setupCode')).trim();
        if (!setupCode)
            throw new Error(t('requiredCode'));
        if (action === 'next')
            return setupStep('choice');
        if (action === 'enroll') {
            const data = await api('setup/totp', { setupCode, user });
            return setupStep('verify', data);
        }
        const result = await api('setup', { setupCode, user, password,
            ...(action === 'verify' ? { enrollment, code: fields.get('code') } : {}),
        });
        setup.reset();
        $('#setup-enrollment').replaceChildren();
        enrollment = '';
        history.replaceState(null, '', '/');
        if (result.recovery?.length)
            showRecovery(result.recovery);
        await start();
    }
    catch (err) {
        fieldError(setup, errorText(err));
    }
    finally {
        setupBusy(false);
    }
}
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
function displayValue(text) {
    const value = el('label', '', t('content'));
    const field = el('textarea');
    field.rows = text.includes('\n') ? 6 : 3;
    field.readOnly = true;
    field.spellcheck = false;
    field.value = text;
    value.append(field);
    ask({ title: t('copyManually'), action: t('copy'), fields: [value],
        message: t('copyInfo'),
        run: async () => {
            field.select();
            try {
                await navigator.clipboard.writeText(text);
            }
            catch {
                throw new Error(t('copyHelp'));
            }
            toast(t('copyDone'));
        },
    });
    field.select();
}
async function copy(text) {
    try {
        await navigator.clipboard.writeText(text);
        toast(t('copied'));
    }
    catch {
        displayValue(text);
    }
}
function linkText(image, markdown) {
    const url = new URL(image.url, session.publicURL || location.origin).href;
    if (!markdown)
        return url;
    const alt = image.name.replace(/[\r\n]/g, ' ').replace(/[\\[\]<>]/g, '\\$&');
    return `![${alt}](<${url}>)`;
}
function copyActions(image) {
    return [button('copyLink', () => copy(linkText(image, false)), 'chain'),
        button('markdown', () => copy(linkText(image, true)), 'code')];
}
$('#logout').onclick = () => {
    const forget = el('label', 'check');
    const check = el('input');
    check.type = 'checkbox';
    check.name = 'forget';
    forget.append(check, t('forget'));
    ask({
        title: t('signOutQuestion'), message: t('signOutInfo'), action: t('signOut'),
        fields: session.trusted ? [forget] : [],
        run: async (fields) => { await api('logout', { forget: fields.has('forget') }); location.replace('/'); },
    });
};
// Browser back/forward restores the selected page without retaining stale results.
let view = '';
let listing;
let searchTimer = 0;
function cancelListing() {
    clearTimeout(searchTimer);
    listing?.abort();
    listing = undefined;
}
const preview = $('#preview');
preview.onclick = event => {
    if (event.target === preview)
        return preview.close();
    const img = event.target;
    if (!(img instanceof HTMLImageElement) || !img.naturalWidth)
        return;
    // object-fit: contain leaves the letterbox inside the image's hit area.
    const { left, top, width, height } = img.getBoundingClientRect();
    const scale = Math.min(width / img.naturalWidth, height / img.naturalHeight);
    if (Math.abs(event.clientX - left - width / 2) > img.naturalWidth * scale / 2 ||
        Math.abs(event.clientY - top - height / 2) > img.naturalHeight * scale / 2)
        preview.close();
};
function navigate() {
    if (!session?.authenticated)
        return;
    hideNotice();
    preview.close();
    if (!submit.disabled)
        modal.close();
    cancelListing();
    setSelection();
    if (location.hash === '#security')
        history.replaceState(null, '', '#settings');
    const [path, page] = location.hash.slice(1).split('/');
    dateSheet.close();
    if (path !== view || !page)
        overview = undefined;
    view = ['gallery', 'trash', 'settings'].includes(path) ? path : 'home';
    const library = view === 'gallery' || view === 'trash';
    $('#home').hidden = view !== 'home';
    $('#library').hidden = !library;
    $('#settings').hidden = view !== 'settings';
    for (const link of document.querySelectorAll('nav a')) {
        if (link.hash === '#' + view) {
            link.setAttribute('aria-current', 'page');
            document.title = link.textContent + ' · ImageFlow';
        }
        else
            link.removeAttribute('aria-current');
    }
    if (library) {
        restoreFilters();
        void loadImages(/^\d{1,8}$/.test(page) ? Math.max(1, Number(page)) : 1);
    }
    if (view === 'settings')
        loadDevices();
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
const defaultFormat = $('#default-format');
function updateFormat() {
    $('#privacy').hidden = format() !== 'original';
    $('#quality-line').hidden = !['webp', 'jpeg'].includes(format());
    $('output').textContent = quality.value;
}
function applyDefault(value) {
    const formats = [...document.querySelectorAll('[name=format]')];
    const input = formats.find(item => item.value === value) ?? formats[0];
    input.checked = true;
    defaultFormat.value = input.value;
    updateFormat();
}
$('.segments').onchange = quality.oninput = updateFormat;
let savedFormat = null;
try {
    savedFormat = localStorage.getItem('defaultFormat');
}
catch { /* storage blocked */ }
applyDefault(savedFormat);
defaultFormat.onchange = () => {
    applyDefault(defaultFormat.value);
    try {
        localStorage.setItem('defaultFormat', defaultFormat.value);
        toast(t('formatSaved'));
    }
    catch {
        toast(t('formatTemporary'));
    }
};
if (/Mac|iPhone|iPad/.test(navigator.platform))
    $('#shortcut').textContent = '⌘ + V';
drop.onclick = event => { if (event.target !== picker)
    picker.click(); };
picker.onchange = () => {
    enqueue([...picker.files]);
    picker.value = '';
};
function canUpload() { return view === 'home' && !modal.open && !preview.open && !recovery.open; }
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
const completed = new WeakMap();
const batchCopy = $('#batch-copy');
function uploadResults() {
    // Completion order can differ from the order the user sees.
    return [...queue.children].flatMap(row => completed.get(row) ?? []);
}
function closeMenu(menu) {
    menu.open = false;
    $('summary', menu).focus({ preventScroll: true });
}
function copyUploads(markdown) {
    closeMenu(batchCopy);
    const lines = uploadResults().map(image => linkText(image, markdown));
    if (lines.length)
        void copy(lines.join('\n'));
}
$('#copy-links').onclick = () => copyUploads(false);
$('#copy-markdown').onclick = () => copyUploads(true);
batchCopy.ontoggle = () => {
    if (!batchCopy.open)
        return;
    hideNotice();
    const anchor = batchCopy.getBoundingClientRect();
    const room = innerHeight - anchor.bottom;
    const needed = $('.copy-options', batchCopy).offsetHeight + $('#nav').offsetHeight + 8;
    batchCopy.classList.toggle('above', room < needed && room < anchor.top);
};
for (const menu of [batchCopy, languages]) {
    menu.onkeydown = event => {
        if (!menu.open)
            return;
        if (event.key === 'Escape')
            closeMenu(menu);
        if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp')
            return;
        event.preventDefault();
        const buttons = [...menu.querySelectorAll('button')];
        const index = buttons.indexOf(document.activeElement);
        const next = event.key === 'ArrowDown' ? index + 1 : index <= 0 ? buttons.length - 1 : index - 1;
        buttons[next % buttons.length].focus();
    };
    for (const event of ['click', 'focusin']) {
        document.addEventListener(event, e => {
            if (menu.open && !menu.contains(e.target))
                menu.open = false;
        });
    }
}
function updateQueue() {
    const count = queue.childElementCount;
    $('#count').textContent = count ? String(count) : '';
    $('#uploads').hidden = !count;
    $('#clear').hidden = !queue.querySelector('.done');
    batchCopy.hidden = !!queue.querySelector('.row:not(.done)') || uploadResults().length < 2;
    if (batchCopy.hidden)
        batchCopy.open = false;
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
    if (!active && view === 'gallery')
        refreshLibrary();
}
class RetryableUploadError extends Error {
}
function send(file, type, q, bar, status) {
    return new Promise((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open('POST', '/api/upload');
        xhr.setRequestHeader('X-CSRF-Token', session.csrf);
        xhr.setRequestHeader('Accept-Language', locale);
        xhr.responseType = 'json';
        xhr.upload.onprogress = event => {
            if (!event.lengthComputable)
                return;
            bar.value = event.loaded / event.total;
            translated(status, bar.value === 1 ? 'processing' : 'progress', Math.floor(bar.value * 100));
        };
        xhr.onerror = xhr.onabort = () => reject(new RetryableUploadError(t('interrupted')));
        xhr.onload = () => {
            if (xhr.status === 200 && xhr.response?.url)
                resolve(xhr.response);
            else {
                if (xhr.status === 401)
                    checkSession();
                const message = xhr.response?.error || t('uploadFailed', xhr.status);
                const transient = xhr.status === 408 || xhr.status === 429 || xhr.status >= 500;
                reject(transient ? new RetryableUploadError(message) : new Error(message));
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
function showUpload(row, image) {
    const thumb = button('', () => {
        const items = uploadResults();
        openPreview(items, items.indexOf(image), false);
    }, '', 'thumb');
    thumb.dataset.label = 'preview';
    thumb.ariaLabel = t('preview', image.name);
    params.set(thumb, [image.name]);
    const img = el('img');
    img.alt = '';
    img.src = image.thumb;
    thumb.append(img);
    const actions = el('div', 'actions');
    actions.append(...copyActions(image));
    completed.set(row, image);
    row.prepend(thumb);
    row.append(actions);
}
function uploadRow(file, type, q) {
    const row = el('div', 'row');
    const details = el('div', 'details');
    const status = el('small');
    const bar = el('progress');
    bar.ariaLabel = file.name;
    details.append(el('strong', '', file.name), status);
    function schedule() {
        status.className = '';
        translated(status, 'queued', size(file.size));
        bar.value = 0;
        details.append(bar);
        row.replaceChildren(details);
        row.classList.remove('done');
        pending.push(upload);
    }
    async function upload() {
        try {
            if (file.size > session.maxBytes)
                throw new Error(t('tooLarge', size(session.maxBytes)));
            if (file.type && !file.type.startsWith('image/'))
                throw new Error(t('notImage'));
            translated(status, 'uploading');
            const image = await send(file, type, q, bar, status);
            translated(status, 'uploaded', metadata(image));
            showUpload(row, image);
        }
        catch (err) {
            status.className = 'error';
            delete status.dataset.i18n;
            status.textContent = errorText(err);
            if (err instanceof RetryableUploadError) {
                row.append(button('retry', () => { schedule(); updateQueue(); pump(); }, '', 'quiet'));
            }
        }
        finally {
            bar.remove();
            row.classList.add('done');
            updateQueue();
        }
    }
    schedule();
    return row;
}
function enqueue(files) {
    const type = format(), q = quality.value;
    const batch = document.createDocumentFragment();
    for (const file of files)
        batch.append(uploadRow(file, type, q));
    queue.prepend(batch);
    updateQueue();
    pump();
}
// Filters belong to the current tab, not the URL or browser storage.
const search = $('#search');
const month = $('#month');
const sort = $('#sort');
const filters = $('#filters');
const groups = $('#groups');
const pages = $('#pages');
const defaultFilters = { query: '', period: '', sort: 'newest', open: false };
const galleryFilters = { ...defaultFilters };
const trashFilters = { ...defaultFilters };
const currentFilters = () => view === 'trash' ? trashFilters : galleryFilters;
let currentPage = 1;
const selectImages = $('#select-images');
const selectPage = $('#select-page');
const selectionBar = $('#selection');
let pageImages = [];
let selected;
function setSelection(ids) {
    if (!ids && !selected)
        return;
    selected = ids;
    selectionBar.hidden = !ids;
    selectImages.ariaExpanded = String(!!ids);
    translated(selectImages, ids ? 'cancel' : 'select');
    groups.querySelectorAll('.tile').forEach((tile, i) => {
        tile.ariaPressed = ids ? String(ids.has(pageImages[i].id)) : null;
    });
    if (!ids)
        return;
    selectPage.checked = ids.size === pageImages.length;
    selectPage.indeterminate = ids.size > 0 && !selectPage.checked;
    translated($('#selection-count'), 'selectedCount', ids.size);
    $('#bulk-trash').hidden = view === 'trash';
    $('#bulk-restore').hidden = $('#bulk-purge').hidden = view !== 'trash';
    for (const action of selectionBar.querySelectorAll('button'))
        action.disabled = !ids.size;
}
selectImages.onclick = () => setSelection(selected ? undefined : new Set());
selectPage.onchange = () => setSelection(new Set(selectPage.checked ? pageImages.map(image => image.id) : []));
$('#library').addEventListener('keydown', event => {
    if (event.key === 'Escape' && selected) {
        event.preventDefault();
        setSelection();
        selectImages.focus();
    }
});
for (const action of ['trash', 'restore', 'purge']) {
    $(`#bulk-${action}`).onclick = () => changeImages(pageImages.filter(image => selected?.has(image.id)), action);
}
const datePanel = $('#date-panel');
const dateSheet = $('#date-sheet');
const dateOpen = $('#date-open');
const clearDate = $('#clear-date');
const calendarMonth = $('#calendar-month');
const calendarDays = $('#calendar-days');
const years = $('#years');
const narrowLibrary = matchMedia('(max-width: 880px)');
let overview;
dateOpen.onclick = () => {
    dateSheet.append(datePanel);
    dateSheet.showModal();
    dateSheet.scrollTop = 0;
};
dateSheet.onclose = () => $('#library-layout').prepend(datePanel);
narrowLibrary.onchange = () => dateSheet.close();
// Construct both local midnights independently: a day need not be 24 hours long.
function periodStart(key, next = false) {
    const parts = key.split('-').map(Number);
    if (next)
        parts[parts.length - 1]++;
    const [year, month = 1, day = 1] = parts;
    const start = new Date(0);
    start.setFullYear(year, month - 1, day);
    start.setHours(0, 0, 0, 0);
    return start;
}
function localDay(seconds) {
    const d = new Date(seconds * 1000);
    const pad = (n) => String(n).padStart(2, '0');
    return `${String(d.getFullYear()).padStart(4, '0')}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}
function periodLabel(key) {
    return periodStart(key).toLocaleDateString(locale, {
        year: 'numeric', month: key.length >= 7 ? 'long' : undefined, day: key.length === 10 ? 'numeric' : undefined,
    });
}
function selectPeriod(key) {
    currentFilters().period = key;
    month.value = key.length >= 7 ? key.slice(0, 7) : '';
    if (!key || key.length === 10)
        dateSheet.close();
    if (key.length === 4)
        setYearOpen(key, true);
    if (key.length === 7)
        dateSheet.scrollTop = datePanel.scrollTop = 0;
    if (!dateSheet.open)
        window.scrollTo(0, 0);
    filterImages();
}
$('#all-dates').onclick = clearDate.onclick = () => selectPeriod('');
function imageCount(count) {
    return count === 1 ? t('single') : t('count', count);
}
function dateButton(key, label, count) {
    const day = key.length === 10;
    const btn = button('', () => selectPeriod(key), '', day ? 'calendar-day' : 'date-row');
    btn.dataset.period = key;
    btn.textContent = label;
    if (!day)
        btn.append(el('span', 'date-count', String(count)));
    btn.ariaLabel = btn.title = `${periodLabel(key)} · ${imageCount(count)}`;
    return btn;
}
function setYearOpen(year, open) {
    const group = document.getElementById(`months-${year}`);
    if (!group)
        return;
    group.hidden = !open;
    $(`[aria-controls="${group.id}"]`, years).ariaExpanded = String(open);
}
function buildOverview(query, dates) {
    const counts = new Map();
    for (const [day, n] of Object.entries(dates)) {
        for (const key of ['', day.slice(0, 4), day.slice(0, 7), day])
            counts.set(key, (counts.get(key) ?? 0) + n);
    }
    const months = [...counts.keys()].filter(key => key.length === 7).sort().reverse();
    overview = { query, counts, months };
    $('#all-dates .date-count').textContent = String(counts.get('') ?? 0);
    years.replaceChildren();
    delete calendarMonth.dataset.period;
    let list;
    for (const key of months) {
        const year = key.slice(0, 4);
        if (!list || list.id !== `months-${year}`) {
            const row = el('div', 'year-row');
            const group = el('div', 'months');
            group.id = `months-${year}`;
            group.hidden = true;
            const toggle = button('', () => setYearOpen(year, !!group.hidden), 'next', 'square');
            toggle.ariaLabel = t('toggleYear', periodLabel(year));
            toggle.ariaExpanded = 'false';
            toggle.setAttribute('aria-controls', group.id);
            row.append(dateButton(year, periodLabel(year), counts.get(year)), toggle);
            years.append(row, group);
            list = group;
        }
        const label = periodStart(key).toLocaleDateString(locale, { month: locale === 'zh-CN' ? 'numeric' : 'long' });
        list.append(dateButton(key, label, counts.get(key)));
    }
}
function showMonth(key, months, counts) {
    calendarMonth.dataset.period = key;
    calendarMonth.textContent = periodLabel(key);
    calendarMonth.onclick = () => selectPeriod(key);
    const earlier = months.find(m => m < key);
    const later = months.filter(m => m > key).at(-1);
    for (const [selector, target] of [['#earlier', earlier], ['#later', later]]) {
        const control = $(selector);
        control.disabled = !target;
        control.onclick = target ? () => selectPeriod(target) : null;
    }
    setYearOpen(key.slice(0, 4), true);
    calendarDays.replaceChildren();
    const chinese = locale === 'zh-CN';
    for (const text of chinese ? '一二三四五六日' : 'SMTWTFS')
        calendarDays.append(el('span', 'weekday', text));
    const offset = (periodStart(key).getDay() + (chinese ? 6 : 0)) % 7;
    for (let i = 0; i < offset; i++)
        calendarDays.append(el('span'));
    const last = new Date(periodStart(key, true).getTime() - 1).getDate();
    for (let n = 1; n <= last; n++) {
        const day = `${key}-${String(n).padStart(2, '0')}`;
        const count = counts.get(day);
        calendarDays.append(count ? dateButton(day, String(n), count) : el('span', '', String(n)));
    }
}
function syncDates() {
    const { period } = currentFilters();
    clearDate.hidden = !period;
    if (period) {
        $('span', clearDate).textContent = periodLabel(period);
        clearDate.ariaLabel = clearDate.title = `${t('clearDate')} · ${periodLabel(period)}`;
    }
    dateOpen.hidden = datePanel.hidden = !overview?.months.length;
    if (!overview?.months.length)
        return;
    const { months, counts } = overview;
    const key = period.length >= 7 ? period.slice(0, 7) : months.find(m => m.startsWith(period)) ?? months[0];
    if (calendarMonth.dataset.period !== key)
        showMonth(key, months, counts);
    for (const btn of datePanel.querySelectorAll('[data-period]')) {
        btn.ariaPressed = String(btn.dataset.period === period);
    }
}
function restoreFilters() {
    const state = currentFilters();
    search.value = state.query;
    month.value = state.period.length >= 7 ? state.period.slice(0, 7) : '';
    sort.value = state.sort;
    filters.setAttribute('aria-expanded', String(state.open));
    $('#filter-options').hidden = !state.open;
}
filters.onclick = () => {
    const state = currentFilters();
    state.open = !state.open;
    restoreFilters();
};
function filterImages(debounce = false) {
    if (view !== 'gallery' && view !== 'trash')
        return;
    cancelListing();
    setSelection();
    selectImages.disabled = true;
    const state = currentFilters();
    state.query = search.value;
    state.sort = sort.value;
    currentPage = 1;
    if (location.hash !== `#${view}`)
        history.replaceState(null, '', `#${view}`);
    if (!debounce)
        return void loadImages(1, true);
    groups.inert = pages.inert = true;
    groups.ariaBusy = 'true';
    searchTimer = window.setTimeout(() => loadImages(1, true), 250);
}
search.oninput = event => {
    if (!(event instanceof InputEvent && event.isComposing))
        filterImages(!!search.value);
};
search.addEventListener('compositionend', () => filterImages(true));
search.onkeydown = event => {
    if (event.key === 'Enter' && !event.isComposing)
        filterImages();
};
month.onchange = () => {
    if (month.reportValidity())
        selectPeriod(month.value);
    else
        restoreFilters();
};
sort.onchange = () => filterImages();
function resetFilters() {
    sort.value = 'newest';
    selectPeriod('');
}
$('#reset-filters').onclick = resetFilters;
function clearSearch() {
    search.value = '';
    filterImages();
    search.focus();
}
function refreshLibrary() {
    overview = undefined;
    void loadImages(currentPage, true);
}
// Group each page in local time; a mutation can remove the last page.
async function loadImages(page, keepResults = false) {
    cancelListing();
    const trash = view === 'trash';
    listing = new AbortController();
    const { signal } = listing;
    currentPage = page;
    const query = search.value.trim();
    const bySize = sort.value === 'largest' || sort.value === 'smallest';
    const { period } = currentFilters();
    const filtered = !!period || sort.value !== 'newest';
    if (!keepResults || overview)
        syncDates();
    filters.classList.toggle('active', filtered);
    $('#reset-filters').hidden = !filtered;
    $('#library h1').textContent = trash ? t('trash') : t('gallery');
    if (!keepResults)
        $('#total').textContent = '';
    selectImages.disabled = selectionBar.inert = true;
    groups.inert = keepResults;
    groups.ariaBusy = 'true';
    pages.inert = false;
    pages.replaceChildren();
    if (!keepResults)
        groups.replaceChildren(el('div', 'placeholder', t('loading')));
    try {
        const params = new URLSearchParams({ trash: trash ? '1' : '0', page: String(page), sort: sort.value });
        if (period) {
            params.set('start', String(periodStart(period).getTime() / 1000));
            params.set('end', String(periodStart(period, true).getTime() / 1000));
        }
        if (overview?.query !== query)
            params.set('dates', Intl.DateTimeFormat().resolvedOptions().timeZone);
        const route = query ? 'images/search' : 'images';
        const result = await api(`${route}?${params}`, query ? { query } : undefined, signal);
        if (signal.aborted)
            return;
        if (result.dates) {
            buildOverview(query, result.dates);
            syncDates();
        }
        else if (overview && (overview.counts.get(period) ?? 0) !== result.total) {
            // Another tab may have changed the library since the last overview.
            return refreshLibrary();
        }
        const last = Math.max(1, Math.ceil(result.total / 60));
        if (page > last) {
            setSelection();
            history.replaceState(null, '', `#${view}/${last}`);
            return void loadImages(last);
        }
        pageImages = result.items;
        selectImages.disabled = !pageImages.length;
        $('#total').textContent = imageCount(result.total);
        groups.replaceChildren();
        groups.classList.toggle('captions', !!query || bySize);
        if (!result.total) {
            setSelection();
            const dateEmpty = period.length === 7 ? 'emptyMonth' : 'emptyPeriod';
            const empty = el('div', 'placeholder', t(query ? 'noMatches' : period ? dateEmpty : trash ? 'emptyTrash' : 'emptyGallery'));
            empty.prepend(icon(period ? 'calendar' : trash ? 'bin' : 'photos'));
            if (period && overview?.months.length)
                empty.append(button('clearDate', () => selectPeriod('')));
            else if (query)
                empty.append(button('clearSearch', clearSearch));
            else if (period)
                empty.append(button('resetFilters', resetFilters));
            else if (!trash)
                empty.append(button('uploadImages', () => go('#home'), 'upload', 'primary'));
            groups.append(empty);
            return;
        }
        let grid, lastDay;
        result.items.forEach((image, index) => {
            const day = query || bySize || period.length === 10 ? '' : localDay(image.created);
            if (lastDay !== day) {
                lastDay = day;
                grid = el('div', 'grid');
                if (day) {
                    const heading = el('h2', 'day', date(image.created));
                    const count = overview?.counts.get(day);
                    if (count && count > 1)
                        heading.append(el('span', '', ` ${imageCount(count)}`));
                    grid.append(heading);
                }
                groups.append(grid);
            }
            const tile = button('', () => {
                if (!selected)
                    return openPreview(result.items, index, trash);
                if (!selected.delete(image.id))
                    selected.add(image.id);
                setSelection(selected);
            }, '', 'tile');
            const img = el('img');
            img.alt = '';
            img.loading = 'lazy';
            img.src = image.thumb;
            const caption = el('span', '', image.name);
            if (bySize)
                caption.append(el('small', '', size(image.size)));
            tile.append(img, caption, icon('tick'));
            grid.append(tile);
        });
        if (selected) {
            // A background upload or a change in another tab can shift the page boundary.
            setSelection(new Set(pageImages.map(image => image.id).filter(id => selected.has(id))));
        }
        if (last > 1) {
            const prev = button('prev', () => go(`#${view}/${page - 1}`));
            const next = button('nextPage', () => go(`#${view}/${page + 1}`));
            prev.disabled = page === 1;
            next.disabled = page === last;
            pages.append(prev, `${page} / ${last}`, next);
        }
    }
    catch (err) {
        if (!signal.aborted) {
            setSelection();
            retry(groups, err, () => loadImages(page));
        }
    }
    finally {
        if (!signal.aborted) {
            selectionBar.inert = groups.inert = false;
            groups.ariaBusy = 'false';
        }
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
        img.src = `/api/preview/${image.id}`;
        $('#caption').textContent = image.name;
        $('small', preview).textContent = `${metadata(image)} · ${date(image.created, true)}`;
        const actions = $('.actions', preview);
        if (trash)
            actions.replaceChildren(button('restore', () => changeImages([image], 'restore'), 'undo'), button('purge', () => changeImages([image], 'purge'), 'bin', 'danger'));
        else
            actions.replaceChildren(...copyActions(image), button('move', () => changeImages([image], 'trash'), 'bin', 'danger'));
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
        if (preview.open)
            return;
        $('img', preview).removeAttribute('src');
        $('.actions', preview).replaceChildren();
        prev.onclick = next.onclick = preview.onkeydown = null;
    };
    render(index);
    preview.showModal();
}
function changeImages(images, command) {
    if (!images.length)
        return;
    const ids = images.map(image => image.id);
    const many = ids.length > 1;
    const { action, info, title, done } = {
        trash: { action: 'move', info: many ? 'trashManyInfo' : 'trashInfo', title: 'trashMany', done: 'trashed' },
        restore: { action: many ? 'restore' : 'restoreImage', info: many ? 'restoreManyInfo' : 'restoreInfo', title: 'restoreMany', done: 'restored' },
        purge: { action: 'purge', info: 'purgeInfo', title: 'purgeMany', done: 'purged' },
    }[command];
    ask({ title: many ? t(title, ids.length) : t('question', t(action)), action: t(action), danger: command !== 'restore',
        message: many ? t(info) : t('imageAction', images[0].name, t(info)),
        run: async () => {
            const { failed = [] } = await api(command, many ? { ids } : { id: ids[0] });
            preview.close();
            if (selected)
                setSelection(failed.length ? new Set(failed) : undefined);
            if (command === 'trash') {
                const moved = new Set(ids.filter(id => !failed.includes(id)));
                for (const row of queue.querySelectorAll('.done')) {
                    const image = completed.get(row);
                    if (image && moved.has(image.id))
                        row.remove();
                }
                updateQueue();
            }
            if (view === 'gallery' || view === 'trash')
                refreshLibrary();
            toast(failed.length ? t('batchFailed', failed.length, ids.length) : t(done));
        },
    });
}
// Security settings
function factorField() {
    const code = input('code', t('code'));
    const field = $('input', code);
    field.autocomplete = 'one-time-code';
    field.spellcheck = false;
    field.autocapitalize = 'none';
    return code;
}
$('#renew-codes').onclick = () => ask({
    title: t('renewQuestion'), message: t('renewInfo') + ' ' + t('rotation'), action: t('renewCodes'),
    fields: [input('password', t('currentPassword'), true), factorField()],
    run: async (fields) => {
        const result = await api('security/recovery', Object.fromEntries(fields));
        showRecovery(result.recovery);
        await start();
    },
});
$('#edit-account').onclick = () => {
    const user = input('user', t('user'));
    const username = $('input', user);
    username.value = session.user;
    username.autocomplete = 'username';
    username.autocapitalize = 'none';
    username.spellcheck = false;
    const passwordFields = [input('newPassword', t('newPassword'), true), input('confirmPassword', t('confirmNew'), true)];
    for (const label of passwordFields) {
        const field = $('input', label);
        field.required = false;
        field.autocomplete = 'new-password';
        field.placeholder = t('length');
    }
    ask({ title: t('edit'), message: t('rotation'), action: t('save'),
        fields: [user, input('password', t('currentPassword'), true), ...passwordFields, ...(session.totp ? [factorField()] : [])],
        run: async (fields) => {
            const { user, password: newPassword } = validateAccount(fields, true);
            await api('security/account', { user, password: fields.get('password'), newPassword, code: fields.get('code') ?? '' });
            await start();
            toast(t('updated'));
        },
    });
};
function enableTotp(data) {
    ask({ title: t('bind'), action: t('enable'), fields: [enrollmentFields(data)],
        message: t('bindShort') + ' ' + t('rotation'),
        run: async (fields) => {
            const result = await api('security/totp/enable', { enrollment: data.enrollment, code: fields.get('code') });
            showRecovery(result.recovery);
            await start();
        },
    });
}
toggleTotp.onclick = () => {
    const password = input('password', t('currentPassword'), true);
    if (session.totp) {
        ask({ title: t('disableQuestion'), message: t('disableInfo') + ' ' + t('rotation'),
            fields: [password, factorField()], action: t('disable'), danger: true,
            run: async (fields) => {
                await api('security/totp/disable', { password: fields.get('password'), code: String(fields.get('code')).trim() });
                await start();
                toast(t('disabledDone'));
            },
        });
    }
    else {
        ask({ title: t('turnOn'), message: t('verifyIdentity'), action: t('next'), fields: [password],
            run: async (fields) => {
                const data = await api('security/totp/start', { password: fields.get('password') });
                modal.addEventListener('close', () => enableTotp(data), { once: true });
            },
        });
    }
};
async function loadDevices() {
    const container = $('#devices');
    const loading = translated(el('div', 'placeholder'), 'loading');
    container.replaceChildren(loading);
    const left = $('#codes-left');
    left.hidden = true;
    try {
        const { items, recoveryRemaining } = await api('devices');
        if (!loading.isConnected)
            return;
        session.trusted = items.some(item => item.kind === 'device' && item.current);
        if (session.totp) {
            translated(left, 'codesLeft', recoveryRemaining);
            left.classList.toggle('low', recoveryRemaining <= 2);
            left.hidden = false;
        }
        container.replaceChildren(...(items.length ? items.map(deviceRow) : [translated(el('div', 'placeholder'), 'noDevices')]));
    }
    catch (err) {
        if (loading.isConnected)
            retry(container, err, loadDevices);
    }
}
function browserName(agent) {
    const browser = /Edg(?:A|iOS)?\//.test(agent) ? 'Edge' : /Firefox\/|FxiOS\//.test(agent) ? 'Firefox'
        : /Chrome\/|CriOS\//.test(agent) ? 'Chrome' : /Safari\//.test(agent) ? 'Safari' : '';
    const platform = ['iPhone', 'iPad', 'Android', 'Windows', 'Macintosh', 'Linux'].find(name => agent.includes(name));
    if (!browser || !platform)
        return agent;
    return `${browser} · ${platform === 'Macintosh' ? 'macOS' : platform}`;
}
function deviceRow(device) {
    const current = device.current && device.kind === 'session';
    const title = el('strong');
    title.append(translated(el('span'), device.kind === 'device' ? 'trusted' : 'session'));
    if (device.current)
        title.append(translated(el('span'), 'current'));
    const row = el('div', 'row');
    const mobile = /iPhone|iPad|Android/.test(device.agent);
    const glyph = el('span', 'row-icon');
    glyph.ariaHidden = 'true';
    glyph.append(icon(mobile ? 'phone' : 'laptop'));
    const info = el('div', 'details');
    info.append(title);
    const browser = browserName(device.agent);
    const abbreviated = browser !== device.agent;
    const detail = translated(el(abbreviated ? 'summary' : 'small'), 'expiry', browser, () => date(device.expires, true));
    if (!abbreviated)
        info.append(detail);
    else {
        const disclosure = el('details');
        disclosure.append(detail, el('small', '', device.agent));
        info.append(disclosure);
    }
    row.append(glyph, info, button('revoke', () => ask({
        title: t(device.kind === 'device' ? 'revokeDevice' : 'revokeSession'),
        message: current ? t('endCurrent') : device.agent, action: t('revoke'), danger: true,
        run: async () => {
            await api('revoke', { id: device.id });
            if (current)
                location.replace('/');
            else
                loadDevices();
        },
    }), '', 'danger'));
    return row;
}
$('#revoke-all').onclick = () => ask({
    title: t('revokeAllQuestion'), message: t('revokeAllInfo'),
    fields: [input('password', t('loginPassword'), true)], action: t('revokeAll'), danger: true,
    run: async (fields) => { await api('revoke-all', Object.fromEntries(fields)); location.replace('/'); },
});
// Switch in place, preserving credentials, enrollment, uploads and the current filter.
for (const option of languageOptions)
    option.onclick = () => {
        closeMenu(languages);
        if (option.lang === locale || (option.lang !== 'en' && option.lang !== 'zh-CN'))
            return;
        locale = option.lang;
        try {
            localStorage.setItem('language', locale);
        }
        catch { /* Session only. */ }
        renderLocale();
        setTheme(document.documentElement.dataset.theme === 'dark');
        fieldError(login);
        fieldError(setup);
        if (!session)
            return;
        const title = session.authenticated ? $('nav [aria-current]').textContent : t(session.setupRequired ? 'setup' : 'signIn');
        document.title = title + ' · ImageFlow';
        if (view === 'gallery' || view === 'trash')
            refreshLibrary();
    };
start();
