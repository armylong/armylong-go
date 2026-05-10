import { Auth } from '/static/_common/auth.js';
import { state, initAppMap } from './state.js';
import { loadDesktopOs } from './app-data.js';
import { render, renderDesktop, renderDock } from './render.js';
import { bindAppleLogoEvent } from './events.js';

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
            await loadDesktopOs();
            render();
            bindAppleLogoEvent();
            renderDesktop();
            renderDock();
        } else {
            state.loginError = result.message || '操作失败，请重试';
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

export async function handleLogout() {
    try {
        await Auth.fetchApi('/auth', 'logout');
        state.user = null;
        state.uid = null;
        Auth.clearToken();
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

export function switchLoginTab(tab) {
    state.loginTab = tab;
    state.loginError = '';
    render();
    setTimeout(() => {
        document.getElementById('loginModal').classList.add('show');
    }, 10);
}

export function closeLoginModal() {
    document.getElementById('loginModal').classList.remove('show');
    state.loginError = '';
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
