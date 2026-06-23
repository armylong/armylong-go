import { escapeHtml } from '/static/_common/ui.js';
import { getCachedAuth, getCachedUserRepos, fetchGhConfig, fetchUserRepos, clearGithubCache } from './github-api.js';

// 展开状态缓存
const CACHE_COLLAPSED = 'github_sidebar_collapsed';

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
    const adminIndex = parts.indexOf('github');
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
    const adminIndex = parts.indexOf('github');
    if (adminIndex >= 0 && adminIndex < parts.length - 1) {
        return parts[adminIndex + 1];
    }
    return '';
}

// 渲染侧边栏
export async function renderSidebar() {
    const container = document.getElementById('sidebar');
    if (!container) return;

    ensureSidebarToggleButton();

    const basePath = getBasePath();
    const currentKey = getCurrentMenuKey();

    // 获取授权状态
    let isAuthorized = getCachedAuth();
    if (isAuthorized === null) {
        try {
            await fetchGhConfig();
            isAuthorized = getCachedAuth();
        } catch (error) {
            console.error('获取GitHub配置失败:', error);
            isAuthorized = false;
        }
    }

    // 未授权：清空缓存
    if (!isAuthorized) {
        clearGithubCache();
    }

    // 获取仓库列表：缓存有数据直接用，缓存为空则请求接口
    let repoList = [];
    if (isAuthorized) {
        repoList = getCachedUserRepos();
        if (!repoList || repoList.length === 0) {
            try {
                repoList = await fetchUserRepos();
            } catch (error) {
                console.error('加载仓库列表失败:', error);
                repoList = [];
            }
        }
    }

    // 渲染仓库菜单
    const repoNavHtml = repoList.map(item => {
        const fullName = item.full_name || '';
        const displayName = item.name || fullName;
        const isDetailActive = currentKey === 'repo-detail' &&
            new URLSearchParams(window.location.search).get('full_name') === fullName;
        return `
            <div class="nav-item${isDetailActive ? ' active' : ''}" onclick="window._githubSidebar.clickRepo('${escapeHtml(fullName)}')">
                <span class="nav-icon">📦</span>
                <span class="nav-text">${escapeHtml(displayName)}</span>
            </div>
        `;
    }).join('');

    // 未授权时只显示概览，授权后才显示添加仓库和仓库列表
    const addRepoHtml = isAuthorized ? `
            <div class="nav-item nav-add" onclick="window._githubSidebar.showAddRepoModal()">
                <span class="nav-icon">➕</span>
                <span class="nav-text">添加仓库</span>
            </div>` : '';

    container.innerHTML = `
        <div class="sidebar-header">
            <h1>GitHub</h1>
            <span class="sidebar-subtitle">仓库管理</span>
        </div>
        <nav class="sidebar-nav">
            ${addRepoHtml}
            <div class="nav-item${!currentKey ? ' active' : ''}" onclick="window._githubSidebar.navigateTo('${basePath}')">
                <span class="nav-icon">📋</span>
                <span class="nav-text">概览</span>
            </div>
            ${repoNavHtml}
        </nav>
    `;

    applySidebarCollapsedState();
}

// 强制刷新侧边栏（清缓存+重新渲染，增删操作后调用）
export async function refreshSidebar() {
    clearGithubCache();
    await renderSidebar();
}

// 点击仓库：跳转详情页
function clickRepo(fullName) {
    const basePath = getBasePath();
    const target = `${basePath}repo-detail/?full_name=${encodeURIComponent(fullName)}`;
    if (isCurrentUrl(target)) return;
    window.location.href = target;
}

// 添加仓库弹窗
function showAddRepoModal() {
    if (typeof window.showAddRepoModal === 'function') {
        window.showAddRepoModal();
        return;
    }

    const basePath = getBasePath();
    const targetUrl = new URL(`${basePath}`, window.location.href);
    targetUrl.searchParams.set('open_add_repo', '1');
    navigateTo(targetUrl.toString());
}

// 跳转页面
function navigateTo(href) {
    if (isCurrentUrl(href)) return;
    window.location.href = href;
}

window._githubSidebar = {
    navigateTo,
    clickRepo,
    showAddRepoModal,
};
