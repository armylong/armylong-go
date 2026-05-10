import { state, APP_ID_MAP } from './state.js';
import { loadDesktopOs, handleUninstall } from './app-data.js';
import { render, renderDesktop, renderDock, showAboutModal, toggleAppleMenu, showLoginModal, switchLoginTab } from './render.js';
import { openAppWindow } from './window-manager.js';
import { handleLogout } from './auth-module.js';

export function handleGlobalClick(e) {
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

export function handleContextMenu(e) {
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

export function handleDoubleClick(e) {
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

export async function handleMenuAction(action) {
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
            const uninstallAppId = parseInt(contextMenu.dataset.targetAppId, 10);
            const uninstallAppName = contextMenu.dataset.targetAppName;
            const success = await handleUninstall(uninstallAppId, uninstallAppName);
            if (success) {
                await loadDesktopOs();
                render();
                renderDesktop();
                renderDock();
            }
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
