import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar } from '../../../_index/js/sidebar.js';

const titleEl = document.getElementById('tableDetailTitle');
const backLinkEl = document.getElementById('backLink');
const infoEl = document.getElementById('tableDetailInfo');

let currentAppToken = '';
let currentTableId = '';

document.addEventListener('DOMContentLoaded', async () => {
    if (!Auth.isAuthenticated()) {
        requireLogin(function() { location.reload(); }, { closable: false });
        return;
    }
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }

    const params = new URLSearchParams(window.location.search);
    currentAppToken = params.get('app_token') || '';
    currentTableId = params.get('table_id') || '';

    if (!currentAppToken || !currentTableId) {
        titleEl.textContent = '参数缺失';
        infoEl.textContent = 'URL中缺少 app_token 或 table_id 参数';
        return;
    }

    backLinkEl.href = `/static/feishu-bitable/bitable-detail/?app_token=${encodeURIComponent(currentAppToken)}`;
    titleEl.textContent = `数据表 ${currentTableId}`;
    infoEl.innerHTML = `
        <div>App Token: <code>${escapeHtml(currentAppToken)}</code></div>
        <div>Table ID: <code>${escapeHtml(currentTableId)}</code></div>
    `;

    await renderSidebar();
});
