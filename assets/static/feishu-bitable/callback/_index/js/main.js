import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';

const API_BASE = '/feishu_config';
const FEISHU_AUTH_MESSAGE_TYPE = 'feishu_auth_result';
const MANAGE_PAGE_URL = '/static/feishu-bitable/';
const MANAGE_STEP3_URL = `${MANAGE_PAGE_URL}?step=3`;

const iconEl = document.getElementById('callbackIcon');
const titleEl = document.getElementById('callbackTitle');
const descEl = document.getElementById('callbackDesc');
const backBtnEl = document.getElementById('backToManageBtn');

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.isAuthenticated()) {
        requireLogin(function() { location.reload(); }, { closable: false });
        return;
    }
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }
    handleCallback();
});

async function handleCallback() {
    const code = new URLSearchParams(window.location.search).get('code');
    if (!code) {
        finishCallback({
            success: false,
            title: '缺少授权参数',
            message: '当前页面未获取到 code 参数，请重新从飞书管理页发起授权。',
        });
        return;
    }

    showLoading();
    try {
        const result = await Auth.fetchApi(API_BASE, 'callback', {
            code,
            redirect_uri: getRedirectURI(),
        });
        finishCallback({
            success: true,
            title: '飞书授权成功',
            message: result.message || '授权成功，正在返回飞书管理页第三步。',
        });
    } catch (error) {
        console.error('飞书授权处理失败:', error);
        finishCallback({
            success: false,
            title: '授权失败',
            message: error.message || '飞书授权处理失败，请返回管理页重试。',
        });
    } finally {
        hideLoading();
    }
}

// 飞书回调地址 redirect_uri==========================================
function getRedirectURI() {
    return `${window.location.origin}/static/feishu-bitable/callback`;
}

function finishCallback({ success, title, message }) {
    if (success) {
        renderSuccess(message);
    } else {
        renderError(title, message);
    }
    notifyOpener({ success, title, message });
    closeCurrentWindow();
}

function notifyOpener({ success, title, message }) {
    if (!window.opener) {
        return;
    }
    try {
        window.opener.postMessage({
            type: FEISHU_AUTH_MESSAGE_TYPE,
            success,
            title,
            message,
        }, window.location.origin);
        window.opener.focus();
    } catch (error) {
        console.error('通知管理页失败:', error);
    }
}

function closeCurrentWindow() {
    setTimeout(() => {
        window.close();
    }, 800);
}

function renderSuccess(message) {
    iconEl.textContent = '✓';
    iconEl.className = 'callback-icon success';
    titleEl.textContent = '飞书授权成功';
    descEl.textContent = message;
    backBtnEl.style.display = 'none';
    showToast('授权成功', 'success');
}

function renderError(title, message) {
    iconEl.textContent = '✕';
    iconEl.className = 'callback-icon error';
    titleEl.textContent = title;
    descEl.textContent = message;
    backBtnEl.style.display = '';
    backBtnEl.textContent = '返回第三步';
    backBtnEl.href = MANAGE_STEP3_URL;
    showToast(message, 'error');
}
