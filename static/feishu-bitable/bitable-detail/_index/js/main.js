import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar, refreshSidebar } from '../../../_index/js/sidebar.js';
import { fetchBitableList, fetchBitableMetadata, fetchRemoteTables } from '../../../_index/js/feishu-api.js';

const FEISHU_BITABLE_CONFIG_API_BASE = '/feishu_bitable_config';

const titleEl = document.getElementById('detailTitle');
const metaBodyEl = document.getElementById('detailMetaBody');
const tableBodyEl = document.getElementById('detailTableBody');
const tableCountBadge = document.getElementById('tableCountBadge');
const deleteBitableBtn = document.getElementById('deleteBitableBtn');

let currentAppToken = '';
let currentBitableConfig = null;
let currentBitableMeta = null;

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
    await loadDetail();
});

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

function buildErrorHtml(title, desc) {
    return `
        <div class="detail-empty">
            <div class="detail-empty-title">${escapeHtml(title)}</div>
            <div class="detail-empty-desc">${escapeHtml(desc)}</div>
        </div>
    `;
}

function getCurrentDisplayName() {
    return currentBitableConfig?.alias || currentBitableMeta?.name || currentAppToken;
}

function updateDetailTitle() {
    titleEl.textContent = getCurrentDisplayName() || '多维表格详情';
}

function renderError(title, desc) {
    titleEl.textContent = title;
    metaBodyEl.innerHTML = buildErrorHtml(title, desc);
    tableBodyEl.innerHTML = buildErrorHtml('无法获取数据表列表', desc);
    tableCountBadge.textContent = '-';
    if (deleteBitableBtn) {
        deleteBitableBtn.disabled = true;
    }
}

async function loadDetail() {
    showCardLoading(metaBodyEl);
    showCardLoading(tableBodyEl);
    tableCountBadge.textContent = '-';

    const hasConfig = await loadBitableInfo();
    if (!hasConfig) {
        metaBodyEl.innerHTML = buildErrorHtml('未找到元数据', '本地配置中未找到该表格。');
        tableBodyEl.innerHTML = buildErrorHtml('无法获取数据表列表', '本地配置中未找到该表格。');
        tableCountBadge.textContent = '-';
        if (deleteBitableBtn) {
            deleteBitableBtn.disabled = true;
        }
        return;
    }

    await Promise.all([
        loadBitableMeta(),
        loadRemoteTables(),
    ]);
}

async function loadBitableInfo() {
    try {
        const list = await fetchBitableList({ status: 1 });
        currentBitableConfig = list.find(item => item.app_token === currentAppToken) || null;
        if (!currentBitableConfig) {
            titleEl.textContent = currentAppToken;
            metaBodyEl.innerHTML = buildErrorHtml('未找到表格', '本地配置中未找到该表格，请返回管理页检查。');
            return false;
        }
        updateDetailTitle();
        return true;
    } catch (error) {
        console.error('加载表格信息失败:', error);
        titleEl.textContent = currentAppToken;
        metaBodyEl.innerHTML = buildErrorHtml('加载失败', error.message || '获取表格信息失败');
        return false;
    }
}

async function loadBitableMeta() {
    try {
        currentBitableMeta = await fetchBitableMetadata(currentAppToken);
        updateDetailTitle();
        renderBitableMeta();
    } catch (error) {
        console.error('加载多维表格元数据失败:', error);
        metaBodyEl.innerHTML = buildErrorHtml('获取元数据失败', error.message || '请检查飞书授权状态和 App Token 是否正确');
    }
}

function renderBitableMeta() {
    const meta = currentBitableMeta || {};
    const aliasValue = currentBitableConfig?.alias || '';
    const metaItems = [
        ['名称', meta.name || '-'],
        ['别名', renderAliasEditor(aliasValue)],
        ['唯一标识 app_token', meta.app_token || currentAppToken || '-'],
        ['版本号', meta.revision ?? '-'],
        ['时区', meta.time_zone || '-'],
        ['公式字段类型', formatFormulaType(meta.formula_type)],
        ['是否开启高级权限', formatIsAdvanced(meta.is_advanced)],
        ['高级权限版本', formatAdvanceVersion(meta.advance_version)],
    ];

    metaBodyEl.innerHTML = metaItems.map(([label, value]) => {
        if (label === '别名') {
            return `
                <div class="detail-info-item">
                    <span class="detail-info-label">${escapeHtml(label)}</span>
                    <span class="detail-info-value detail-info-value-editable">${value}</span>
                </div>
            `;
        }
        return `
            <div class="detail-info-item">
                <span class="detail-info-label">${escapeHtml(label)}</span>
                <span class="detail-info-value ${shouldUseMono(label) ? 'detail-info-mono' : ''}">${escapeHtml(String(value))}</span>
            </div>
        `;
    }).join('');
}

async function loadRemoteTables() {
    try {
        const items = await fetchRemoteTables(currentAppToken);
        tableCountBadge.textContent = `${items.length} 个数据表`;
        renderTableList(items);
    } catch (error) {
        console.error('加载远程数据表失败:', error);
        tableCountBadge.textContent = '-';
        tableBodyEl.innerHTML = buildErrorHtml('获取数据表失败', error.message || '请检查飞书授权状态和 App Token 是否正确');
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

function renderAliasEditor(aliasValue) {
    return `
        <span class="detail-alias-editor">
            <input type="text" class="detail-alias-input" id="detailAliasInput" placeholder="请输入别名" value="${escapeHtml(aliasValue)}">
            <button type="button" class="detail-alias-save-btn" id="detailAliasSaveBtn" onclick="window.saveBitableAlias()">✅</button>
        </span>
    `;
}

function formatBoolean(value) {
    if (value === true) {
        return '是';
    }
    if (value === false) {
        return '否';
    }
    return '-';
}

function formatIsAdvanced(value) {
    if (value === true) {
        return 'true：开启了高级权限';
    }
    if (value === false) {
        return 'false：关闭了高级权限';
    }
    return '-';
}

function formatFormulaType(value) {
    if (value === 1) {
        return '1：不支持指定公式字段类型';
    }
    if (value === 2) {
        return '2：支持指定公式字段类型';
    }
    return value === null || value === undefined || value === '' ? '-' : String(value);
}

function formatAdvanceVersion(value) {
    if (value === 'v1') {
        return 'v1：v1版本';
    }
    if (value === 'v2') {
        return 'v2：v2版本';
    }
    return value ? String(value) : '-';
}

function shouldUseMono(label) {
    return /token|id|time_zone|advance_version/i.test(label);
}

async function saveBitableAlias() {
    if (!currentBitableConfig || !currentBitableConfig.id) {
        showToast('未找到当前表格配置', 'error');
        return;
    }

    const aliasInput = document.getElementById('detailAliasInput');
    const saveBtn = document.getElementById('detailAliasSaveBtn');
    const nextAlias = aliasInput ? aliasInput.value.trim() : '';

    if (saveBtn) {
        saveBtn.disabled = true;
    }

    try {
        await Auth.fetchApi(FEISHU_BITABLE_CONFIG_API_BASE, 'update', {
            id: currentBitableConfig.id,
            app_token: currentBitableConfig.app_token,
            alias: nextAlias,
            status: currentBitableConfig.status,
        });
        currentBitableConfig.alias = nextAlias;
        updateDetailTitle();
        renderBitableMeta();
        await refreshSidebar();
        showToast('别名已更新', 'success');
    } catch (error) {
        console.error('更新别名失败:', error);
        showToast('更新失败: ' + (error.message || '未知错误'), 'error');
    } finally {
        if (saveBtn) {
            saveBtn.disabled = false;
        }
    }
}

async function deleteCurrentBitable() {
    if (!currentBitableConfig || !currentBitableConfig.id) {
        showToast('未找到当前表格配置', 'error');
        return;
    }
    if (!window.confirm(`确定删除「${getCurrentDisplayName()}」吗？`)) {
        return;
    }

    if (deleteBitableBtn) {
        deleteBitableBtn.disabled = true;
        deleteBitableBtn.textContent = '删除中...';
    }

    try {
        await Auth.fetchApi(FEISHU_BITABLE_CONFIG_API_BASE, 'delete', {
            id: currentBitableConfig.id,
        });
        await refreshSidebar();
        showToast('表格已删除', 'success');
        window.location.href = '/static/feishu-bitable/';
    } catch (error) {
        console.error('删除表格失败:', error);
        showToast('删除失败: ' + (error.message || '未知错误'), 'error');
        if (deleteBitableBtn) {
            deleteBitableBtn.disabled = false;
            deleteBitableBtn.textContent = '删除当前表格';
        }
    }
}

window.saveBitableAlias = saveBitableAlias;
window.deleteCurrentBitable = deleteCurrentBitable;
