import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { renderTabNav } from '/static/long-chat/_common/tab-nav.js';

const API_FRIEND = '/long_chat/friend';
const API_CHAT = '/long_chat/chat';

let friends = [];

document.addEventListener('DOMContentLoaded', async () => {
    renderTabNav('contacts');
    setupEventListeners();
    await loadFriends();
    await loadPendingCount();
});

async function fetchFriendApi(action, params = {}) {
    return Auth.fetchApi(API_FRIEND, action, params);
}

async function fetchChatApi(action, params = {}) {
    return Auth.fetchApi(API_CHAT, action, params);
}

// 加载好友列表
async function loadFriends() {
    try {
        const result = await fetchFriendApi('listFriends', {});
        friends = result.data.list || [];
        renderFriends();
    } catch (error) {
        showToast(error.message || '加载失败', { type: 'error' });
    }
}

// 加载待确认好友请求数量
async function loadPendingCount() {
    try {
        const result = await fetchFriendApi('listPendingRequests', {});
        const list = result.data.list || [];
        const badge = document.getElementById('friendReqBadge');
        if (list.length > 0) {
            badge.textContent = list.length > 99 ? '99+' : list.length;
            badge.classList.remove('hidden');
        } else {
            badge.classList.add('hidden');
        }
    } catch (e) {}
}

// 渲染好友列表
function renderFriends() {
    const container = document.getElementById('contactsList');
    const countEl = document.getElementById('friendCount');
    countEl.textContent = '好友' + (friends.length > 0 ? ' (' + friends.length + ')' : '');

    if (!friends || friends.length === 0) {
        container.innerHTML = '<div class="empty-contacts">暂无好友</div>';
        return;
    }

    container.innerHTML = friends.map(friend => {
        const name = friend.name || '用户' + friend.friend_uid;
        const avatarText = getAvatarText(name);
        return '<div class="contact-item" data-friend-uid="' + friend.friend_uid + '">' +
            '<div class="contact-avatar">' + avatarText + '</div>' +
            '<div class="contact-info">' +
                '<div class="contact-name">' + escapeHtml(name) + '</div>' +
            '</div>' +
            '<div class="contact-action">' +
                '<button class="btn btn-primary btn-sm" data-action="chat" data-uid="' + friend.friend_uid + '">发消息</button>' +
            '</div>' +
        '</div>';
    }).join('');

    // 绑定发消息按钮
    container.querySelectorAll('[data-action="chat"]').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            e.stopPropagation();
            const uid = parseInt(btn.dataset.uid);
            await startPrivateChat(uid);
        });
    });
}

function getAvatarText(name) {
    if (!name) return 'U';
    return String(name).charAt(0).toUpperCase();
}

// 发起单聊
async function startPrivateChat(targetUid) {
    showLoading();
    try {
        const result = await fetchChatApi('createPrivateChat', { target_uid: targetUid });
        const chatId = result.data.chat_id;
        window.location.href = '/static/long-chat/chat/index.html?chat_id=' + chatId + '&chat_type=1';
    } catch (error) {
        showToast(error.message || '创建聊天失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

// 设置事件监听
function setupEventListeners() {
    // 新的朋友
    document.getElementById('menuFriendReq').addEventListener('click', () => {
        window.location.href = '/static/long-chat/friend-req/index.html';
    });

    // 创建群聊
    document.getElementById('menuCreateGroup').addEventListener('click', () => {
        window.location.href = '/static/long-chat/create-group/index.html';
    });

    // 添加好友按钮
    document.getElementById('btnAddFriend').addEventListener('click', () => {
        document.getElementById('addModal').classList.add('show');
        setTimeout(() => document.getElementById('searchInput').focus(), 100);
    });

    // 添加弹窗关闭
    document.getElementById('addModalClose').addEventListener('click', () => {
        document.getElementById('addModal').classList.remove('show');
    });
    document.getElementById('addModal').addEventListener('click', (e) => {
        if (e.target === e.currentTarget) e.currentTarget.classList.remove('show');
    });

    // 搜索
    document.getElementById('searchBtn').addEventListener('click', doSearch);
    document.getElementById('searchInput').addEventListener('keydown', (e) => {
        if (e.key === 'Enter') doSearch();
    });
}

// 搜索用户
async function doSearch() {
    const keyword = document.getElementById('searchInput').value.trim();
    if (!keyword) {
        showToast('请输入搜索内容', { type: 'warning' });
        return;
    }

    showLoading();
    try {
        const result = await fetchFriendApi('search', { keyword });
        const list = result.data.list || [];
        renderSearchResults(list);
    } catch (error) {
        showToast(error.message || '搜索失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

// 渲染搜索结果
function renderSearchResults(list) {
    const container = document.getElementById('searchResults');

    if (!list || list.length === 0) {
        container.innerHTML = '<div class="search-no-result">未找到用户</div>';
        return;
    }

    container.innerHTML = list.map(user => {
        const avatarText = getAvatarText(user.name || user.account);
        const isFriend = user.is_friend === true;
        const actionHtml = isFriend
            ? '<span class="search-status">已是好友</span>'
            : '<button class="btn btn-primary btn-sm" data-action="add" data-uid="' + user.uid + '">添加</button>';

        return '<div class="search-result-item" data-uid="' + user.uid + '">' +
            '<div class="search-result-avatar">' + avatarText + '</div>' +
            '<div class="search-result-info">' +
                '<div class="search-result-name">' + escapeHtml(user.name || user.account) + '</div>' +
                '<div class="search-result-account">账号: ' + escapeHtml(user.account || '') + '</div>' +
            '</div>' +
            '<div class="search-result-action">' + actionHtml + '</div>' +
        '</div>';
    }).join('');

    // 绑定添加按钮
    container.querySelectorAll('[data-action="add"]').forEach(btn => {
        btn.addEventListener('click', async (e) => {
            e.stopPropagation();
            const uid = parseInt(btn.dataset.uid);
            await addFriend(uid, btn);
        });
    });
}

// 添加好友
async function addFriend(friendUid, btn) {
    showLoading();
    try {
        await fetchFriendApi('addFriend', { friend_uid: friendUid });
        showToast('好友请求已发送', { type: 'success' });
        btn.textContent = '已发送';
        btn.disabled = true;
        btn.classList.remove('btn-primary');
        btn.classList.add('btn-secondary');
    } catch (error) {
        showToast(error.message || '添加失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}
