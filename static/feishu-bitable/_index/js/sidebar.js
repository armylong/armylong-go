import { Auth } from '/static/_common/auth.js';
import { escapeHtml } from '/static/_common/ui.js';

const FEISHU_BITABLE_CONFIG_API_BASE = '/feishu_bitable_config';
const FEISHU_BITABLE_API_BASE = '/feishu_bitable';

const CACHE_LIST = 'feishu_sidebar_list';
const CACHE_TABLES = 'feishu_sidebar_tables';
const CACHE_EXPANDED = 'feishu_sidebar_expanded';

// 缓存读写
function getCache(key) {
    try {
        const raw = sessionStorage.getItem(key);
        return raw ? JSON.parse(raw) : null;
    } catch {
        return null;
    }
}

function setCache(key, data) {
    try {
        sessionStorage.setItem(key, JSON.stringify(data));
    } catch {}
}

// 展开状态读写
function getExpandedKeys() {
    return getCache(CACHE_EXPANDED) || [];
}

function addExpandedKey(appToken) {
    const keys = getExpandedKeys();
    if (!keys.includes(appToken)) {
        keys.push(appToken);
        setCache(CACHE_EXPANDED, keys);
    }
}

function removeExpandedKey(appToken) {
    const keys = getExpandedKeys().filter(k => k !== appToken);
    setCache(CACHE_EXPANDED, keys);
}

// 计算相对基础路径
function getBasePath() {
    const path = window.location.pathname;
    const parts = path.split('/').filter(Boolean);
    const adminIndex = parts.indexOf('feishu-bitable');
    if (adminIndex >= 0 && adminIndex < parts.length - 1) {
        return '../'.repeat(parts.length - adminIndex - 1);
    }
    return './';
}

// 判断目标URL是否就是当前页面
function isCurrentUrl(href) {
    const a = document.createElement('a');
    a.href = href;
    return a.pathname === window.location.pathname && a.search === window.location.search;
}

// 获取当前激活的菜单key
function getCurrentMenuKey() {
    const path = window.location.pathname;
    const parts = path.split('/').filter(Boolean);
    const adminIndex = parts.indexOf('feishu-bitable');
    if (adminIndex >= 0 && adminIndex < parts.length - 1) {
        return parts[adminIndex + 1];
    }
    return '';
}

// 渲染侧边栏
export async function renderSidebar() {
    const container = document.getElementById('sidebar');
    if (!container) return;

    const basePath = getBasePath();
    const currentKey = getCurrentMenuKey();

    // 获取表格列表：有缓存用缓存，没有就请求
    let bitableList = getCache(CACHE_LIST);
    if (!bitableList) {
        try {
            const result = await Auth.fetchApi(FEISHU_BITABLE_CONFIG_API_BASE, 'list', {
                page: 1,
                page_size: 100,
                status: 1,
            });
            bitableList = result.data && Array.isArray(result.data.list) ? result.data.list : [];
            setCache(CACHE_LIST, bitableList);
        } catch (error) {
            console.error('加载表格列表失败:', error);
            bitableList = [];
        }
    }

    // 渲染DOM
    const bitableNavHtml = bitableList.map(item => {
        const isDetailActive = currentKey === 'bitable-detail' &&
            new URLSearchParams(window.location.search).get('app_token') === item.app_token;
        return `
            <div class="nav-group" data-app-token="${escapeHtml(item.app_token)}">
                <div class="nav-group-header${isDetailActive ? ' active' : ''}" onclick="window._feishuSidebar.clickBitable('${escapeHtml(item.app_token)}')">
                    <span class="nav-icon">📊</span>
                    <span class="nav-text">${escapeHtml(item.alias || item.app_token)}</span>
                    <span class="nav-arrow" onclick="event.stopPropagation(); window._feishuSidebar.toggleBitable('${escapeHtml(item.app_token)}')">▶</span>
                </div>
                <div class="nav-group-children" id="nav-children-${escapeHtml(item.app_token)}"></div>
            </div>
        `;
    }).join('');

    container.innerHTML = `
        <div class="sidebar-header">
            <h1>飞书表格</h1>
            <span class="sidebar-subtitle">管理后台</span>
        </div>
        <nav class="sidebar-nav">
            <div class="nav-item nav-add" onclick="window._feishuSidebar.showAddBitableModal()">
                <span class="nav-icon">➕</span>
                <span class="nav-text">添加表格</span>
            </div>
            <div class="nav-item${!currentKey ? ' active' : ''}" onclick="window._feishuSidebar.navigateTo('${basePath}')">
                <span class="nav-icon">📋</span>
                <span class="nav-text">概览</span>
            </div>
            ${bitableNavHtml}
        </nav>
    `;

    // 从sessionStorage恢复展开状态
    const expandedKeys = getExpandedKeys();
    for (const appToken of expandedKeys) {
        await toggleBitable(appToken);
    }
}

// 强制刷新侧边栏（清除缓存 + 重新渲染）
export async function refreshSidebar() {
    sessionStorage.removeItem(CACHE_LIST);
    sessionStorage.removeItem(CACHE_TABLES);
    await renderSidebar();
}

// 点击多维表格：跳转详情页（已在当前页则不跳）
function clickBitable(appToken) {
    const basePath = getBasePath();
    const target = `${basePath}bitable-detail/?app_token=${encodeURIComponent(appToken)}`;
    if (isCurrentUrl(target)) return;
    window.location.href = target;
}

// 展开/收起二级菜单
async function toggleBitable(appToken) {
    const childrenEl = document.getElementById(`nav-children-${appToken}`);
    const headerEl = childrenEl ? childrenEl.previousElementSibling : null;
    if (!childrenEl || !headerEl) return;

    // 已展开则收起
    if (childrenEl.classList.contains('expanded')) {
        headerEl.classList.remove('expanded');
        childrenEl.classList.remove('expanded');
        removeExpandedKey(appToken);
        return;
    }

    // 展开
    headerEl.classList.add('expanded');
    childrenEl.classList.add('expanded');
    addExpandedKey(appToken);

    // 获取数据表列表：有缓存用缓存，没有就请求
    const allTables = getCache(CACHE_TABLES) || {};
    let items = allTables[appToken];

    if (!items) {
        childrenEl.innerHTML = '<div class="nav-child-loading">加载中...</div>';
        try {
            const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'listTables', {
                app_token: appToken,
                page_size: 100,
            });
            items = result.data && Array.isArray(result.data.items) ? result.data.items : [];
            allTables[appToken] = items;
            setCache(CACHE_TABLES, allTables);
        } catch (error) {
            console.error('加载数据表列表失败:', error);
            childrenEl.innerHTML = '<div class="nav-child-loading">加载失败</div>';
            return;
        }
    }

    // 渲染二级菜单
    const basePath = getBasePath();
    const currentTableId = new URLSearchParams(window.location.search).get('table_id');

    if (!items || items.length === 0) {
        childrenEl.innerHTML = '<div class="nav-child-loading">暂无数据表</div>';
        return;
    }

    childrenEl.innerHTML = items.map(item => {
        const href = `${basePath}table-detail/?app_token=${encodeURIComponent(appToken)}&table_id=${encodeURIComponent(item.table_id)}`;
        const isActive = currentTableId === item.table_id;
        return `
            <div class="nav-child${isActive ? ' active' : ''}" onclick="window._feishuSidebar.navigateTo('${href}')">
                <span class="nav-child-icon">📄</span>
                <span class="nav-child-text">${escapeHtml(item.name || '未命名')}</span>
            </div>
        `;
    }).join('');
}

// 跳转页面（已在当前页则不跳）
function navigateTo(href) {
    if (isCurrentUrl(href)) return;
    window.location.href = href;
}

window._feishuSidebar = {
    navigateTo,
    clickBitable,
    toggleBitable,
    showAddBitableModal: null,
};
