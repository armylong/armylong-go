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
    loginError: '',
    dockPosition: 'bottom',
    isDraggingDock: false,
    dockDragStartX: 0,
    dockDragStartY: 0,
    windows: [],
    activeWindowId: null,
    windowZIndex: 100,
    activeApps: [],
    isDraggingWindow: false,
    dragWindowId: null,
    dragStartX: 0,
    dragStartY: 0,
    dragWindowStartX: 0,
    dragWindowStartY: 0,
    isResizingWindow: false,
    resizeWindowId: null,
    resizeDirection: null,
    resizeStartX: 0,
    resizeStartY: 0,
    resizeWindowStartWidth: 0,
    resizeWindowStartHeight: 0,
    resizeWindowStartX: 0,
    resizeWindowStartY: 0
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
    loadDockPosition();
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
        <div class="dock dock-position-${state.dockPosition}" id="dock">
            <div class="dock-handle" id="dockHandle"></div>
            <div class="dock-icons-container" id="dockIconsContainer"></div>
        </div>
        <div class="dock-drop-zone" id="dockDropZone"></div>

        <div class="context-menu" id="contextMenu">
            <div class="menu-item" data-action="about-app">
                <span class="menu-item-text">关于</span>
            </div>
            <div class="menu-item" data-action="open-new-tab">
                <span class="menu-item-text">在新标签打开</span>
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
    const dockIconsContainer = document.getElementById('dockIconsContainer');
    if (!dockIconsContainer) return;
    
    const hasActiveApps = state.activeApps.length > 0;
    
    let html = '';
    
    state.dockApps.forEach((appData, index) => {
        const app = APP_ID_MAP[appData.app_id];
        if (!app) return;
        
        const isActive = state.windows.some(w => w.appId === appData.app_id);
        
        html += `
            <div class="dock-icon ${isActive ? 'active' : ''}" 
                 data-app-id="${appData.app_id}" 
                 data-app-name="${app.app_name}"
                 data-index="${index}"
                 data-is-fixed="true"
                 draggable="true">
                <div class="dock-tooltip">${app.app_name}</div>
                <div class="dock-icon-image">${app.icon}</div>
                ${isActive ? '<div class="dock-indicator"></div>' : ''}
            </div>
        `;
    });
    
    if (hasActiveApps) {
        html += '<div class="dock-divider"></div>';
        
        state.activeApps.forEach((appData, index) => {
            const isInDock = state.dockApps.some(dockApp => dockApp.app_id === appData.appId);
            if (isInDock) return;
            
            const isMinimized = state.windows.some(w => w.appId === appData.appId && w.isMinimized);
            const isActive = state.windows.some(w => w.appId === appData.appId && !w.isMinimized);
            
            html += `
                <div class="dock-icon ${isActive ? 'active' : ''} ${isMinimized ? 'minimized' : ''}" 
                     data-app-id="${appData.appId}" 
                     data-app-name="${appData.appName}"
                     data-is-fixed="false"
                     draggable="true">
                    <div class="dock-tooltip">${appData.appName}</div>
                    <div class="dock-icon-image">${appData.appIcon}</div>
                    ${isActive ? '<div class="dock-indicator"></div>' : ''}
                </div>
            `;
        });
    }
    
    dockIconsContainer.innerHTML = html;
    
    bindDockIconEvents();
}

function bindDockIconEvents() {
    document.querySelectorAll('.dock-icon').forEach(icon => {
        icon.addEventListener('click', handleDockIconClick);
    });
}

function handleDockIconClick(e) {
    const dockIcon = e.currentTarget;
    const appId = parseInt(dockIcon.dataset.appId, 10);
    const app = APP_ID_MAP[appId];
    
    if (!app) return;
    
    const openWindows = state.windows.filter(w => w.appId === appId);
    
    if (openWindows.length === 0) {
        openAppWindow(appId, app);
    } else {
        const visibleWindow = openWindows.find(w => !w.isMinimized);
        const minimizedWindow = openWindows.find(w => w.isMinimized);
        
        if (visibleWindow) {
            if (state.activeWindowId === visibleWindow.id) {
                minimizeWindow(visibleWindow.id);
            } else {
                bringWindowToFront(visibleWindow.id);
            }
        } else if (minimizedWindow) {
            restoreWindow(minimizedWindow.id);
        }
    }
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
    bindDockEvents();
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

function bindDockEvents() {
    const dockHandle = document.getElementById('dockHandle');
    const dock = document.getElementById('dock');
    
    if (dockHandle && dock) {
        dockHandle.addEventListener('mousedown', handleDockDragStart);
        document.addEventListener('mousemove', handleDockDrag);
        document.addEventListener('mouseup', handleDockDragEnd);
    }
}

function handleDockDragStart(e) {
    state.isDraggingDock = true;
    state.dockDragStartX = e.clientX;
    state.dockDragStartY = e.clientY;
    e.preventDefault();
    e.stopPropagation();
}

function handleDockDrag(e) {
    if (!state.isDraggingDock) return;
    
    const screenWidth = window.innerWidth;
    const screenHeight = window.innerHeight;
    const mouseX = e.clientX;
    const mouseY = e.clientY;
    
    const edgeThreshold = 60;
    let newPosition = state.dockPosition;
    
    if (mouseY < edgeThreshold) {
        newPosition = 'top';
    } else if (mouseY > screenHeight - edgeThreshold) {
        newPosition = 'bottom';
    } else if (mouseX < edgeThreshold) {
        newPosition = 'left';
    } else if (mouseX > screenWidth - edgeThreshold) {
        newPosition = 'right';
    }
    
    if (newPosition !== state.dockPosition) {
        state.dockPosition = newPosition;
        updateDockPosition();
    }
}

function handleDockDragEnd(e) {
    if (state.isDraggingDock) {
        state.isDraggingDock = false;
        saveDockPosition();
    }
}

function updateDockPosition() {
    const dock = document.getElementById('dock');
    if (dock) {
        dock.classList.remove('dock-position-bottom', 'dock-position-top', 'dock-position-left', 'dock-position-right');
        dock.classList.add(`dock-position-${state.dockPosition}`);
    }
}

function saveDockPosition() {
    try {
        localStorage.setItem('soloCoder_dockPosition', state.dockPosition);
    } catch (e) {
        console.error('Failed to save dock position:', e);
    }
}

function loadDockPosition() {
    try {
        const savedPosition = localStorage.getItem('soloCoder_dockPosition');
        if (savedPosition && ['bottom', 'top', 'left', 'right'].includes(savedPosition)) {
            state.dockPosition = savedPosition;
        }
    } catch (e) {
        console.error('Failed to load dock position:', e);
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
        const app = APP_ID_MAP[appId];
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
        
        contextMenu.classList.add('show');
        
        const menuRect = contextMenu.getBoundingClientRect();
        const screenWidth = window.innerWidth;
        const screenHeight = window.innerHeight;
        
        let left = e.clientX;
        let top = e.clientY;
        
        if (dockIcon) {
            if (top + menuRect.height > screenHeight) {
                top = e.clientY - menuRect.height;
            }
        } else {
            if (top + menuRect.height > screenHeight) {
                top = e.clientY - menuRect.height;
            }
            if (top < 25) {
                top = e.clientY;
            }
        }
        
        if (left + menuRect.width > screenWidth) {
            left = screenWidth - menuRect.width - 10;
        }
        if (left < 0) {
            left = 10;
        }
        
        contextMenu.style.left = `${left}px`;
        contextMenu.style.top = `${top}px`;
        contextMenu.dataset.targetAppId = appId;
        contextMenu.dataset.targetAppName = appName;
        contextMenu.dataset.targetAppUrl = app ? app.url : '';
    }
}

function handleDoubleClick(e) {
    const desktopIcon = e.target.closest('.desktop-icon');
    const dockIcon = e.target.closest('.dock-icon');
    if (desktopIcon || dockIcon) {
        const appId = parseInt((desktopIcon || dockIcon).dataset.appId, 10);
        const app = APP_ID_MAP[appId];
        if (app && app.url) {
            openAppWindow(appId, app);
        }
    }
}

function getWindowsContainer() {
    let container = document.getElementById('windowsContainer');
    if (!container) {
        container = document.createElement('div');
        container.id = 'windowsContainer';
        document.body.appendChild(container);
    }
    return container;
}

function openAppWindow(appId, app) {
    const existingWindows = state.windows.filter(w => w.appId === appId);
    
    if (existingWindows.length > 0) {
        const visibleWindow = existingWindows.find(w => !w.isMinimized);
        const minimizedWindow = existingWindows.find(w => w.isMinimized);
        
        if (visibleWindow) {
            bringWindowToFront(visibleWindow.id);
            return;
        } else if (minimizedWindow) {
            restoreWindow(minimizedWindow.id);
            return;
        }
    }
    
    const windowId = Date.now();
    const screenWidth = window.innerWidth;
    const screenHeight = window.innerHeight;
    const windowWidth = Math.min(900, screenWidth - 100);
    const windowHeight = Math.min(600, screenHeight - 150);
    const windowX = (screenWidth - windowWidth) / 2;
    const windowY = (screenHeight - windowHeight) / 2 - 25;
    
    const newWindow = {
        id: windowId,
        appId: appId,
        appName: app.app_name,
        appIcon: app.icon,
        url: app.url,
        x: windowX,
        y: windowY,
        width: windowWidth,
        height: windowHeight,
        isMinimized: false,
        isMaximized: false,
        prevX: windowX,
        prevY: windowY,
        prevWidth: windowWidth,
        prevHeight: windowHeight,
        zIndex: ++state.windowZIndex
    };
    
    state.windows.push(newWindow);
    state.activeWindowId = windowId;
    
    const isFixedApp = state.dockApps.some(dockApp => dockApp.app_id === appId);
    if (!isFixedApp) {
        const existingActiveApp = state.activeApps.find(a => a.appId === appId);
        if (!existingActiveApp) {
            state.activeApps.push({
                appId: appId,
                appName: app.app_name,
                appIcon: app.icon,
                windowId: windowId
            });
        }
    }
    
    createWindowElement(newWindow);
    renderDock();
    bringWindowToFront(windowId);
}

function createWindowElement(win) {
    const container = getWindowsContainer();
    
    const windowEl = document.createElement('div');
    windowEl.className = 'app-window active';
    windowEl.dataset.windowId = win.id;
    windowEl.style.cssText = `
        position: fixed;
        left: ${win.x}px;
        top: ${win.y}px;
        width: ${win.width}px;
        height: ${win.height}px;
        z-index: ${win.zIndex};
    `;
    
    windowEl.innerHTML = `
        <div class="window-titlebar" data-window-id="${win.id}">
            <div class="window-controls">
                <button class="window-btn window-btn-close" data-action="close" data-window-id="${win.id}" title="关闭"></button>
                <button class="window-btn window-btn-minimize" data-action="minimize" data-window-id="${win.id}" title="最小化"></button>
                <button class="window-btn window-btn-fullscreen" data-action="fullscreen" data-window-id="${win.id}" title="全屏"></button>
            </div>
            <div class="window-title">${win.appIcon} ${win.appName}</div>
        </div>
        <div class="window-content">
            <iframe src="${win.url}" frameborder="0" sandbox="allow-same-origin allow-scripts allow-forms allow-popups"></iframe>
        </div>
        <div class="window-click-capture" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-nw" data-direction="nw" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-n" data-direction="n" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-ne" data-direction="ne" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-e" data-direction="e" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-se" data-direction="se" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-s" data-direction="s" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-sw" data-direction="sw" data-window-id="${win.id}"></div>
        <div class="window-resize-handle resize-w" data-direction="w" data-window-id="${win.id}"></div>
    `;
    
    bindSingleWindowEvents(windowEl, win.id);
    
    container.appendChild(windowEl);
}

function bindSingleWindowEvents(windowEl, windowId) {
    const titlebar = windowEl.querySelector('.window-titlebar');
    if (titlebar) {
        titlebar.addEventListener('mousedown', handleWindowTitlebarMouseDown);
        titlebar.addEventListener('dblclick', handleWindowTitlebarDoubleClick);
    }
    
    windowEl.querySelectorAll('.window-btn').forEach(btn => {
        btn.addEventListener('click', handleWindowButtonClick);
    });
    
    windowEl.querySelectorAll('.window-resize-handle').forEach(handle => {
        handle.addEventListener('mousedown', handleWindowResizeStart);
    });
    
    const clickCapture = windowEl.querySelector('.window-click-capture');
    if (clickCapture) {
        clickCapture.addEventListener('mousedown', (e) => {
            e.preventDefault();
            e.stopPropagation();
            bringWindowToFront(windowId);
        });
    }
    
    windowEl.addEventListener('mousedown', (e) => {
        if (e.target.closest('.window-controls') || e.target.closest('.window-resize-handle')) return;
        if (e.target.classList.contains('window-click-capture')) return;
        bringWindowToFront(windowId);
    });
}

function handleWindowTitlebarMouseDown(e) {
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    const win = state.windows.find(w => w.id === windowId);
    
    if (!win || win.isMaximized) return;
    
    if (e.target.closest('.window-controls')) return;
    
    state.isDraggingWindow = true;
    state.dragWindowId = windowId;
    state.dragStartX = e.clientX;
    state.dragStartY = e.clientY;
    state.dragWindowStartX = win.x;
    state.dragWindowStartY = win.y;
    
    bringWindowToFront(windowId);
    e.preventDefault();
}

function handleWindowTitlebarDoubleClick(e) {
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    if (e.target.closest('.window-controls')) return;
    toggleMaximize(windowId);
}

function handleWindowButtonClick(e) {
    e.stopPropagation();
    const action = e.currentTarget.dataset.action;
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    
    switch (action) {
        case 'close':
            closeWindow(windowId);
            break;
        case 'minimize':
            minimizeWindow(windowId);
            break;
        case 'fullscreen':
            toggleFullscreen(windowId);
            break;
    }
}

function handleWindowResizeStart(e) {
    const direction = e.currentTarget.dataset.direction;
    const windowId = parseInt(e.currentTarget.dataset.windowId, 10);
    const win = state.windows.find(w => w.id === windowId);
    
    if (!win || win.isMaximized) return;
    
    state.isResizingWindow = true;
    state.resizeWindowId = windowId;
    state.resizeDirection = direction;
    state.resizeStartX = e.clientX;
    state.resizeStartY = e.clientY;
    state.resizeWindowStartX = win.x;
    state.resizeWindowStartY = win.y;
    state.resizeWindowStartWidth = win.width;
    state.resizeWindowStartHeight = win.height;
    
    e.preventDefault();
    e.stopPropagation();
}

function bringWindowToFront(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    state.activeWindowId = windowId;
    win.zIndex = ++state.windowZIndex;
    
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        document.querySelectorAll('.app-window').forEach(el => {
            el.classList.remove('active');
            const capture = el.querySelector('.window-click-capture');
            if (capture) {
                capture.style.display = 'block';
            }
        });
        windowEl.classList.add('active');
        windowEl.style.zIndex = win.zIndex;
        
        const activeCapture = windowEl.querySelector('.window-click-capture');
        if (activeCapture) {
            activeCapture.style.display = 'none';
        }
    }
}

function closeWindow(windowId) {
    const winIndex = state.windows.findIndex(w => w.id === windowId);
    if (winIndex === -1) return;
    
    const win = state.windows[winIndex];
    const appId = win.appId;
    
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.remove();
    }
    
    state.windows.splice(winIndex, 1);
    
    const otherWindowsWithSameApp = state.windows.filter(w => w.appId === appId);
    if (otherWindowsWithSameApp.length === 0) {
        const activeAppIndex = state.activeApps.findIndex(a => a.appId === appId);
        if (activeAppIndex !== -1) {
            state.activeApps.splice(activeAppIndex, 1);
        }
    }
    
    if (state.activeWindowId === windowId) {
        const remainingWindows = state.windows.filter(w => !w.isMinimized);
        if (remainingWindows.length > 0) {
            state.activeWindowId = remainingWindows[remainingWindows.length - 1].id;
            bringWindowToFront(state.activeWindowId);
        } else {
            state.activeWindowId = null;
        }
    }
    
    renderDock();
}

function minimizeWindow(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    win.isMinimized = true;
    
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.classList.add('minimized');
    }
    
    if (state.activeWindowId === windowId) {
        const remainingWindows = state.windows.filter(w => !w.isMinimized);
        if (remainingWindows.length > 0) {
            state.activeWindowId = remainingWindows[remainingWindows.length - 1].id;
            bringWindowToFront(state.activeWindowId);
        } else {
            state.activeWindowId = null;
        }
    }
    
    renderDock();
}

function restoreWindow(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    win.isMinimized = false;
    state.activeWindowId = windowId;
    win.zIndex = ++state.windowZIndex;
    
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (windowEl) {
        windowEl.classList.remove('minimized');
    }
    
    renderDock();
    bringWindowToFront(windowId);
}

function toggleMaximize(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (!windowEl) return;
    
    if (win.isMaximized) {
        win.isMaximized = false;
        win.x = win.prevX;
        win.y = win.prevY;
        win.width = win.prevWidth;
        win.height = win.prevHeight;
        
        windowEl.classList.remove('maximized');
        windowEl.style.left = `${win.x}px`;
        windowEl.style.top = `${win.y}px`;
        windowEl.style.width = `${win.width}px`;
        windowEl.style.height = `${win.height}px`;
        windowEl.style.right = '';
        windowEl.style.bottom = '';
    } else {
        win.prevX = win.x;
        win.prevY = win.y;
        win.prevWidth = win.width;
        win.prevHeight = win.height;
        win.isMaximized = true;
        
        windowEl.classList.add('maximized');
        windowEl.style.left = '0';
        windowEl.style.top = '25px';
        windowEl.style.right = '0';
        windowEl.style.bottom = '0';
        windowEl.style.width = 'auto';
        windowEl.style.height = 'auto';
    }
    
    bringWindowToFront(windowId);
}

let currentFullscreenWindowId = null;

function toggleFullscreen(windowId) {
    const win = state.windows.find(w => w.id === windowId);
    if (!win) return;
    
    const windowEl = document.querySelector(`.app-window[data-window-id="${windowId}"]`);
    if (!windowEl) return;
    
    if (document.fullscreenElement) {
        document.exitFullscreen();
        currentFullscreenWindowId = null;
    } else {
        currentFullscreenWindowId = windowId;
        windowEl.requestFullscreen().catch(err => {
            console.error('Fullscreen error:', err);
        });
    }
}

document.addEventListener('fullscreenchange', () => {
    if (!document.fullscreenElement && currentFullscreenWindowId) {
        currentFullscreenWindowId = null;
    }
});

document.addEventListener('mousemove', (e) => {
    if (state.isDraggingWindow) {
        const win = state.windows.find(w => w.id === state.dragWindowId);
        if (win) {
            const deltaX = e.clientX - state.dragStartX;
            const deltaY = e.clientY - state.dragStartY;
            win.x = state.dragWindowStartX + deltaX;
            win.y = state.dragWindowStartY + deltaY;
            
            const windowEl = document.querySelector(`.app-window[data-window-id="${win.id}"]`);
            if (windowEl) {
                windowEl.style.left = `${win.x}px`;
                windowEl.style.top = `${win.y}px`;
            }
        }
    }
    
    if (state.isResizingWindow) {
        const win = state.windows.find(w => w.id === state.resizeWindowId);
        if (win) {
            const deltaX = e.clientX - state.resizeStartX;
            const deltaY = e.clientY - state.resizeStartY;
            const minWidth = 300;
            const minHeight = 200;
            
            switch (state.resizeDirection) {
                case 'e':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth + deltaX);
                    break;
                case 'se':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth + deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight + deltaY);
                    break;
                case 's':
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight + deltaY);
                    break;
                case 'sw':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth - deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight + deltaY);
                    if (win.width > minWidth) {
                        win.x = state.resizeWindowStartX + deltaX;
                    }
                    break;
                case 'w':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth - deltaX);
                    if (win.width > minWidth) {
                        win.x = state.resizeWindowStartX + deltaX;
                    }
                    break;
                case 'nw':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth - deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight - deltaY);
                    if (win.width > minWidth) {
                        win.x = state.resizeWindowStartX + deltaX;
                    }
                    if (win.height > minHeight) {
                        win.y = state.resizeWindowStartY + deltaY;
                    }
                    break;
                case 'n':
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight - deltaY);
                    if (win.height > minHeight) {
                        win.y = state.resizeWindowStartY + deltaY;
                    }
                    break;
                case 'ne':
                    win.width = Math.max(minWidth, state.resizeWindowStartWidth + deltaX);
                    win.height = Math.max(minHeight, state.resizeWindowStartHeight - deltaY);
                    if (win.height > minHeight) {
                        win.y = state.resizeWindowStartY + deltaY;
                    }
                    break;
            }
            
            const windowEl = document.querySelector(`.app-window[data-window-id="${win.id}"]`);
            if (windowEl) {
                windowEl.style.left = `${win.x}px`;
                windowEl.style.top = `${win.y}px`;
                windowEl.style.width = `${win.width}px`;
                windowEl.style.height = `${win.height}px`;
            }
        }
    }
});

document.addEventListener('mouseup', () => {
    state.isDraggingWindow = false;
    state.dragWindowId = null;
    state.isResizingWindow = false;
    state.resizeWindowId = null;
    state.resizeDirection = null;
});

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
        case 'open-new-tab':
            const appUrl = contextMenu.dataset.targetAppUrl;
            if (appUrl) {
                window.open(appUrl, '_blank');
            }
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
        bindAppleLogoEvent();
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

function isMouseOverDock(clientX, clientY) {
    const dock = document.getElementById('dock');
    if (!dock) return false;
    
    const dockRect = dock.getBoundingClientRect();
    return clientX >= dockRect.left && clientX <= dockRect.right &&
           clientY >= dockRect.top && clientY <= dockRect.bottom;
}

function handleDragOver(e) {
    e.preventDefault();
    const dockDropZone = document.getElementById('dockDropZone');
    
    if (isMouseOverDock(e.clientX, e.clientY)) {
        dockDropZone.classList.add('active');
        
        if (state.dragData && state.dragData.type === 'dock') {
            updateDragIndicator(e.clientX, e.clientY);
        }
    } else {
        dockDropZone.classList.remove('active');
        clearDragIndicator();
    }
}

function updateDragIndicator(clientX, clientY) {
    clearDragIndicator();
    
    const dockIconsContainer = document.getElementById('dockIconsContainer');
    if (!dockIconsContainer) return;
    
    const icons = dockIconsContainer.querySelectorAll('.dock-icon[data-is-fixed="true"]');
    if (icons.length === 0) return;
    
    let insertIndex = icons.length;
    
    for (let i = 0; i < icons.length; i++) {
        const iconRect = icons[i].getBoundingClientRect();
        const isHorizontal = state.dockPosition === 'bottom' || state.dockPosition === 'top';
        
        if (isHorizontal) {
            const iconCenterX = iconRect.left + iconRect.width / 2;
            if (clientX < iconCenterX) {
                insertIndex = i;
                break;
            }
        } else {
            const iconCenterY = iconRect.top + iconRect.height / 2;
            if (clientY < iconCenterY) {
                insertIndex = i;
                break;
            }
        }
    }
    
    state.dragData.targetIndex = insertIndex;
    
    const indicator = document.createElement('div');
    indicator.className = 'dock-drag-indicator';
    indicator.id = 'dockDragIndicator';
    
    if (insertIndex < icons.length) {
        const targetIcon = icons[insertIndex];
        const targetRect = targetIcon.getBoundingClientRect();
        const isHorizontal = state.dockPosition === 'bottom' || state.dockPosition === 'top';
        
        if (isHorizontal) {
            indicator.style.left = `${targetRect.left}px`;
            indicator.style.top = `${targetRect.top}px`;
            indicator.style.height = `${targetRect.height}px`;
        } else {
            indicator.style.left = `${targetRect.left}px`;
            indicator.style.top = `${targetRect.top}px`;
            indicator.style.width = `${targetRect.width}px`;
        }
    } else if (icons.length > 0) {
        const lastIcon = icons[icons.length - 1];
        const lastRect = lastIcon.getBoundingClientRect();
        const isHorizontal = state.dockPosition === 'bottom' || state.dockPosition === 'top';
        
        if (isHorizontal) {
            indicator.style.left = `${lastRect.right}px`;
            indicator.style.top = `${lastRect.top}px`;
            indicator.style.height = `${lastRect.height}px`;
        } else {
            indicator.style.left = `${lastRect.left}px`;
            indicator.style.top = `${lastRect.bottom}px`;
            indicator.style.width = `${lastRect.width}px`;
        }
    }
    
    document.body.appendChild(indicator);
}

function clearDragIndicator() {
    const indicator = document.getElementById('dockDragIndicator');
    if (indicator) {
        indicator.remove();
    }
}

async function handleDrop(e) {
    e.preventDefault();
    if (!state.dragData) return;

    const dockDropZone = document.getElementById('dockDropZone');
    dockDropZone.classList.remove('active');
    clearDragIndicator();

    const isDroppingToDock = isMouseOverDock(e.clientX, e.clientY);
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
        
        await reorderDockApps();
        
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
    } else if (state.dragData.type === 'dock' && isDroppingToDock) {
        const fromIndex = state.dragData.index;
        const toIndex = state.dragData.targetIndex !== undefined ? state.dragData.targetIndex : fromIndex;
        
        if (fromIndex !== toIndex) {
            const appData = state.dockApps[fromIndex];
            
            state.dockApps.splice(fromIndex, 1);
            
            const adjustedToIndex = toIndex > fromIndex ? toIndex - 1 : toIndex;
            state.dockApps.splice(adjustedToIndex, 0, appData);
            
            await reorderDockApps();
            
            renderDock();
        }
    }
}

async function reorderDockApps() {
    for (let i = 0; i < state.dockApps.length; i++) {
        state.dockApps[i].dock_index = i;
        await saveDockApp(state.dockApps[i].app_id, i);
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
