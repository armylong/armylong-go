let APPS = [];
const APP_MAP = {};
const APP_ID_MAP = {};

let state = {
    uid: null,
    user: null,
    token: null,
    userPermission: 0,
    desktopApps: [],
    dockApps: [],
    selectedIcon: null,
    dragData: null,
    loginTab: 'login',
    loginError: ''
};

function initAppMap(apps) {
    APPS = apps || [];
    Object.keys(APP_MAP).forEach(key => delete APP_MAP[key]);
    Object.keys(APP_ID_MAP).forEach(key => delete APP_ID_MAP[key]);
    APPS.forEach(app => {
        APP_MAP[app.app_name] = app;
        APP_ID_MAP[app.app_id] = app;
    });
}

function fetchWithAuth(url, options = {}) {
    const headers = options.headers || {};
    if (state.token) {
        headers['Authorization'] = state.token;
    }
    return fetch(url, { ...options, headers });
}

async function init() {
    loadTokenFromStorage();
    await loadDesktopOs();
    render();
    bindEvents();
    startClock();
}

function loadTokenFromStorage() {
    state.token = localStorage.getItem('auth_token');
}

function saveTokenToStorage(token) {
    state.token = token;
    if (token) {
        localStorage.setItem('auth_token', token);
    } else {
        localStorage.removeItem('auth_token');
    }
}

async function loadDesktopOs() {
    if (!state.token) {
        APPS = [];
        state.desktopApps = [];
        state.dockApps = [];
        return;
    }

    try {
        const response = await fetchWithAuth('/index/desktopOs');
        const result = await response.json();

        if (result.errorCode === 0 && result.responseData) {
            const data = result.responseData;
            state.user = data.user;
            state.uid = data.user?.uid;
            state.userPermission = data.user_permission || 0;
            initAppMap(data.apps || []);

            if (data.layout) {
                state.desktopApps = (data.layout.desktop_apps || []).map(app => ({
                    app_id: app.app_id,
                    app_name: app.app_name,
                    x: app.x,
                    y: app.y
                }));
                state.dockApps = (data.layout.dock_apps || []).map(app => ({
                    app_id: app.app_id,
                    app_name: app.app_name,
                    dock_index: app.dock_index
                }));
            }
        } else if (result.errorCode === 401) {
            saveTokenToStorage(null);
            initAppMap([]);
            state.desktopApps = [];
            state.dockApps = [];
        }
    } catch (e) {
        console.error('Failed to load desktop os:', e);
        initAppMap([]);
        state.desktopApps = [];
        state.dockApps = [];
    }
}

async function saveDesktopApp(appId, x, y) {
    if (!state.uid || !appId) return;
    try {
        const response = await fetchWithAuth('/settings/setDesktopApp', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                uid: state.uid,
                app_id: appId,
                x: x,
                y: y
            })
        });
        const result = await response.json();
        if (result.errorCode !== 0) {
            console.error('Failed to save desktop app:', result.errorMsg);
        }
    } catch (e) {
        console.error('Failed to save desktop app:', e);
    }
}

async function saveDockApp(appId, dockIndex) {
    if (!state.uid || !appId) return;
    try {
        const response = await fetchWithAuth('/settings/setDockApp', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                uid: state.uid,
                app_id: appId,
                dock_index: dockIndex
            })
        });
        const result = await response.json();
        if (result.errorCode !== 0) {
            console.error('Failed to save dock app:', result.errorMsg);
        }
    } catch (e) {
        console.error('Failed to save dock app:', e);
    }
}

function render() {
    const app = document.getElementById('app');
    app.innerHTML = `
        <div class="statusbar">
            <div class="statusbar-left">
                <div class="apple-logo">🍎</div>
                <div class="site-name">阿米龙</div>
            </div>
            <div class="statusbar-right">
                <div class="datetime" id="datetime"></div>
            </div>
        </div>

        <div class="apple-menu" id="appleMenu">
            <div class="menu-item" data-action="about">
                <span class="menu-item-icon"></span>
                <span class="menu-item-text">关于阿米龙</span>
            </div>
            <div class="menu-divider"></div>
            <div class="user-section" id="userSection">
                ${renderUserSection()}
            </div>
            <div class="menu-divider"></div>
            <div class="menu-item" data-action="settings">
                <span class="menu-item-icon">⚙️</span>
                <span class="menu-item-text">系统设置</span>
            </div>
            ${state.user ? `
            <div class="menu-divider"></div>
            <div class="menu-item" data-action="logout">
                <span class="menu-item-icon">🚪</span>
                <span class="menu-item-text">退出登录</span>
            </div>
            ` : ''}
        </div>

        <div class="desktop" id="desktop"></div>
        <div class="dock" id="dock"></div>
        <div class="dock-drop-zone" id="dockDropZone"></div>

        <div class="context-menu" id="contextMenu">
            <div class="menu-item" data-action="about-app">
                <span class="menu-item-text">关于</span>
            </div>
            <div class="menu-divider" id="uninstallDivider" style="display: none;"></div>
            <div class="menu-item" data-action="uninstall" id="uninstallMenuItem" style="display: none;">
                <span class="menu-item-text" style="color: #ff3b30;">卸载</span>
            </div>
        </div>

        <div class="about-modal" id="aboutModal">
            <div class="about-modal-content">
                <div class="about-modal-icon" id="aboutModalIcon"></div>
                <div class="about-modal-title" id="aboutModalTitle"></div>
                <div class="about-modal-version" id="aboutModalVersion"></div>
                <div class="about-modal-description" id="aboutModalDescription"></div>
                <button class="about-modal-btn" onclick="closeAboutModal()">确定</button>
            </div>
        </div>

        <div class="login-modal" id="loginModal">
            <div class="login-modal-content">
                <button class="login-modal-close" onclick="closeLoginModal()">×</button>
                <div class="login-modal-header">
                    <div class="login-modal-title">阿米龙</div>
                </div>
                <div class="login-tabs">
                    <div class="login-tab ${state.loginTab === 'login' ? 'active' : ''}" data-tab="login">登录</div>
                    <div class="login-tab ${state.loginTab === 'register' ? 'active' : ''}" data-tab="register">注册</div>
                </div>
                <form class="login-form" id="loginForm" onsubmit="handleLoginSubmit(event)">
                    ${state.loginTab === 'login' ? `
                        <div class="login-form-group">
                            <label>账号</label>
                            <input type="text" name="account" placeholder="请输入账号" required>
                        </div>
                        <div class="login-form-group">
                            <label>密码</label>
                            <input type="password" name="password" placeholder="请输入密码" required>
                        </div>
                    ` : `
                        <div class="login-form-group">
                            <label>账号</label>
                            <input type="text" name="account" placeholder="请输入账号" required>
                        </div>
                        <div class="login-form-group">
                            <label>用户名</label>
                            <input type="text" name="name" placeholder="请输入用户名" required>
                        </div>
                        <div class="login-form-group">
                            <label>密码</label>
                            <input type="password" name="password" placeholder="请输入密码" required>
                        </div>
                    `}
                    <button type="submit" class="login-submit-btn">${state.loginTab === 'login' ? '登录' : '注册'}</button>
                    ${state.loginError ? `<div class="login-error">${state.loginError}</div>` : ''}
                </form>
            </div>
        </div>
    `;
    renderDesktop();
    renderDock();
}

function renderUserSection() {
    if (state.user) {
        let adminBadge = '';
        if (state.userPermission === 1) {
            adminBadge = '<span style="color: #ff6b6b; font-size: 12px;">超级管理员</span>';
        } else if (state.userPermission === 2) {
            adminBadge = '<span style="color: #4ecdc4; font-size: 12px;">管理员</span>';
        }
        return `
            <div class="user-avatar">👤</div>
            <div class="user-info">
                <div class="user-name">${state.user.name || '用户'} ${adminBadge}</div>
                <div class="user-account">${state.user.account || ''}</div>
            </div>
        `;
    } else {
        return `
            <div class="user-avatar">👤</div>
            <div class="user-info">
                <div class="user-name">未登录</div>
                <div class="user-account">点击登录使用更多功能</div>
            </div>
            <button class="user-login-btn" data-action="login">登录</button>
        `;
    }
}

function renderDesktop() {
    const desktop = document.getElementById('desktop');
    const desktopRect = desktop.getBoundingClientRect();
    desktop.innerHTML = state.desktopApps.map((appData, index) => {
        const app = APP_ID_MAP[appData.app_id];
        if (!app) return '';
        const x = (appData.x / 100) * desktopRect.width;
        const y = (appData.y / 100) * (desktopRect.height - 80);
        return `
            <div class="desktop-icon" 
                 data-app-id="${appData.app_id}" 
                 data-app-name="${app.app_name}"
                 data-index="${index}"
                 style="left: ${x}px; top: ${y}px;"
                 draggable="true">
                <div class="desktop-icon-image">${app.icon}</div>
                <div class="desktop-icon-label">${app.app_name}</div>
            </div>
        `;
    }).join('');
}

function renderDock() {
    const dock = document.getElementById('dock');
    dock.innerHTML = state.dockApps.map((appData, index) => {
        const app = APP_ID_MAP[appData.app_id];
        if (!app) return '';
        return `
            <div class="dock-icon" 
                 data-app-id="${appData.app_id}" 
                 data-app-name="${app.app_name}"
                 data-index="${index}"
                 draggable="true">
                <div class="dock-tooltip">${app.app_name}</div>
                <div class="dock-icon-image">${app.icon}</div>
            </div>
        `;
    }).join('');
}

function bindEvents() {
    document.addEventListener('click', handleGlobalClick);
    document.addEventListener('contextmenu', handleContextMenu);
    document.addEventListener('dblclick', handleDoubleClick);
    document.addEventListener('dragstart', handleDragStart);
    document.addEventListener('dragover', handleDragOver);
    document.addEventListener('drop', handleDrop);
    document.addEventListener('dragend', handleDragEnd);
    bindAppleLogoEvent();
}

function bindAppleLogoEvent() {
    const appleLogo = document.querySelector('.apple-logo');
    if (appleLogo) {
        appleLogo.onclick = (e) => {
            e.stopPropagation();
            toggleAppleMenu();
        };
    }
}

function handleGlobalClick(e) {
    const appleMenu = document.getElementById('appleMenu');
    const contextMenu = document.getElementById('contextMenu');

    if (!e.target.closest('.apple-logo') && !e.target.closest('.apple-menu')) {
        appleMenu.classList.remove('show');
    }
    contextMenu.classList.remove('show');

    if (e.target.closest('.desktop-icon')) {
        document.querySelectorAll('.desktop-icon').forEach(icon => icon.classList.remove('selected'));
        e.target.closest('.desktop-icon').classList.add('selected');
        state.selectedIcon = e.target.closest('.desktop-icon');
    } else if (!e.target.closest('.context-menu')) {
        document.querySelectorAll('.desktop-icon').forEach(icon => icon.classList.remove('selected'));
        state.selectedIcon = null;
    }

    if (e.target.closest('.menu-item')) {
        handleMenuAction(e.target.closest('.menu-item').dataset.action);
    }
    if (e.target.closest('.user-login-btn')) {
        showLoginModal();
    }
    if (e.target.closest('.login-tab')) {
        switchLoginTab(e.target.closest('.login-tab').dataset.tab);
    }
}

function handleContextMenu(e) {
    e.preventDefault();
    const desktopIcon = e.target.closest('.desktop-icon');
    const dockIcon = e.target.closest('.dock-icon');
    if (desktopIcon || dockIcon) {
        const appId = parseInt((desktopIcon || dockIcon).dataset.appId, 10);
        const appName = (desktopIcon || dockIcon).dataset.appName;
        const contextMenu = document.getElementById('contextMenu');
        const uninstallDivider = document.getElementById('uninstallDivider');
        const uninstallMenuItem = document.getElementById('uninstallMenuItem');
        
        const isLongStore = appName === 'Long Store';
        
        if (isLongStore) {
            uninstallDivider.style.display = 'none';
            uninstallMenuItem.style.display = 'none';
        } else {
            uninstallDivider.style.display = 'block';
            uninstallMenuItem.style.display = 'block';
        }
        
        contextMenu.style.left = `${e.clientX}px`;
        contextMenu.style.top = `${e.clientY}px`;
        contextMenu.dataset.targetAppId = appId;
        contextMenu.dataset.targetAppName = appName;
        contextMenu.classList.add('show');
    }
}

function handleDoubleClick(e) {
    const desktopIcon = e.target.closest('.desktop-icon');
    const dockIcon = e.target.closest('.dock-icon');
    if (desktopIcon || dockIcon) {
        const appId = parseInt((desktopIcon || dockIcon).dataset.appId, 10);
        const app = APP_ID_MAP[appId];
        if (app && app.url) {
            window.open(app.url, '_blank');
        }
    }
}

async function handleMenuAction(action) {
    const contextMenu = document.getElementById('contextMenu');
    switch (action) {
        case 'about':
            showAboutModal({
                icon: '🍎',
                app_name: '阿米龙',
                desc: '阿米龙是一个综合应用平台，提供棋牌游戏、休闲游戏等多种娱乐应用。'
            });
            break;
        case 'settings':
            alert('系统设置功能开发中...');
            break;
        case 'about-app':
            const appId = parseInt(contextMenu.dataset.targetAppId, 10);
            const app = APP_ID_MAP[appId];
            if (app) showAboutModal(app);
            break;
        case 'uninstall':
            await handleUninstall(contextMenu);
            break;
        case 'login':
            showLoginModal();
            break;
        case 'logout':
            await handleLogout();
            break;
    }
    document.getElementById('appleMenu').classList.remove('show');
    contextMenu.classList.remove('show');
}

async function handleUninstall(contextMenu) {
    const appId = parseInt(contextMenu.dataset.targetAppId, 10);
    const appName = contextMenu.dataset.targetAppName;
    
    if (!confirm(`确定要卸载应用"${appName}"吗？`)) {
        return;
    }
    
    try {
        const response = await fetchWithAuth('/long_store/uninstall', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                app_id: appId
            })
        });
        const result = await response.json();
        
        if (result.errorCode === 0 && result.responseData && result.responseData.success) {
            await loadDesktopOs();
            render();
            renderDesktop();
            renderDock();
        } else {
            alert(result.errorMsg || '卸载失败');
        }
    } catch (e) {
        console.error('Uninstall failed:', e);
        alert('卸载失败: ' + e.message);
    }
}

function showAboutModal(app) {
    document.getElementById('aboutModalIcon').textContent = app.icon || '📱';
    document.getElementById('aboutModalTitle').textContent = app.app_name || '应用';
    document.getElementById('aboutModalVersion').textContent = '版本 1.0.0';
    document.getElementById('aboutModalDescription').textContent = app.desc || '';
    document.getElementById('aboutModal').classList.add('show');
}

function closeAboutModal() {
    document.getElementById('aboutModal').classList.remove('show');
}

function toggleAppleMenu() {
    document.getElementById('appleMenu').classList.toggle('show');
}

function showLoginModal() {
    state.loginError = '';
    state.loginTab = 'login';
    render();
    document.getElementById('appleMenu').classList.remove('show');
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}

function closeLoginModal() {
    document.getElementById('loginModal').classList.remove('show');
    state.loginError = '';
}

function switchLoginTab(tab) {
    state.loginTab = tab;
    state.loginError = '';
    render();
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}

async function handleLoginSubmit(e) {
    e.preventDefault();
    const form = e.target;
    const formData = new FormData(form);
    const data = {};
    for (const [key, value] of formData.entries()) {
        data[key] = value;
    }
    data.device_type = 'pc';

    const url = state.loginTab === 'login' ? '/auth/login' : '/auth/register';
    try {
        const response = await fetch(url, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        const result = await response.json();

        if (result.errorCode === 0 && result.responseData) {
            state.user = result.responseData.user;
            state.uid = result.responseData.user.uid;
            saveTokenToStorage(result.responseData.token);
            state.loginError = '';
            state.desktopApps = [];
            state.dockApps = [];

            closeLoginModal();
            await loadDesktopOs();
            render();
            bindAppleLogoEvent();
            renderDesktop();
            renderDock();
        } else {
            state.loginError = result.errorMsg || '操作失败，请重试';
            render();
            setTimeout(() => {
                document.getElementById('loginModal').classList.add('show');
            }, 10);
        }
    } catch (e) {
        state.loginError = '网络错误，请重试';
        render();
        setTimeout(() => {
            document.getElementById('loginModal').classList.add('show');
        }, 10);
    }
}

async function handleLogout() {
    try {
        await fetchWithAuth('/auth/logout', { method: 'POST' });
        state.user = null;
        state.uid = null;
        state.userPermission = 0;
        saveTokenToStorage(null);
        state.desktopApps = [];
        state.dockApps = [];
        initAppMap([]);

        await loadDesktopOs();
        render();
        renderDesktop();
        renderDock();
    } catch (e) {
        console.error('Logout failed:', e);
    }
}

function handleDragStart(e) {
    const desktopIcon = e.target.closest('.desktop-icon');
    const dockIcon = e.target.closest('.dock-icon');
    if (desktopIcon) {
        desktopIcon.classList.add('dragging');
        state.dragData = {
            type: 'desktop',
            app_id: parseInt(desktopIcon.dataset.appId, 10),
            app_name: desktopIcon.dataset.appName,
            index: parseInt(desktopIcon.dataset.index, 10)
        };
        e.dataTransfer.effectAllowed = 'move';
    } else if (dockIcon) {
        dockIcon.classList.add('dragging');
        state.dragData = {
            type: 'dock',
            app_id: parseInt(dockIcon.dataset.appId, 10),
            app_name: dockIcon.dataset.appName,
            index: parseInt(dockIcon.dataset.index, 10)
        };
        e.dataTransfer.effectAllowed = 'move';
    }
}

function handleDragOver(e) {
    e.preventDefault();
    const dockDropZone = document.getElementById('dockDropZone');
    if (e.clientY > window.innerHeight - 80) {
        dockDropZone.classList.add('active');
    } else {
        dockDropZone.classList.remove('active');
    }
}

async function handleDrop(e) {
    e.preventDefault();
    if (!state.dragData) return;

    const dockDropZone = document.getElementById('dockDropZone');
    dockDropZone.classList.remove('active');

    const isDroppingToDock = e.clientY > window.innerHeight - 80;
    const desktop = document.getElementById('desktop');
    const desktopRect = desktop.getBoundingClientRect();

    if (state.dragData.type === 'desktop' && isDroppingToDock) {
        const appData = state.desktopApps[state.dragData.index];
        state.desktopApps.splice(state.dragData.index, 1);
        const newDockIndex = state.dockApps.length;
        state.dockApps.push({
            app_id: appData.app_id,
            app_name: appData.app_name,
            dock_index: newDockIndex
        });
        await saveDockApp(appData.app_id, newDockIndex);
        renderDesktop();
        renderDock();
    } else if (state.dragData.type === 'dock' && !isDroppingToDock) {
        const appData = state.dockApps[state.dragData.index];
        state.dockApps.splice(state.dragData.index, 1);
        const newX = Math.round(((e.clientX - desktopRect.left) / desktopRect.width) * 100);
        const newY = Math.round(((e.clientY - desktopRect.top - 25) / (desktopRect.height - 80)) * 100);
        state.desktopApps.push({
            app_id: appData.app_id,
            app_name: appData.app_name,
            x: newX,
            y: newY
        });
        await saveDesktopApp(appData.app_id, newX, newY);
        renderDesktop();
        renderDock();
    } else if (state.dragData.type === 'desktop' && !isDroppingToDock) {
        const appData = state.desktopApps[state.dragData.index];
        const newX = Math.round(((e.clientX - desktopRect.left) / desktopRect.width) * 100);
        const newY = Math.round(((e.clientY - desktopRect.top - 25) / (desktopRect.height - 80)) * 100);
        appData.x = newX;
        appData.y = newY;
        await saveDesktopApp(appData.app_id, newX, newY);
        renderDesktop();
    }
}

function handleDragEnd(e) {
    document.querySelectorAll('.desktop-icon.dragging, .dock-icon.dragging').forEach(el => {
        el.classList.remove('dragging');
    });
    document.getElementById('dockDropZone').classList.remove('active');
    state.dragData = null;
}

function startClock() {
    function updateClock() {
        const now = new Date();
        const weekdays = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'];
        const datetimeEl = document.getElementById('datetime');
        if (datetimeEl) {
            datetimeEl.textContent = `${now.getMonth() + 1}月${now.getDate()}日 ${weekdays[now.getDay()]} ${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}`;
        }
    }
    updateClock();
    setInterval(updateClock, 1000);
}

window.closeAboutModal = closeAboutModal;
window.closeLoginModal = closeLoginModal;
window.handleLoginSubmit = handleLoginSubmit;
window.switchLoginTab = switchLoginTab;

init();
