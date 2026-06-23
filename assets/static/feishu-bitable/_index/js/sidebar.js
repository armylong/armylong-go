import { escapeHtml } from '/static/_common/ui.js';
import { getCachedAuth, getCachedBitableList, getCachedBitableMetadata, getCachedRemoteTables, fetchFsConfig, fetchBitableList, fetchBitableMetadata, fetchRemoteTables, clearFeishuCache } from './feishu-api.js';

// 展开状态单独缓存，不属于API数据缓存
const CACHE_EXPANDED = 'feishu_sidebar_expanded';
const CACHE_COLLAPSED = 'feishu_sidebar_collapsed';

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

function isSidebarCollapsed() {
    return Boolean(getCache(CACHE_COLLAPSED));
}

function setSidebarCollapsed(collapsed) {
    setCache(CACHE_COLLAPSED, Boolean(collapsed));
}

function applySidebarCollapsedState() {
    const appContainer = document.querySelector('.app-container');
    const sidebar = document.getElementById('sidebar');
    const mainContent = document.querySelector('.main-content');
    const toggleBtn = document.getElementById('sidebarToggleBtn');
    const collapsed = isSidebarCollapsed();

    if (appContainer) {
        appContainer.classList.toggle('sidebar-collapsed', collapsed);
    }
    if (sidebar) {
        sidebar.classList.toggle('sidebar-collapsed', collapsed);
    }
    if (mainContent) {
        mainContent.classList.toggle('sidebar-collapsed', collapsed);
    }
    if (toggleBtn) {
        toggleBtn.textContent = collapsed ? '›' : '‹';
        toggleBtn.title = collapsed ? '展开菜单栏' : '收起菜单栏';
        toggleBtn.setAttribute('aria-label', collapsed ? '展开菜单栏' : '收起菜单栏');
    }
}

function ensureSidebarToggleButton() {
    const appContainer = document.querySelector('.app-container');
    if (!appContainer) return;

    let toggleBtn = document.getElementById('sidebarToggleBtn');
    if (!toggleBtn) {
        toggleBtn = document.createElement('button');
        toggleBtn.id = 'sidebarToggleBtn';
        toggleBtn.className = 'sidebar-toggle-btn';
        toggleBtn.type = 'button';
        toggleBtn.addEventListener('click', () => {
            setSidebarCollapsed(!isSidebarCollapsed());
            applySidebarCollapsedState();
        });
        appContainer.appendChild(toggleBtn);
    }

    applySidebarCollapsedState();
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

async function getSidebarBitableDisplayName(item) {
    if (item.alias) {
        return item.alias;
    }
    try {
        const cachedMeta = getCachedBitableMetadata(item.app_token);
        if (cachedMeta && cachedMeta.name) {
            return cachedMeta.name;
        }
        const meta = await fetchBitableMetadata(item.app_token);
        return meta.name || item.app_token;
    } catch (error) {
        console.error('获取多维表格元数据失败:', error);
        return item.app_token;
    }
}

// 渲染侧边栏
// 优先从缓存读，缓存为空则请求接口
export async function renderSidebar() {
    const container = document.getElementById('sidebar');
    if (!container) return;

    ensureSidebarToggleButton();

    const basePath = getBasePath();
    const currentKey = getCurrentMenuKey();

    // 获取授权状态：缓存为空则请求接口
    let isAuthorized = getCachedAuth();
    if (isAuthorized === null) {
        try {
            await fetchFsConfig();
            isAuthorized = getCachedAuth();
        } catch (error) {
            console.error('获取飞书配置失败:', error);
            isAuthorized = false;
        }
    }

    // 未授权：清空缓存，不展示多维表格菜单
    if (!isAuthorized) {
        clearFeishuCache();
    }

    // 获取表格列表：已授权且缓存为空则请求接口
    let bitableList = [];
    if (isAuthorized) {
        bitableList = getCachedBitableList();
        if (!bitableList || bitableList.length === 0) {
            try {
                bitableList = await fetchBitableList();
            } catch (error) {
                console.error('加载表格列表失败:', error);
                bitableList = [];
            }
        }
    }

    const bitableDisplayList = await Promise.all(bitableList.map(async item => ({
        ...item,
        display_name: await getSidebarBitableDisplayName(item),
    })));

    // 渲染DOM
    const bitableNavHtml = bitableDisplayList.map(item => {
        const isDetailActive = currentKey === 'bitable-detail' &&
            new URLSearchParams(window.location.search).get('app_token') === item.app_token;
        return `
            <div class="nav-group" data-app-token="${escapeHtml(item.app_token)}">
                <div class="nav-group-header${isDetailActive ? ' active' : ''}" onclick="window._feishuSidebar.clickBitable('${escapeHtml(item.app_token)}')">
                    <span class="nav-icon">📊</span>
                    <span class="nav-text">${escapeHtml(item.display_name || item.app_token)}</span>
                    <span class="nav-arrow" onclick="event.stopPropagation(); window._feishuSidebar.toggleBitable('${escapeHtml(item.app_token)}')">▶</span>
                </div>
                <div class="nav-group-children" id="nav-children-${escapeHtml(item.app_token)}"></div>
            </div>
        `;
    }).join('');

    // 未授权时只显示概览，授权后才显示添加表格和表格列表
    const addBitableHtml = isAuthorized ? `
            <div class="nav-item nav-add" onclick="window._feishuSidebar.showAddBitableModal()">
                <span class="nav-icon">➕</span>
                <span class="nav-text">添加表格</span>
            </div>` : '';

    container.innerHTML = `
        <div class="sidebar-header">
            <h1>飞书表格</h1>
            <span class="sidebar-subtitle">管理后台</span>
        </div>
        <nav class="sidebar-nav">
            ${addBitableHtml}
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

    applySidebarCollapsedState();
}

// 强制刷新侧边栏（清除缓存 + 重新渲染）
export async function refreshSidebar() {
    clearFeishuCache();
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

    // 获取数据表列表：缓存为空则请求接口
    let items = getCachedRemoteTables(appToken);

    if (!items) {
        childrenEl.innerHTML = '<div class="nav-child-loading">加载中...</div>';
        try {
            items = await fetchRemoteTables(appToken);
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

function showAddBitableModal() {
    if (typeof window.showAddBitableModal === 'function') {
        window.showAddBitableModal();
        return;
    }

    const basePath = getBasePath();
    const targetUrl = new URL(`${basePath}`, window.location.href);
    targetUrl.searchParams.set('open_add_bitable', '1');
    navigateTo(targetUrl.toString());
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
    showAddBitableModal,
};
