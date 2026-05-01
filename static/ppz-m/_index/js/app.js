import { Auth } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';

export const AppState = {
    currentUser: null,
    isCertifiedDriver: false,
    loginRedirectUrl: null,
    activeTab: 'ride'
};

export const PageConfig = {
    pages: {
        ride: {
            url: '/static/ppz-m/ride.html',
            name: '拼车',
            icon: '🚗',
            requireAuth: false
        },
        profile: {
            url: '/static/ppz-m/profile.html',
            name: '我的',
            icon: '👤',
            requireAuth: true
        }
    }
};

export function navigateTo(page, requireAuth = false) {
    if (requireAuth && !Auth.isAuthenticated()) {
        AppState.loginRedirectUrl = PageConfig.pages[page]?.url || window.location.href;
        showAuthModal();
        return false;
    }
    
    const pageConfig = PageConfig.pages[page];
    if (pageConfig) {
        window.location.href = pageConfig.url;
    }
    return true;
}

export function switchTab(tab) {
    AppState.activeTab = tab;
    const pageConfig = PageConfig.pages[tab];
    
    if (pageConfig?.requireAuth && !Auth.isAuthenticated()) {
        AppState.loginRedirectUrl = pageConfig.url;
        showAuthModal();
        return;
    }
    
    if (pageConfig) {
        window.location.href = pageConfig.url;
    }
}

export function showAuthModal() {
    const modal = document.getElementById('authModal');
    if (modal) {
        modal.classList.add('show');
        showLoginForm();
    }
}

export function hideAuthModal() {
    const modal = document.getElementById('authModal');
    if (modal) {
        modal.classList.remove('show');
    }
}

export function showLoginForm() {
    const loginPage = document.getElementById('modalLoginPage');
    const registerPage = document.getElementById('modalRegisterPage');
    
    if (loginPage) loginPage.classList.remove('hidden');
    if (registerPage) registerPage.classList.add('hidden');
}

export function showRegisterForm() {
    const loginPage = document.getElementById('modalLoginPage');
    const registerPage = document.getElementById('modalRegisterPage');
    
    if (loginPage) loginPage.classList.add('hidden');
    if (registerPage) registerPage.classList.remove('hidden');
}

export async function handleModalLogin(e) {
    e.preventDefault();
    
    const account = document.getElementById('modalLoginAccount').value.trim();
    const password = document.getElementById('modalLoginPassword').value;
    
    if (!account || !password) {
        showToast('请输入账号和密码', { type: 'error' });
        return;
    }
    
    showLoading();
    
    try {
        const result = await Auth.fetchApi('/auth', 'login', {
            account: account,
            password: password
        });
        
        const data = result.data;
        if (data && data.token) {
            Auth.setToken(data.token);
            showToast('登录成功', { type: 'success' });
            hideAuthModal();
            
            if (AppState.loginRedirectUrl) {
                const redirectUrl = AppState.loginRedirectUrl;
                AppState.loginRedirectUrl = null;
                window.location.href = redirectUrl;
            } else if (typeof window.onLoginSuccess === 'function') {
                window.onLoginSuccess();
            }
        } else {
            showToast('登录失败', { type: 'error' });
        }
    } catch (error) {
        console.error('登录失败:', error);
        showToast(error.message || '登录失败', 'error');
    } finally {
        hideLoading();
    }
}

export async function handleModalRegister(e) {
    e.preventDefault();
    
    const account = document.getElementById('modalRegisterAccount').value.trim();
    const password = document.getElementById('modalRegisterPassword').value;
    const confirmPassword = document.getElementById('modalRegisterConfirmPassword').value;
    
    if (!account || !password) {
        showToast('请输入账号和密码', { type: 'error' });
        return;
    }
    
    if (password !== confirmPassword) {
        showToast('两次输入的密码不一致', { type: 'error' });
        return;
    }
    
    showLoading();
    
    try {
        await Auth.fetchApi('/auth', 'register', {
            account: account,
            password: password,
            confirmPassword: confirmPassword
        });
        
        showToast('注册成功，请登录', { type: 'success' });
        showLoginForm();
        document.getElementById('modalLoginAccount').value = account;
    } catch (error) {
        console.error('注册失败:', error);
        showToast(error.message || '注册失败', 'error');
    } finally {
        hideLoading();
    }
}

export async function loadUserInfo() {
    if (!Auth.isAuthenticated()) {
        AppState.currentUser = null;
        AppState.isCertifiedDriver = false;
        return null;
    }
    
    try {
        const result = await Auth.fetchApi('/user', 'getUserInfo', {});
        const data = result.data;
        if (data) {
            AppState.currentUser = data;
            await loadPpzUserInfo();
            return AppState.currentUser;
        }
    } catch (error) {
        console.error('获取用户信息失败:', error);
        if (error.message && (error.message.includes('登录') || error.message.includes('401'))) {
            Auth.clearToken();
        }
    }
    return null;
}

async function loadPpzUserInfo() {
    try {
        const result = await Auth.fetchApi('/ppz', 'getPpzUserInfo', {});
        const data = result.data;
        if (data) {
            AppState.isCertifiedDriver = (data.car_count || 0) > 0;
        }
    } catch (error) {
        console.error('获取拼拼坐用户信息失败:', error);
        AppState.isCertifiedDriver = false;
    }
}

export function updateUserInfoDisplay() {
    if (!AppState.currentUser) {
        return;
    }
    
    const firstChar = AppState.currentUser.name ? AppState.currentUser.name.charAt(0).toUpperCase() : 'U';
    
    const avatarText = document.getElementById('avatarText');
    const userName = document.getElementById('userName');
    const userPhone = document.getElementById('userPhone');
    
    if (avatarText) avatarText.textContent = firstChar;
    
    if (userName) {
        userName.innerHTML = (AppState.currentUser.name || AppState.currentUser.account);
        
        if (AppState.isCertifiedDriver) {
            userName.innerHTML += ' <span class="driver-tag">认证司机</span>';
        }
    }
    
    if (userPhone) {
        userPhone.textContent = AppState.currentUser.phone || '未绑定手机号';
    }
}

export function initTabNavigation(currentTab) {
    AppState.activeTab = currentTab;
    
    const tabItems = document.querySelectorAll('.tab-item');
    tabItems.forEach(tab => {
        const tabName = tab.dataset.tab;
        if (tabName === currentTab) {
            tab.classList.add('active');
        } else {
            tab.classList.remove('active');
        }
        
        tab.addEventListener('click', () => {
            switchTab(tabName);
        });
    });
}

export function initAuthModal() {
    const loginForm = document.getElementById('modalLoginForm');
    const registerForm = document.getElementById('modalRegisterForm');
    const modal = document.getElementById('authModal');
    const modalContent = document.querySelector('.auth-modal-content');
    
    if (loginForm) {
        loginForm.addEventListener('submit', handleModalLogin);
    }
    if (registerForm) {
        registerForm.addEventListener('submit', handleModalRegister);
    }
    
    if (modal) {
        modal.addEventListener('click', (e) => {
            if (e.target === modal) {
                hideAuthModal();
            }
        });
    }
    
    const closeBtn = document.querySelector('.auth-modal-close');
    if (closeBtn) {
        closeBtn.addEventListener('click', hideAuthModal);
    }
}

window.showAuthModal = showAuthModal;
window.hideAuthModal = hideAuthModal;
window.showLoginForm = showLoginForm;
window.showRegisterForm = showRegisterForm;
