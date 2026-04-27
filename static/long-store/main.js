const API_BASE = '/long_store';
const USER_PERMISSION_NORMAL = 0;
const USER_PERMISSION_SUPER_ADMIN = 1;
const USER_PERMISSION_ADMIN = 2;

let currentTab = 'applications';
let userPermission = USER_PERMISSION_NORMAL;
let applications = [];
let games = [];
let confirmCallback = null;
let staticPathsLoaded = false;
let staticPathsData = [];

document.addEventListener('DOMContentLoaded', () => {
    loadUserInfo();
    loadAppList();

    const appUrlInput = document.getElementById('appUrl');
    if (appUrlInput) {
        appUrlInput.addEventListener('focus', function() {
            showPathDropdown(this.value);
        });
        appUrlInput.addEventListener('input', function() {
            showPathDropdown(this.value);
        });
    }

    document.addEventListener('click', function(e) {
        const dropdown = document.getElementById('pathDropdown');
        if (dropdown && !e.target.closest('.form-group')) {
            dropdown.classList.remove('show');
        }
    });
});

function showLoading() {
    document.getElementById('loading').classList.add('show');
}

function hideLoading() {
    document.getElementById('loading').classList.remove('show');
}

function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_BASE, action, params);
}

function showToast(message, type = 'info') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = `toast ${type} show`;
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

function getPermissionLabel(permission) {
    switch (permission) {
        case USER_PERMISSION_SUPER_ADMIN:
            return '超级管理员';
        case USER_PERMISSION_ADMIN:
            return '管理员';
        default:
            return '';
    }
}

function getPermissionBadgeClass(permission) {
    switch (permission) {
        case USER_PERMISSION_SUPER_ADMIN:
            return 'badge-super-admin';
        case USER_PERMISSION_ADMIN:
            return 'badge-admin';
        default:
            return '';
    }
}

function isSuperAdmin() {
    return userPermission === USER_PERMISSION_SUPER_ADMIN;
}

function showConfirm(icon, title, message, callback) {
    document.getElementById('confirmIcon').textContent = icon;
    document.getElementById('confirmTitle').textContent = title;
    document.getElementById('confirmMessage').textContent = message;
    confirmCallback = callback;
    document.getElementById('confirmModal').classList.add('show');
}

function closeConfirmModal() {
    document.getElementById('confirmModal').classList.remove('show');
    confirmCallback = null;
}

async function loadUserInfo() {
    try {
        const data = await Auth.fetchApi('/index', 'desktopOs', {});
        userPermission = data.user_permission || USER_PERMISSION_NORMAL;
        
        if (isSuperAdmin()) {
            document.getElementById('addAppBtn').style.display = 'flex';
        }
    } catch (error) {
        console.error('加载用户信息失败:', error);
    }
}

async function loadAppList() {
    showLoading();
    try {
        const data = await fetchApi('list');
        applications = data.applications || [];
        games = data.games || [];
        
        renderApplications();
        renderGames();
    } catch (error) {
        console.error('加载应用列表失败:', error);
        showToast('加载应用列表失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function refreshAppList() {
    loadAppList();
}

function renderAppCard(app) {
    const permissionLabel = getPermissionLabel(app.permission);
    const permissionBadgeClass = getPermissionBadgeClass(app.permission);
    const showPermissionBadge = app.permission !== USER_PERMISSION_NORMAL;
    
    const installBtnClass = app.is_installed ? 'btn-uninstall' : 'btn-install';
    const installBtnText = app.is_installed ? '卸载' : '安装';
    
    let adminButtons = '';
    if (isSuperAdmin()) {
        adminButtons = `
            <button class="btn btn-sm btn-edit" onclick="editApp(${app.app_id})" title="编辑">
                ✏️
            </button>
            <button class="btn btn-sm btn-delete" onclick="confirmDeleteApp(${app.app_id}, '${escapeHtml(app.app_name)}')" title="删除">
                🗑️
            </button>
        `;
    }
    
    return `
        <div class="app-card" data-app-id="${app.app_id}">
            <div class="app-icon">${app.icon || '📱'}</div>
            <div class="app-info">
                <div class="app-name-row">
                    <span class="app-name">${escapeHtml(app.app_name)}</span>
                    ${showPermissionBadge ? `<span class="permission-badge ${permissionBadgeClass}">${permissionLabel}</span>` : ''}
                </div>
                <p class="app-desc">${escapeHtml(app.desc) || '暂无描述'}</p>
            </div>
            <div class="app-actions">
                <button class="btn ${installBtnClass}" onclick="toggleInstall(${app.app_id}, ${app.is_installed})">
                    ${installBtnText}
                </button>
                ${adminButtons}
            </div>
        </div>
    `;
}

function renderApplications() {
    const grid = document.getElementById('applicationsGrid');
    const countEl = document.getElementById('applicationsCount');
    
    countEl.textContent = `${applications.length} 个应用`;
    
    if (applications.length === 0) {
        grid.innerHTML = `
            <div class="empty-state">
                <div class="empty-icon">📱</div>
                <p>暂无可用应用</p>
            </div>
        `;
        return;
    }
    
    grid.innerHTML = applications.map(app => renderAppCard(app)).join('');
}

function renderGames() {
    const grid = document.getElementById('gamesGrid');
    const countEl = document.getElementById('gamesCount');
    
    countEl.textContent = `${games.length} 个游戏`;
    
    if (games.length === 0) {
        grid.innerHTML = `
            <div class="empty-state">
                <div class="empty-icon">🎮</div>
                <p>暂无可用游戏</p>
            </div>
        `;
        return;
    }
    
    grid.innerHTML = games.map(app => renderAppCard(app)).join('');
}

function switchTab(tab) {
    currentTab = tab;
    
    document.querySelectorAll('.tab-item').forEach(item => {
        item.classList.toggle('active', item.dataset.tab === tab);
    });
    
    document.getElementById('applicationsSection').style.display = tab === 'applications' ? 'block' : 'none';
    document.getElementById('gamesSection').style.display = tab === 'games' ? 'block' : 'none';
}

async function toggleInstall(appId, isInstalled) {
    showLoading();
    try {
        const action = isInstalled ? 'uninstall' : 'install';
        const result = await fetchApi(action, { app_id: appId });
        
        if (result.success) {
            showToast(result.message, 'success');
            
            const updateApp = (apps) => {
                return apps.map(app => {
                    if (app.app_id === appId) {
                        return { ...app, is_installed: !isInstalled };
                    }
                    return app;
                });
            };
            
            applications = updateApp(applications);
            games = updateApp(games);
            
            renderApplications();
            renderGames();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('操作失败:', error);
        showToast('操作失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function showAddAppModal() {
    document.getElementById('modalTitle').textContent = '添加应用';
    document.getElementById('editAppId').value = '';
    document.getElementById('appName').value = '';
    document.getElementById('appIcon').value = '';
    document.getElementById('appUrl').value = '';
    document.getElementById('appDesc').value = '';
    document.getElementById('appType').value = '1';
    document.getElementById('appPermission').value = '0';
    document.getElementById('addAppModal').classList.add('show');
    loadStaticPaths();
}

function editApp(appId) {
    const allApps = [...applications, ...games];
    const app = allApps.find(a => a.app_id === appId);
    
    if (!app) {
        showToast('应用不存在', 'error');
        return;
    }
    
    document.getElementById('modalTitle').textContent = '编辑应用';
    document.getElementById('editAppId').value = appId;
    document.getElementById('appName').value = app.app_name;
    document.getElementById('appIcon').value = app.icon || '';
    document.getElementById('appUrl').value = app.url;
    document.getElementById('appDesc').value = app.desc || '';
    document.getElementById('appType').value = app.type.toString();
    document.getElementById('appPermission').value = app.permission.toString();
    document.getElementById('addAppModal').classList.add('show');
    loadStaticPaths();
}

function closeAddAppModal() {
    document.getElementById('addAppModal').classList.remove('show');
}

async function loadStaticPaths() {
    if (staticPathsLoaded) return;
    try {
        const data = await Auth.fetchApi(API_BASE, 'staticPaths');
        if (data.paths) {
            staticPathsData = data.paths;
            staticPathsLoaded = true;
        }
    } catch (e) {
        console.error('加载静态路径失败:', e);
    }
}

function showPathDropdown(filter) {
    const dropdown = document.getElementById('pathDropdown');
    if (!staticPathsData.length) return;

    const keyword = (filter || '').toLowerCase();
    const filtered = keyword
        ? staticPathsData.filter(p => p.name.toLowerCase().includes(keyword) || p.path.toLowerCase().includes(keyword))
        : staticPathsData;

    if (!filtered.length) {
        dropdown.classList.remove('show');
        return;
    }

    dropdown.innerHTML = filtered.map((p, i) => `
        <div class="path-dropdown-item" data-index="${i}">
            <div class="item-name">${p.name}</div>
            <div class="item-path">${p.path}/index.html</div>
            ${p.desc ? `<div class="item-desc">${p.desc}</div>` : ''}
        </div>
    `).join('');
    dropdown.classList.add('show');

    dropdown.querySelectorAll('.path-dropdown-item').forEach(el => {
        el.addEventListener('click', function() {
            const idx = parseInt(this.dataset.index);
            const item = filtered[idx];
            document.getElementById('appUrl').value = item.path + '/index.html';
            document.getElementById('appName').value = item.name;
            if (item.desc) {
                document.getElementById('appDesc').value = item.desc;
            }
            dropdown.classList.remove('show');
        });
    });
}

async function submitAppForm(event) {
    event.preventDefault();
    
    const editAppId = document.getElementById('editAppId').value;
    const isEdit = editAppId !== '';
    
    const data = {
        app_name: document.getElementById('appName').value.trim(),
        icon: document.getElementById('appIcon').value.trim() || '📱',
        url: document.getElementById('appUrl').value.trim(),
        desc: document.getElementById('appDesc').value.trim(),
        type: parseInt(document.getElementById('appType').value),
        permission: parseInt(document.getElementById('appPermission').value)
    };
    
    if (!data.app_name) {
        showToast('请输入应用名称', 'error');
        return;
    }
    if (!data.url) {
        showToast('请输入应用URL', 'error');
        return;
    }
    
    showLoading();
    try {
        let result;
        if (isEdit) {
            data.app_id = parseInt(editAppId);
            result = await fetchApi('update', data);
        } else {
            result = await fetchApi('add', data);
        }
        
        if (result.success) {
            showToast(result.message, 'success');
            closeAddAppModal();
            loadAppList();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('保存失败:', error);
        showToast('保存失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

function confirmDeleteApp(appId, appName) {
    showConfirm('🗑️', '删除应用', `确定要删除应用"${appName}"吗？`, async () => {
        showLoading();
        try {
            const result = await fetchApi('delete', { app_id: appId });
            if (result.success) {
                showToast(result.message, 'success');
                loadAppList();
            } else {
                showToast(result.message, 'error');
            }
        } catch (error) {
            console.error('删除失败:', error);
            showToast('删除失败: ' + error.message, 'error');
        } finally {
            hideLoading();
        }
    });
}

document.getElementById('confirmBtn').addEventListener('click', () => {
    if (confirmCallback) {
        confirmCallback();
    }
    closeConfirmModal();
});

function escapeHtml(text) {
    if (text === null || text === undefined) {
        return '';
    }
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal')) {
        closeAddAppModal();
        closeConfirmModal();
    }
});