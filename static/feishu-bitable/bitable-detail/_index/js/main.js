import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar } from '../../../_index/js/sidebar.js';

const FEISHU_BITABLE_CONFIG_API_BASE = '/feishu_bitable_config';
const FEISHU_BITABLE_API_BASE = '/feishu_bitable';

const titleEl = document.getElementById('detailTitle');
const infoBodyEl = document.getElementById('detailInfoBody');
const tableBodyEl = document.getElementById('detailTableBody');
const tableCountBadge = document.getElementById('tableCountBadge');

let currentAppToken = '';
let currentBitableConfig = null;

document.addEventListener('DOMContentLoaded', async () => {
    if (!Auth.isAuthenticated()) {
        requireLogin(function() { location.reload(); }, { closable: false });
        return;
    }
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }

    currentAppToken = new URLSearchParams(window.location.search).get('app_token') || '';
    if (!currentAppToken) {
        renderError('缺少参数', 'URL中未找到 app_token 参数，请从管理页进入。');
        return;
    }

    await renderSidebar();
    loadDetail();
});

// 局部loading骨架
function showCardLoading(el) {
    el.innerHTML = `
        <div class="detail-card-loading">
            <div class="detail-card-loading-line"></div>
            <div class="detail-card-loading-line short"></div>
            <div class="detail-card-loading-line"></div>
            <div class="detail-card-loading-line short"></div>
        </div>
    `;
}

async function loadDetail() {
    // 两块区域各自loading
    showCardLoading(infoBodyEl);
    showCardLoading(tableBodyEl);
    tableCountBadge.textContent = '-';

    // 加载多维表格信息
    try {
        const configResult = await Auth.fetchApi(FEISHU_BITABLE_CONFIG_API_BASE, 'list', {
            page: 1,
            page_size: 100,
            status: 1,
        });
        const list = configResult.data && Array.isArray(configResult.data.list) ? configResult.data.list : [];
        currentBitableConfig = list.find(item => item.app_token === currentAppToken);

        if (!currentBitableConfig) {
            infoBodyEl.innerHTML = `
                <div class="detail-empty">
                    <div class="detail-empty-title">未找到表格</div>
                    <div class="detail-empty-desc">本地配置中未找到该表格，请返回管理页检查。</div>
                </div>
            `;
            return;
        }

        titleEl.textContent = currentBitableConfig.alias || currentBitableConfig.app_token;
        renderBitableInfo();
    } catch (error) {
        console.error('加载表格信息失败:', error);
        infoBodyEl.innerHTML = `
            <div class="detail-empty">
                <div class="detail-empty-title">加载失败</div>
                <div class="detail-empty-desc">${escapeHtml(error.message || '获取表格信息失败')}</div>
            </div>
        `;
    }

    // 加载数据表列表（独立于表格信息）
    await loadRemoteTables();
}

function renderBitableInfo() {
    if (!currentBitableConfig) return;

    infoBodyEl.innerHTML = `
        <div class="detail-info-item">
            <span class="detail-info-label">别名</span>
            <span class="detail-info-value">${escapeHtml(currentBitableConfig.alias || '-')}</span>
        </div>
        <div class="detail-info-item">
            <span class="detail-info-label">App Token</span>
            <span class="detail-info-value detail-info-mono">${escapeHtml(currentBitableConfig.app_token)}</span>
        </div>
        <div class="detail-info-item">
            <span class="detail-info-label">创建时间</span>
            <span class="detail-info-value">${escapeHtml(currentBitableConfig.created_at || '-')}</span>
        </div>
        <div class="detail-info-item">
            <span class="detail-info-label">更新时间</span>
            <span class="detail-info-value">${escapeHtml(currentBitableConfig.updated_at || '-')}</span>
        </div>
    `;
}

async function loadRemoteTables() {
    try {
        const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'listTables', {
            app_token: currentAppToken,
            page_size: 100,
        });

        const items = result.data && Array.isArray(result.data.items) ? result.data.items : [];
        const total = result.data && result.data.total !== undefined ? result.data.total : items.length;

        tableCountBadge.textContent = `${total} 个数据表`;
        renderTableList(items);
    } catch (error) {
        console.error('加载远程数据表失败:', error);
        tableCountBadge.textContent = '-';
        tableBodyEl.innerHTML = `
            <div class="detail-empty">
                <div class="detail-empty-title">获取数据表失败</div>
                <div class="detail-empty-desc">${escapeHtml(error.message || '请检查飞书授权状态和 App Token 是否正确')}</div>
            </div>
        `;
    }
}

function renderTableList(items) {
    if (!items || items.length === 0) {
        tableBodyEl.innerHTML = `
            <div class="detail-empty">
                <div class="detail-empty-title">暂无数据表</div>
                <div class="detail-empty-desc">该多维表格下尚未创建任何数据表</div>
            </div>
        `;
        return;
    }

    tableBodyEl.innerHTML = `
        <div class="detail-table-list">
            ${items.map((item, index) => `
                <div class="detail-table-item" onclick="window.location.href='/static/feishu-bitable/table-detail/?app_token=${encodeURIComponent(currentAppToken)}&table_id=${encodeURIComponent(item.table_id)}'">
                    <div class="detail-table-index">${index + 1}</div>
                    <div class="detail-table-info">
                        <div class="detail-table-name">${escapeHtml(item.name || '未命名数据表')}</div>
                        <div class="detail-table-id">Table ID: ${escapeHtml(item.table_id || '-')}</div>
                    </div>
                    <div class="detail-table-revision">v${item.revision || 0}</div>
                    <div class="detail-table-arrow">→</div>
                </div>
            `).join('')}
        </div>
    `;
}
