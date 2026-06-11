import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar } from '../../../_index/js/sidebar.js';

const FEISHU_BITABLE_API_BASE = '/feishu_bitable';

const titleEl = document.getElementById('tableDetailTitle');
const backLinkEl = document.getElementById('backLink');
const tableContainerEl = document.getElementById('tableContainer');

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
        tableContainerEl.innerHTML = '<div class="table-detail-empty">URL中缺少 app_token 或 table_id 参数</div>';
        return;
    }

    backLinkEl.href = `/static/feishu-bitable/bitable-detail/?app_token=${encodeURIComponent(currentAppToken)}`;
    titleEl.textContent = '加载中...';

    await renderSidebar();
    await loadFields();
});

// 加载字段列表
async function loadFields() {
    tableContainerEl.innerHTML = '<div class="table-detail-loading">加载字段中...</div>';

    try {
        const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', {
            action: 'listFields',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
            },
            query: { page_size: 100 },
        });

        const items = result.data && Array.isArray(result.data.items) ? result.data.items : [];
        // 更新标题为数据表名称
        titleEl.textContent = `数据表 ${currentTableId}`;
        renderTableHeader(items);
    } catch (error) {
        console.error('加载字段列表失败:', error);
        titleEl.textContent = '加载失败';
        tableContainerEl.innerHTML = `<div class="table-detail-empty">加载字段失败: ${escapeHtml(error.message || '未知错误')}</div>`;
    }
}

// 渲染表头
function renderTableHeader(fields) {
    if (!fields || fields.length === 0) {
        tableContainerEl.innerHTML = '<div class="table-detail-empty">暂无字段</div>';
        return;
    }

    let headerHtml = '<tr><th class="table-row-index">#</th>';
    for (const field of fields) {
        const fieldName = escapeHtml(field.field_name || '');
        const fieldType = escapeHtml(field.type || '');
        headerHtml += `<th title="${fieldName} (${fieldType})">${fieldName}</th>`;
    }
    headerHtml += '</tr>';

    tableContainerEl.innerHTML = `
        <div class="table-detail-table-wrapper">
            <table class="table-detail-table">
                <thead>${headerHtml}</thead>
                <tbody>
                    <tr>
                        <td class="table-row-index">1</td>
                        ${fields.map(() => '<td class="table-cell-empty">-</td>').join('')}
                    </tr>
                </tbody>
            </table>
        </div>
        <div class="table-detail-field-count">共 ${fields.length} 个字段</div>
    `;
}
