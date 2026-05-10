import { Auth, PERMISSION, PERMISSION_NAMES } from '/static/_common/auth.js';
import { state, APP_ID_MAP } from './state.js';
import { bindDockIconEvents } from './dock-events.js';
import { setRenderDock } from './render-helper.js';

export function render() {
    setRenderDock(renderDock);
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
                <button class="about-modal-btn" onclick="window.closeAboutModal()">确定</button>
            </div>
        </div>

        <div class="login-modal" id="loginModal">
            <div class="login-modal-content">
                <button class="login-modal-close" onclick="window.closeLoginModal()">×</button>
                <div class="login-modal-header">
                    <div class="login-modal-title">阿米龙</div>
                </div>
                <div class="login-tabs">
                    <div class="login-tab ${state.loginTab === 'login' ? 'active' : ''}" data-tab="login">登录</div>
                    <div class="login-tab ${state.loginTab === 'register' ? 'active' : ''}" data-tab="register">注册</div>
                </div>
                <form class="login-form" id="loginForm" onsubmit="window.handleLoginSubmit(event)">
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

export function renderUserSection() {
    if (state.user) {
        let adminBadge = '';
        if (Auth.isSuperAdmin()) {
            adminBadge = `<span style="color: #ff6b6b; font-size: 12px;">${PERMISSION_NAMES[PERMISSION.SUPER_ADMIN]}</span>`;
        } else if (Auth.isAdmin()) {
            adminBadge = `<span style="color: #4ecdc4; font-size: 12px;">${PERMISSION_NAMES[PERMISSION.ADMIN]}</span>`;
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

export function renderDesktop() {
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

export function renderDock() {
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

export function updateDockPosition() {
    const dock = document.getElementById('dock');
    if (dock) {
        dock.classList.remove('dock-position-bottom', 'dock-position-top', 'dock-position-left', 'dock-position-right');
        dock.classList.add(`dock-position-${state.dockPosition}`);
    }
}

export function showAboutModal(app) {
    document.getElementById('aboutModalIcon').textContent = app.icon || '📱';
    document.getElementById('aboutModalTitle').textContent = app.app_name || '应用';
    document.getElementById('aboutModalVersion').textContent = '版本 1.0.0';
    document.getElementById('aboutModalDescription').textContent = app.desc || '';
    document.getElementById('aboutModal').classList.add('show');
}

export function closeAboutModal() {
    document.getElementById('aboutModal').classList.remove('show');
}

export function toggleAppleMenu() {
    document.getElementById('appleMenu').classList.toggle('show');
}

export function showLoginModal() {
    state.loginError = '';
    state.loginTab = 'login';
    render();
    document.getElementById('appleMenu').classList.remove('show');
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}

export function closeLoginModal() {
    document.getElementById('loginModal').classList.remove('show');
    state.loginError = '';
}

export function switchLoginTab(tab) {
    state.loginTab = tab;
    state.loginError = '';
    render();
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}
