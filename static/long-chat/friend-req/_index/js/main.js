import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';

const API_FRIEND = '/long_chat/friend';

let requestList = [];

document.addEventListener('DOMContentLoaded', async () => {
    setupEventListeners();
    await loadPendingRequests();
});

async function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_FRIEND, action, params);
}

// 加载待确认好友请求
async function loadPendingRequests() {
    showLoading();
    try {
        const result = await fetchApi('listPendingRequests', {});
        requestList = result.data.list || [];
        renderRequests();
    } catch (error) {
        showToast(error.message || '加载失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

// 渲染请求列表
function renderRequests() {
    const container = document.getElementById('requestList');

    if (!requestList || requestList.length === 0) {
        container.innerHTML = '<div class="empty-state">暂无好友请求</div>';
        return;
    }

    container.innerHTML = requestList.map(req => {
        const name = req.friend_name || ('用户' + req.uid);
        const avatarText = getAvatarText(name);
        const time = formatTime(req.created_at);
        const status = req.status;

        let actionHtml = '';
        if (status === 1) {
            // 待确认
            actionHtml = '<div class="request-actions">' +
                '<button class="btn btn-primary btn-sm" data-action="accept" data-uid="' + req.uid + '">同意</button>' +
                '<button class="btn btn-secondary btn-sm" data-action="reject" data-uid="' + req.uid + '">拒绝</button>' +
            '</div>';
        } else if (status === 2) {
            actionHtml = '<span class="request-status">已同意</span>';
        } else if (status === 3) {
            actionHtml = '<span class="request-status">已拒绝</span>';
        }

        return '<div class="request-item" data-uid="' + req.uid + '">' +
            '<div class="request-avatar">' + avatarText + '</div>' +
            '<div class="request-info">' +
                '<div class="request-name">' + escapeHtml(name) + '</div>' +
                '<div class="request-time">' + time + '</div>' +
            '</div>' +
            actionHtml +
        '</div>';
    }).join('');

    // 绑定按钮事件
    container.querySelectorAll('[data-action="accept"]').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            e.stopPropagation();
            const uid = parseInt(btn.dataset.uid);
            await acceptFriend(uid);
        });
    });

    container.querySelectorAll('[data-action="reject"]').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            e.stopPropagation();
            const uid = parseInt(btn.dataset.uid);
            await rejectFriend(uid);
        });
    });
}

// 同意好友
async function acceptFriend(friendUid) {
    showLoading();
    try {
        await fetchApi('acceptFriend', { friend_uid: friendUid });
        showToast('已添加好友', { type: 'success' });
        // 更新本地状态
        const req = requestList.find(r => r.uid === friendUid);
        if (req) req.status = 2;
        renderRequests();
    } catch (error) {
        showToast(error.message || '操作失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

// 拒绝好友
async function rejectFriend(friendUid) {
    showLoading();
    try {
        await fetchApi('rejectFriend', { friend_uid: friendUid });
        showToast('已拒绝', { type: 'info' });
        const req = requestList.find(r => r.uid === friendUid);
        if (req) req.status = 3;
        renderRequests();
    } catch (error) {
        showToast(error.message || '操作失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

function getAvatarText(name) {
    if (!name) return 'U';
    return String(name).charAt(0).toUpperCase();
}

function formatTime(timeStr) {
    if (!timeStr) return '';
    try {
        const date = new Date(timeStr);
        const now = new Date();
        const diff = now - date;
        if (diff < 60000) return '刚刚';
        if (diff < 3600000) return Math.floor(diff / 60000) + '分钟前';
        if (diff < 86400000) return Math.floor(diff / 3600000) + '小时前';
        if (diff < 172800000) return '昨天';
        return (date.getMonth() + 1) + '/' + date.getDate();
    } catch (e) {
        return '';
    }
}

function setupEventListeners() {
    document.getElementById('btnBack').addEventListener('click', () => {
        window.location.href = '/static/long-chat/contacts/';
    });
}
