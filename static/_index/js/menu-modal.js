import { state, APP_ID_MAP } from './state.js';
import { Auth } from '/static/_common/auth.js';

let _reloadCallback = null;

export function setReloadCallback(cb) {
    _reloadCallback = cb;
}

function reload() {
    if (_reloadCallback) _reloadCallback();
}

// 处理菜单动作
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

// 卸载应用
async function handleUninstall(contextMenu) {
    const appId = parseInt(contextMenu.dataset.targetAppId, 10);
    const appName = contextMenu.dataset.targetAppName;

    if (!confirm(`确定要卸载应用"${appName}"吗？`)) {
        return;
    }

    try {
        const result = await Auth.fetchApi('/long_store', 'uninstall', {
            app_id: appId
        });

        if (result.data && result.data.success) {
            reload();
        } else {
            alert(result.message || '卸载失败');
        }
    } catch (e) {
        console.error('Uninstall failed:', e);
        alert('卸载失败: ' + e.message);
    }
}

// 显示关于弹窗
export function showAboutModal(app) {
    document.getElementById('aboutModalIcon').textContent = app.icon || '📱';
    document.getElementById('aboutModalTitle').textContent = app.app_name || '应用';
    document.getElementById('aboutModalVersion').textContent = '版本 1.0.0';
    document.getElementById('aboutModalDescription').textContent = app.desc || '';
    document.getElementById('aboutModal').classList.add('show');
}

// 关闭关于弹窗
export function closeAboutModal() {
    document.getElementById('aboutModal').classList.remove('show');
}

// 切换苹果菜单
export function toggleAppleMenu() {
    document.getElementById('appleMenu').classList.toggle('show');
}

// 显示登录弹窗
export function showLoginModal() {
    state.loginError = '';
    state.loginTab = 'login';
    reload();
    document.getElementById('appleMenu').classList.remove('show');
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}

// 关闭登录弹窗
export function closeLoginModal() {
    document.getElementById('loginModal').classList.remove('show');
    state.loginError = '';
}

// 切换登录Tab
export function switchLoginTab(tab) {
    state.loginTab = tab;
    state.loginError = '';
    reload();
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}

// 处理登录提交
export async function handleLoginSubmit(e) {
    e.preventDefault();
    const form = e.target;
    const formData = new FormData(form);
    const data = {};
    for (const [key, value] of formData.entries()) {
        data[key] = value;
    }
    data.device_type = 'pc';

    const baseUrl = state.loginTab === 'login' ? '/auth' : '/auth';
    const action = state.loginTab === 'login' ? 'login' : 'register';
    try {
        const result = await Auth.fetchApi(baseUrl, action, data);

        if (result.data) {
            state.user = result.data.user;
            state.uid = result.data.user.uid;
            Auth.setToken(result.data.token);
            state.loginError = '';
            state.desktopApps = [];
            state.dockApps = [];

            closeLoginModal();
            reload();
        } else {
            state.loginError = result.message || '操作失败，请重试';
            reload();
            setTimeout(() => {
                document.getElementById('loginModal').classList.add('show');
            }, 10);
        }
    } catch (e) {
        state.loginError = '网络错误，请重试';
        reload();
        setTimeout(() => {
            document.getElementById('loginModal').classList.add('show');
        }, 10);
    }
}

// 退出登录
export async function handleLogout() {
    try {
        await Auth.fetchApi('/auth', 'logout');
        state.user = null;
        state.uid = null;
        Auth.clearToken();
        state.desktopApps = [];
        state.dockApps = [];
        reload();
    } catch (e) {
        console.error('Logout failed:', e);
    }
}
