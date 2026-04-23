const API_BASE = '/user_management';
let currentPage = 1;
const pageSize = 20;
let totalUsers = 0;

document.addEventListener('DOMContentLoaded', () => {
    loadStats();
    loadUserList(1);
});

function showLoading() {
    document.getElementById('loading').classList.add('show');
}

function hideLoading() {
    document.getElementById('loading').classList.remove('show');
}

function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_BASE, action, params);
}

function showToast(message, type = 'info') {
    const toast = document.getElementById('toast');
    toast.textContent = message;
    toast.className = `toast ${type} show`;
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

async function loadStats() {
    try {
        const data = await fetchApi('stats');
        document.getElementById('totalUsers').textContent = data.total_users;
        document.getElementById('adminUsers').textContent = data.admin_users;
    } catch (error) {
        console.error('加载统计数据失败:', error);
        showToast('加载统计数据失败: ' + error.message, 'error');
    }
}

async function loadUserList(page) {
    showLoading();
    try {
        currentPage = page;
        const data = await fetchApi('userList', {
            page: page,
            page_size: pageSize
        });
        
        totalUsers = data.total || 0;
        const users = data.users || [];
        
        renderUserTable(users);
        renderPagination(page, totalUsers);
        
        document.getElementById('totalCount').textContent = totalUsers;
    } catch (error) {
        console.error('加载用户列表失败:', error);
        showToast('加载用户列表失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function renderUserTable(users) {
    const tbody = document.getElementById('userTableBody');
    
    if (users.length === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="8" class="empty-state">
                    <p>暂无用户数据</p>
                </td>
            </tr>
        `;
        return;
    }
    
    tbody.innerHTML = users.map(user => `
        <tr>
            <td>${user.uid}</td>
            <td>${escapeHtml(user.account)}</td>
            <td>${escapeHtml(user.name)}</td>
            <td>${escapeHtml(user.email || '-')}</td>
            <td>${escapeHtml(user.phone || '-')}</td>
            <td>
                <span class="status-badge ${user.status === 1 ? 'status-active' : 'status-disabled'}">
                    ${user.status === 1 ? '正常' : '禁用'}
                </span>
            </td>
            <td>
                <span class="admin-badge ${user.is_admin ? 'admin-yes' : 'admin-no'}">
                    ${user.is_admin ? '管理员' : '普通用户'}
                </span>
            </td>
            <td>
                <div class="action-buttons">
                    ${user.status === 1 
                        ? `<button class="btn btn-danger btn-sm" onclick="banUser(${user.uid})">封禁</button>`
                        : `<button class="btn btn-success btn-sm" onclick="unbanUser(${user.uid})">解封</button>`
                    }
                    <button class="btn btn-warning btn-sm" onclick="kickoffUser(${user.uid})">踢下线</button>
                    <button class="btn btn-info btn-sm" onclick="openPasswordModal(${user.uid})">修改密码</button>
                    ${user.is_admin
                        ? `<button class="btn btn-secondary btn-sm" onclick="removeAdmin(${user.uid})">取消管理员</button>`
                        : `<button class="btn btn-primary btn-sm" onclick="setAdmin(${user.uid})">设置管理员</button>`
                    }
                </div>
            </td>
        </tr>
    `).join('');
}

function renderPagination(currentPage, totalCount) {
    const totalPages = Math.ceil(totalCount / pageSize) || 1;
    
    document.getElementById('prevPage').disabled = currentPage <= 1;
    document.getElementById('nextPage').disabled = currentPage >= totalPages;
    
    const pageNumbers = document.getElementById('pageNumbers');
    let html = '';
    
    const maxVisible = 5;
    let startPage = Math.max(1, currentPage - Math.floor(maxVisible / 2));
    let endPage = Math.min(totalPages, startPage + maxVisible - 1);
    
    if (endPage - startPage + 1 < maxVisible) {
        startPage = Math.max(1, endPage - maxVisible + 1);
    }
    
    if (startPage > 1) {
        html += `<div class="page-number" onclick="goToPage(1)">1</div>`;
        if (startPage > 2) {
            html += `<div class="page-ellipsis">...</div>`;
        }
    }
    
    for (let i = startPage; i <= endPage; i++) {
        if (i === currentPage) {
            html += `<div class="page-number active">${i}</div>`;
        } else {
            html += `<div class="page-number" onclick="goToPage(${i})">${i}</div>`;
        }
    }
    
    if (endPage < totalPages) {
        if (endPage < totalPages - 1) {
            html += `<div class="page-ellipsis">...</div>`;
        }
        html += `<div class="page-number" onclick="goToPage(${totalPages})">${totalPages}</div>`;
    }
    
    pageNumbers.innerHTML = html;
}

function goToPage(page) {
    loadUserList(page);
}

function prevPage() {
    if (currentPage > 1) {
        loadUserList(currentPage - 1);
    }
}

function nextPage() {
    const totalPages = Math.ceil(totalUsers / pageSize);
    if (currentPage < totalPages) {
        loadUserList(currentPage + 1);
    }
}

function refreshUserList() {
    loadStats();
    loadUserList(currentPage);
}

async function banUser(uid) {
    if (!confirm('确定要封禁该用户吗？')) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('updateStatus', {
            uid: uid,
            status: 0
        });
        
        if (result.success) {
            showToast(result.message, 'success');
            refreshUserList();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('封禁用户失败:', error);
        showToast('封禁用户失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

async function unbanUser(uid) {
    if (!confirm('确定要解封该用户吗？')) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('updateStatus', {
            uid: uid,
            status: 1
        });
        
        if (result.success) {
            showToast(result.message, 'success');
            refreshUserList();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('解封用户失败:', error);
        showToast('解封用户失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

async function kickoffUser(uid) {
    if (!confirm('确定要踢该用户下线吗？')) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('kickoff', {
            uid: uid,
            device_type: ''
        });
        
        if (result.success) {
            showToast(result.message, 'success');
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('踢下线失败:', error);
        showToast('踢下线失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function openPasswordModal(uid) {
    document.getElementById('passwordUid').value = uid;
    document.getElementById('newPassword').value = '';
    document.getElementById('confirmPassword').value = '';
    document.getElementById('passwordModal').classList.add('show');
}

function closePasswordModal() {
    document.getElementById('passwordModal').classList.remove('show');
}

async function submitPassword(event) {
    event.preventDefault();
    
    const uid = parseInt(document.getElementById('passwordUid').value);
    const newPassword = document.getElementById('newPassword').value;
    const confirmPassword = document.getElementById('confirmPassword').value;
    
    if (newPassword !== confirmPassword) {
        showToast('两次输入的密码不一致', 'error');
        return false;
    }
    
    if (newPassword.length < 6) {
        showToast('密码长度至少为6位', 'error');
        return false;
    }
    
    showLoading();
    try {
        const result = await fetchApi('updatePassword', {
            uid: uid,
            new_password: newPassword
        });
        
        if (result.success) {
            showToast(result.message, 'success');
            closePasswordModal();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('修改密码失败:', error);
        showToast('修改密码失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
    
    return false;
}

async function setAdmin(uid) {
    if (!confirm('确定要设置该用户为管理员吗？')) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('updateAdmin', {
            uid: uid,
            is_admin: true
        });
        
        if (result.success) {
            showToast(result.message, 'success');
            refreshUserList();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('设置管理员失败:', error);
        showToast('设置管理员失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

async function removeAdmin(uid) {
    if (!confirm('确定要取消该用户的管理员权限吗？')) {
        return;
    }
    
    showLoading();
    try {
        const result = await fetchApi('updateAdmin', {
            uid: uid,
            is_admin: false
        });
        
        if (result.success) {
            showToast(result.message, 'success');
            refreshUserList();
        } else {
            showToast(result.message, 'error');
        }
    } catch (error) {
        console.error('取消管理员失败:', error);
        showToast('取消管理员失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function escapeHtml(text) {
    if (text === null || text === undefined) {
        return '';
    }
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal')) {
        closePasswordModal();
    }
});
