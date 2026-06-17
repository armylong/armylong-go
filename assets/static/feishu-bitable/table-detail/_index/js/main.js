import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar } from '../../../_index/js/sidebar.js';
import { getCachedRemoteTables, buildFeishuProxyRequest } from '../../../_index/js/feishu-api.js';
import { renderCellValue, renderAttachmentCards, renderPersonCards, getPlainTextFromCellValue, normalizeCellValueForDisplay, getFieldCapabilities, getFieldEditState, isEditableField, setRelationRecordLookup, getRelationRecordLookup } from './cell-renderer.js';

const FEISHU_BITABLE_API_BASE = '/feishu';
const FEISHU_UPLOAD_API_PATH = '/feishu/upload';
const UPLOAD_ALL_MAX_SIZE = 20 * 1024 * 1024;

// 关联字段类型（单选关联18、双向关联21）
const RELATION_FIELD_TYPES_LOCAL = new Set([18, 21]);

// 飞书API统一请求封装
// 对飞书代理请求做一层包装，自动处理飞书业务码（code !== 0时弹通知并抛异常）
async function feishuProxyApi(params) {
    const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', params);
    if (result.code !== 0) {
        const errMsg = (result.error && result.error.message) || result.msg || '飞书接口请求失败';
        const detail = JSON.stringify(result, null, 2);
        const error = new Error(errMsg);
        error.feishuResult = result;
        error.detail = detail;
        // 自动弹出飞书错误通知
        showFeishuError('飞书接口错误', error);
        throw error;
    }
    return result;
}

async function feishuProxyApiSilent(params) {
    const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', params);
    if (result.code !== 0) {
        const errMsg = (result.error && result.error.message) || result.msg || '飞书接口请求失败';
        const error = new Error(errMsg);
        error.feishuResult = result;
        throw error;
    }
    return result;
}

// 展示飞书错误通知，包含完整返回值
function showFeishuError(prefix, error) {
    const msg = error.detail
        ? `${prefix}: ${error.message}\n\n${error.detail}`
        : `${prefix}: ${error.message}`;
    showToast(msg, { type: 'error', duration: 0, closable: true });
    // 让toast支持换行和左对齐，方便查看完整JSON
    const toast = document.getElementById('toast');
    if (toast) {
        toast.style.textAlign = 'left';
        toast.style.width = 'max-content';
        toast.style.maxWidth = '80vw';
        const span = toast.querySelector('span');
        if (span) {
            span.style.whiteSpace = 'pre-wrap';
            span.style.fontSize = '12px';
            span.style.maxHeight = '60vh';
            span.style.overflowY = 'auto';
        }
    }
}

// 上传接口请求封装
// 统一处理multipart/form-data上传与后端返回码
async function feishuUploadApi(formData) {
    const response = await Auth.fetchWithAuth(FEISHU_UPLOAD_API_PATH, {
        method: 'POST',
        body: formData,
    });
    const result = await response.json().catch(() => ({ code: -1, message: '上传接口返回格式错误' }));
    if (!response.ok || result.code < 0) {
        throw new Error(result.message || result.msg || '上传失败');
    }
    return result.data || {};
}

const titleEl = document.getElementById('tableDetailTitle');
const tableContainerEl = document.getElementById('tableContainer');

let currentAppToken = '';
let currentTableId = '';
let fieldList = [];
let records = [];
let isLoadingRecords = false;
let primaryFieldName = '';

// 懒加载状态
let nextPageToken = '';
const pageSizeSteps = [50, 100, 200, 500];
let currentPageSizeIndex = 0;
let totalRecords = 0;
let hasMore = false;

// 排序状态
let currentSortField = '';
let currentSortOrder = '';

// 字段可见性（localStorage持久化）
let hiddenFields = new Set();

// 树折叠状态（localStorage持久化）
let collapsedTreeRecordIds = new Set();

// 筛选条件（localStorage持久化）
let filterConditions = [];

// 选中状态
let selectedRecordIds = new Set();

// 编辑状态
let editingRecordId = null;
let editingRecordFields = null;

let selectedPickerRecordIds = new Set();
let pendingParentRecordPickerAnchorId = '';
let parentRecordPickerModalState = {
    isOpen: false,
    widgetEl: null,
    field: null,
    currentRecordId: '',
    selectedRecordId: '',
    selectedRecordText: '',
};

// 当前打开的浮层类型：'fieldConfig' | 'filter' | null
let activePopoverType = null;
let cellPreviewEl = null;
let cellPreviewHideTimer = null;
let cellPreviewAnchorEl = null;

const VIRTUAL_FIELD_DEFINITIONS = [];

function getVirtualFieldDefinitions() {
    return VIRTUAL_FIELD_DEFINITIONS.map(field => ({ ...field }));
}

function mergeFieldsWithVirtual(realFields = []) {
    return [...getVirtualFieldDefinitions(), ...realFields];
}

function isVirtualField(field = {}) {
    return Boolean(field && field._virtual);
}

function getFieldColumnKey(field = {}) {
    return isVirtualField(field)
        ? `_virtual_${field.virtual_key || field.field_name || 'field'}`
        : (field.field_name || '');
}

function isFieldVisibleInConfig(field = {}) {
    return !isVirtualField(field) || field.visibleInFieldConfig !== false;
}

function isFieldVisibleInForm(field = {}) {
    return isVirtualField(field) && field.visibleInForm !== false;
}

function canFieldUseClientFilter(field = {}) {
    return !isVirtualField(field) || field.filterable === true;
}

function canFieldOpenCellModal(field = {}) {
    return !isVirtualField(field) || field.openModalOnDoubleClick !== false;
}

function resolveFieldValueFromRecord(record, field) {
    if (!field) {
        return '';
    }
    if (isVirtualField(field)) {
        if (typeof field.resolveValue === 'function') {
            const value = field.resolveValue(record, field);
            return value === null || value === undefined ? '' : value;
        }
        return getCellValue(record, field.field_name);
    }
    return getCellValue(record?.fields, field.field_name);
}

function isParentRelationEditableField(field = {}) {
    return Number(field?.type || 0) === 18 && String(field?.property?.table_id || '') === currentTableId;
}

function getRelationRecordIds(value) {
    if (!value) {
        return [];
    }
    if (Array.isArray(value)) {
        if (value.every(item => typeof item === 'string')) {
            return value.filter(Boolean);
        }
        return value.flatMap(item => getRelationRecordIds(item));
    }
    if (typeof value === 'object') {
        const ids = value.link_record_ids || value.record_ids || [];
        return Array.isArray(ids) ? ids.filter(Boolean) : [];
    }
    return [];
}

function buildRelationFieldWriteValue(recordIds = []) {
    return Array.from(new Set((Array.isArray(recordIds) ? recordIds : []).filter(Boolean)));
}

function getRelationDisplayTextByRecordId(recordId = '') {
    if (!recordId) {
        return '';
    }
    const lookup = getRelationRecordLookup();
    if (lookup && lookup[recordId]) {
        return lookup[recordId];
    }
    const record = records.find(item => item && item.record_id === recordId);
    if (!record) {
        return recordId;
    }
    const primaryValue = record.fields ? record.fields[primaryFieldName] : undefined;
    return getPlainTextFromCellValue(primaryValue, { field_name: primaryFieldName }) || recordId;
}

function prepareLoadedRecords(recordsList = [], startIndex = 0) {
    return recordsList.map((record, index) => {
        if (record && typeof record === 'object') {
            record.__source_order_index = startIndex + index;
            record.__virtual_row_index = startIndex + index + 1;
            record.__tree_depth = 0;
        }
        return record;
    });
}

function assignDisplayRecordSequence(recordsList = []) {
    let rootRecordIndex = 0;
    return recordsList.map((record) => {
        if (record && typeof record === 'object') {
            if (Number(record.__tree_depth || 0) > 0) {
                record.__virtual_row_index = '';
            } else {
                rootRecordIndex += 1;
                record.__virtual_row_index = rootRecordIndex;
            }
        }
        return record;
    });
}

function ensureRecordSourceOrder(recordsList = []) {
    let nextSourceOrderIndex = recordsList.reduce((maxIndex, record) => {
        return Number.isFinite(record?.__source_order_index)
            ? Math.max(maxIndex, record.__source_order_index)
            : maxIndex;
    }, -1) + 1;

    recordsList.forEach((record) => {
        if (record && typeof record === 'object' && !Number.isFinite(record.__source_order_index)) {
            record.__source_order_index = nextSourceOrderIndex;
            nextSourceOrderIndex += 1;
        }
    });

    return recordsList;
}

function getNextSourceOrderIndex(recordsList = []) {
    return recordsList.reduce((maxIndex, record) => {
        return Number.isFinite(record?.__source_order_index)
            ? Math.max(maxIndex, record.__source_order_index)
            : maxIndex;
    }, -1) + 1;
}

function assignRecordSequence(recordsList = [], startIndex = 0) {
    return buildTreeOrderedRecords(prepareLoadedRecords(recordsList, startIndex));
}

function getSingleLinkParentRecordId(record, relationFields, recordMap) {
    if (!record || !record.record_id) {
        return '';
    }
    for (const field of relationFields) {
        const cellValue = resolveFieldValueFromRecord(record, field);
        const recordIds = getRelationRecordIds(cellValue);
        if (!Array.isArray(recordIds) || recordIds.length === 0) {
            continue;
        }
        const parentId = recordIds.find(id => id && id !== record.record_id && recordMap.has(id));
        if (parentId) {
            return parentId;
        }
    }
    return '';
}

function buildTreeOrderedRecords(recordsList = []) {
    if (!Array.isArray(recordsList) || recordsList.length === 0) {
        return [];
    }

    const normalizedRecords = ensureRecordSourceOrder(recordsList);
    normalizedRecords.forEach((record) => {
        if (record && typeof record === 'object') {
            record.__tree_depth = 0;
            record.__tree_parent_record_id = '';
            record.__tree_child_record_ids = [];
            record.__tree_has_children = false;
            record.__tree_is_collapsed = false;
            record.__tree_last_visible_descendant_record_id = '';
            record.__tree_visible_descendant_count = 0;
        }
    });

    const relationFields = getFields(false).filter(field => field && field.type === 18);
    if (relationFields.length === 0) {
        return assignDisplayRecordSequence(normalizedRecords);
    }

    const sourceOrderedRecords = [...normalizedRecords].sort((a, b) => (a?.__source_order_index || 0) - (b?.__source_order_index || 0));
    const recordMap = new Map(sourceOrderedRecords.filter(record => record && record.record_id).map(record => [record.record_id, record]));
    const childrenMap = new Map();
    const parentMap = new Map();

    sourceOrderedRecords.forEach(record => {
        const parentId = getSingleLinkParentRecordId(record, relationFields, recordMap);
        if (!parentId) {
            return;
        }
        parentMap.set(record.record_id, parentId);
        if (!childrenMap.has(parentId)) {
            childrenMap.set(parentId, []);
        }
        childrenMap.get(parentId).push(record);
    });

    normalizedRecords.forEach((record) => {
        if (!record || !record.record_id) {
            return;
        }
        const childRecords = childrenMap.get(record.record_id) || [];
        record.__tree_parent_record_id = parentMap.get(record.record_id) || '';
        record.__tree_child_record_ids = childRecords.map(child => child.record_id).filter(Boolean);
        record.__tree_has_children = childRecords.length > 0;
    });

    const ordered = [];
    const visited = new Set();
    const walking = new Set();

    const appendRecordTree = (record, depth) => {
        if (!record || !record.record_id || visited.has(record.record_id)) {
            return;
        }
        visited.add(record.record_id);
        walking.add(record.record_id);
        record.__tree_depth = depth;
        ordered.push(record);
        const children = childrenMap.get(record.record_id) || [];
        children.forEach(child => {
            if (!walking.has(child.record_id)) {
                appendRecordTree(child, depth + 1);
            }
        });
        walking.delete(record.record_id);
    };

    sourceOrderedRecords.forEach(record => {
        if (!parentMap.has(record.record_id)) {
            appendRecordTree(record, 0);
        }
    });

    sourceOrderedRecords.forEach(record => {
        if (!visited.has(record.record_id)) {
            appendRecordTree(record, 0);
        }
    });

    return assignDisplayRecordSequence(ordered);
}

function getVisibleRecords(recordsList = records) {
    if (!Array.isArray(recordsList) || recordsList.length === 0) {
        return [];
    }

    const visibleRecords = [];
    const collapsedDepthStack = [];
    const expandedAncestorStack = [];

    const closeExpandedAncestors = (currentDepth, lastVisibleRecord) => {
        while (expandedAncestorStack.length && currentDepth <= expandedAncestorStack[expandedAncestorStack.length - 1].depth) {
            const currentAncestor = expandedAncestorStack.pop();
            const visibleDescendantCount = Math.max(0, visibleRecords.length - currentAncestor.startVisibleIndex - 1);
            currentAncestor.record.__tree_visible_descendant_count = visibleDescendantCount;
            currentAncestor.record.__tree_last_visible_descendant_record_id = visibleDescendantCount > 0 && lastVisibleRecord
                ? lastVisibleRecord.record_id || ''
                : '';
        }
    };

    recordsList.forEach((record) => {
        if (!record || typeof record !== 'object') {
            return;
        }

        const currentDepth = Number(record.__tree_depth || 0);
        const isCollapsed = Boolean(record.record_id && collapsedTreeRecordIds.has(record.record_id));
        record.__tree_is_collapsed = isCollapsed;
        record.__tree_last_visible_descendant_record_id = '';
        record.__tree_visible_descendant_count = 0;

        while (collapsedDepthStack.length && currentDepth <= collapsedDepthStack[collapsedDepthStack.length - 1]) {
            collapsedDepthStack.pop();
        }

        const isHiddenByAncestorCollapse = collapsedDepthStack.length > 0;
        if (isHiddenByAncestorCollapse) {
            return;
        }

        closeExpandedAncestors(currentDepth, visibleRecords[visibleRecords.length - 1] || null);
        visibleRecords.push(record);

        if (record.__tree_has_children) {
            if (isCollapsed) {
                collapsedDepthStack.push(currentDepth);
            } else {
                expandedAncestorStack.push({
                    record,
                    depth: currentDepth,
                    startVisibleIndex: visibleRecords.length - 1,
                });
            }
        }
    });

    closeExpandedAncestors(-1, visibleRecords[visibleRecords.length - 1] || null);
    return visibleRecords;
}

function refreshRecordSequence() {
    records = buildTreeOrderedRecords(records);
}

function getCurrentTableName() {
    const tables = getCachedRemoteTables(currentAppToken) || [];
    const currentTable = tables.find(item => item.table_id === currentTableId);
    return currentTable?.name || '';
}

function updateTitle() {
    const tableName = getCurrentTableName();
    titleEl.textContent = tableName
        ? `${tableName} ${currentTableId}`
        : (currentTableId || '数据表详情');
}

// localStorage key
function getFieldVisibilityKey() {
    return `field_visibility_${currentAppToken}_${currentTableId}`;
}
function getTreeCollapseStateKey() {
    return `tree_collapsed_${currentAppToken}_${currentTableId}`;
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
        const collapsed = localStorage.getItem(getTreeCollapseStateKey());
        collapsedTreeRecordIds = collapsed ? new Set(JSON.parse(collapsed)) : new Set();
    } catch { collapsedTreeRecordIds = new Set(); }
    try {
        const filters = localStorage.getItem(getFilterConditionsKey());
        filterConditions = filters ? JSON.parse(filters) : [];
    } catch { filterConditions = []; }
}

// 保存字段可见性到localStorage
function persistFieldVisibility() {
    localStorage.setItem(getFieldVisibilityKey(), JSON.stringify([...hiddenFields]));
}

// 保存树折叠状态到localStorage
function persistTreeCollapseState() {
    localStorage.setItem(getTreeCollapseStateKey(), JSON.stringify([...collapsedTreeRecordIds]));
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

function isScrollableAxisEnabled(element, axis) {
    if (!(element instanceof HTMLElement)) {
        return false;
    }
    const style = window.getComputedStyle(element);
    const overflow = axis === 'x' ? style.overflowX : style.overflowY;
    return overflow === 'auto' || overflow === 'scroll' || overflow === 'overlay';
}

function canElementConsumeWheel(element, deltaX, deltaY) {
    if (!(element instanceof HTMLElement)) {
        return false;
    }
    if (deltaY !== 0 && isScrollableAxisEnabled(element, 'y') && element.scrollHeight > element.clientHeight) {
        const maxScrollTop = element.scrollHeight - element.clientHeight;
        if ((deltaY < 0 && element.scrollTop > 0) || (deltaY > 0 && element.scrollTop < maxScrollTop - 1)) {
            return true;
        }
    }
    if (deltaX !== 0 && isScrollableAxisEnabled(element, 'x') && element.scrollWidth > element.clientWidth) {
        const maxScrollLeft = element.scrollWidth - element.clientWidth;
        if ((deltaX < 0 && element.scrollLeft > 0) || (deltaX > 0 && element.scrollLeft < maxScrollLeft - 1)) {
            return true;
        }
    }
    return false;
}

function shouldContainWheelWithin(rootEl, event) {
    const target = event.target;
    if (!(rootEl instanceof HTMLElement) || !(target instanceof HTMLElement) || !rootEl.contains(target)) {
        return false;
    }
    let current = target;
    while (current && current instanceof HTMLElement) {
        if (canElementConsumeWheel(current, Number(event.deltaX || 0), Number(event.deltaY || 0))) {
            return false;
        }
        if (current === rootEl) {
            break;
        }
        current = current.parentElement;
    }
    return true;
}

function shouldContainOverlayWheel(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement)) {
        return false;
    }
    const overlayRoot = target.closest('.parent-record-picker-modal.show, .edit-modal.show, .cell-modal.show');
    if (!overlayRoot) {
        return false;
    }
    return shouldContainWheelWithin(overlayRoot, event);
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
    selectedPickerRecordIds.clear();
    pendingParentRecordPickerAnchorId = '';

    if (!currentAppToken || !currentTableId) {
        titleEl.textContent = '参数缺失';
        tableContainerEl.innerHTML = '<div class="table-detail-empty">URL中缺少 app_token 或 table_id 参数</div>';
        return;
    }

    titleEl.textContent = '加载中...';

    // 弹窗点击背景关闭
    document.addEventListener('click', (e) => {
        if (!e.target.closest('[data-user-editor]')) {
            closeAllUserFieldDropdowns();
        }
        if (e.target.classList.contains('cell-modal')) {
            closeCellModal();
        }
        if (e.target.classList.contains('edit-modal')) {
            closeEditModal();
        }
        if (e.target.classList.contains('create-modal')) {
            closeCreateModal();
        }
        if (e.target.classList.contains('parent-record-picker-modal')) {
            closeParentRecordPickerModal();
        }
        if (activePopoverType && !e.target.closest('.toolbar-popover-wrapper')) {
            closePopover();
        }
    });

    document.addEventListener('keydown', (e) => {
        if (e.key !== 'Escape') {
            return;
        }
        if (parentRecordPickerModalState.isOpen) {
            e.preventDefault();
            closeParentRecordPickerModal();
            return;
        }
        const cellModal = document.getElementById('cellModal');
        if (cellModal && cellModal.classList.contains('show')) {
            e.preventDefault();
            closeCellModal();
            return;
        }
        const editModal = document.getElementById('editModal');
        if (editModal && editModal.classList.contains('show')) {
            e.preventDefault();
            closeEditModal();
            return;
        }
        const createModal = document.getElementById('createModal');
        if (createModal && createModal.classList.contains('show')) {
            e.preventDefault();
            closeCreateModal();
        }
    });

    document.addEventListener('wheel', (e) => {
        if (shouldContainOverlayWheel(e)) {
            e.preventDefault();
        }
    }, { passive: false });

    initDrawerResize('editDrawerResize', 'editModal');
    initDrawerResize('createDrawerResize', 'createModal');
    setupCellPreview();
    await renderSidebar();
    updateTitle();
    loadPersistedState();
    await loadFields();
});

// 加载字段列表
async function loadFields() {
    tableContainerEl.innerHTML = '<div class="table-detail-loading">加载字段中...</div>';

    try {
        const result = await feishuProxyApi(buildFeishuProxyRequest('bitableFieldList', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId },
            query: { page_size: 100 },
        }));

        const remoteFields = result.data && Array.isArray(result.data.items) ? result.data.items : [];
        // 记录主键字段名（is_primary为true的字段）
        const primaryField = remoteFields.find(f => f.is_primary);
        primaryFieldName = primaryField ? primaryField.field_name : '';
        fieldList = mergeFieldsWithVirtual(remoteFields.filter(field => field.field_name));
        updateTitle();
        resetPageSizeStrategy();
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

function encodeCellPreviewText(text) {
    return encodeURIComponent(text || '');
}

function decodeCellPreviewText(text) {
    try {
        return decodeURIComponent(text || '');
    } catch {
        return text || '';
    }
}

function ensureCellPreview() {
    if (cellPreviewEl) {
        return cellPreviewEl;
    }
    const preview = document.createElement('div');
    preview.id = 'cellPreview';
    preview.className = 'cell-preview';
    preview.innerHTML = '<div class="cell-preview-header"><div class="cell-preview-tip">点击复制</div></div><div class="cell-preview-content"></div>';
    preview.addEventListener('mouseenter', () => {
        if (cellPreviewHideTimer) {
            clearTimeout(cellPreviewHideTimer);
            cellPreviewHideTimer = null;
        }
    });
    preview.addEventListener('wheel', (event) => {
        if (shouldContainWheelWithin(preview, event)) {
            event.preventDefault();
        }
    }, { passive: false });
    preview.addEventListener('mouseleave', (event) => {
        const relatedTarget = event.relatedTarget;
        if (cellPreviewAnchorEl && relatedTarget && cellPreviewAnchorEl.contains(relatedTarget)) {
            return;
        }
        scheduleHideCellPreview();
    });
    preview.addEventListener('click', () => {
        const copyText = preview.dataset.copyText || '';
        const tip = preview.querySelector('.cell-preview-tip');
        if (!copyText) {
            return;
        }
        navigator.clipboard.writeText(copyText).then(() => {
            if (tip) {
                tip.textContent = '已复制';
                tip.classList.add('is-copied');
            }
        }).catch(() => {
            if (tip) {
                tip.textContent = '复制失败';
                tip.classList.remove('is-copied');
            }
        });
    });
    document.body.appendChild(preview);
    cellPreviewEl = preview;
    return preview;
}

function positionCellPreview(anchorEl) {
    const preview = ensureCellPreview();
    const anchorRect = anchorEl.getBoundingClientRect();
    const gap = 0;
    preview.style.maxWidth = `${Math.min(520, window.innerWidth - 24)}px`;
    preview.style.left = '12px';
    preview.style.top = '12px';
    const previewRect = preview.getBoundingClientRect();
    let left = anchorRect.right + gap;
    if (left + previewRect.width > window.innerWidth - 12) {
        left = anchorRect.left - previewRect.width - gap;
    }
    if (left < 12) {
        left = Math.max(12, Math.min(anchorRect.left, window.innerWidth - previewRect.width - 12));
    }
    let top = anchorRect.top + anchorRect.height / 2 - previewRect.height / 2;
    if (top + previewRect.height > window.innerHeight - 12) {
        top = window.innerHeight - previewRect.height - 12;
    }
    if (top < 12) {
        top = 12;
    }
    preview.style.left = `${left}px`;
    preview.style.top = `${top}px`;
}

function hideCellPreview() {
    if (cellPreviewHideTimer) {
        clearTimeout(cellPreviewHideTimer);
        cellPreviewHideTimer = null;
    }
    if (cellPreviewEl) {
        cellPreviewEl.classList.remove('show');
        cellPreviewEl.dataset.copyText = '';
    }
    cellPreviewAnchorEl = null;
}

function scheduleHideCellPreview() {
    if (cellPreviewHideTimer) {
        clearTimeout(cellPreviewHideTimer);
    }
    cellPreviewHideTimer = setTimeout(() => {
        hideCellPreview();
    }, 120);
}

function isElementContentTruncated(element) {
    if (!(element instanceof HTMLElement)) {
        return false;
    }
    if (element.clientWidth <= 0 || element.clientHeight <= 0) {
        return false;
    }
    return element.scrollWidth - element.clientWidth > 1 || element.scrollHeight - element.clientHeight > 1;
}

function shouldShowCellPreview(anchorEl) {
    if (!(anchorEl instanceof HTMLElement)) {
        return false;
    }
    const candidates = [anchorEl, ...anchorEl.querySelectorAll('*')];
    for (const candidate of candidates) {
        if (!(candidate instanceof HTMLElement)) {
            continue;
        }
        if (candidate.getClientRects().length === 0) {
            continue;
        }
        const style = window.getComputedStyle(candidate);
        const maybeClipped = candidate === anchorEl
            || style.overflowX !== 'visible'
            || style.overflowY !== 'visible'
            || style.textOverflow === 'ellipsis'
            || style.whiteSpace === 'nowrap';
        if (!maybeClipped) {
            continue;
        }
        if (isElementContentTruncated(candidate)) {
            return true;
        }
    }
    return false;
}

function showCellPreview(anchorEl) {
    const previewText = decodeCellPreviewText(anchorEl.getAttribute('data-preview-text') || '');
    if (!previewText || !shouldShowCellPreview(anchorEl)) {
        hideCellPreview();
        return;
    }
    if (cellPreviewHideTimer) {
        clearTimeout(cellPreviewHideTimer);
        cellPreviewHideTimer = null;
    }
    const preview = ensureCellPreview();
    const content = preview.querySelector('.cell-preview-content');
    const tip = preview.querySelector('.cell-preview-tip');
    if (content) {
        content.textContent = previewText;
    }
    if (tip) {
        tip.textContent = '点击复制';
        tip.classList.remove('is-copied');
    }
    preview.dataset.copyText = previewText;
    preview.classList.add('show');
    cellPreviewAnchorEl = anchorEl;
    positionCellPreview(anchorEl);
}

function setupCellPreview() {
    ensureCellPreview();
    document.addEventListener('mouseover', (event) => {
        const cell = event.target.closest('.data-table td[data-preview-text]');
        if (!cell) {
            return;
        }
        showCellPreview(cell);
    });
    document.addEventListener('mouseout', (event) => {
        const cell = event.target.closest('.data-table td[data-preview-text]');
        if (!cell) {
            return;
        }
        const relatedTarget = event.relatedTarget;
        if (cell.contains(relatedTarget)) {
            return;
        }
        if (cellPreviewEl && relatedTarget && cellPreviewEl.contains(relatedTarget)) {
            return;
        }
        scheduleHideCellPreview();
    });
    window.addEventListener('scroll', (event) => {
        const target = event.target;
        if (cellPreviewEl && target instanceof Node && cellPreviewEl.contains(target)) {
            return;
        }
        hideCellPreview();
    }, true);
    window.addEventListener('resize', hideCellPreview);
}

function getCurrentPageSize() {
    return pageSizeSteps[currentPageSizeIndex] || pageSizeSteps[pageSizeSteps.length - 1];
}

function resetPageSizeStrategy() {
    currentPageSizeIndex = 0;
}

function advancePageSizeStrategy() {
    if (currentPageSizeIndex < pageSizeSteps.length - 1) {
        currentPageSizeIndex += 1;
    }
}

// 加载记录数据（isAppend=true时追加行，否则重新渲染）
async function loadRecords(isAppend = false) {
    if (isLoadingRecords) return;
    isLoadingRecords = true;
    let shouldAutoLoadNext = false;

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
        const reqBody = buildFeishuProxyRequest('bitableRecordSearch', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId },
            query: { page_size: getCurrentPageSize() },
        });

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

        const result = await feishuProxyApi(reqBody);

        const items = result.data && Array.isArray(result.data.items) ? result.data.items : [];
        totalRecords = result.data && result.data.total !== undefined ? result.data.total : 0;
        nextPageToken = result.data && result.data.page_token || '';
        hasMore = result.data && result.data.has_more || false;

        if (isAppend) {
            appendRows(items);
        } else {
            records = assignRecordSequence(items || []);
            renderTableViews();
        }
        if (items.length > 0 && hasMore) {
            advancePageSizeStrategy();
        }
        shouldAutoLoadNext = hasMore;
        // 构建关联记录查找表并更新DOM中的关联tag
        buildRelationLookupAndUpdate();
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
        if (shouldAutoLoadNext) {
            requestAnimationFrame(() => {
                loadRecords(true);
            });
        }
    }
}

// 构建关联记录查找表（record_id -> 主键字段值），并更新DOM中的关联tag
async function buildRelationLookupAndUpdate() {
    if (!primaryFieldName || records.length === 0) return;

    // 从当前已加载的记录构建查找表（本表关联）
    const lookup = {};
    for (const record of records) {
        if (!record || !record.record_id) continue;
        const primaryValue = record.fields ? record.fields[primaryFieldName] : undefined;
        if (primaryValue !== undefined && primaryValue !== null && primaryValue !== '') {
            lookup[record.record_id] = getPlainTextFromCellValue(primaryValue, { field_name: primaryFieldName }) || String(primaryValue);
        }
    }

    // 收集跨表关联字段的关联记录ID，按table_id分组
    const crossTableRecordIds = {};
    const realFields = getFields(false);
    for (const field of realFields) {
        if (!RELATION_FIELD_TYPES_LOCAL.has(field.type)) continue;
        const targetTableId = field.property && field.property.table_id;
        if (!targetTableId || targetTableId === currentTableId) continue;
        // 从所有记录中收集该字段的关联record_id
        for (const record of records) {
            const cellValue = resolveFieldValueFromRecord(record, field);
            const ids = (cellValue && cellValue.link_record_ids) || [];
            for (const id of ids) {
                if (!lookup[id]) {
                    if (!crossTableRecordIds[targetTableId]) crossTableRecordIds[targetTableId] = new Set();
                    crossTableRecordIds[targetTableId].add(id);
                }
            }
        }
    }

    await Promise.all(Object.entries(crossTableRecordIds).map(async ([tableId, idSet]) => {
        try {
            const recordIds = Array.from(idSet).filter(id => !lookup[id]);
            if (recordIds.length === 0) {
                return;
            }

            const fieldResult = await feishuProxyApi(buildFeishuProxyRequest('bitableFieldList', {
                pathParams: { app_token: currentAppToken, table_id: tableId },
                query: { page_size: 100 },
            }));
            const targetFields = fieldResult.data && Array.isArray(fieldResult.data.items) ? fieldResult.data.items : [];
            const targetPrimaryField = targetFields.find(f => f.is_primary);
            const targetPrimaryFieldName = targetPrimaryField ? targetPrimaryField.field_name : '';
            if (!targetPrimaryFieldName) {
                return;
            }

            const batchRequests = [];
            for (let start = 0; start < recordIds.length; start += 100) {
                batchRequests.push(feishuProxyApi(buildFeishuProxyRequest('bitableRecordBatchGet', {
                    pathParams: { app_token: currentAppToken, table_id: tableId },
                    body: { record_ids: recordIds.slice(start, start + 100) },
                })));
            }

            const batchResults = await Promise.allSettled(batchRequests);
            for (const batchResult of batchResults) {
                if (batchResult.status !== 'fulfilled') {
                    continue;
                }
                const targetRecords = batchResult.value.data && Array.isArray(batchResult.value.data.items) ? batchResult.value.data.items : [];
                for (const rec of targetRecords) {
                    if (!rec.record_id) {
                        continue;
                    }
                    const val = rec.fields ? rec.fields[targetPrimaryFieldName] : undefined;
                    if (val !== undefined && val !== null && val !== '') {
                        lookup[rec.record_id] = getPlainTextFromCellValue(val, { field_name: targetPrimaryFieldName }) || String(val);
                    }
                }
            }
        } catch (e) {
            console.warn('跨表关联记录查找失败:', tableId, e);
        }
    }));

    // 合并到全局查找表
    const existingLookup = getRelationRecordLookup();
    const mergedLookup = { ...existingLookup, ...lookup };
    setRelationRecordLookup(mergedLookup);

    // 更新DOM中所有带data-relation-record-id的tag
    document.querySelectorAll('.cell-tag-relation[data-relation-record-id]').forEach(tag => {
        const recordId = tag.getAttribute('data-relation-record-id');
        const resolvedText = mergedLookup[recordId];
        if (resolvedText) {
            tag.textContent = resolvedText;
        }
    });
}

// 渲染表格
function buildTableToolbarHtml(currentTitle, options = {}) {
    const { showToolbar = true } = options;
    if (!showToolbar) {
        return '';
    }
    return `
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
            <div class="table-toolbar-center">
                <h1 class="table-toolbar-title">${currentTitle}</h1>
            </div>
            <div class="table-toolbar-right">
                <button class="btn-sm btn-batch-delete ${selectedRecordIds.size > 0 ? 'visible' : ''}" id="batchDeleteBtn" onclick="window._tableDetail.batchDelete()">
                    删除选中 (${selectedRecordIds.size})
                </button>
            </div>
        </div>
    `;
}

function buildTableHeaderHtml(visibleFields, colWidths, options = {}) {
    const { pickerMode = false, pickerSelectMode = 'single', selectionScope = 'main', sortableHeaders = true } = options;
    const selectionScopeAttr = escapeHtml(selectionScope);
    let headerHtml = '<tr>';
    if (pickerMode && pickerSelectMode === 'single') {
        headerHtml += '<th class="checkbox-col parent-picker-checkbox-col"></th>';
    } else {
        headerHtml += `<th class="checkbox-col"><input type="checkbox" data-selection-scope="${selectionScopeAttr}" onchange="window._tableDetail.toggleSelectAll(this)"></th>`;
    }
    for (const field of visibleFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const fieldType = escapeHtml(field.type || '');
        const isAsc = currentSortField === field.field_name && currentSortOrder === 'ASC';
        const isDesc = currentSortField === field.field_name && currentSortOrder === 'DESC';
        const colKey = getFieldColumnKey(field);
        const widthStyle = colWidths[colKey] ? ` style="width:${colWidths[colKey]}px"` : '';
        if (!sortableHeaders || (isVirtualField(field) && field.sortable !== true)) {
            const headerClassAttr = field.headerClassName ? ` class="${field.headerClassName}"` : (!sortableHeaders ? ' class="picker-header-cell"' : '');
            headerHtml += `<th${headerClassAttr}${widthStyle} data-col-key="${colKey}"><span class="col-resize-handle"></span>${fieldName}</th>`;
            continue;
        }
        headerHtml += `<th class="sortable-header" title="${fieldName} (${fieldType})"${widthStyle} data-col-key="${colKey}">
            <span class="column-name">${fieldName}</span>
            <span class="sort-buttons">
                <span class="sort-btn ${isAsc ? 'active' : ''}" onclick="window._tableDetail.sortBy('${fieldName}', 'ASC')">▲</span>
                <span class="sort-btn ${isDesc ? 'active' : ''}" onclick="window._tableDetail.sortBy('${fieldName}', 'DESC')">▼</span>
            </span>
            <span class="col-resize-handle"></span>
        </th>`;
    }
    if (!pickerMode) {
        headerHtml += '<th class="action-col">操作</th>';
    }
    headerHtml += '</tr>';
    return headerHtml;
}

function buildTableHtml(currentTitle, visibleFields, visibleRecords, colWidths, options = {}) {
    const { pickerMode = false, endTipId = 'tableEndTip', scrollContainerId = 'tableScrollContainer' } = options;
    const toolbarHtml = buildTableToolbarHtml(currentTitle, options);
    const headerHtml = buildTableHeaderHtml(visibleFields, colWidths, options);
    let bodyHtml = '';
    if (!visibleRecords || visibleRecords.length === 0) {
        const colSpan = visibleFields.length + (pickerMode ? 1 : 2);
        bodyHtml = `<tr><td colspan="${colSpan}" style="text-align:center;color:#999;">暂无数据</td></tr>`;
    } else {
        visibleRecords.forEach((record) => {
            bodyHtml += buildRowHtml(record, visibleFields, colWidths, options);
        });
    }
    return `
        ${toolbarHtml}
        <div class="table-scroll-container" id="${scrollContainerId}">
            <table class="data-table">
                <thead>${headerHtml}</thead>
                <tbody>${bodyHtml}</tbody>
            </table>
            <div class="table-end-tip" id="${endTipId}" style="display:${hasMore ? 'none' : 'block'}">没有更多了</div>
        </div>
    `;
}

function renderTable() {
    hideCellPreview();
    refreshRecordSequence();
    if (!getFields(true) || getFields(true).length === 0) {
        tableContainerEl.innerHTML = '<div class="table-detail-empty">暂无字段</div>';
        return;
    }

    const visibleFields = getVisibleFields();
    const visibleRecords = getVisibleRecords(records);
    const currentTitle = escapeHtml(titleEl.textContent || '数据表详情');
    const colWidths = getColWidths();

    tableContainerEl.innerHTML = buildTableHtml(currentTitle, visibleFields, visibleRecords, colWidths, {
        pickerMode: false,
        showToolbar: true,
        sortableHeaders: true,
        selectionScope: 'main',
        endTipId: 'tableEndTip',
        scrollContainerId: 'tableScrollContainer',
    });

    renderFieldConfigContent();
    renderFilterContent();

    if (activePopoverType) {
        const popoverId = activePopoverType === 'fieldConfig' ? 'fieldConfigPopover' : 'filterPopover';
        const popover = document.getElementById(popoverId);
        if (popover) {
            popover.style.display = 'block';
            popover.addEventListener('click', e => e.stopPropagation());
        }
    }

    initColResize();
    bindTableScroll(tableContainerEl);
}

function renderParentRecordPickerTable() {
    const pickerContainerEl = document.getElementById('parentRecordPickerTableContainer');
    if (!pickerContainerEl || !parentRecordPickerModalState.isOpen) {
        return;
    }
    refreshRecordSequence();
    if (!getFields(true) || getFields(true).length === 0) {
        pickerContainerEl.innerHTML = '<div class="table-detail-empty">暂无字段</div>';
        return;
    }

    const visibleFields = getVisibleFields();
    const visibleRecords = getVisibleRecords(records);
    const currentTitle = escapeHtml(titleEl.textContent || '数据表详情');
    const colWidths = getColWidths();

    pickerContainerEl.innerHTML = buildTableHtml(currentTitle, visibleFields, visibleRecords, colWidths, {
        pickerMode: true,
        pickerSelectMode: 'single',
        showToolbar: false,
        sortableHeaders: false,
        selectionScope: 'parent-picker',
        endTipId: 'parentPickerTableEndTip',
        scrollContainerId: 'parentPickerTableScrollContainer',
    });

    bindTableScroll(pickerContainerEl);
    requestAnimationFrame(() => {
        syncParentRecordPickerAnchor();
        syncParentRecordPickerSelectionState();
    });
}

function shouldPreventHorizontalSwipeNavigation(scrollContainerEl, event) {
    if (!scrollContainerEl || !event) {
        return false;
    }
    const maxScrollLeft = Math.max(0, scrollContainerEl.scrollWidth - scrollContainerEl.clientWidth);
    if (maxScrollLeft <= 0) {
        return false;
    }
    const deltaX = Number(event.deltaX || 0);
    if (deltaX === 0) {
        return false;
    }
    const currentLeft = scrollContainerEl.scrollLeft;
    return (currentLeft <= 0 && deltaX < 0) || (currentLeft >= maxScrollLeft - 1 && deltaX > 0);
}

function bindTableScroll(containerEl) {
    const scrollContainerEl = containerEl ? containerEl.querySelector('.table-scroll-container') : null;
    if (!scrollContainerEl) {
        return;
    }
    scrollContainerEl.onwheel = (event) => {
        if (shouldPreventHorizontalSwipeNavigation(scrollContainerEl, event)) {
            event.preventDefault();
        }
    };
}

function renderTableViews() {
    renderTable();
    if (parentRecordPickerModalState.isOpen) {
        renderParentRecordPickerTable();
    }
}

function syncParentRecordPickerAnchor() {
    if (!parentRecordPickerModalState.isOpen || !pendingParentRecordPickerAnchorId) {
        return;
    }
    const pickerContainerEl = document.getElementById('parentRecordPickerTableContainer');
    const rowEl = pickerContainerEl ? pickerContainerEl.querySelector(`.data-table tbody tr[data-record-id="${CSS.escape(pendingParentRecordPickerAnchorId)}"]`) : null;
    if (!rowEl) {
        return;
    }
    rowEl.scrollIntoView({ block: 'center', inline: 'nearest' });
    pendingParentRecordPickerAnchorId = '';
}

function syncParentRecordPickerSelectionState() {
    if (!parentRecordPickerModalState.isOpen) {
        return;
    }
    const selectedRecordId = Array.from(selectedPickerRecordIds)[0] || '';
    parentRecordPickerModalState.selectedRecordId = selectedRecordId;
    parentRecordPickerModalState.selectedRecordText = getRelationDisplayTextByRecordId(selectedRecordId);
    updateParentRecordPickerConfirmState();
}

function buildRowHtml(record, visibleFields, colWidths, options = {}) {
    if (!visibleFields) visibleFields = getVisibleFields();
    if (!colWidths) colWidths = {};
    const { pickerMode = false, pickerSelectMode = 'single', selectionScope = 'main' } = options;
    const recordId = escapeHtml(record.record_id || '');
    const isChecked = pickerMode ? selectedPickerRecordIds.has(record.record_id || '') : selectedRecordIds.has(record.record_id || '');
    const rowIndexText = escapeHtml(String(record?.__virtual_row_index || ''));
    const recordIdPreviewAttr = record?.record_id ? ` data-preview-text="${encodeCellPreviewText(record.record_id)}"` : '';
    const inputType = pickerMode && pickerSelectMode === 'single' ? 'radio' : 'checkbox';
    const inputNameAttr = pickerMode && pickerSelectMode === 'single' ? ` name="${escapeHtml(selectionScope)}-row"` : '';
    const selectionScopeAttr = ` data-selection-scope="${escapeHtml(selectionScope)}"`;
    let html = `<tr data-record-id="${recordId}">`;
    html += `<td class="checkbox-col${isChecked ? ' is-selected' : ''}"${recordIdPreviewAttr}><div class="row-select-cell"><span class="row-index-label">${rowIndexText}</span><label class="row-checkbox-wrapper"><input type="${inputType}" class="row-checkbox"${inputNameAttr}${selectionScopeAttr} data-record-id="${recordId}" ${isChecked ? 'checked' : ''} onchange="window._tableDetail.toggleRowSelection(this)" onclick="event.stopPropagation()"></label></div></td>`;
    for (const [fieldIndex, field] of visibleFields.entries()) {
        const fieldName = field.field_name || '';
        const colKey = getFieldColumnKey(field);
        const cellValue = resolveFieldValueFromRecord(record, field);
        const widthStyle = colWidths[colKey] ? `width:${colWidths[colKey]}px;` : '';
        const treeDepth = Number(record?.__tree_depth || 0);
        const hasChildren = Boolean(record?.__tree_has_children);
        const isCollapsed = Boolean(record?.__tree_is_collapsed);
        const cellClasses = [];
        if (field.cellClassName) {
            cellClasses.push(field.cellClassName);
        }
        if (fieldIndex === 0) {
            cellClasses.push('tree-cell-td');
        }
        const cellClassAttr = cellClasses.length > 0 ? ` class="${cellClasses.join(' ')}"` : '';
        const cellStyleAttr = fieldIndex === 0
            ? ` style="${widthStyle}--tree-depth:${treeDepth};"`
            : (widthStyle ? ` style="${widthStyle}"` : '');
        const recordKey = escapeHtml(record.record_id || '');
        const fieldKey = escapeHtml(fieldName);
        const previewText = getCellDisplayText(cellValue, field);
        const previewAttr = previewText ? ` data-preview-text="${encodeCellPreviewText(previewText)}"` : '';
        const clickEditAttr = !pickerMode && canFieldOpenCellModal(field)
            ? ` onclick="window._tableDetail.handleCellDoubleClick('${recordKey}', '${fieldKey}')"`
            : '';
        const renderedCellValue = renderCellValue(cellValue, field);
        const cellContent = renderedCellValue || (previewText ? escapeHtml(formatCellRawValue(cellValue) || '') : '');
        const treeToggleHtml = hasChildren
            ? `<span class="tree-toggle-gutter" data-record-id="${recordId}" style="--tree-depth:${treeDepth};"><button type="button" class="tree-toggle-btn ${isCollapsed ? 'is-collapsed' : 'is-expanded'}" onclick="window._tableDetail.toggleTreeRecord('${recordKey}'); event.stopPropagation();">${isCollapsed ? '›' : '⌄'}</button></span>`
            : `<span class="tree-toggle-gutter is-spacer" style="--tree-depth:${treeDepth};" aria-hidden="true"></span>`;
        const treeGuideLinesHtml = Array.from({ length: treeDepth }, (_, index) => `<span class="tree-guide-line" style="--tree-guide-index:${index};"></span>`).join('');
        const treeTailGuideHtml = hasChildren && !isCollapsed ? `<span class="tree-guide-line tree-guide-line-tail" style="--tree-guide-index:${treeDepth};"></span>` : '';
        const treeGuideHtml = fieldIndex === 0 && (treeDepth > 0 || hasChildren)
            ? `<span class="tree-guide-lines" style="--tree-depth:${treeDepth};" aria-hidden="true">${treeGuideLinesHtml}${treeTailGuideHtml}</span>`
            : '';
        const contentHtml = fieldIndex === 0
            ? `${treeGuideHtml}<div class="tree-cell-content" style="--tree-depth:${treeDepth};">${treeToggleHtml}<span class="tree-cell-value">${cellContent}</span></div>`
            : cellContent;
        html += `<td${cellClassAttr}${previewAttr}${cellStyleAttr}${clickEditAttr}>${contentHtml}</td>`;
    }
    if (!pickerMode) {
        html += `<td class="action-col">
            <button class="btn-edit-row" onclick="window._tableDetail.editRow('${recordId}')" title="编辑">✏️</button>
            <button class="btn-delete-row" onclick="window._tableDetail.deleteRow('${recordId}')" title="删除">🗑</button>
        </td>`;
    }
    html += '</tr>';
    return html;
}

// 追加行（懒加载）
function appendRows(newRecords) {
    if (!newRecords || newRecords.length === 0) return;
    const appendedRecords = prepareLoadedRecords(newRecords, getNextSourceOrderIndex(records));
    records = buildTreeOrderedRecords(records.concat(appendedRecords));
    renderTableViews();
}

// 更新底部状态栏
function updateStatusBar() {
    const bar = document.getElementById('statusBar');
    if (!bar) return;
    bar.textContent = `共 ${totalRecords} 条记录，已加载 ${records.length} 条${hasMore ? '，自动加载中' : '，已全部加载'}`;

    const endTip = document.getElementById('tableEndTip');
    if (endTip) {
        endTip.style.display = hasMore ? 'none' : 'block';
    }
}

// 从记录中获取指定字段的值
function getCellValue(fields, fieldName) {
    if (!fieldName) return '';
    if (fieldName === 'record_id') {
        return fields && fields.record_id ? fields.record_id : '';
    }
    if (!fields) return '';
    const value = fields[fieldName];
    if (value === null || value === undefined) return '';
    return value;
}

function toggleTreeRecord(recordId) {
    if (!recordId) {
        return;
    }
    const targetRecord = records.find(record => record && record.record_id === recordId);
    if (!targetRecord || !targetRecord.__tree_has_children) {
        return;
    }
    if (collapsedTreeRecordIds.has(recordId)) {
        collapsedTreeRecordIds.delete(recordId);
    } else {
        collapsedTreeRecordIds.add(recordId);
    }
    persistTreeCollapseState();
    renderTableViews();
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
    resetPageSizeStrategy();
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

    const configurableFields = getFields(true).filter(isFieldVisibleInConfig);
    let html = '<div class="field-config-list">';
    for (const field of configurableFields) {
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
    renderTableViews();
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

    const filterFields = getFields(true).filter(canFieldUseClientFilter);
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
                        ${filterFields.map(f => `<option value="${escapeHtml(f.field_name)}" ${cond.field_name === f.field_name ? 'selected' : ''}>${escapeHtml(f.field_name)}</option>`).join('')}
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
    resetPageSizeStrategy();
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

function resolveFieldValueForFormSource(source, field) {
    if (!field) {
        return '';
    }
    if (source && typeof source === 'object' && !Array.isArray(source) && ('fields' in source || 'record_id' in source)) {
        const value = resolveFieldValueFromRecord(source, field);
        return value === '' || value === null || value === undefined ? '' : value;
    }
    const fieldName = field.field_name || '';
    const value = source && typeof source === 'object' ? source[fieldName] : '';
    return value === '' || value === null || value === undefined ? '' : value;
}

function resolveRecordIdForFormSource(source) {
    if (source && typeof source === 'object' && !Array.isArray(source) && typeof source.record_id === 'string') {
        return source.record_id;
    }
    return '';
}

function buildRecordForm(containerEl, source, includeVirtual = false) {
    const virtualFields = includeVirtual ? getFields(true).filter(isFieldVisibleInForm) : [];
    const realFields = getFields();
    const formRecordId = resolveRecordIdForFormSource(source);

    let formHtml = '';
    for (const field of virtualFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const fieldValue = resolveFieldValueForFormSource(source, field);
        const capabilities = getFieldCapabilities(field || {});
        formHtml += `
            <div class="form-group" data-editor-type="${escapeHtml(capabilities.editorType || 'text')}">
                <label class="form-label">${fieldName}</label>
                ${buildSharedFieldWidgetHtml(field, fieldValue, { editable: false, scope: 'drawer', recordId: formRecordId })}
            </div>
        `;
    }
    for (const field of realFields) {
        const fieldName = escapeHtml(field.field_name || '');
        const fieldType = escapeHtml(field.type || '');
        const fieldValue = resolveFieldValueForFormSource(source, field);
        const capabilities = getFieldCapabilities(field || {});
        formHtml += `
            <div class="form-group" data-editor-type="${escapeHtml(capabilities.editorType || 'text')}">
                <label class="form-label">${fieldName} <span style="color:#999;font-weight:normal;">(${fieldType})</span></label>
                ${buildSharedFieldWidgetHtml(field, fieldValue, { editable: true, scope: 'drawer', recordId: formRecordId })}
            </div>
        `;
    }
    containerEl.innerHTML = formHtml;

    containerEl.querySelectorAll('[data-field-widget]').forEach(widgetEl => {
        const fieldName = widgetEl.getAttribute('data-field-name') || '';
        const field = getFieldByName(fieldName, true);
        if (!field) {
            return;
        }
        hydrateSharedFieldWidget(widgetEl, field, resolveFieldValueForFormSource(source, field));
    });
}

function resolveFieldWriteStrategy(field) {
    const capabilities = getFieldCapabilities(field || {});
    if (capabilities.editorType === 'text') {
        return 'plain_text';
    }
    if (capabilities.editorType === 'email' || capabilities.editorType === 'tel') {
        return 'plain_string';
    }
    if (capabilities.editorType === 'url') {
        return 'url_object';
    }
    return null;
}

function convertFieldValueToEditorValue(field, value) {
    const strategy = resolveFieldWriteStrategy(field);
    if (strategy === 'plain_text' || strategy === 'plain_string') {
        return getPlainTextFromCellValue(value, field) || '';
    }
    if (strategy === 'url_object') {
        if (!value) return { link: '', text: '' };
        if (typeof value === 'string') return { link: value, text: value };
        return { link: value.link || value.url || '', text: value.text || value.link || value.url || '' };
    }
    return value;
}

function convertEditorValueToFieldValue(field, editorValue, originalValue = '') {
    const strategy = resolveFieldWriteStrategy(field);
    if (strategy === 'plain_text' || strategy === 'plain_string') {
        return typeof editorValue === 'string' ? editorValue : '';
    }
    if (strategy === 'url_object') {
        const url = typeof editorValue === 'string' ? editorValue.trim() : '';
        if (!url) return '';
        return { link: url, text: url };
    }
    return buildTextareaEditorValue(editorValue, originalValue);
}

// 附件值归一化
// 统一把接口返回值和上传后的前端值整理成可编辑结构
function normalizeAttachmentItems(value) {
    if (!value) {
        return [];
    }
    const list = Array.isArray(value) ? value : [value];
    return list
        .filter(item => item && typeof item === 'object')
        .map(item => ({
            file_token: item.file_token || '',
            name: item.name || item.file_name || '附件',
            type: item.type || item.mime_type || '',
            size: item.size || 0,
            url: item.url || item.tmp_url || '',
            tmp_url: item.tmp_url || item.url || '',
        }));
}

function cloneAttachmentItems(items) {
    return normalizeAttachmentItems(items).map(item => ({ ...item }));
}

function convertAttachmentItemsToWriteValue(items) {
    return normalizeAttachmentItems(items).map(item => {
        if (item.file_token) {
            return { file_token: item.file_token };
        }
        return item;
    });
}

function normalizeUserFieldItems(value) {
    if (!value) {
        return [];
    }
    const list = Array.isArray(value) ? value : [value];
    const seenIds = new Set();
    return list
        .filter(item => item && typeof item === 'object')
        .map(item => {
            const openId = String(item.open_id || item.id || '').trim();
            const userId = String(item.user_id || '').trim();
            const id = openId || userId;
            if (!id || seenIds.has(id)) {
                return null;
            }
            seenIds.add(id);
            const name = String(item.name || item.en_name || userId || id).trim() || id;
            const avatar = item.avatar && typeof item.avatar === 'object' ? item.avatar : {};
            return {
                id,
                open_id: openId || id,
                user_id: userId,
                name,
                en_name: String(item.en_name || '').trim(),
                email: String(item.email || '').trim(),
                avatar_url: String(item.avatar_url || avatar.avatar_72 || avatar.avatar_240 || avatar.avatar_origin || '').trim(),
            };
        })
        .filter(Boolean);
}

function cloneUserFieldItems(items) {
    return normalizeUserFieldItems(items).map(item => ({ ...item }));
}

function isMultiPersonField(field = {}) {
    return Boolean(field?.property?.multiple);
}

function buildUserFieldWriteValue(items, field = {}) {
    const normalizedItems = cloneUserFieldItems(items);
    const finalItems = isMultiPersonField(field) ? normalizedItems : normalizedItems.slice(0, 1);
    return finalItems.length > 0 ? finalItems.map(item => ({ id: item.id })) : null;
}

function getUserAvatarInitial(name = '') {
    const text = String(name || '').trim();
    return escapeHtml(text ? text.charAt(0).toUpperCase() : '人');
}

function renderUserAvatar(user, size = 'md') {
    const avatarUrl = String(user?.avatar_url || '').trim();
    const className = `cell-edit-user-avatar cell-edit-user-avatar-${escapeHtml(size)}`;
    if (avatarUrl) {
        return `<img class="${className}" src="${escapeHtml(avatarUrl)}" alt="${escapeHtml(user?.name || '成员')}" />`;
    }
    return `<span class="${className} is-fallback" aria-hidden="true">${getUserAvatarInitial(user?.name || '')}</span>`;
}

async function searchFeishuUsers(keyword) {
    const trimmedKeyword = String(keyword || '').trim();
    if (!trimmedKeyword) {
        return [];
    }
    const result = await feishuProxyApiSilent(buildFeishuProxyRequest('contactUserSearch', {
        query: {
            query: trimmedKeyword,
            page_size: '20',
        },
    }));
    const items = result.data && Array.isArray(result.data.users) ? result.data.users : [];
    return normalizeUserFieldItems(items);
}

function closeUserFieldDropdown(widgetEl, options = {}) {
    if (!widgetEl) {
        return false;
    }
    const { clearKeyword = false } = options;
    const wasOpen = Boolean(widgetEl._userDropdownOpen);
    if (widgetEl._userSearchTimer) {
        clearTimeout(widgetEl._userSearchTimer);
        widgetEl._userSearchTimer = null;
    }
    widgetEl._userDropdownOpen = false;
    widgetEl._userSearchLoading = false;
    widgetEl._userSearchError = '';
    widgetEl._userSearchResults = clearKeyword ? [] : (widgetEl._userSearchResults || []);
    if (clearKeyword) {
        widgetEl._userSearchKeyword = '';
    }
    const dropdownEl = widgetEl.querySelector('[data-user-dropdown]');
    if (dropdownEl) {
        dropdownEl.innerHTML = '';
        dropdownEl.hidden = true;
    }
    const inputEl = widgetEl.querySelector('[data-user-search-input]');
    if (inputEl && clearKeyword) {
        inputEl.value = '';
    }
    return wasOpen;
}

function closeAllUserFieldDropdowns(options = {}) {
    let closed = false;
    document.querySelectorAll('[data-user-editor]').forEach(widgetEl => {
        closed = closeUserFieldDropdown(widgetEl, options) || closed;
    });
    return closed;
}

function dispatchUserFieldWidgetChange(widgetEl) {
    widgetEl.dispatchEvent(new Event('change', { bubbles: true }));
}

function serializeFieldValueForWrite(field, value) {
    const capabilities = getFieldCapabilities(field || {});
    if (capabilities.editorType === 'user-picker') {
        return buildUserFieldWriteValue(value, field);
    }
    if (capabilities.editorType === 'relation-picker' && isParentRelationEditableField(field)) {
        return buildRelationFieldWriteValue(getRelationRecordIds(value).slice(0, 1));
    }
    if (capabilities.editorType === 'attachment') {
        return convertAttachmentItemsToWriteValue(value);
    }
    if (capabilities.editorType === 'tel' && typeof value === 'string' && value.trim() === '') {
        return null;
    }
    if (capabilities.editorType === 'url') {
        if (typeof value === 'string') {
            const link = value.trim();
            return link ? { link, text: link } : null;
        }
        if (!value || typeof value !== 'object') {
            return null;
        }
        const link = String(value.link || value.url || '').trim();
        const text = String(value.text || value.name || link).trim();
        return link ? { link, text: text || link } : null;
    }
    return value;
}

function serializeRecordFieldsForWrite(fields) {
    const result = {};
    Object.entries(fields || {}).forEach(([fieldName, value]) => {
        const field = getFieldByName(fieldName, true);
        result[fieldName] = serializeFieldValueForWrite(field, value);
    });
    return result;
}

function isImageAttachmentFile(fileName = '') {
    return /\.(png|jpe?g|gif|webp|bmp|svg)$/i.test(fileName);
}

function resolveAttachmentParentType(fileName = '') {
    return isImageAttachmentFile(fileName) ? 'bitable_image' : 'bitable_file';
}

function buildAttachmentUploadItem(file, fileToken) {
    return {
        file_token: fileToken || '',
        name: file?.name || '附件',
        type: file?.type || '',
        size: file?.size || 0,
        url: '',
        tmp_url: '',
    };
}

function buildUploadPrepareBody(file, tableToken) {
    const parentType = resolveAttachmentParentType(file?.name || '');
    return {
        file_name: file.name,
        parent_type: parentType,
        parent_node: tableToken,
        size: file.size,
        extra: JSON.stringify({ drive_route_token: tableToken }),
    };
}

async function uploadAttachmentFile(file, tableToken, onProgress) {
    if (!(file instanceof File)) {
        throw new Error('未获取到有效文件');
    }
    if (!tableToken) {
        throw new Error('缺少表格 Token');
    }
    if (file.size <= UPLOAD_ALL_MAX_SIZE) {
        onProgress?.(`正在上传 ${file.name}`);
        const formData = new FormData();
        formData.append('type', 'UploadAll');
        formData.append('table_token', tableToken);
        formData.append('parent_type', resolveAttachmentParentType(file.name));
        formData.append('file', file, file.name);
        const data = await feishuUploadApi(formData);
        if (!data.file_token) {
            throw new Error('上传成功但未返回 file_token');
        }
        return buildAttachmentUploadItem(file, data.file_token);
    }

    onProgress?.(`正在预上传 ${file.name}`);
    const prepareResult = await feishuProxyApi(buildFeishuProxyRequest('driveMediaUploadPrepare', {
        body: buildUploadPrepareBody(file, tableToken),
    }));
    const prepareData = prepareResult.data || {};
    const uploadId = prepareData.upload_id || '';
    const blockSize = Number(prepareData.block_size || 0);
    const blockNum = Number(prepareData.block_num || 0);
    if (!uploadId || blockSize <= 0 || blockNum <= 0) {
        throw new Error('预上传成功但返回参数不完整');
    }

    let finalFileToken = '';
    for (let seq = 0; seq < blockNum; seq += 1) {
        const start = seq * blockSize;
        const end = Math.min(start + blockSize, file.size);
        const chunk = file.slice(start, end);
        onProgress?.(`正在上传 ${file.name}（${seq + 1}/${blockNum}）`);
        const formData = new FormData();
        formData.append('type', 'UploadMultipart');
        formData.append('table_token', tableToken);
        formData.append('upload_id', uploadId);
        formData.append('seq', String(seq));
        formData.append('block_num', String(blockNum));
        formData.append('file', chunk, file.name);
        const data = await feishuUploadApi(formData);
        if (data.done && data.file_token) {
            finalFileToken = data.file_token;
        }
    }

    if (!finalFileToken) {
        throw new Error('分片上传完成但未返回 file_token');
    }
    return buildAttachmentUploadItem(file, finalFileToken);
}

function renderSharedCellValue(value, field, emptyText = '空') {
    const html = renderCellValue(value, field);
    return html || `<span class="cell-empty-value">${escapeHtml(emptyText)}</span>`;
}

function buildSharedFieldWidgetHtml(field, value, options = {}) {
    const { editable = false, scope = 'drawer', recordId = '' } = options;
    const fieldName = escapeHtml(field?.field_name || '');
    const capabilities = getFieldCapabilities(field || {});
    const editState = capabilities.editState || getFieldEditState(field || {});
    const allowParentRelationEdit = editable && Boolean(recordId) && isParentRelationEditableField(field);
    const canEdit = capabilities.editorType === 'relation-picker'
        ? allowParentRelationEdit
        : (editable && editState.status === 'editable');
    const mode = canEdit ? 'editable' : 'readonly';
    const shouldHideReadonlyTip = editState.reason === 'semantic_readonly' || allowParentRelationEdit;
    const tipHtml = editable && !canEdit && !shouldHideReadonlyTip
        ? `<div class="cell-edit-tip">${escapeHtml(editState.message || '该字段当前不可编辑')}</div>`
        : '';

    return `
        <div class="shared-field-widget shared-field-widget-${mode}" data-field-widget data-field-name="${fieldName}" data-editor-type="${escapeHtml(capabilities.editorType || 'text')}" data-scope="${escapeHtml(scope)}" data-record-id="${escapeHtml(recordId)}" data-editable="${canEdit ? 'true' : 'false'}">
            ${canEdit ? buildEditableFieldWidgetControlHtml(field, capabilities) : renderSharedCellValue(value, field)}
            ${tipHtml}
        </div>
    `;
}

function buildEditableFieldWidgetControlHtml(field, capabilities) {
    const options = Array.isArray(field?.property?.options) ? field.property.options : [];
    const choiceName = `field-choice-${encodeURIComponent(field?.field_name || 'field')}`;

    if (capabilities.editorType === 'single-select') {
        return `
            <div class="shared-field-option-list" data-field-input>
                <label class="shared-field-option">
                    <input type="radio" class="shared-field-choice-input" data-editor-control="single-select" name="${choiceName}" data-option-value="" />
                    <span class="shared-field-option-visual shared-field-option-empty">空</span>
                </label>
                ${options.map(option => `<label class="shared-field-option"><input type="radio" class="shared-field-choice-input" data-editor-control="single-select" name="${choiceName}" data-option-value="${escapeHtml(option.name || '')}" /><span class="shared-field-option-visual">${renderSharedCellValue(option.name || '', field, option.name || '')}</span></label>`).join('')}
            </div>
        `;
    }

    if (capabilities.editorType === 'multi-select') {
        return `
            <div class="shared-field-option-list" data-field-input>
                ${options.map(option => `<label class="shared-field-option"><input type="checkbox" class="shared-field-choice-input" data-editor-control="multi-select" data-option-value="${escapeHtml(option.name || '')}" /><span class="shared-field-option-visual">${renderSharedCellValue(option.name || '', field, option.name || '')}</span></label>`).join('')}
            </div>
        `;
    }

    if (capabilities.editorType === 'datetime') {
        const inputType = shouldUseDateTimeInput(field) ? 'datetime-local' : 'date';
        return `<input class="form-input cell-edit-input" data-editor-control="datetime" type="${inputType}" />`;
    }

    if (capabilities.editorType === 'checkbox') {
        return `
            <label class="cell-edit-checkbox-row">
                <input class="cell-edit-checkbox" data-editor-control="checkbox" type="checkbox" />
                <span class="cell-checkbox-box cell-edit-checkbox-box" aria-hidden="true"></span>
            </label>
        `;
    }

    if (capabilities.editorType === 'number' || capabilities.editorType === 'progress' || capabilities.editorType === 'rating') {
        return `<input class="form-input cell-edit-input" data-editor-control="number" type="number" />`;
    }

    if (capabilities.editorType === 'email' || capabilities.editorType === 'tel') {
        return `<input class="form-input cell-edit-input" data-editor-control="${escapeHtml(capabilities.editorType)}" type="${escapeHtml(capabilities.editorType)}" />`;
    }

    if (capabilities.editorType === 'user-picker') {
        return `
            <div class="cell-edit-user" data-user-editor>
                <div class="cell-edit-user-list" data-user-list></div>
                <div class="cell-edit-user-search">
                    <input class="form-input cell-edit-input cell-edit-user-input" data-user-search-input type="text" placeholder="搜索人员" autocomplete="off" />
                    <div class="cell-edit-user-dropdown" data-user-dropdown hidden></div>
                </div>
            </div>
        `;
    }

    if (capabilities.editorType === 'url') {
        return `
            <div class="cell-edit-url-group">
                <div class="cell-edit-url-row">
                    <label class="cell-edit-url-label">链接地址</label>
                    <input class="form-input cell-edit-input" data-editor-control="url-link" type="url" placeholder="https://" />
                </div>
                <div class="cell-edit-url-row">
                    <label class="cell-edit-url-label">显示文本</label>
                    <input class="form-input cell-edit-input" data-editor-control="url-text" type="text" placeholder="可选，留空则用链接地址" />
                </div>
            </div>
        `;
    }

    if (capabilities.editorType === 'relation-picker' && isParentRelationEditableField(field)) {
        return `
            <div class="cell-edit-parent-relation" data-parent-relation-editor>
                <div class="cell-edit-parent-relation-current" data-parent-relation-current></div>
                <button type="button" class="cell-edit-parent-relation-trigger" data-parent-relation-trigger>选择父记录</button>
            </div>
        `;
    }

    if (capabilities.editorType === 'attachment') {
        return `
            <div class="cell-edit-attachment" data-attachment-editor>
                <input class="cell-edit-attachment-input" data-attachment-input type="file" multiple />
                <div class="cell-edit-attachment-list" data-attachment-list></div>
                <button type="button" class="cell-edit-attachment-trigger" data-attachment-trigger>+ 添加本地文件</button>
                <div class="cell-edit-attachment-status" data-attachment-status>拖拽文件到这里，或点击上方按钮上传</div>
            </div>
        `;
    }

    return `<textarea class="form-input cell-edit-textarea" data-editor-control="textarea" rows="1"></textarea>`;
}

function renderParentRelationFieldWidget(widgetEl) {
    const currentEl = widgetEl.querySelector('[data-parent-relation-current]');
    const triggerEl = widgetEl.querySelector('[data-parent-relation-trigger]');
    if (!currentEl || !triggerEl) {
        return;
    }

    const field = widgetEl._field || getFieldByName(widgetEl.getAttribute('data-field-name') || '', true) || {};
    const relationValue = widgetEl._parentRelationValue || buildRelationFieldWriteValue([]);
    const recordIds = getRelationRecordIds(relationValue);
    const parentRecordId = recordIds[0] || '';
    const displayText = getRelationDisplayTextByRecordId(parentRecordId) || parentRecordId;

    currentEl.innerHTML = parentRecordId
        ? `
            <div class="cell-edit-parent-relation-entry">
                <div class="cell-edit-parent-relation-chip">
                    <div class="cell-edit-parent-relation-value">${renderSharedCellValue(buildRelationFieldWriteValue([parentRecordId]), field, '')}</div>
                    <button type="button" class="cell-edit-parent-relation-clear" data-parent-relation-clear aria-label="删除父记录">×</button>
                </div>
            </div>
        `
        : '<div class="cell-edit-parent-relation-empty">未设置父记录</div>';

    triggerEl.textContent = '选择父记录';
    triggerEl.disabled = false;
    widgetEl._parentRelationDisplayText = displayText;
}

function bindParentRelationFieldWidget(widgetEl) {
    const triggerEl = widgetEl.querySelector('[data-parent-relation-trigger]');
    const clearEl = widgetEl.querySelector('[data-parent-relation-clear]');
    if (triggerEl) {
        triggerEl.onclick = () => {
            openParentRecordPickerModal(widgetEl);
        };
    }
    if (clearEl) {
        clearEl.onclick = () => {
            widgetEl._parentRelationValue = buildRelationFieldWriteValue([]);
            widgetEl._parentRelationDisplayText = '';
            renderParentRelationFieldWidget(widgetEl);
            bindParentRelationFieldWidget(widgetEl);
            widgetEl.dispatchEvent(new Event('change', { bubbles: true }));
        };
    }
}

function renderUserFieldWidget(widgetEl) {
    const field = widgetEl._field || {};
    const listEl = widgetEl.querySelector('[data-user-list]');
    const inputEl = widgetEl.querySelector('[data-user-search-input]');
    const dropdownEl = widgetEl.querySelector('[data-user-dropdown]');
    if (!listEl || !inputEl || !dropdownEl) {
        return;
    }

    const selectedItems = cloneUserFieldItems(widgetEl._userItems || []);
    const selectedIds = new Set(selectedItems.map(item => item.id));
    const isMultiple = isMultiPersonField(field);
    const keyword = String(widgetEl._userSearchKeyword || '');
    const loading = Boolean(widgetEl._userSearchLoading);
    const errorText = String(widgetEl._userSearchError || '');
    const results = cloneUserFieldItems(widgetEl._userSearchResults || []);
    const isOpen = Boolean(widgetEl._userDropdownOpen);

    // 只在人员列表真正变化时才重渲染，避免搜索时头像抖动
    const listKey = selectedItems.map(i => i.id).join(',');
    if (widgetEl._userListCacheKey !== listKey) {
        widgetEl._userListCacheKey = listKey;
        listEl.innerHTML = selectedItems.length > 0
            ? renderPersonCards(selectedItems, { editable: true })
            : `<div class="cell-edit-user-empty">${isMultiple ? '暂无人员' : '未选择人员'}</div>`;
    }

    if (inputEl.value !== keyword) {
        inputEl.value = keyword;
    }
    inputEl.placeholder = isMultiple ? '搜索并添加人员' : '搜索人员';

    let dropdownHtml = '';
    if (loading) {
        dropdownHtml = '<div class="cell-edit-user-dropdown-state">搜索中...</div>';
    } else if (errorText) {
        dropdownHtml = `<div class="cell-edit-user-dropdown-state is-error">${escapeHtml(errorText)}</div>`;
    } else if (keyword.trim() && results.length === 0) {
        dropdownHtml = '<div class="cell-edit-user-dropdown-state">未找到匹配人员</div>';
    } else if (results.length > 0) {
        dropdownHtml = results.map(user => {
            const isSelected = selectedIds.has(user.id);
            return `
                <button type="button" class="cell-edit-user-result-item${isSelected ? ' is-selected' : ''}" data-user-result-id="${escapeHtml(user.id)}">
                    <span class="cell-edit-user-result-main">
                        ${renderUserAvatar(user, 'sm')}
                        <span class="cell-edit-user-result-name">${escapeHtml(user.name || user.id || '成员')}</span>
                    </span>
                    <span class="cell-edit-user-result-status">${isSelected ? '已选择' : '选择'}</span>
                </button>
            `;
        }).join('');
    }

    dropdownEl.innerHTML = dropdownHtml;
    dropdownEl.hidden = !(isOpen && dropdownHtml);
}

function bindUserFieldWidget(widgetEl) {
    const inputEl = widgetEl.querySelector('[data-user-search-input]');
    if (inputEl) {
        inputEl.onfocus = () => {
            closeAllUserFieldDropdowns();
            if ((widgetEl._userSearchKeyword || '').trim()) {
                widgetEl._userDropdownOpen = true;
                renderUserFieldWidget(widgetEl);
                bindUserFieldWidget(widgetEl);
            }
        };
        inputEl.oninput = () => {
            const keyword = inputEl.value;
            widgetEl._userSearchKeyword = keyword;
            widgetEl._userSearchError = '';
            if (widgetEl._userSearchTimer) {
                clearTimeout(widgetEl._userSearchTimer);
                widgetEl._userSearchTimer = null;
            }
            if (!keyword.trim()) {
                widgetEl._userSearchLoading = false;
                widgetEl._userSearchResults = [];
                widgetEl._userDropdownOpen = false;
                renderUserFieldWidget(widgetEl);
                bindUserFieldWidget(widgetEl);
                return;
            }
            widgetEl._userDropdownOpen = true;
            widgetEl._userSearchLoading = true;
            renderUserFieldWidget(widgetEl);
            bindUserFieldWidget(widgetEl);
            const requestId = Number(widgetEl._userSearchRequestId || 0) + 1;
            widgetEl._userSearchRequestId = requestId;
            widgetEl._userSearchTimer = setTimeout(async () => {
                try {
                    const result = await searchFeishuUsers(keyword);
                    if (widgetEl._userSearchRequestId !== requestId || (widgetEl._userSearchKeyword || '') !== keyword) {
                        return;
                    }
                    widgetEl._userSearchResults = result;
                    widgetEl._userSearchError = '';
                } catch (error) {
                    if (widgetEl._userSearchRequestId !== requestId || (widgetEl._userSearchKeyword || '') !== keyword) {
                        return;
                    }
                    console.error('搜索人员失败:', error);
                    widgetEl._userSearchResults = [];
                    widgetEl._userSearchError = error.message || '搜索失败';
                } finally {
                    if (widgetEl._userSearchRequestId !== requestId || (widgetEl._userSearchKeyword || '') !== keyword) {
                        return;
                    }
                    widgetEl._userSearchLoading = false;
                    renderUserFieldWidget(widgetEl);
                    bindUserFieldWidget(widgetEl);
                }
            }, 300);
        };
        inputEl.onkeydown = (event) => {
            if (event.key === 'Escape' && widgetEl._userDropdownOpen) {
                event.preventDefault();
                event.stopPropagation();
                closeUserFieldDropdown(widgetEl);
            }
        };
    }

    widgetEl.querySelectorAll('[data-user-remove]').forEach(removeBtn => {
        removeBtn.onclick = () => {
            const index = Number(removeBtn.getAttribute('data-user-remove'));
            const items = cloneUserFieldItems(widgetEl._userItems || []);
            if (Number.isNaN(index) || index < 0 || index >= items.length) {
                return;
            }
            items.splice(index, 1);
            widgetEl._userItems = items;
            renderUserFieldWidget(widgetEl);
            bindUserFieldWidget(widgetEl);
            dispatchUserFieldWidgetChange(widgetEl);
        };
    });

    widgetEl.querySelectorAll('[data-user-result-id]').forEach(resultBtn => {
        resultBtn.onclick = () => {
            const userId = String(resultBtn.getAttribute('data-user-result-id') || '').trim();
            if (!userId) {
                return;
            }
            const matchedUser = cloneUserFieldItems(widgetEl._userSearchResults || []).find(item => item.id === userId);
            if (!matchedUser) {
                return;
            }
            const field = widgetEl._field || {};
            const nextItems = isMultiPersonField(field)
                ? (() => {
                    const currentItems = cloneUserFieldItems(widgetEl._userItems || []);
                    return currentItems.some(item => item.id === matchedUser.id) ? currentItems : [...currentItems, matchedUser];
                })()
                : [matchedUser];
            widgetEl._userItems = nextItems;
            widgetEl._userSearchKeyword = '';
            widgetEl._userSearchResults = [];
            widgetEl._userSearchError = '';
            widgetEl._userSearchLoading = false;
            widgetEl._userDropdownOpen = false;
            renderUserFieldWidget(widgetEl);
            bindUserFieldWidget(widgetEl);
            dispatchUserFieldWidgetChange(widgetEl);
        };
    });
}

function renderAttachmentFieldWidget(widgetEl) {
    const items = cloneAttachmentItems(widgetEl._attachmentItems || []);
    const isUploading = Boolean(widgetEl._attachmentUploading);
    const listEl = widgetEl.querySelector('[data-attachment-list]');
    const statusEl = widgetEl.querySelector('[data-attachment-status]');
    const inputEl = widgetEl.querySelector('[data-attachment-input]');
    const triggerEl = widgetEl.querySelector('[data-attachment-trigger]');
    if (!listEl || !statusEl || !inputEl || !triggerEl) {
        return;
    }

    widgetEl.setAttribute('data-uploading', isUploading ? 'true' : 'false');
    inputEl.disabled = isUploading;
    triggerEl.disabled = isUploading;

    listEl.innerHTML = items.length > 0
        ? renderAttachmentCards(items, { editable: true })
        : '<div class="cell-edit-attachment-empty">暂无文件</div>';

    listEl.querySelectorAll('[data-attachment-remove]').forEach(btn => {
        btn.disabled = isUploading;
    });

    if (widgetEl._attachmentStatusText) {
        statusEl.textContent = widgetEl._attachmentStatusText;
    } else {
        statusEl.textContent = isUploading ? '文件上传中，请稍候...' : '拖拽文件到这里，或点击上方按钮上传';
    }
}

function dispatchAttachmentWidgetChange(widgetEl) {
    widgetEl.dispatchEvent(new Event('change', { bubbles: true }));
}

function bindAttachmentFieldWidget(widgetEl) {
    const inputEl = widgetEl.querySelector('[data-attachment-input]');
    const triggerEl = widgetEl.querySelector('[data-attachment-trigger]');
    const editorEl = widgetEl.querySelector('[data-attachment-editor]');
    if (!inputEl || !triggerEl || !editorEl) {
        return;
    }

    triggerEl.onclick = () => {
        if (!widgetEl._attachmentUploading) {
            inputEl.click();
        }
    };

    inputEl.onchange = async () => {
        const files = Array.from(inputEl.files || []);
        inputEl.value = '';
        if (files.length === 0) {
            return;
        }
        await handleAttachmentFilesSelected(widgetEl, files);
    };

    editorEl.ondragover = (event) => {
        event.preventDefault();
        if (!widgetEl._attachmentUploading) {
            editorEl.classList.add('is-dragover');
        }
    };
    editorEl.ondragleave = (event) => {
        if (!editorEl.contains(event.relatedTarget)) {
            editorEl.classList.remove('is-dragover');
        }
    };
    editorEl.ondrop = async (event) => {
        event.preventDefault();
        editorEl.classList.remove('is-dragover');
        if (widgetEl._attachmentUploading) {
            return;
        }
        const files = Array.from(event.dataTransfer?.files || []);
        if (files.length === 0) {
            return;
        }
        await handleAttachmentFilesSelected(widgetEl, files);
    };

    for (const removeBtn of widgetEl.querySelectorAll('[data-attachment-remove]')) {
        removeBtn.onclick = () => {
            if (widgetEl._attachmentUploading) {
                return;
            }
            const index = Number(removeBtn.getAttribute('data-attachment-remove'));
            const items = cloneAttachmentItems(widgetEl._attachmentItems || []);
            if (Number.isNaN(index) || index < 0 || index >= items.length) {
                return;
            }
            items.splice(index, 1);
            widgetEl._attachmentItems = items;
            widgetEl._attachmentStatusText = '';
            renderAttachmentFieldWidget(widgetEl);
            bindAttachmentFieldWidget(widgetEl);
            dispatchAttachmentWidgetChange(widgetEl);
        };
    }
}

async function handleAttachmentFilesSelected(widgetEl, files) {
    if (widgetEl._attachmentUploading) {
        return;
    }

    widgetEl._attachmentUploading = true;
    renderAttachmentFieldWidget(widgetEl);
    bindAttachmentFieldWidget(widgetEl);

    try {
        const nextItems = cloneAttachmentItems(widgetEl._attachmentItems || []);
        for (let index = 0; index < files.length; index += 1) {
            const file = files[index];
            const uploadedItem = await uploadAttachmentFile(file, currentAppToken, (message) => {
                widgetEl._attachmentStatusText = `${message}（${index + 1}/${files.length}）`;
                renderAttachmentFieldWidget(widgetEl);
            });
            nextItems.push(uploadedItem);
            widgetEl._attachmentItems = nextItems;
            renderAttachmentFieldWidget(widgetEl);
        }
        widgetEl._attachmentStatusText = `已上传 ${files.length} 个文件`;
        showToast('文件上传成功', 'success');
        dispatchAttachmentWidgetChange(widgetEl);
    } catch (error) {
        console.error('上传附件失败:', error);
        widgetEl._attachmentStatusText = error.message || '上传失败';
        showToast(widgetEl._attachmentStatusText, 'error');
    } finally {
        widgetEl._attachmentUploading = false;
        renderAttachmentFieldWidget(widgetEl);
        bindAttachmentFieldWidget(widgetEl);
    }
}

function hydrateSharedFieldWidget(widgetEl, field, value) {
    const capabilities = getFieldCapabilities(field || {});
    const canEdit = widgetEl.getAttribute('data-editable') === 'true';
    widgetEl._originalValue = value;
    widgetEl._field = field;

    if (!canEdit || capabilities.editState?.status !== 'editable') {
        return;
    }

    if (capabilities.editorType === 'single-select') {
        const currentValue = typeof value === 'string' ? value : '';
        widgetEl.querySelectorAll('.shared-field-choice-input').forEach(inputEl => {
            inputEl.checked = (inputEl.getAttribute('data-option-value') || '') === currentValue;
        });
        return;
    }

    if (capabilities.editorType === 'multi-select') {
        const selectedValues = Array.isArray(value) ? value.map(item => String(item)) : [];
        widgetEl.querySelectorAll('.shared-field-choice-input').forEach(inputEl => {
            inputEl.checked = selectedValues.includes(inputEl.getAttribute('data-option-value') || '');
        });
        return;
    }

    if (capabilities.editorType === 'datetime') {
        const input = widgetEl.querySelector('[data-editor-control="datetime"]');
        if (input) {
            input.value = formatDateEditorValue(value, field);
        }
        return;
    }

    if (capabilities.editorType === 'checkbox') {
        const input = widgetEl.querySelector('[data-editor-control="checkbox"]');
        if (input) {
            input.checked = Boolean(value);
        }
        return;
    }

    if (capabilities.editorType === 'number' || capabilities.editorType === 'progress' || capabilities.editorType === 'rating') {
        const input = widgetEl.querySelector('.cell-edit-input');
        if (input) {
            input.value = value === null || value === undefined ? '' : String(value);
        }
        return;
    }

    if (capabilities.editorType === 'email' || capabilities.editorType === 'tel') {
        const input = widgetEl.querySelector('.cell-edit-input');
        if (input) {
            input.value = convertFieldValueToEditorValue(field, value);
        }
        return;
    }

    if (capabilities.editorType === 'user-picker') {
        widgetEl._userItems = cloneUserFieldItems(value);
        widgetEl._userSearchKeyword = '';
        widgetEl._userSearchResults = [];
        widgetEl._userSearchLoading = false;
        widgetEl._userSearchError = '';
        widgetEl._userDropdownOpen = false;
        renderUserFieldWidget(widgetEl);
        bindUserFieldWidget(widgetEl);
        return;
    }

    if (capabilities.editorType === 'url') {
        const editorValue = convertFieldValueToEditorValue(field, value);
        const linkInput = widgetEl.querySelector('[data-editor-control="url-link"]');
        const textInput = widgetEl.querySelector('[data-editor-control="url-text"]');
        if (linkInput) {
            linkInput.value = editorValue.link || '';
        }
        if (textInput) {
            textInput.value = editorValue.text || '';
        }
        return;
    }

    if (capabilities.editorType === 'relation-picker' && isParentRelationEditableField(field)) {
        const relationIds = getRelationRecordIds(value);
        widgetEl._parentRelationValue = buildRelationFieldWriteValue(relationIds.slice(0, 1));
        widgetEl._parentRelationDisplayText = getRelationDisplayTextByRecordId(relationIds[0] || '');
        renderParentRelationFieldWidget(widgetEl);
        bindParentRelationFieldWidget(widgetEl);
        return;
    }

    if (capabilities.editorType === 'attachment') {
        widgetEl._attachmentItems = cloneAttachmentItems(value);
        widgetEl._attachmentUploading = false;
        widgetEl._attachmentStatusText = '';
        renderAttachmentFieldWidget(widgetEl);
        bindAttachmentFieldWidget(widgetEl);
        return;
    }

    const textarea = widgetEl.querySelector('.cell-edit-textarea');
    if (textarea) {
        textarea.value = convertFieldValueToEditorValue(field, value);
        requestAnimationFrame(() => autoResizeTextarea(textarea));
        textarea.addEventListener('input', () => {
            autoResizeTextarea(textarea);
        });
    }
}

function readSharedFieldWidgetValue(widgetEl, field, originalValue = '') {
    if (!widgetEl || widgetEl.getAttribute('data-editable') !== 'true') {
        return originalValue;
    }

    const capabilities = getFieldCapabilities(field || {});

    if (capabilities.editorType === 'single-select') {
        const active = widgetEl.querySelector('.shared-field-choice-input:checked');
        return active && active.getAttribute('data-option-value') ? active.getAttribute('data-option-value') : null;
    }

    if (capabilities.editorType === 'multi-select') {
        return Array.from(widgetEl.querySelectorAll('.shared-field-choice-input:checked')).map(item => item.getAttribute('data-option-value') || '').filter(Boolean);
    }

    if (capabilities.editorType === 'datetime') {
        const input = widgetEl.querySelector('[data-editor-control="datetime"]');
        return parseDateEditorValue(input ? input.value : '', field);
    }

    if (capabilities.editorType === 'checkbox') {
        const input = widgetEl.querySelector('[data-editor-control="checkbox"]');
        return Boolean(input && input.checked);
    }

    if (capabilities.editorType === 'number' || capabilities.editorType === 'progress' || capabilities.editorType === 'rating') {
        const input = widgetEl.querySelector('.cell-edit-input');
        if (!input || input.value === '') {
            return null;
        }
        return Number(input.value);
    }

    if (capabilities.editorType === 'email' || capabilities.editorType === 'tel') {
        const input = widgetEl.querySelector('.cell-edit-input');
        return convertEditorValueToFieldValue(field, input ? input.value : '', originalValue);
    }

    if (capabilities.editorType === 'user-picker') {
        return cloneUserFieldItems(widgetEl._userItems || originalValue);
    }

    if (capabilities.editorType === 'url') {
        const linkInput = widgetEl.querySelector('[data-editor-control="url-link"]');
        const textInput = widgetEl.querySelector('[data-editor-control="url-text"]');
        const link = linkInput ? linkInput.value.trim() : '';
        const text = textInput ? textInput.value.trim() : '';
        if (!link) return '';
        return { link, text: text || link };
    }

    if (capabilities.editorType === 'relation-picker' && isParentRelationEditableField(field)) {
        return widgetEl._parentRelationValue || buildRelationFieldWriteValue([]);
    }

    if (capabilities.editorType === 'attachment') {
        return cloneAttachmentItems(widgetEl._attachmentItems || originalValue);
    }

    const textarea = widgetEl.querySelector('.cell-edit-textarea');
    if (!textarea) {
        return originalValue;
    }
    return convertEditorValueToFieldValue(field, textarea.value, originalValue);
}

function collectRecordFormValues(containerSelector, omitEmpty = false) {
    const fields = {};
    document.querySelectorAll(`${containerSelector} [data-field-widget]`).forEach(widgetEl => {
        if (widgetEl.getAttribute('data-editable') !== 'true') {
            return;
        }
        const fieldName = widgetEl.getAttribute('data-field-name') || '';
        const field = getFieldByName(fieldName, true);
        if (!field) {
            return;
        }
        const value = readSharedFieldWidgetValue(widgetEl, field, widgetEl._originalValue);
        if (omitEmpty && isFieldValueEmpty(value)) {
            return;
        }
        fields[fieldName] = value;
    });
    return fields;
}

function isFieldValueEmpty(value) {
    if (value === '' || value === null || value === undefined) {
        return true;
    }
    if (Array.isArray(value)) {
        return value.length === 0;
    }
    if (typeof value === 'object') {
        if ('link_record_ids' in value || 'record_ids' in value) {
            return getRelationRecordIds(value).length === 0;
        }
        return false;
    }
    return false;
}

function hasUploadingFieldWidgets(containerSelector) {
    return Boolean(document.querySelector(`${containerSelector} [data-field-widget][data-uploading="true"]`));
}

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
    if (hasUploadingFieldWidgets('#createModalBody')) {
        showToast('文件上传中，请稍后再保存', 'warning');
        return;
    }
    const fields = collectRecordFormValues('#createModalBody', true);
    const requestFields = serializeRecordFieldsForWrite(fields);

    showLoading();
    try {
        const result = await feishuProxyApi(buildFeishuProxyRequest('bitableRecordCreate', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId },
            body: {
                fields: requestFields,
            },
        }));
        showToast('创建成功', 'success');
        // 接口返回新记录，push到records
        if (result.data && result.data.record) {
            records.push(result.data.record);
            totalRecords++;
        }
        closeCreateModal();
        renderTableViews();
    } catch (error) {
        console.error('创建失败:', error);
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

function updateParentRecordPickerConfirmState() {
    const confirmBtn = document.getElementById('parentRecordPickerConfirmBtn');
    if (!confirmBtn) {
        return;
    }
    confirmBtn.disabled = !parentRecordPickerModalState.selectedRecordId;
}

function openParentRecordPickerModal(widgetEl) {
    const currentRecordId = widgetEl.getAttribute('data-record-id') || '';
    if (!currentRecordId) {
        showToast('当前记录信息缺失');
        return;
    }

    const fieldName = widgetEl.getAttribute('data-field-name') || '';
    const field = getFieldByName(fieldName, true);
    if (!field || !isParentRelationEditableField(field)) {
        showToast('当前字段暂不支持选择父记录');
        return;
    }

    const selectedRecordId = getRelationRecordIds(widgetEl._parentRelationValue || widgetEl._originalValue).slice(0, 1)[0] || '';
    const modal = document.getElementById('parentRecordPickerModal');
    const pickerContainerEl = document.getElementById('parentRecordPickerTableContainer');
    if (!modal || !pickerContainerEl) {
        return;
    }

    selectedPickerRecordIds = new Set(selectedRecordId ? [selectedRecordId] : []);
    pendingParentRecordPickerAnchorId = selectedRecordId || currentRecordId;
    parentRecordPickerModalState = {
        isOpen: true,
        widgetEl,
        field,
        currentRecordId,
        selectedRecordId,
        selectedRecordText: getRelationDisplayTextByRecordId(selectedRecordId),
    };
    updateParentRecordPickerConfirmState();
    modal.classList.add('show');
    renderParentRecordPickerTable();
}

function closeParentRecordPickerModal() {
    const modal = document.getElementById('parentRecordPickerModal');
    const pickerContainerEl = document.getElementById('parentRecordPickerTableContainer');
    if (pickerContainerEl) {
        pickerContainerEl.innerHTML = '';
    }
    if (modal) {
        modal.classList.remove('show');
    }
    selectedPickerRecordIds.clear();
    pendingParentRecordPickerAnchorId = '';
    parentRecordPickerModalState = {
        isOpen: false,
        widgetEl: null,
        field: null,
        currentRecordId: '',
        selectedRecordId: '',
        selectedRecordText: '',
    };
}

function confirmParentRecordPicker() {
    const { widgetEl, currentRecordId, selectedRecordId, selectedRecordText } = parentRecordPickerModalState;
    if (!widgetEl || !selectedRecordId) {
        return;
    }
    if (selectedRecordId === currentRecordId) {
        showToast('父记录不能选择当前记录', 'warning');
        return;
    }
    widgetEl._parentRelationValue = buildRelationFieldWriteValue([selectedRecordId]);
    widgetEl._parentRelationDisplayText = selectedRecordText || getRelationDisplayTextByRecordId(selectedRecordId);
    renderParentRelationFieldWidget(widgetEl);
    bindParentRelationFieldWidget(widgetEl);
    widgetEl.dispatchEvent(new Event('change', { bubbles: true }));
    closeParentRecordPickerModal();
}

// ===== 选中管理 =====

function updateRowSelectionCellState(checkbox) {
    const cell = checkbox ? checkbox.closest('.checkbox-col') : null;
    if (!cell) {
        return;
    }
    cell.classList.toggle('is-selected', Boolean(checkbox.checked));
}

function toggleSelectAll(checkbox) {
    const selectionScope = checkbox.getAttribute('data-selection-scope') || 'main';
    if (selectionScope === 'parent-picker') {
        checkbox.checked = false;
        return;
    }
    const isChecked = checkbox.checked;
    const rowCheckboxes = document.querySelectorAll(`.row-checkbox[data-selection-scope="${selectionScope}"]`);
    rowCheckboxes.forEach(cb => {
        cb.checked = isChecked;
        updateRowSelectionCellState(cb);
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
    const selectionScope = checkbox.getAttribute('data-selection-scope') || 'main';
    const recordId = checkbox.getAttribute('data-record-id') || '';
    if (selectionScope === 'parent-picker') {
        selectedPickerRecordIds = new Set(checkbox.checked && recordId ? [recordId] : []);
        document.querySelectorAll('.row-checkbox[data-selection-scope="parent-picker"]').forEach(cb => {
            const isCurrent = selectedPickerRecordIds.has(cb.getAttribute('data-record-id') || '');
            cb.checked = isCurrent;
            updateRowSelectionCellState(cb);
        });
        syncParentRecordPickerSelectionState();
        return;
    }
    updateRowSelectionCellState(checkbox);
    if (checkbox.checked) {
        selectedRecordIds.add(recordId);
    } else {
        selectedRecordIds.delete(recordId);
    }
    updateSelectAllCheckbox(selectionScope);
    updateBatchDeleteBtn();
}

function updateSelectAllCheckbox(selectionScope = 'main') {
    const rowCheckboxes = document.querySelectorAll(`.row-checkbox[data-selection-scope="${selectionScope}"]`);
    const selectAllCheckbox = document.querySelector(`input[type="checkbox"][data-selection-scope="${selectionScope}"]`);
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
        await feishuProxyApi(buildFeishuProxyRequest('bitableRecordDelete', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId, record_id: recordId },
        }));
        showToast('删除成功', 'success');
        selectedRecordIds.delete(recordId);
        records = records.filter(r => r.record_id !== recordId);
        totalRecords--;
        renderTableViews();
    } catch (error) {
        console.error('删除失败:', error);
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
        await feishuProxyApi(buildFeishuProxyRequest('bitableRecordBatchDelete', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId },
            body: {
                records: Array.from(selectedRecordIds),
            },
        }));
        showToast(`成功删除 ${selectedRecordIds.size} 条记录`, 'success');
        const deleteCount = selectedRecordIds.size;
        records = records.filter(r => !selectedRecordIds.has(r.record_id));
        totalRecords -= deleteCount;
        selectedRecordIds.clear();
        renderTableViews();
    } catch (error) {
        console.error('批量删除失败:', error);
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

    for (const field of getFields(true)) {
        const fieldName = field.field_name || '';
        const fieldType = field.type || '';
        editingRecordFields[fieldName] = fieldType;
    }

    buildRecordForm(document.getElementById('editModalBody'), record, true);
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
    if (hasUploadingFieldWidgets('#editModalBody')) {
        showToast('文件上传中，请稍后再保存', 'warning');
        return;
    }

    const fields = collectRecordFormValues('#editModalBody');
    const requestFields = serializeRecordFieldsForWrite(fields);

    showLoading();
    try {
        await feishuProxyApi(buildFeishuProxyRequest('bitableRecordUpdate', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId, record_id: editingRecordId },
            body: {
                fields: requestFields,
            },
        }));
        showToast('更新成功', 'success');
        const idx = records.findIndex(r => r.record_id === editingRecordId);
        if (idx !== -1) {
            records[idx].fields = { ...(records[idx].fields || {}), ...fields };
        }
        records = buildTreeOrderedRecords(records);
        closeEditModal();
        renderTableViews();
    } catch (error) {
        console.error('更新失败:', error);
        showCellEditError(error);
    } finally {
        hideLoading();
    }
}

function closeEditModal() {
    closeParentRecordPickerModal();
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

const CELL_CLICK_DELAY_MS = 320;

let pendingCellClickTimer = null;

let cellModalEditState = {
    recordId: '',
    fieldName: '',
    fieldType: '',
    field: null,
    originalValue: '',
    originalRawValue: '',
    displayText: '',
    editorType: 'text',
    editState: { status: 'editable', reason: 'editable', message: '' },
};

function handleCellClick(recordId, fieldName) {
    if (pendingCellClickTimer) {
        clearTimeout(pendingCellClickTimer);
    }
    pendingCellClickTimer = window.setTimeout(() => {
        pendingCellClickTimer = null;
        copyCellContent(recordId, fieldName);
    }, CELL_CLICK_DELAY_MS);
}

function handleCellDoubleClick(recordId, fieldName) {
    if (pendingCellClickTimer) {
        clearTimeout(pendingCellClickTimer);
        pendingCellClickTimer = null;
    }
    showCellModal(recordId, fieldName);
}

function copyCellContent(recordId, fieldName) {
    const record = records.find(item => item.record_id === recordId);
    if (!record) {
        return;
    }
    const field = getFieldByName(fieldName, true);
    const cellValue = resolveFieldValueFromRecord(record, field);
    const copyText = getCellDisplayText(cellValue, field || {});
    if (!copyText) {
        return;
    }
    navigator.clipboard.writeText(copyText).then(() => {
        showToast('已复制', {
            type: 'success',
            duration: 1000,
            pauseOnHover: false,
        });
    }).catch(() => {
        showToast('复制失败', {
            type: 'error',
            duration: 1500,
            pauseOnHover: false,
        });
    });
}

function canFieldEditInCellModal(field = {}) {
    const capabilities = getFieldCapabilities(field || {});
    if (capabilities.editorType === 'relation-picker') {
        return isParentRelationEditableField(field || {});
    }
    return isEditableField(field || {});
}

function showCellModal(recordId, fieldName) {
    const record = records.find(r => r.record_id === recordId);
    if (!record) return;

    const field = getFieldByName(fieldName, true);
    const fieldType = field?.type || '';
    const cellValue = resolveFieldValueFromRecord(record, field);
    const capabilities = getFieldCapabilities(field || {});
    const editState = getFieldEditState(field || {});
    const rawValue = formatCellRawValue(cellValue);
    const displayText = getCellDisplayText(cellValue, field || {});

    cellModalEditState = {
        recordId,
        fieldName,
        fieldType,
        field,
        originalValue: cellValue,
        originalRawValue: rawValue,
        displayText,
        editorType: capabilities.editorType || 'text',
        editState,
    };

    const titleType = field?.ui_type || fieldType;
    document.getElementById('cellModalTitle').textContent = `${fieldName} (${titleType})`;
    document.getElementById('cellModal').classList.add('show');

    if (canFieldEditInCellModal(field || {})) {
        enterCellEditMode();
        return;
    }

    renderCellModalReadonly();
}

function getFieldByName(fieldName, includeVirtual = false) {
    return getFields(includeVirtual).find(field => field.field_name === fieldName) || null;
}

function formatCellRawValue(value) {
    if (value === '' || value === null || value === undefined) {
        return '';
    }
    // 空对象{}视为空值
    if (typeof value === 'object' && Object.keys(value).length === 0) {
        return '';
    }
    return typeof value === 'object' ? JSON.stringify(value, null, 2) : String(value);
}

function getCellDisplayText(value, field = {}) {
    const normalized = normalizeCellValueForDisplay(value, field || {});
    if (normalized.kind === 'empty') {
        return '';
    }
    return normalized.plainText || formatCellRawValue(value) || '';
}

function renderCellModalReadonly() {
    const body = document.getElementById('cellModalBody');
    body.innerHTML = buildSharedFieldWidgetHtml(cellModalEditState.field || {}, cellModalEditState.originalValue, { editable: true, scope: 'modal' });
    document.getElementById('btnSaveCell').style.display = 'none';
}

function enterCellEditMode() {
    if (!canFieldEditInCellModal(cellModalEditState.field || {})) {
        showToast(cellModalEditState.editState?.message || '该字段当前不可编辑', 'error');
        return;
    }

    const body = document.getElementById('cellModalBody');
    body.innerHTML = buildCellEditorHtml();
    hydrateCellEditorValue();
    document.getElementById('btnSaveCell').style.display = 'none';
    bindCellEditorChangeTracker();
}

function buildCellEditorHtml() {
    return buildSharedFieldWidgetHtml(cellModalEditState.field || {}, cellModalEditState.originalValue, { editable: true, scope: 'modal', recordId: cellModalEditState.recordId });
}

function hydrateCellEditorValue() {
    const editorEl = document.querySelector('#cellModalBody [data-field-widget]');
    if (!editorEl) {
        return;
    }
    hydrateSharedFieldWidget(editorEl, cellModalEditState.field || {}, cellModalEditState.originalValue);
}

// 监听编辑器内容变化，有变化才显示保存按钮
function bindCellEditorChangeTracker() {
    const editorEl = document.querySelector('#cellModalBody [data-field-widget]');
    if (!editorEl) return;

    const checkChange = () => {
        const fieldValue = readCellEditorValue();
        const unchanged = isCellEditorValueUnchanged(fieldValue);
        document.getElementById('btnSaveCell').style.display = unchanged ? 'none' : '';
    };

    // input/textarea/checkbox 变化
    editorEl.addEventListener('input', checkChange);
    editorEl.addEventListener('change', checkChange);
}

function cancelCellEdit() {
    closeCellModal();
}

async function saveCellEdit() {
    if (!canFieldEditInCellModal(cellModalEditState.field || {})) {
        return;
    }
    if (hasUploadingFieldWidgets('#cellModalBody')) {
        showToast('文件上传中，请稍后再保存', 'warning');
        return;
    }

    const fieldValue = readCellEditorValue();
    const requestValue = serializeFieldValueForWrite(cellModalEditState.field || {}, fieldValue);
    const nextRawValue = formatCellRawValue(fieldValue);
    if (isCellEditorValueUnchanged(fieldValue)) {
        closeCellModal();
        return;
    }

    showLoading();
    try {
        await feishuProxyApi(buildFeishuProxyRequest('bitableRecordUpdate', {
            pathParams: { app_token: currentAppToken, table_id: currentTableId, record_id: cellModalEditState.recordId },
            body: {
                fields: {
                    [cellModalEditState.fieldName]: requestValue,
                },
            },
        }));
        showToast('更新成功', 'success');
        const record = records.find(r => r.record_id === cellModalEditState.recordId);
        if (record) {
            record.fields[cellModalEditState.fieldName] = fieldValue;
        }
        records = buildTreeOrderedRecords(records);
        cellModalEditState.originalValue = fieldValue;
        cellModalEditState.originalRawValue = nextRawValue;
        cellModalEditState.displayText = getCellDisplayText(fieldValue, cellModalEditState.field || {});
        closeCellModal();
        renderTableViews();
    } catch (error) {
        console.error('更新失败:', error);
        showCellEditError(error);
    } finally {
        hideLoading();
    }
}

function isCellEditorValueUnchanged(fieldValue) {
    const textarea = document.querySelector('#cellModalBody .cell-edit-textarea');
    if (textarea) {
        return textarea.value === (cellModalEditState.displayText || '');
    }
    return JSON.stringify(fieldValue) === JSON.stringify(cellModalEditState.originalValue);
}

function readCellEditorValue() {
    const editorEl = document.querySelector('#cellModalBody [data-field-widget]');
    if (!editorEl) {
        return cellModalEditState.originalValue;
    }
    return readSharedFieldWidgetValue(editorEl, cellModalEditState.field || {}, cellModalEditState.originalValue);
}

function buildTextareaEditorValue(text, originalValue = '') {
    const nextText = text || '';
    if (Array.isArray(originalValue) && isRichTextValue(originalValue)) {
        return nextText ? [{ text: nextText, type: 'text' }] : [];
    }
    return nextText;
}

function isRichTextValue(value) {
    return Array.isArray(value)
        && value.every(item => item && typeof item === 'object' && typeof item.text === 'string' && typeof item.type === 'string');
}

function shouldUseDateTimeInput(field) {
    const formatter = field?.property?.date_formatter || '';
    return field?.ui_type === 'DateTime' || formatter.includes('HH') || formatter.includes('mm') || formatter.includes('ss');
}

function formatDateEditorValue(value, field) {
    if (value === null || value === undefined || value === '') {
        return '';
    }
    const date = new Date(Number(value));
    if (Number.isNaN(date.getTime())) {
        return '';
    }
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    if (!shouldUseDateTimeInput(field)) {
        return `${year}-${month}-${day}`;
    }
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    return `${year}-${month}-${day}T${hours}:${minutes}`;
}

function parseDateEditorValue(value, field) {
    if (!value) {
        return null;
    }
    if (shouldUseDateTimeInput(field)) {
        return new Date(value).getTime();
    }
    return new Date(`${value}T00:00:00`).getTime();
}

function getCellEditErrorMessage(error) {
    const rawMessage = String(error?.message || '未知错误');
    if (isPermissionDeniedMessage(rawMessage)) {
        return '更新失败：当前没有编辑该字段或记录的权限';
    }
    return '更新失败：' + rawMessage;
}

// 展示单元格编辑错误提示
function showCellEditError(error) {
    const prefix = getCellEditErrorMessage(error);
    showToast(prefix, { type: 'error' });
}

function isPermissionDeniedMessage(message) {
    if (!message) {
        return false;
    }
    const normalized = String(message).toLowerCase();
    return normalized.includes('permission')
        || normalized.includes('forbidden')
        || normalized.includes('unauthorized')
        || normalized.includes('无权限')
        || normalized.includes('没有权限')
        || normalized.includes('权限不足')
        || normalized.includes('无编辑权限')
        || normalized.includes('禁止访问');
}

function closeCellModal() {
    if (pendingCellClickTimer) {
        clearTimeout(pendingCellClickTimer);
        pendingCellClickTimer = null;
    }
    document.getElementById('cellModal').classList.remove('show');
}

// 刷新
function refreshData() {
    nextPageToken = '';
    resetPageSizeStrategy();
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
    toggleTreeRecord,
    toggleSelectAll,
    toggleRowSelection,
    deleteRow,
    batchDelete,
    editRow,
    saveEdit,
    closeEditModal,
    showCellModal,
    closeCellModal,
    handleCellClick,
    handleCellDoubleClick,
    enterCellEditMode,
    cancelCellEdit,
    saveCellEdit,
    refreshData,
    openCreateModal,
    saveCreate,
    closeCreateModal,
    closeParentRecordPickerModal,
    confirmParentRecordPicker,
    toggleFieldConfig,
    toggleFieldVisibility,
    toggleFilterPanel,
    addFilterCondition,
    removeFilterCondition,
    onFilterFieldChange,
    onFilterOperatorChange,
    onFilterValueBlur,
};
