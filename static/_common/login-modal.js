import { Auth } from '/static/_common/auth.js';
import { SessionData } from '/static/_common/session-data.js';
import { showLoading, hideLoading, showToast } from '/static/_common/ui.js';

// 登录成功后的回调
let pendingCallback = null;
// 当前视图：login / register
let currentView = 'login';

// 创建登录弹窗DOM
function createLoginModal() {
    if (document.getElementById('loginModalOverlay')) return;

    const overlay = document.createElement('div');
    overlay.id = 'loginModalOverlay';
    overlay.className = 'login-modal-overlay';
    overlay.innerHTML =
        '<div class="login-modal-card">' +
            '<button class="login-modal-close" onclick="window.closeLoginModal()">&times;</button>' +
            '<div id="loginModalContent"></div>' +
        '</div>';

    overlay.addEventListener('click', function(e) {
        if (e.target === overlay) closeLoginModal();
    });

    document.body.appendChild(overlay);
}

// 渲染登录表单
function renderLoginView() {
    currentView = 'login';
    const content = document.getElementById('loginModalContent');
    if (!content) return;

    content.innerHTML =
        '<div class="login-modal-header">' +
            '<div class="login-modal-logo">🚗</div>' +
            '<h2>欢迎回来</h2>' +
            '<p>登录拼拼坐，开启拼车之旅</p>' +
        '</div>' +
        '<form class="login-modal-form" id="loginModalForm" onsubmit="return window.handleModalLogin(event)">' +
            '<div class="form-group">' +
                '<input type="text" id="modalLoginAccount" placeholder="请输入账号" required>' +
            '</div>' +
            '<div class="form-group">' +
                '<input type="password" id="modalLoginPassword" placeholder="请输入密码" required>' +
            '</div>' +
            '<button type="submit" class="login-modal-btn login-modal-btn-primary">登录</button>' +
        '</form>' +
        '<div class="login-modal-footer">' +
            '<span>还没有账号？</span>' +
            '<a class="login-modal-link" onclick="window.switchToRegister()">立即注册</a>' +
        '</div>';
}

// 渲染注册表单
function renderRegisterView() {
    currentView = 'register';
    const content = document.getElementById('loginModalContent');
    if (!content) return;

    content.innerHTML =
        '<div class="login-modal-header">' +
            '<div class="login-modal-logo">🚗</div>' +
            '<h2>创建账号</h2>' +
            '<p>注册拼拼坐，享受便捷出行</p>' +
        '</div>' +
        '<form class="login-modal-form" id="loginModalForm" onsubmit="return window.handleModalRegister(event)">' +
            '<div class="form-group">' +
                '<input type="text" id="modalRegisterAccount" placeholder="请输入用户名" required>' +
            '</div>' +
            '<div class="form-group">' +
                '<input type="password" id="modalRegisterPassword" placeholder="请输入密码" required>' +
            '</div>' +
            '<div class="form-group">' +
                '<input type="password" id="modalRegisterConfirmPassword" placeholder="请再次输入密码" required>' +
            '</div>' +
            '<button type="submit" class="login-modal-btn login-modal-btn-primary">注册</button>' +
        '</form>' +
        '<div class="login-modal-footer">' +
            '<span>已有账号？</span>' +
            '<a class="login-modal-link" onclick="window.switchToLogin()">去登录</a>' +
        '</div>';
}

// 弹出登录弹窗
function showLoginModal(callback) {
    createLoginModal();
    pendingCallback = callback || null;
    renderLoginView();

    requestAnimationFrame(function() {
        const overlay = document.getElementById('loginModalOverlay');
        if (overlay) overlay.classList.add('show');
    });
}

// 关闭登录弹窗
function closeLoginModal() {
    const overlay = document.getElementById('loginModalOverlay');
    if (!overlay) return;

    overlay.classList.remove('show');
    setTimeout(function() {
        overlay.remove();
    }, 300);
}

// 切换到注册视图
function switchToRegister() {
    renderRegisterView();
}

// 切换到登录视图
function switchToLogin() {
    renderLoginView();
}

// 处理登录提交
async function handleModalLogin(e) {
    e.preventDefault();

    const account = document.getElementById('modalLoginAccount').value.trim();
    const password = document.getElementById('modalLoginPassword').value;

    if (!account || !password) {
        showToast('请输入账号和密码', { type: 'error' });
        return false;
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
            await SessionData.fetch(['user']);
            hideLoading();
            showToast('登录成功', { type: 'success' });
            closeLoginModal();
            if (pendingCallback) {
                pendingCallback();
                pendingCallback = null;
            }
        } else {
            hideLoading();
            showToast('登录失败', { type: 'error' });
        }
    } catch (error) {
        hideLoading();
        showToast(error.message || '登录失败', 'error');
    }

    return false;
}

// 处理注册提交
async function handleModalRegister(e) {
    e.preventDefault();

    const account = document.getElementById('modalRegisterAccount').value.trim();
    const password = document.getElementById('modalRegisterPassword').value;
    const confirmPassword = document.getElementById('modalRegisterConfirmPassword').value;

    if (!account || !password) {
        showToast('请输入账号和密码', { type: 'error' });
        return false;
    }

    if (password !== confirmPassword) {
        showToast('两次输入的密码不一致', { type: 'error' });
        return false;
    }

    showLoading();

    try {
        await Auth.fetchApi('/auth', 'register', {
            account: account,
            password: password,
            confirmPassword: confirmPassword
        });

        hideLoading();
        showToast('注册成功，请登录', { type: 'success' });
        switchToLogin();

        const loginAccount = document.getElementById('modalLoginAccount');
        if (loginAccount) loginAccount.value = account;
    } catch (error) {
        hideLoading();
        showToast(error.message || '注册失败', 'error');
    }

    return false;
}

// 需要登录才能执行的操作，未登录则弹出登录框
export function requireLogin(callback) {
    if (Auth.isAuthenticated()) {
        if (callback) callback();
        return;
    }
    showLoginModal(callback);
}

window.closeLoginModal = closeLoginModal;
window.switchToRegister = switchToRegister;
window.switchToLogin = switchToLogin;
window.handleModalLogin = handleModalLogin;
window.handleModalRegister = handleModalRegister;
