const USER_API_BASE = '/user';
const AUTH_API_BASE = '/auth';

let currentUser = null;
let currentTab = 'ride';

document.addEventListener('DOMContentLoaded', () => {
    initApp();
    setupEventListeners();
});

function initApp() {
    const isAuthenticated = Auth.isAuthenticated();
    
    if (isAuthenticated) {
        switchTab('ride');
        loadUserInfo();
    } else {
        switchTab('profile');
        showLogin();
    }
}

function setupEventListeners() {
    document.getElementById('loginForm').addEventListener('submit', handleLogin);
    document.getElementById('registerForm').addEventListener('submit', handleRegister);
    
    document.addEventListener('click', function(e) {
        if (e.target.classList.contains('modal')) {
            closeEditFieldModal();
            closeChangePasswordModal();
        }
    });
}

function showLoading() {
    document.getElementById('loading').classList.add('show');
}

function hideLoading() {
    document.getElementById('loading').classList.remove('show');
}

function showToast(message, type = 'info') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = `toast ${type}`;
    
    setTimeout(() => {
        toast.classList.add('show');
    }, 10);
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

function fetchApi(baseUrl, action, params = {}) {
    return Auth.fetchApi(baseUrl, action, params);
}

function switchTab(tab) {
    currentTab = tab;
    
    document.getElementById('tabRide').classList.remove('active');
    document.getElementById('tabProfile').classList.remove('active');
    document.getElementById('rideContent').classList.remove('active');
    document.getElementById('profileContent').classList.remove('active');
    
    if (tab === 'ride') {
        document.getElementById('tabRide').classList.add('active');
        document.getElementById('rideContent').classList.add('active');
    } else {
        document.getElementById('tabProfile').classList.add('active');
        document.getElementById('profileContent').classList.add('active');
        
        if (Auth.isAuthenticated() && currentUser) {
            showProfilePage();
        } else {
            showLogin();
        }
    }
}

function showLogin() {
    document.getElementById('loginPage').classList.remove('hidden');
    document.getElementById('registerPage').classList.add('hidden');
    document.getElementById('profilePage').classList.add('hidden');
    document.getElementById('userInfoPage').classList.add('hidden');
}

function showRegister() {
    document.getElementById('loginPage').classList.add('hidden');
    document.getElementById('registerPage').classList.remove('hidden');
    document.getElementById('profilePage').classList.add('hidden');
    document.getElementById('userInfoPage').classList.add('hidden');
}

function showProfilePage() {
    document.getElementById('loginPage').classList.add('hidden');
    document.getElementById('registerPage').classList.add('hidden');
    document.getElementById('profilePage').classList.remove('hidden');
    document.getElementById('userInfoPage').classList.add('hidden');
}

function showUserInfoPage() {
    document.getElementById('loginPage').classList.add('hidden');
    document.getElementById('registerPage').classList.add('hidden');
    document.getElementById('profilePage').classList.add('hidden');
    document.getElementById('userInfoPage').classList.remove('hidden');
}

async function handleLogin(e) {
    e.preventDefault();
    
    const account = document.getElementById('loginAccount').value.trim();
    const password = document.getElementById('loginPassword').value;
    
    if (!account || !password) {
        showToast('请输入账号和密码', 'error');
        return;
    }
    
    showLoading();
    
    try {
        const result = await fetchApi(AUTH_API_BASE, 'login', {
            account: account,
            password: password
        });
        
        Auth.setToken(result.token);
        currentUser = result.user;
        
        showToast('登录成功', 'success');
        
        switchTab('ride');
        loadUserInfo();
        
    } catch (error) {
        console.error('登录失败:', error);
        showToast(error.message || '登录失败', 'error');
    } finally {
        hideLoading();
    }
}

async function handleRegister(e) {
    e.preventDefault();
    
    const account = document.getElementById('registerAccount').value.trim();
    const password = document.getElementById('registerPassword').value;
    const confirmPassword = document.getElementById('registerConfirmPassword').value;
    
    if (!account || !password) {
        showToast('请输入用户名和密码', 'error');
        return;
    }
    
    if (password !== confirmPassword) {
        showToast('两次输入的密码不一致', 'error');
        return;
    }
    
    if (password.length < 6) {
        showToast('密码长度至少为6位', 'error');
        return;
    }
    
    showLoading();
    
    try {
        const result = await fetchApi(AUTH_API_BASE, 'register', {
            account: account,
            password: password,
            name: account
        });
        
        Auth.setToken(result.token);
        currentUser = result.user;
        
        showToast('注册成功', 'success');
        
        switchTab('ride');
        loadUserInfo();
        
    } catch (error) {
        console.error('注册失败:', error);
        showToast(error.message || '注册失败', 'error');
    } finally {
        hideLoading();
    }
}

async function loadUserInfo() {
    if (!Auth.isAuthenticated()) {
        return;
    }
    
    try {
        const result = await fetchApi(USER_API_BASE, 'getUserInfo', {});
        if (result && result.user) {
            currentUser = result.user;
            updateUserInfoDisplay();
        }
    } catch (error) {
        console.error('获取用户信息失败:', error);
        if (error.message && (error.message.includes('登录') || error.message.includes('401'))) {
            Auth.clearToken();
            switchTab('profile');
            showLogin();
        }
    }
}

function updateUserInfoDisplay() {
    if (!currentUser) {
        return;
    }
    
    const firstChar = currentUser.name ? currentUser.name.charAt(0).toUpperCase() : 'U';
    
    document.getElementById('avatarText').textContent = firstChar;
    document.getElementById('editAvatarText').textContent = firstChar;
    document.getElementById('userName').textContent = currentUser.name || currentUser.account;
    document.getElementById('userPhone').textContent = currentUser.phone || '未绑定手机号';
    
    document.getElementById('infoAccount').textContent = currentUser.account || '-';
    document.getElementById('infoName').textContent = currentUser.name || '点击编辑';
    document.getElementById('infoPhone').textContent = currentUser.phone || '未绑定';
    document.getElementById('infoEmail').textContent = currentUser.email || '未绑定';
}

function goToUserInfo() {
    showUserInfoPage();
}

function goBackToProfile() {
    showProfilePage();
}

function editField(field) {
    const fieldConfig = {
        name: { title: '编辑昵称', value: currentUser?.name || '' },
        phone: { title: '编辑手机号', value: currentUser?.phone || '' },
        email: { title: '编辑邮箱', value: currentUser?.email || '' }
    };
    
    const config = fieldConfig[field];
    if (!config) {
        return;
    }
    
    document.getElementById('editFieldName').value = field;
    document.getElementById('editFieldTitle').textContent = config.title;
    document.getElementById('editFieldValue').value = config.value;
    document.getElementById('editFieldValue').placeholder = `请输入${config.title.replace('编辑', '')}`;
    
    document.getElementById('editFieldModal').classList.add('show');
    document.getElementById('editFieldValue').focus();
}

function closeEditFieldModal() {
    document.getElementById('editFieldModal').classList.remove('show');
}

async function submitEditField(e) {
    e.preventDefault();
    
    const field = document.getElementById('editFieldName').value;
    const value = document.getElementById('editFieldValue').value.trim();
    
    const params = {};
    params[field] = value;
    
    showLoading();
    
    try {
        const result = await fetchApi(USER_API_BASE, 'updateUserInfo', params);
        
        if (result.success) {
            currentUser = result.user;
            updateUserInfoDisplay();
            showToast('更新成功', 'success');
            closeEditFieldModal();
        } else {
            showToast(result.message || '更新失败', 'error');
        }
    } catch (error) {
        console.error('更新失败:', error);
        showToast(error.message || '更新失败', 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

function openChangePasswordModal() {
    document.getElementById('oldPassword').value = '';
    document.getElementById('newPassword').value = '';
    document.getElementById('confirmNewPassword').value = '';
    document.getElementById('changePasswordModal').classList.add('show');
}

function closeChangePasswordModal() {
    document.getElementById('changePasswordModal').classList.remove('show');
}

async function submitChangePassword(e) {
    e.preventDefault();
    
    const oldPassword = document.getElementById('oldPassword').value;
    const newPassword = document.getElementById('newPassword').value;
    const confirmNewPassword = document.getElementById('confirmNewPassword').value;
    
    if (!oldPassword || !newPassword || !confirmNewPassword) {
        showToast('请填写所有密码字段', 'error');
        return false;
    }
    
    if (newPassword !== confirmNewPassword) {
        showToast('两次输入的新密码不一致', 'error');
        return false;
    }
    
    if (newPassword.length < 6) {
        showToast('新密码长度至少为6位', 'error');
        return false;
    }
    
    showLoading();
    
    try {
        const result = await fetchApi(USER_API_BASE, 'changePassword', {
            old_password: oldPassword,
            new_password: newPassword,
            confirm_password: confirmNewPassword
        });
        
        if (result.success) {
            showToast(result.message, 'success');
            closeChangePasswordModal();
            
            Auth.clearToken();
            currentUser = null;
            
            setTimeout(() => {
                switchTab('profile');
                showLogin();
            }, 1500);
        } else {
            showToast(result.message || '修改密码失败', 'error');
        }
    } catch (error) {
        console.error('修改密码失败:', error);
        showToast(error.message || '修改密码失败', 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

async function logout() {
    if (!confirm('确定要退出登录吗？')) {
        return;
    }
    
    showLoading();
    
    try {
        await fetchApi(AUTH_API_BASE, 'logout', {});
    } catch (error) {
        console.error('登出接口调用失败:', error);
    }
    
    Auth.clearToken();
    currentUser = null;
    
    hideLoading();
    showToast('已退出登录', 'success');
    
    switchTab('profile');
    showLogin();
}
