import { Auth } from '/static/common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/common/ui.js';

let currentTab = 'ride';
let currentUser = null;
let isCertifiedDriver = false;

function initPage() {
    setupEventListeners();
    switchTab('profile');
    checkAuthAndLoad();
}

function setupEventListeners() {
    const loginForm = document.getElementById('loginForm');
    const registerForm = document.getElementById('registerForm');
    
    if (loginForm) {
        loginForm.addEventListener('submit', handleLogin);
    }
    if (registerForm) {
        registerForm.addEventListener('submit', handleRegister);
    }
    
    document.addEventListener('click', function(e) {
        if (e.target.classList.contains('modal')) {
            closeEditFieldModal();
            closeChangePasswordModal();
        }
    });
}

function checkAuthAndLoad() {
    if (Auth.isAuthenticated()) {
        showProfilePage();
        loadUserInfo();
    } else {
        showLogin();
    }
}

function switchTab(tab) {
    currentTab = tab;
    
    const tabRide = document.getElementById('tabRide');
    const tabProfile = document.getElementById('tabProfile');
    const rideContent = document.getElementById('rideContent');
    const profileContent = document.getElementById('profileContent');
    
    if (tabRide) {
        tabRide.classList.toggle('active', tab === 'ride');
    }
    if (tabProfile) {
        tabProfile.classList.toggle('active', tab === 'profile');
    }
    if (rideContent) {
        rideContent.classList.toggle('active', tab === 'ride');
    }
    if (profileContent) {
        profileContent.classList.toggle('active', tab === 'profile');
    }
}

function showLogin() {
    const loginPage = document.getElementById('loginPage');
    const registerPage = document.getElementById('registerPage');
    const profilePage = document.getElementById('profilePage');
    const userInfoPage = document.getElementById('userInfoPage');
    
    if (loginPage) loginPage.classList.remove('hidden');
    if (registerPage) registerPage.classList.add('hidden');
    if (profilePage) profilePage.classList.add('hidden');
    if (userInfoPage) userInfoPage.classList.add('hidden');
}

function showRegister() {
    const loginPage = document.getElementById('loginPage');
    const registerPage = document.getElementById('registerPage');
    const profilePage = document.getElementById('profilePage');
    const userInfoPage = document.getElementById('userInfoPage');
    
    if (loginPage) loginPage.classList.add('hidden');
    if (registerPage) registerPage.classList.remove('hidden');
    if (profilePage) profilePage.classList.add('hidden');
    if (userInfoPage) userInfoPage.classList.add('hidden');
}

function showProfilePage() {
    const loginPage = document.getElementById('loginPage');
    const registerPage = document.getElementById('registerPage');
    const profilePage = document.getElementById('profilePage');
    const userInfoPage = document.getElementById('userInfoPage');
    
    if (loginPage) loginPage.classList.add('hidden');
    if (registerPage) registerPage.classList.add('hidden');
    if (profilePage) profilePage.classList.remove('hidden');
    if (userInfoPage) userInfoPage.classList.add('hidden');
}

function showUserInfoPage() {
    const loginPage = document.getElementById('loginPage');
    const registerPage = document.getElementById('registerPage');
    const profilePage = document.getElementById('profilePage');
    const userInfoPage = document.getElementById('userInfoPage');
    
    if (loginPage) loginPage.classList.add('hidden');
    if (registerPage) registerPage.classList.add('hidden');
    if (profilePage) profilePage.classList.add('hidden');
    if (userInfoPage) userInfoPage.classList.remove('hidden');
}

async function handleLogin(e) {
    e.preventDefault();
    
    const account = document.getElementById('loginAccount').value.trim();
    const password = document.getElementById('loginPassword').value;
    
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
            showProfilePage();
            loadUserInfo();
        } else {
            showToast('登录失败', { type: 'error' });
        }
    } catch (error) {
        console.error('登录失败:', error);
        showToast(error.message || '登录失败', 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

async function handleRegister(e) {
    e.preventDefault();
    
    const account = document.getElementById('registerAccount').value.trim();
    const password = document.getElementById('registerPassword').value;
    const confirmPassword = document.getElementById('registerConfirmPassword').value;
    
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
        showLogin();
        document.getElementById('loginAccount').value = account;
    } catch (error) {
        console.error('注册失败:', error);
        showToast(error.message || '注册失败', 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

async function loadUserInfo() {
    if (!Auth.isAuthenticated()) {
        return;
    }
    
    try {
            const result = await Auth.fetchApi('/user', 'getUserInfo', {});
            const data = result.data;
            if (data) {
                currentUser = data;
                await loadPpzUserInfo();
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

async function loadPpzUserInfo() {
    try {
        const result = await Auth.fetchApi('/ppz', 'getPpzUserInfo', {});
        const data = result.data;
        if (data) {
            isCertifiedDriver = (data.car_count || 0) > 0;
        }
    } catch (error) {
        console.error('获取拼拼坐用户信息失败:', error);
        isCertifiedDriver = false;
    }
}

function updateUserInfoDisplay() {
    if (!currentUser) {
        return;
    }
    
    const firstChar = currentUser.name ? currentUser.name.charAt(0).toUpperCase() : 'U';
    
    const avatarText = document.getElementById('avatarText');
    const editAvatarText = document.getElementById('editAvatarText');
    const userName = document.getElementById('userName');
    const userPhone = document.getElementById('userPhone');
    
    if (avatarText) avatarText.textContent = firstChar;
    if (editAvatarText) editAvatarText.textContent = firstChar;
    
    if (userName) {
        userName.innerHTML = (currentUser.name || currentUser.account);
        
        if (isCertifiedDriver) {
            userName.innerHTML += ' <span class="driver-tag">认证司机</span>';
        }
    }
    
    if (userPhone) {
        userPhone.textContent = currentUser.phone || '未绑定手机号';
    }
    
    const infoAccount = document.getElementById('infoAccount');
    const infoName = document.getElementById('infoName');
    const infoPhone = document.getElementById('infoPhone');
    const infoEmail = document.getElementById('infoEmail');
    
    if (infoAccount) infoAccount.textContent = currentUser.account || '-';
    if (infoName) infoName.textContent = currentUser.name || '点击编辑';
    if (infoPhone) infoPhone.textContent = currentUser.phone || '未绑定';
    if (infoEmail) infoEmail.textContent = currentUser.email || '未绑定';
}

function goToCarManagement() {
    window.location.href = '/static/ppz-m/my-cars/index.html';
}

function goToAddressManagement() {
    window.location.href = '/static/ppz-m/address/index.html';
}

function goToAddressMap() {
    window.location.href = '/static/ppz-m/address-map/index.html';
}

function goToUserInfo() {
    showUserInfoPage();
}

function goBackToProfile() {
    showProfilePage();
}

async function logout() {
    if (!confirm('确定要退出登录吗？')) {
        return;
    }
    
    showLoading();
    
    try {
        await Auth.fetchApi('/auth', 'logout', {});
    } catch (error) {
        console.error('登出接口调用失败:', error);
    }
    
    Auth.clearToken();
    currentUser = null;
    isCertifiedDriver = false;
    
    hideLoading();
    showToast('已退出登录', { type: 'success' });
    
    switchTab('profile');
    showLogin();
}

function editField(fieldName) {
    const editFieldName = document.getElementById('editFieldName');
    const editFieldTitle = document.getElementById('editFieldTitle');
    const editFieldValue = document.getElementById('editFieldValue');
    
    if (!editFieldName || !editFieldTitle || !editFieldValue) return;
    
    const fieldLabels = {
        name: '昵称',
        phone: '手机号',
        email: '邮箱'
    };
    
    const currentValue = currentUser ? currentUser[fieldName] || '' : '';
    
    editFieldName.value = fieldName;
    editFieldTitle.textContent = '修改' + (fieldLabels[fieldName] || fieldName);
    editFieldValue.value = currentValue;
    editFieldValue.placeholder = '请输入' + (fieldLabels[fieldName] || fieldName);
    
    openEditFieldModal();
}

function openEditFieldModal() {
    const modal = document.getElementById('editFieldModal');
    if (modal) modal.classList.add('show');
}

function closeEditFieldModal() {
    const modal = document.getElementById('editFieldModal');
    if (modal) modal.classList.remove('show');
}

async function submitEditField(e) {
    e.preventDefault();
    
    const fieldName = document.getElementById('editFieldName').value;
    const value = document.getElementById('editFieldValue').value.trim();
    
    if (!value) {
        showToast('请输入内容', { type: 'error' });
        return false;
    }
    
    showLoading();
    
    try {
        const result = await Auth.fetchApi('/user', 'updateUserInfo', {
            [fieldName]: value
        });
        
        showToast('修改成功', { type: 'success' });
        closeEditFieldModal();
        loadUserInfo();
    } catch (error) {
        console.error('修改失败:', error);
        showToast(error.message || '修改失败', 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

function openChangePasswordModal() {
    const modal = document.getElementById('changePasswordModal');
    const form = document.getElementById('changePasswordForm');
    if (form) form.reset();
    if (modal) modal.classList.add('show');
}

function closeChangePasswordModal() {
    const modal = document.getElementById('changePasswordModal');
    if (modal) modal.classList.remove('show');
}

async function submitChangePassword(e) {
    e.preventDefault();
    
    const oldPassword = document.getElementById('oldPassword').value;
    const newPassword = document.getElementById('newPassword').value;
    const confirmNewPassword = document.getElementById('confirmNewPassword').value;
    
    if (!oldPassword || !newPassword || !confirmNewPassword) {
        showToast('请填写所有密码字段', { type: 'error' });
        return false;
    }
    
    if (newPassword !== confirmNewPassword) {
        showToast('两次输入的新密码不一致', { type: 'error' });
        return false;
    }
    
    showLoading();
    
    try {
        await Auth.fetchApi('/user', 'changePassword', {
            oldPassword: oldPassword,
            newPassword: newPassword,
            confirmNewPassword: confirmNewPassword
        });
        
        showToast('密码修改成功，请重新登录', { type: 'success' });
        closeChangePasswordModal();
        Auth.clearToken();
        switchTab('profile');
        showLogin();
    } catch (error) {
        console.error('修改密码失败:', error);
        showToast(error.message || '修改失败', 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

document.addEventListener('DOMContentLoaded', initPage);

window.switchTab = switchTab;
window.showLogin = showLogin;
window.showRegister = showRegister;
window.goToCarManagement = goToCarManagement;
window.goToAddressManagement = goToAddressManagement;
window.goToAddressMap = goToAddressMap;
window.goToUserInfo = goToUserInfo;
window.goBackToProfile = goBackToProfile;
window.logout = logout;
window.editField = editField;
window.openEditFieldModal = openEditFieldModal;
window.closeEditFieldModal = closeEditFieldModal;
window.submitEditField = submitEditField;
window.openChangePasswordModal = openChangePasswordModal;
window.closeChangePasswordModal = closeChangePasswordModal;
window.submitChangePassword = submitChangePassword;
window.handleLogin = handleLogin;
window.handleRegister = handleRegister;
