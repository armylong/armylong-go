import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { renderTabNav } from '/static/long-chat/_common/tab-nav.js';
import { ws, WS_STATUS, WS_PATH } from '/static/_common/ws.js';

const API_CHAT = '/long_chat/chat';
const API_FRIEND = '/long_chat/friend';

let chatList = [];
let currentUid = null;

document.addEventListener('DOMContentLoaded', async () => {
    renderTabNav('chats');
    setupEventListeners();
    initWebSocket();

    if (Auth.isAuthenticated()) {
        await loadChatList();
    }
});

async function fetchChatApi(action, params = {}) {
    return Auth.fetchApi(API_CHAT, action, params);
}

async function fetchFriendApi(action, params = {}) {
    return Auth.fetchApi(API_FRIEND, action, params);
}

// 初始化WebSocket，监听新消息
function initWebSocket() {
    ws.on('long_chat', onNewMessage);
    ws.onStatusChange((status) => {
        if (status === WS_STATUS.OPEN && Auth.isAuthenticated()) {
            loadChatList();
        }
    });

    if (Auth.isAuthenticated()) {
        ws.connect(WS_PATH.LONG_CHAT);
    }
}

// 收到新消息推送
function onNewMessage(msg) {
    const data = msg.data;
    if (!data || !data.chat_id) return;

    // 更新列表中对应聊天的最后消息和未读数
    const item = chatList.find(c => c.chat_id === data.chat_id);
    if (item) {
        item.last_msg = data.content || '';
        item.last_msg_at = data.created_at || '';
        if (data.from_uid !== currentUid) {
            item.unread = (item.unread || 0) + 1;
        }
        // 移到列表顶部
        chatList = chatList.filter(c => c.chat_id !== data.chat_id);
        chatList.unshift(item);
    } else {
        // 新聊天，重新加载列表
        loadChatList();
        return;
    }
    renderChatList();
}

// 加载聊天列表
async function loadChatList() {
    try {
        const result = await fetchChatApi('getChatList', {});
        chatList = result.data.list || [];
        currentUid = result.data.uid || null;
        renderChatList();
    } catch (error) {
        showToast(error.message || '加载失败', { type: 'error' });
    }
}

// 渲染聊天列表
function renderChatList() {
    const container = document.getElementById('chatList');
    const emptyState = document.getElementById('emptyState');

    if (!chatList || chatList.length === 0) {
        container.innerHTML = '';
        container.appendChild(emptyState || createEmptyState());
        return;
    }

    container.innerHTML = chatList.map(item => {
        const isGroup = item.chat_type === 2;
        const avatarClass = isGroup ? 'group' : 'private';
        const avatarText = isGroup ? '👥' : getAvatarText(item.chat_name);
        const time = formatTime(item.last_msg_at);
        const unreadHtml = item.unread > 0
            ? '<span class="chat-unread">' + (item.unread > 99 ? '99+' : item.unread) + '</span>'
            : '';

        return '<div class="chat-item" data-chat-id="' + item.chat_id + '" data-chat-type="' + item.chat_type + '">' +
            '<div class="chat-avatar ' + avatarClass + '">' + avatarText + '</div>' +
            '<div class="chat-info">' +
                '<div class="chat-info-top">' +
                    '<span class="chat-name">' + escapeHtml(item.chat_name || '未命名') + '</span>' +
                    '<span class="chat-time">' + time + '</span>' +
                '</div>' +
                '<div class="chat-info-bottom">' +
                    '<span class="chat-last-msg">' + escapeHtml(item.last_msg || '') + '</span>' +
                    unreadHtml +
                '</div>' +
            '</div>' +
        '</div>';
    }).join('');
}

function createEmptyState() {
    const div = document.createElement('div');
    div.className = 'empty-state';
    div.id = 'emptyState';
    div.innerHTML = '<div class="empty-icon">💬</div><div class="empty-text">暂无聊天</div><div class="empty-hint">点击右上角 ➕ 发起聊天</div>';
    return div;
}

// 获取头像文字
function getAvatarText(name) {
    if (!name) return 'U';
    return name.charAt(0).toUpperCase();
}

// 格式化时间
function formatTime(timeStr) {
    if (!timeStr) return '';
    try {
        const date = new Date(timeStr);
        const now = new Date();
        const diff = now - date;

        if (diff < 60000) return '刚刚';
        if (diff < 3600000) return Math.floor(diff / 60000) + '分钟前';

        const isToday = date.toDateString() === now.toDateString();
        if (isToday) {
            return padZero(date.getHours()) + ':' + padZero(date.getMinutes());
        }

        const yesterday = new Date(now);
        yesterday.setDate(yesterday.getDate() - 1);
        if (date.toDateString() === yesterday.toDateString()) {
            return '昨天';
        }

        return (date.getMonth() + 1) + '/' + date.getDate();
    } catch (e) {
        return '';
    }
}

function padZero(n) {
    return n < 10 ? '0' + n : '' + n;
}

// 设置事件监听
function setupEventListeners() {
    // 聊天项点击
    document.getElementById('chatList').addEventListener('click', (e) => {
        const item = e.target.closest('.chat-item');
        if (!item) return;
        const chatId = item.dataset.chatId;
        const chatType = item.dataset.chatType;
        window.location.href = '/static/long-chat/chat/index.html?chat_id=' + chatId + '&chat_type=' + chatType;
    });

    // 添加按钮
    document.getElementById('btnAdd').addEventListener('click', async () => {
        if (!Auth.isAuthenticated()) {
            const { requireLogin } = await import('/static/_common/login-modal.js');
            requireLogin(() => { document.getElementById('addModal').classList.add('show'); });
            return;
        }
        document.getElementById('addModal').classList.add('show');
    });

    // 添加弹窗关闭
    document.getElementById('addModalClose').addEventListener('click', () => {
        document.getElementById('addModal').classList.remove('show');
    });
    document.getElementById('addModal').addEventListener('click', (e) => {
        if (e.target === e.currentTarget) e.currentTarget.classList.remove('show');
    });

    // 添加好友菜单
    document.getElementById('menuAddFriend').addEventListener('click', () => {
        document.getElementById('addModal').classList.remove('show');
        document.getElementById('searchModal').classList.add('show');
        setTimeout(() => document.getElementById('searchInput').focus(), 100);
    });

    // 创建群聊菜单
    document.getElementById('menuCreateGroup').addEventListener('click', () => {
        document.getElementById('addModal').classList.remove('show');
        window.location.href = '/static/long-chat/create-group/index.html';
    });

    // 搜索弹窗
    document.getElementById('btnSearch').addEventListener('click', async () => {
        if (!Auth.isAuthenticated()) {
            const { requireLogin } = await import('/static/_common/login-modal.js');
            requireLogin(() => { document.getElementById('searchModal').classList.add('show'); });
            return;
        }
        document.getElementById('searchModal').classList.add('show');
        setTimeout(() => document.getElementById('searchInput').focus(), 100);
    });

    document.getElementById('searchModalClose').addEventListener('click', () => {
        document.getElementById('searchModal').classList.remove('show');
    });
    document.getElementById('searchModal').addEventListener('click', (e) => {
        if (e.target === e.currentTarget) e.currentTarget.classList.remove('show');
    });

    // 搜索按钮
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
        const avatarText = getAvatarText(user.name || user.phone);
        return '<div class="search-result-item" data-uid="' + user.uid + '">' +
            '<div class="search-result-avatar">' + avatarText + '</div>' +
            '<div class="search-result-info">' +
                '<div class="search-result-name">' + escapeHtml(user.name || user.phone) + '</div>' +
                '<div class="search-result-phone">手机号: ' + escapeHtml(user.phone || '') + '</div>' +
            '</div>' +
            '<div class="search-result-action">' +
                '<button class="btn btn-primary btn-sm" data-action="chat" data-uid="' + user.uid + '">发消息</button>' +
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

// 发起单聊
async function startPrivateChat(targetUid) {
    showLoading();
    try {
        const result = await fetchChatApi('createPrivateChat', { target_uid: targetUid });
        const chatId = result.data.chat_id;
        document.getElementById('searchModal').classList.remove('show');
        window.location.href = '/static/long-chat/chat/index.html?chat_id=' + chatId + '&chat_type=1';
    } catch (error) {
        showToast(error.message || '创建聊天失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}
