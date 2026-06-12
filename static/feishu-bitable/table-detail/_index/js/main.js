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
let fieldList = [];
let records = [];
let isLoadingRecords = false;

// 懒加载状态
let nextPageToken = '';
const pageSize = 50;
let totalRecords = 0;
let hasMore = false;

// 排序状态
let currentSortField = '';
let currentSortOrder = '';

// 字段可见性（localStorage持久化）
let hiddenFields = new Set();

// 筛选条件（localStorage持久化）
let filterConditions = [];

// 选中状态
let selectedRecordIds = new Set();

// 编辑状态
let editingRecordId = null;
let editingRecordFields = null;

// 当前打开的浮层类型：'fieldConfig' | 'filter' | null
let activePopoverType = null;

// localStorage key
function getFieldVisibilityKey() {
    return `field_visibility_${currentAppToken}_${currentTableId}`;
}
function getFilterConditionsKey() {
    return `filter_conditions_${currentAppToken}_${currentTableId}`;
}

// 从localStorage加载持久化数据
function loadPersistedState() {
    try {
        const hidden = localStorage.getItem(getFieldVisibilityKey());
        hiddenFields = hidden ? new Set(JSON.parse(hidden)) : new Set();
    } catch { hiddenFields = new Set(); }
    try {
        const filters = localStorage.getItem(getFilterConditionsKey());
        filterConditions = filters ? JSON.parse(filters) : [];
    } catch { filterConditions = []; }
}

// 保存字段可见性到localStorage
function persistFieldVisibility() {
    localStorage.setItem(getFieldVisibilityKey(), JSON.stringify([...hiddenFields]));
}

// 保存筛选条件到localStorage
function persistFilterConditions() {
    localStorage.setItem(getFilterConditionsKey(), JSON.stringify(filterConditions));
}

// 从条件数组中提取有效条件（排序后便于对比）
function getValidConditions(conditions) {
    if (!Array.isArray(conditions)) return [];
    return conditions.filter(c => {
        if (!c.field_name || !c.operator) return false;
        // 为空/不为空：只需字段+运算符
        if (c.operator === 'isEmpty' || c.operator === 'isNotEmpty') return true;
        // 其他运算符：还需要value
        return !!c.value;
    }).map(c => {
        const item = { field_name: c.field_name, operator: c.operator };
        if (c.operator !== 'isEmpty' && c.operator !== 'isNotEmpty') {
            item.value = c.value;
        }
        return item;
    }).sort((a, b) => a.field_name.localeCompare(b.field_name));
}

// 有效条件的JSON key，用于对比
function getValidConditionsKey(conditions) {
    return JSON.stringify(getValidConditions(conditions));
}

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

    // 弹窗点击背景关闭
    document.addEventListener('click', (e) => {
        if (e.target.classList.contains('cell-modal')) {
            closeCellModal();
        }
        if (e.target.classList.contains('edit-modal')) {
            closeEditModal();
        }
        if (e.target.classList.contains('create-modal')) {
            closeCreateModal();
        }
        // 点击浮层外部关闭
        if (activePopoverType && !e.target.closest('.toolbar-popover-wrapper')) {
            closePopover();
        }
    });

    // 抽屉拖拽调宽初始化
    initDrawerResize('editDrawerResize', 'editModal');
    initDrawerResize('createDrawerResize', 'createModal');

    await renderSidebar();
    loadPersistedState();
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

        fieldList = result.data && Array.isArray(result.data.items) ? result.data.items : [];
        // 过滤掉field_name为空的字段
        fieldList = fieldList.filter(f => f.field_name);
        // 最前面加record_id字段，作为统一数据源
        fieldList.unshift({ field_name: 'record_id', type: 'text', _virtual: true });
        titleEl.textContent = `数据表 ${currentTableId}`;
        await loadRecords();
    } catch (error) {
        console.error('加载字段列表失败:', error);
        titleEl.textContent = '加载失败';
        tableContainerEl.innerHTML = `<div class="table-detail-empty">加载字段失败: ${escapeHtml(error.message || '未知错误')}</div>`;
    }
}

// 获取字段列表，includeVirtual=true时包含虚拟字段（如record_id）
function getFields(includeVirtual = false) {
    return includeVirtual ? fieldList : fieldList.filter(f => !f._virtual);
}

// 获取可见字段列表（排除隐藏的）
function getVisibleFields() {
    return getFields(true).filter(f => !hiddenFields.has(f.field_name));
}

// 加载记录数据（isAppend=true时追加行，否则重新渲染）
async function loadRecords(isAppend = false) {
    if (isLoadingRecords) return;
    isLoadingRecords = true;

    const visibleFields = getVisibleFields();

    // 追加加载时显示加载提示
    if (isAppend) {
        const tbody = document.querySelector('.data-table tbody');
        if (tbody) {
            const loadingRow = document.createElement('tr');
            loadingRow.id = 'lazyLoadRow';
            loadingRow.innerHTML = `<td colspan="${visibleFields.length + 2}" style="text-align:center;color:#999;padding:12px;">加载中...</td>`;
            tbody.appendChild(loadingRow);
        }
    }

    try {
        const reqBody = {
            action: 'searchRecords',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
            },
            query: { page_size: pageSize },
        };

        // 分页token
        if (isAppend && nextPageToken) {
            reqBody.query.page_token = nextPageToken;
        }

        // 构建body（排序+筛选）
        const bodyObj = {};

        // 排序
        if (currentSortField && currentSortOrder) {
            bodyObj.sort = [{
                field_name: currentSortField,
                desc: currentSortOrder === 'DESC',
            }];
        }

        // 筛选
        const validConditions = getValidConditions(filterConditions);
        if (validConditions.length > 0) {
            bodyObj.filter = {
                conjunction: 'and',
                conditions: validConditions.map(c => {
                    const cond = { field_name: c.field_name, operator: c.operator };
                    if (c.operator !== 'isEmpty' && c.operator !== 'isNotEmpty') {
                        cond.value = [c.value || ''];
                    } else {
                        cond.value = [];
                    }
                    return cond;
                }),
            };
        }

        if (Object.keys(bodyObj).length > 0) {
            reqBody.body = bodyObj;
        }

        const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', reqBody);

        const items = result.data && Array.isArray(result.data.items) ? result.data.items : [];
        totalRecords = result.data && result.data.total !== undefined ? result.data.total : 0;
        nextPageToken = result.data && result.data.page_token || '';
        hasMore = result.data && result.data.has_more || false;

        if (isAppend) {
            appendRows(items);
        } else {
            records = items || [];
            renderTable();
        }
    } catch (error) {
        console.error('加载记录失败:', error);
        if (!isAppend) {
            tableContainerEl.innerHTML = `<div class="table-detail-empty">加载记录失败: ${escapeHtml(error.message || '未知错误')}</div>`;
        }
    } finally {
        // 移除加载提示行
        const loadingRow = document.getElementById('lazyLoadRow');
        if (loadingRow) loadingRow.remove();
        isLoadingRecords = false;
        updateStatusBar();
        // 加载完成后检查是否需要继续加载
        const scrollContainer = document.querySelector('.table-scroll-container');
        checkAutoLoad(scrollContainer);
    }
}

// 渲染表格
function renderTable() {
    if (!getFields(true) || getFields(true).length === 0) {
        tableContainerEl.innerHTML = '<div class="table-detail-empty">暂无字段</div>';
        return;
    }

    const visibleFields = getVisibleFields();

    // 工具栏
    const toolbarHtml = `
        <div class="table-toolbar">
            <div class="table-toolbar-left">
                <div class="toolbar-popover-wrapper">
                    <button class="btn-toolbar" id="btnAddRecord" onclick="window._tableDetail.openCreateModal()">+ 添加记录</button>
                </div>
                <div class="toolbar-popover-wrapper" id="fieldConfigWrapper">
                    <button class="btn-toolbar" id="btnFieldConfig" onclick="window._tableDetail.toggleFieldConfig(event)">☰ 字段配置</button>
                    <div class="toolbar-popover" id="fieldConfigPopover" style="display:none;"></div>
                </div>
                <div class="toolbar-popover-wrapper" id="filterWrapper">
                    <button class="btn-toolbar ${getValidConditions(filterConditions).length > 0 ? 'has-filter' : ''}" id="btnFilter" onclick="window._tableDetail.toggleFilterPanel(event)">⏳ 筛选${getValidConditions(filterConditions).length > 0 ? ` (${getValidConditions(filterConditions).length})` : ''}</button>
                    <div class="toolbar-popover toolbar-popover-wide" id="filterPopover" style="display:none;"></div>
                </div>
            </div>
            <div class="table-toolbar-right">
                <button class="btn-sm btn-batch-delete ${selectedRecordIds.size > 0 ? 'visible' : ''}" id="batchDeleteBtn" onclick="window._tableDetail.batchDelete()">
                    删除选中 (${selectedRecordIds.size})
                </button>
                <button class="btn-sm btn-refresh" onclick="window._tableDetail.refreshData()">刷新</button>
            </div>
        </div>
    `;

    // 表头
    const colWidths = getColWidths();
    let headerHtml = '<tr>';
    headerHtml += '<th class="checkbox-col"><input type="checkbox" id="selectAllCheckbox" onchange="window._tableDetail.toggleSelectAll(this)"></th>';
    for (const field of visibleFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const fieldType = escapeHtml(field.type || '');
        const isAsc = currentSortField === field.field_name && currentSortOrder === 'ASC';
        const isDesc = currentSortField === field.field_name && currentSortOrder === 'DESC';
        const colKey = field._virtual ? '_virtual_record_id' : field.field_name;
        const widthStyle = colWidths[colKey] ? ` style="width:${colWidths[colKey]}px"` : '';
        if (field._virtual) {
            headerHtml += `<th class="col-record-id"${widthStyle} data-col-key="${colKey}"><span class="col-resize-handle"></span>${fieldName}</th>`;
        } else {
            headerHtml += `<th class="sortable-header" title="${fieldName} (${fieldType})"${widthStyle} data-col-key="${colKey}">
                <span class="column-name">${fieldName}</span>
                <span class="sort-buttons">
                    <span class="sort-btn ${isAsc ? 'active' : ''}" onclick="window._tableDetail.sortBy('${fieldName}', 'ASC')">▲</span>
                    <span class="sort-btn ${isDesc ? 'active' : ''}" onclick="window._tableDetail.sortBy('${fieldName}', 'DESC')">▼</span>
                </span>
                <span class="col-resize-handle"></span>
            </th>`;
        }
    }
    headerHtml += '<th class="action-col">操作</th>';
    headerHtml += '</tr>';

    // 表体
    let bodyHtml = '';
    if (!records || records.length === 0) {
        const colSpan = visibleFields.length + 2;
        bodyHtml = `<tr><td colspan="${colSpan}" style="text-align:center;color:#999;">暂无数据</td></tr>`;
    } else {
        records.forEach((record) => {
            bodyHtml += buildRowHtml(record, visibleFields, colWidths);
        });
    }

    tableContainerEl.innerHTML = `
        ${toolbarHtml}
        <div class="table-scroll-container">
            <table class="data-table">
                <thead>${headerHtml}</thead>
                <tbody>${bodyHtml}</tbody>
            </table>
            <div class="table-end-tip" id="tableEndTip" style="display:${hasMore ? 'none' : 'block'}">没有更多了</div>
        </div>
    `;

    // 渲染字段配置浮层内容
    renderFieldConfigContent();
    // 渲染筛选浮层内容
    renderFilterContent();

    // 重新打开之前活跃的浮层
    if (activePopoverType) {
        const popoverId = activePopoverType === 'fieldConfig' ? 'fieldConfigPopover' : 'filterPopover';
        const popover = document.getElementById(popoverId);
        if (popover) {
            popover.style.display = 'block';
            // 阻止浮层内部点击冒泡到document，防止浮层被关闭
            popover.addEventListener('click', e => e.stopPropagation());
        }
    }

    // 绑定滚动监听
    setupScrollListener();
    // 初始化列宽拖拽
    initColResize();
}

// 构建单行HTML
function buildRowHtml(record, visibleFields, colWidths) {
    if (!visibleFields) visibleFields = getVisibleFields();
    if (!colWidths) colWidths = {};
    const recordId = escapeHtml(record.record_id || '');
    const isChecked = selectedRecordIds.has(record.record_id || '');
    let html = `<tr data-record-id="${recordId}">`;
    html += `<td class="checkbox-col"><input type="checkbox" class="row-checkbox" data-record-id="${recordId}" ${isChecked ? 'checked' : ''} onchange="window._tableDetail.toggleRowSelection(this)"></td>`;
    for (const field of visibleFields) {
        const fieldName = field.field_name || '';
        const colKey = field._virtual ? '_virtual_record_id' : fieldName;
        const dataSource = field._virtual ? record : record.fields;
        const cellValue = getCellValue(dataSource, fieldName, field.type);
        const widthStyle = colWidths[colKey] ? ` style="width:${colWidths[colKey]}px"` : '';
        if (fieldName === 'record_id') {
            html += `<td class="col-record-id" title="${recordId}"${widthStyle}>${recordId}</td>`;
        } else {
            html += `<td${widthStyle} onclick="window._tableDetail.showCellModal('${escapeHtml(record.record_id || '')}', '${escapeHtml(fieldName)}')">${renderCellValue(cellValue, field.type)}</td>`;
        }
    }
    html += `<td class="action-col">
        <button class="btn-edit-row" onclick="window._tableDetail.editRow('${recordId}')" title="编辑">✏️</button>
        <button class="btn-delete-row" onclick="window._tableDetail.deleteRow('${recordId}')" title="删除">🗑</button>
    </td>`;
    html += '</tr>';
    return html;
}

// 追加行（懒加载）
function appendRows(newRecords) {
    if (!newRecords || newRecords.length === 0) return;
    records = records.concat(newRecords);
    const visibleFields = getVisibleFields();

    const tbody = document.querySelector('.data-table tbody');
    if (!tbody) return;

    // 移除"暂无数据"行
    const emptyRow = tbody.querySelector('td[colspan]');
    if (emptyRow) emptyRow.parentElement.remove();

    newRecords.forEach((record) => {
        tbody.insertAdjacentHTML('beforeend', buildRowHtml(record, visibleFields, getColWidths()));
    });
}

// 获取懒加载触发阈值
function getLazyLoadThreshold() {
    const rows = document.querySelectorAll('.data-table tbody tr');
    if (rows.length < 2) return 1000;
    const sampleRows = Array.from(rows).slice(-5);
    const totalHeight = sampleRows.reduce((sum, row) => sum + row.offsetHeight, 0);
    const avgHeight = totalHeight / sampleRows.length;
    return avgHeight * 80;
}

// 滚动监听
function setupScrollListener() {
    const scrollContainer = document.querySelector('.table-scroll-container');
    if (!scrollContainer) return;

    scrollContainer.addEventListener('scroll', () => {
        if (!hasMore || isLoadingRecords) return;
        const { scrollTop, scrollHeight, clientHeight } = scrollContainer;
        const threshold = getLazyLoadThreshold();
        if (scrollHeight - scrollTop - clientHeight < threshold) {
            loadRecords(true);
        }
    });

    checkAutoLoad(scrollContainer);
}

// 检查是否需要自动加载
function checkAutoLoad(scrollContainer) {
    if (!scrollContainer || !hasMore || isLoadingRecords) return;
    requestAnimationFrame(() => {
        if (!hasMore || isLoadingRecords) return;
        const { scrollHeight, scrollTop, clientHeight } = scrollContainer;
        const threshold = getLazyLoadThreshold();
        if (scrollHeight - scrollTop - clientHeight < threshold) {
            loadRecords(true);
        }
    });
}

// 更新底部状态栏
function updateStatusBar() {
    const bar = document.getElementById('statusBar');
    if (!bar) return;
    bar.textContent = `共 ${totalRecords} 条记录，已加载 ${records.length} 条${hasMore ? '，滚动加载更多' : ''}`;

    const endTip = document.getElementById('tableEndTip');
    if (endTip) {
        endTip.style.display = hasMore ? 'none' : 'block';
    }
}

// 从记录中获取指定字段的值
function getCellValue(fields, fieldName, fieldType) {
    if (!fieldName) return '';
    if (fieldName === 'record_id') {
        return fields && fields.record_id ? fields.record_id : '';
    }
    if (!fields) return '';
    const value = fields[fieldName];
    if (value === null || value === undefined) return '';
    return value;
}

// 渲染单元格值
function renderCellValue(value, fieldType) {
    if (value === '' || value === null || value === undefined) {
        return '';
    }

    if (typeof value === 'string') {
        const text = value.length > 100 ? value.substring(0, 100) + '...' : value;
        return escapeHtml(text);
    }

    if (Array.isArray(value)) {
        if (value.length === 0) return '';
        if (typeof value[0] === 'string') {
            return value.map(v => `<span class="cell-tag">${escapeHtml(v)}</span>`).join('');
        }
        if (value[0] && value[0].name) {
            return value.map(v => `<span class="cell-tag">${escapeHtml(v.name || '')}</span>`).join('');
        }
        return value.map(v => `<span class="cell-tag">${escapeHtml(typeof v === 'object' ? JSON.stringify(v) : String(v))}</span>`).join('');
    }

    if (typeof value === 'object') {
        if (value.link && value.text) {
            return `<a href="${escapeHtml(value.link)}" target="_blank" class="cell-link">${escapeHtml(value.text)}</a>`;
        }
        if (value.file_token || (value.url && value.name)) {
            return `<span class="cell-file">${escapeHtml(value.name || '附件')}</span>`;
        }
        const str = JSON.stringify(value);
        return escapeHtml(str.length > 100 ? str.substring(0, 100) + '...' : str);
    }

    return escapeHtml(String(value));
}

// 排序
function sortBy(fieldName, direction) {
    if (currentSortField === fieldName && currentSortOrder === direction) {
        currentSortField = '';
        currentSortOrder = '';
    } else {
        currentSortField = fieldName;
        currentSortOrder = direction;
    }
    nextPageToken = '';
    selectedRecordIds.clear();
    loadRecords();
}

// ===== 浮层管理 =====

function closePopover() {
    if (activePopoverType) {
        const el = document.getElementById(activePopoverType === 'fieldConfig' ? 'fieldConfigPopover' : 'filterPopover');
        if (el) el.style.display = 'none';
        activePopoverType = null;
    }
}

// 字段配置浮层
function toggleFieldConfig(event) {
    event.stopPropagation();
    if (activePopoverType === 'fieldConfig') {
        closePopover();
        return;
    }
    closePopover();
    activePopoverType = 'fieldConfig';
    const popover = document.getElementById('fieldConfigPopover');
    if (popover) {
        popover.style.display = 'block';
        popover.addEventListener('click', e => e.stopPropagation());
    }
}

function renderFieldConfigContent() {
    const popover = document.getElementById('fieldConfigPopover');
    if (!popover) return;

    const realFields = getFields();
    let html = '<div class="field-config-list">';
    for (const field of realFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const isHidden = hiddenFields.has(field.field_name);
        html += `
            <div class="field-config-item" onclick="window._tableDetail.toggleFieldVisibility('${fieldName}')">
                <span class="field-config-name">${fieldName}</span>
                <span class="field-config-eye ${isHidden ? 'eye-closed' : 'eye-open'}">${isHidden ? '🙈' : '👁'}</span>
            </div>
        `;
    }
    html += '</div>';
    popover.innerHTML = html;
}

function toggleFieldVisibility(fieldName) {
    if (hiddenFields.has(fieldName)) {
        hiddenFields.delete(fieldName);
    } else {
        hiddenFields.add(fieldName);
    }
    persistFieldVisibility();
    renderFieldConfigContent();
    renderTable();
}

// 筛选浮层
function toggleFilterPanel(event) {
    event.stopPropagation();
    if (activePopoverType === 'filter') {
        closePopover();
        return;
    }
    closePopover();
    activePopoverType = 'filter';
    const popover = document.getElementById('filterPopover');
    if (popover) {
        popover.style.display = 'block';
        popover.addEventListener('click', e => e.stopPropagation());
    }
}

function renderFilterContent() {
    const popover = document.getElementById('filterPopover');
    if (!popover) return;

    const realFields = getFields();
    const operatorOptions = [
        { value: 'is', label: '等于' },
        { value: 'isNot', label: '不等于' },
        { value: 'contains', label: '包含' },
        { value: 'doesNotContain', label: '不包含' },
        { value: 'isEmpty', label: '为空' },
        { value: 'isNotEmpty', label: '不为空' },
    ];

    let html = '<div class="filter-panel">';
    html += `<button class="btn-add-condition" onclick="window._tableDetail.addFilterCondition()">+ 添加条件</button>`;
    if (filterConditions.length > 0) {
        filterConditions.forEach((cond, idx) => {
            const needsValue = cond.operator !== 'isEmpty' && cond.operator !== 'isNotEmpty';
            html += `
                <div class="filter-condition-row">
                    <select class="filter-cond-field" data-idx="${idx}" onchange="window._tableDetail.onFilterFieldChange(${idx}, this.value)">
                        <option value="">选择字段</option>
                        ${realFields.map(f => `<option value="${escapeHtml(f.field_name)}" ${cond.field_name === f.field_name ? 'selected' : ''}>${escapeHtml(f.field_name)}</option>`).join('')}
                    </select>
                    <select class="filter-cond-op" data-idx="${idx}" onchange="window._tableDetail.onFilterOperatorChange(${idx}, this.value)">
                        ${operatorOptions.map(op => `<option value="${op.value}" ${cond.operator === op.value ? 'selected' : ''}>${op.label}</option>`).join('')}
                    </select>
                    ${needsValue ? `<input class="filter-cond-value" data-idx="${idx}" placeholder="值" value="${escapeHtml(cond.value || '')}" onblur="window._tableDetail.onFilterValueBlur(${idx}, this.value)" />` : ''}
                    <button class="filter-cond-remove" onclick="window._tableDetail.removeFilterCondition(${idx})">×</button>
                </div>
            `;
        });
    }
    html += '</div>';
    popover.innerHTML = html;
}

function addFilterCondition() {
    filterConditions.push({ field_name: '', operator: '', value: '' });
    persistFilterConditions();
    renderFilterContent();
}

function removeFilterCondition(idx) {
    filterConditions.splice(idx, 1);
    // 对比localStorage中的有效条件，不同才触发筛选
    const oldKey = getValidConditionsKey(JSON.parse(localStorage.getItem(getFilterConditionsKey()) || '[]'));
    persistFilterConditions();
    const newKey = getValidConditionsKey(filterConditions);
    if (oldKey !== newKey) {
        applyFilter();
    } else {
        renderFilterContent();
    }
}

function onFilterFieldChange(idx, value) {
    filterConditions[idx].field_name = value;
    // 对比localStorage中的有效条件，不同才触发筛选
    const oldKey = getValidConditionsKey(JSON.parse(localStorage.getItem(getFilterConditionsKey()) || '[]'));
    persistFilterConditions();
    const newKey = getValidConditionsKey(filterConditions);
    if (oldKey !== newKey) {
        applyFilter();
    }
    renderFilterContent();
}

function onFilterOperatorChange(idx, value) {
    filterConditions[idx].operator = value;
    // 为空/不为空时清空value
    if (value === 'isEmpty' || value === 'isNotEmpty') {
        filterConditions[idx].value = '';
    }
    // 对比localStorage中的有效条件，不同才触发筛选
    const oldKey = getValidConditionsKey(JSON.parse(localStorage.getItem(getFilterConditionsKey()) || '[]'));
    persistFilterConditions();
    const newKey = getValidConditionsKey(filterConditions);
    if (oldKey !== newKey) {
        applyFilter();
    }
    renderFilterContent();
}

function onFilterValueBlur(idx, value) {
    filterConditions[idx].value = value;
    // 对比localStorage中的有效条件，不同才触发筛选
    const oldKey = getValidConditionsKey(JSON.parse(localStorage.getItem(getFilterConditionsKey()) || '[]'));
    persistFilterConditions();
    const newKey = getValidConditionsKey(filterConditions);
    if (oldKey !== newKey) {
        applyFilter();
    }
}

function applyFilter() {
    nextPageToken = '';
    selectedRecordIds.clear();
    // 更新筛选按钮状态
    const btn = document.getElementById('btnFilter');
    if (btn) {
        const validCount = getValidConditions(filterConditions).length;
        btn.className = `btn-toolbar ${validCount > 0 ? 'has-filter' : ''}`;
        btn.innerHTML = `⏳ 筛选${validCount > 0 ? ` (${validCount})` : ''}`;
    }
    loadRecords();
}

// ===== 添加记录 =====

// 通用表单生成：textarea + DOM API设值，创建和编辑共用
// includeVirtual: 是否包含虚拟字段（如record_id），包含时虚拟字段只读展示在最上方
function buildRecordForm(containerEl, fieldValues, includeVirtual = false) {
    const virtualFields = includeVirtual ? getFields(true).filter(f => f._virtual) : [];
    const realFields = getFields();

    let formHtml = '';
    // 虚拟字段只读展示
    for (const field of virtualFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const rawValue = fieldValues[field.field_name] || '';
        formHtml += `
            <div class="form-group">
                <label class="form-label">${fieldName}</label>
                <div class="form-readonly">${escapeHtml(String(rawValue))}</div>
            </div>
        `;
    }
    // 真实字段可编辑
    for (const field of realFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const fieldType = escapeHtml(field.type || '');
        formHtml += `
            <div class="form-group">
                <label class="form-label">${fieldName} <span style="color:#999;font-weight:normal;">(${fieldType})</span></label>
                <textarea class="form-input" data-field-name="${fieldName}" rows="1"></textarea>
            </div>
        `;
    }
    containerEl.innerHTML = formHtml;

    // 用DOM API设值，避免HTML属性转义问题
    const textareas = containerEl.querySelectorAll('.form-input');
    textareas.forEach(ta => {
        const fn = ta.getAttribute('data-field-name');
        const rawValue = fieldValues[fn] !== undefined && fieldValues[fn] !== null ? fieldValues[fn] : '';
        ta.value = typeof rawValue === 'object' ? JSON.stringify(rawValue, null, 2) : String(rawValue);
        // 等浏览器完成布局后再撑高
        requestAnimationFrame(() => autoResizeTextarea(ta));
        ta.addEventListener('input', () => autoResizeTextarea(ta));
    });
}

// textarea自动撑高
function autoResizeTextarea(el) {
    el.style.height = 'auto';
    el.style.height = el.scrollHeight + 'px';
}

// 抽屉宽度sessionStorage存取
const DRAWER_WIDTH_KEY = 'drawerWidth';
function getDrawerWidth() {
    const v = sessionStorage.getItem(DRAWER_WIDTH_KEY);
    return v ? parseInt(v, 10) : null;
}
function setDrawerWidth(w) {
    sessionStorage.setItem(DRAWER_WIDTH_KEY, String(w));
}

// 抽屉拖拽调宽
function initDrawerResize(handleId, modalId) {
    const handle = document.getElementById(handleId);
    if (!handle) return;
    const content = handle.closest('.edit-modal-content');

    handle.addEventListener('mousedown', (e) => {
        e.preventDefault();
        handle.classList.add('active');
        // 拖拽时禁用transition避免卡顿
        content.style.transition = 'none';
        const startX = e.clientX;
        const startWidth = content.offsetWidth;

        const onMouseMove = (ev) => {
            const diff = startX - ev.clientX;
            const newWidth = Math.max(320, Math.min(window.innerWidth * 0.9, startWidth + diff));
            content.style.width = newWidth + 'px';
        };

        const onMouseUp = () => {
            handle.classList.remove('active');
            content.style.transition = '';
            setDrawerWidth(content.offsetWidth);
            document.removeEventListener('mousemove', onMouseMove);
            document.removeEventListener('mouseup', onMouseUp);
        };

        document.addEventListener('mousemove', onMouseMove);
        document.addEventListener('mouseup', onMouseUp);
    });
}

// 应用持久化的抽屉宽度
function applyDrawerWidth(contentEl) {
    const w = getDrawerWidth();
    if (w) contentEl.style.width = w + 'px';
}

// 列宽sessionStorage存取（按tableId隔离）
function getColWidthsKey() {
    return `colWidths_${currentTableId}`;
}
function getColWidths() {
    try {
        const v = sessionStorage.getItem(getColWidthsKey());
        return v ? JSON.parse(v) : {};
    } catch { return {}; }
}
function setColWidths(widths) {
    sessionStorage.setItem(getColWidthsKey(), JSON.stringify(widths));
}

// 列宽拖拽
function initColResize() {
    const table = document.querySelector('.data-table');
    if (!table) return;
    const scrollContainer = table.closest('.table-scroll-container');

    table.addEventListener('mousedown', (e) => {
        const handle = e.target.closest('.col-resize-handle');
        if (!handle) return;
        e.preventDefault();
        const th = handle.closest('th');
        if (!th) return;

        handle.classList.add('active');
        const colKey = th.getAttribute('data-col-key');
        const startX = e.clientX;
        const startWidth = th.offsetWidth;

        // 创建贯穿整表的指示线
        let resizeLine = scrollContainer.querySelector('.col-resize-line');
        if (!resizeLine) {
            resizeLine = document.createElement('div');
            resizeLine.className = 'col-resize-line';
            scrollContainer.appendChild(resizeLine);
        }
        const thRect = th.getBoundingClientRect();
        const containerRect = scrollContainer.getBoundingClientRect();
        resizeLine.style.left = (thRect.right - containerRect.left + scrollContainer.scrollLeft) + 'px';
        resizeLine.style.display = 'block';

        const onMouseMove = (ev) => {
            const diff = ev.clientX - startX;
            const newWidth = Math.max(60, startWidth + diff);
            // 更新指示线位置
            resizeLine.style.left = (thRect.right - containerRect.left + scrollContainer.scrollLeft + diff) + 'px';
            // 同步更新整列宽度
            const colIndex = Array.from(th.parentNode.children).indexOf(th);
            const cells = table.querySelectorAll(`tr > :nth-child(${colIndex + 1})`);
            cells.forEach(cell => { cell.style.width = newWidth + 'px'; });
        };

        const onMouseUp = () => {
            handle.classList.remove('active');
            resizeLine.style.display = 'none';
            // 持久化
            const widths = getColWidths();
            widths[colKey] = th.offsetWidth;
            setColWidths(widths);
            document.removeEventListener('mousemove', onMouseMove);
            document.removeEventListener('mouseup', onMouseUp);
        };

        document.addEventListener('mousemove', onMouseMove);
        document.addEventListener('mouseup', onMouseUp);
    });
}

function openCreateModal() {
    buildRecordForm(document.getElementById('createModalBody'), {});
    const modal = document.getElementById('createModal');
    const content = modal.querySelector('.edit-modal-content');
    // 清除关闭时残留的inline transform，让CSS class接管动画
    content.style.transform = '';
    // 应用持久化的抽屉宽度
    applyDrawerWidth(content);
    modal.classList.add('show');
}

async function saveCreate() {
    const fields = {};
    const inputs = document.querySelectorAll('#createModalBody .form-input');
    inputs.forEach(input => {
        const fieldName = input.getAttribute('data-field-name');
        const value = input.value;
        if (value === '') return;
        try {
            fields[fieldName] = JSON.parse(value);
        } catch {
            fields[fieldName] = value;
        }
    });

    showLoading();
    try {
        const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', {
            action: 'createRecord',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
            },
            body: fields,
        });
        showToast('创建成功', 'success');
        // 接口返回新记录，push到records
        if (result.data && result.data.record) {
            records.push(result.data.record);
            totalRecords++;
        }
        closeCreateModal();
        renderTable();
    } catch (error) {
        console.error('创建失败:', error);
        showToast('创建失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function closeCreateModal() {
    const modal = document.getElementById('createModal');
    const content = modal.querySelector('.edit-modal-content');
    // 先触发滑出动画
    content.style.transform = 'translateX(100%)';
    content.addEventListener('transitionend', function handler() {
        content.removeEventListener('transitionend', handler);
        modal.classList.remove('show');
        content.style.transform = '';
    }, { once: true });
}

// ===== 选中管理 =====

function toggleSelectAll(checkbox) {
    const isChecked = checkbox.checked;
    const rowCheckboxes = document.querySelectorAll('.row-checkbox');
    rowCheckboxes.forEach(cb => {
        cb.checked = isChecked;
        const recordId = cb.getAttribute('data-record-id');
        if (isChecked) {
            selectedRecordIds.add(recordId);
        } else {
            selectedRecordIds.delete(recordId);
        }
    });
    updateBatchDeleteBtn();
}

function toggleRowSelection(checkbox) {
    const recordId = checkbox.getAttribute('data-record-id');
    if (checkbox.checked) {
        selectedRecordIds.add(recordId);
    } else {
        selectedRecordIds.delete(recordId);
    }
    updateSelectAllCheckbox();
    updateBatchDeleteBtn();
}

function updateSelectAllCheckbox() {
    const rowCheckboxes = document.querySelectorAll('.row-checkbox');
    const selectAllCheckbox = document.getElementById('selectAllCheckbox');
    if (rowCheckboxes.length === 0) {
        if (selectAllCheckbox) selectAllCheckbox.checked = false;
        return;
    }
    let allChecked = true;
    rowCheckboxes.forEach(cb => {
        if (!cb.checked) allChecked = false;
    });
    if (selectAllCheckbox) {
        selectAllCheckbox.checked = allChecked;
    }
}

function updateBatchDeleteBtn() {
    const btn = document.getElementById('batchDeleteBtn');
    if (!btn) return;
    if (selectedRecordIds.size > 0) {
        btn.classList.add('visible');
        btn.textContent = `删除选中 (${selectedRecordIds.size})`;
    } else {
        btn.classList.remove('visible');
    }
}

// ===== 删除 =====

async function deleteRow(recordId) {
    if (!confirm(`确定要删除记录 ${recordId} 吗？此操作不可恢复！`)) {
        return;
    }

    showLoading();
    try {
        await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', {
            action: 'deleteRecord',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
                record_id: recordId,
            },
        });
        showToast('删除成功', 'success');
        selectedRecordIds.delete(recordId);
        records = records.filter(r => r.record_id !== recordId);
        totalRecords--;
        renderTable();
    } catch (error) {
        console.error('删除失败:', error);
        showToast('删除失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

async function batchDelete() {
    if (selectedRecordIds.size === 0) {
        showToast('请先选择要删除的记录', { type: 'warning', closable: true });
        return;
    }

    if (!confirm(`确定要删除选中的 ${selectedRecordIds.size} 条记录吗？此操作不可恢复！`)) {
        return;
    }

    showLoading();
    try {
        await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', {
            action: 'batchDeleteRecords',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
            },
            body: {
                records: Array.from(selectedRecordIds),
            },
        });
        showToast(`成功删除 ${selectedRecordIds.size} 条记录`, 'success');
        const deleteCount = selectedRecordIds.size;
        records = records.filter(r => !selectedRecordIds.has(r.record_id));
        totalRecords -= deleteCount;
        selectedRecordIds.clear();
        renderTable();
    } catch (error) {
        console.error('批量删除失败:', error);
        showToast('批量删除失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

// ===== 编辑 =====

async function editRow(recordId) {
    const record = records.find(r => r.record_id === recordId);
    if (!record) return;

    editingRecordId = recordId;
    editingRecordFields = {};

    // 构建字段值映射
    const fieldValues = { record_id: recordId };
    for (const field of getFields()) {
        const fieldName = field.field_name || '';
        const fieldType = field.type || '';
        const cellValue = getCellValue(record.fields, fieldName, fieldType);
        fieldValues[fieldName] = cellValue === '' || cellValue === null || cellValue === undefined
            ? ''
            : cellValue;
        editingRecordFields[fieldName] = fieldType;
    }

    buildRecordForm(document.getElementById('editModalBody'), fieldValues, true);
    document.getElementById('editModalTitle').textContent = `编辑记录 ${recordId}`;
    const modal = document.getElementById('editModal');
    const content = modal.querySelector('.edit-modal-content');
    // 清除关闭时残留的inline transform，让CSS class接管动画
    content.style.transform = '';
    // 应用持久化的抽屉宽度
    applyDrawerWidth(content);
    modal.classList.add('show');
}

async function saveEdit() {
    if (!editingRecordId) return;

    const fields = {};
    const inputs = document.querySelectorAll('#editModalBody .form-input');
    inputs.forEach(input => {
        const fieldName = input.getAttribute('data-field-name');
        const value = input.value;
        try {
            fields[fieldName] = JSON.parse(value);
        } catch {
            fields[fieldName] = value;
        }
    });

    showLoading();
    try {
        await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', {
            action: 'updateRecord',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
                record_id: editingRecordId,
            },
            body: fields,
        });
        showToast('更新成功', 'success');
        const idx = records.findIndex(r => r.record_id === editingRecordId);
        if (idx !== -1) {
            records[idx].fields = fields;
        }
        closeEditModal();
        renderTable();
    } catch (error) {
        console.error('更新失败:', error);
        showToast('更新失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function closeEditModal() {
    const modal = document.getElementById('editModal');
    const content = modal.querySelector('.edit-modal-content');
    // 先触发滑出动画
    content.style.transform = 'translateX(100%)';
    content.addEventListener('transitionend', function handler() {
        content.removeEventListener('transitionend', handler);
        modal.classList.remove('show');
        content.style.transform = '';
        editingRecordId = null;
        editingRecordFields = null;
    }, { once: true });
}

// ===== 单元格弹窗 =====

// 单元格弹窗编辑状态
let cellModalEditState = {
    recordId: '',
    fieldName: '',
    fieldType: '',
    originalRawValue: '',
};

function showCellModal(recordId, fieldName) {
    const record = records.find(r => r.record_id === recordId);
    if (!record) return;

    const fieldType = (getFields(true).find(f => f.field_name === fieldName) || {}).type || '';
    const cellValue = getCellValue(record.fields, fieldName, fieldType);

    const rawValue = (cellValue === '' || cellValue === null || cellValue === undefined) ? '' : (typeof cellValue === 'object' ? JSON.stringify(cellValue, null, 2) : String(cellValue));
    cellModalEditState = { recordId, fieldName, fieldType, originalRawValue: rawValue };

    document.getElementById('cellModalTitle').textContent = `${fieldName} (${fieldType})`;

    let copyText = rawValue;
    let bodyContent = rawValue ? `<pre>${escapeHtml(rawValue)}</pre>` : '<pre style="color:#999;">空</pre>';

    window._tableDetail._cellModalCopyText = copyText;
    document.getElementById('cellModalBody').innerHTML = bodyContent;
    // 重置按钮状态
    document.getElementById('btnEditCell').style.display = '';
    document.getElementById('btnCancelCell').style.display = 'none';
    document.getElementById('btnSaveCell').style.display = 'none';
    document.getElementById('cellModal').classList.add('show');
}

// 进入编辑模式
function enterCellEditMode() {
    const body = document.getElementById('cellModalBody');
    const textarea = document.createElement('textarea');
    textarea.className = 'cell-edit-textarea';
    textarea.value = cellModalEditState.originalRawValue;
    body.innerHTML = '';
    body.appendChild(textarea);
    // 自动撑高
    textarea.style.height = 'auto';
    textarea.style.height = textarea.scrollHeight + 'px';
    textarea.addEventListener('input', () => {
        textarea.style.height = 'auto';
        textarea.style.height = textarea.scrollHeight + 'px';
    });
    // 切换按钮
    document.getElementById('btnEditCell').style.display = 'none';
    document.getElementById('btnCancelCell').style.display = '';
    document.getElementById('btnSaveCell').style.display = '';
}

// 撤销编辑
function cancelCellEdit() {
    // 恢复只读内容
    document.getElementById('cellModalBody').innerHTML = `<pre>${escapeHtml(cellModalEditState.originalRawValue)}</pre>`;
    // 切换按钮
    document.getElementById('btnEditCell').style.display = '';
    document.getElementById('btnCancelCell').style.display = 'none';
    document.getElementById('btnSaveCell').style.display = 'none';
}

// 保存编辑
async function saveCellEdit() {
    const textarea = document.querySelector('#cellModalBody .cell-edit-textarea');
    if (!textarea) return;

    const newValue = textarea.value;
    // 没变化直接退出编辑模式
    if (newValue === cellModalEditState.originalRawValue) {
        cancelCellEdit();
        return;
    }

    // 解析值
    let fieldValue;
    try {
        fieldValue = JSON.parse(newValue);
    } catch {
        fieldValue = newValue;
    }

    showLoading();
    try {
        await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', {
            action: 'updateRecord',
            path_params: {
                app_token: currentAppToken,
                table_id: currentTableId,
                record_id: cellModalEditState.recordId,
            },
            body: {
                fields: {
                    [cellModalEditState.fieldName]: fieldValue,
                },
            },
        });
        showToast('更新成功', 'success');
        // 更新本地数据
        const record = records.find(r => r.record_id === cellModalEditState.recordId);
        if (record) {
            record.fields[cellModalEditState.fieldName] = fieldValue;
        }
        // 更新原始值并退出编辑模式
        cellModalEditState.originalRawValue = newValue;
        window._tableDetail._cellModalCopyText = newValue;
        cancelCellEdit();
        renderTable();
    } catch (error) {
        console.error('更新失败:', error);
        showToast('更新失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function closeCellModal() {
    document.getElementById('cellModal').classList.remove('show');
    const btn = document.getElementById('btnCopyCell');
    if (btn) {
        btn.textContent = '复制';
        btn.style.background = '';
    }
}

// 刷新
function refreshData() {
    nextPageToken = '';
    currentSortField = '';
    currentSortOrder = '';
    filterConditions = [];
    persistFilterConditions();
    selectedRecordIds.clear();
    loadRecords();
}

// 暴露给HTML onclick
window._tableDetail = {
    sortBy,
    toggleSelectAll,
    toggleRowSelection,
    deleteRow,
    batchDelete,
    editRow,
    saveEdit,
    closeEditModal,
    showCellModal,
    closeCellModal,
    enterCellEditMode,
    cancelCellEdit,
    saveCellEdit,
    refreshData,
    openCreateModal,
    saveCreate,
    closeCreateModal,
    toggleFieldConfig,
    toggleFieldVisibility,
    toggleFilterPanel,
    addFilterCondition,
    removeFilterCondition,
    onFilterFieldChange,
    onFilterOperatorChange,
    onFilterValueBlur,
    _cellModalCopyText: '',
    copyCellModalContent() {
        if (window._tableDetail._cellModalCopyText) {
            navigator.clipboard.writeText(window._tableDetail._cellModalCopyText).then(() => {
                const btn = document.getElementById('btnCopyCell');
                if (btn) {
                    btn.textContent = '✓';
                    btn.style.background = '#43e97b';
                }
            });
        }
    },
};
