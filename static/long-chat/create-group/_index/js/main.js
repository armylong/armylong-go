import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';

const API_FRIEND = '/long_chat/friend';
const API_CHAT = '/long_chat/chat';

let friends = [];
let selectedUids = new Set();

document.addEventListener('DOMContentLoaded', async () => {
    setupEventListeners();
    await loadFriends();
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
        renderMemberList();
    } catch (error) {
        showToast(error.message || '加载好友列表失败', { type: 'error' });
    }
}

// 渲染好友列表
function renderMemberList() {
    const container = document.getElementById('memberList');

    if (!friends || friends.length === 0) {
        container.innerHTML = '<div class="empty-members">暂无好友，先去添加好友吧</div>';
        return;
    }

    container.innerHTML = friends.map(friend => {
        const name = friend.friend_name || ('用户' + friend.friend_uid);
        const avatarText = getAvatarText(name);
        const isSelected = selectedUids.has(friend.friend_uid);
        const cls = isSelected ? 'member-item selected' : 'member-item';
        const checkHtml = isSelected ? '✓' : '';

        return '<div class="' + cls + '" data-uid="' + friend.friend_uid + '" data-name="' + escapeHtml(name) + '">' +
            '<div class="member-avatar">' + avatarText + '</div>' +
            '<span class="member-name">' + escapeHtml(name) + '</span>' +
            '<div class="member-check">' + checkHtml + '</div>' +
        '</div>';
    }).join('');

    // 绑定点击事件
    container.querySelectorAll('.member-item').forEach(item => {
        item.addEventListener('click', () => {
            const uid = parseInt(item.dataset.uid);
            const name = item.dataset.name;
            toggleMember(uid, name);
        });
    });
}

// 切换成员选中状态
function toggleMember(uid, name) {
    if (selectedUids.has(uid)) {
        selectedUids.delete(uid);
    } else {
        selectedUids.add(uid);
    }
    renderMemberList();
    renderSelectedMembers();
    updateCreateButton();
}

// 渲染已选成员
function renderSelectedMembers() {
    const container = document.getElementById('selectedMembers');

    if (selectedUids.size === 0) {
        container.innerHTML = '<span class="selected-hint">点击下方好友添加</span>';
        return;
    }

    container.innerHTML = Array.from(selectedUids).map(uid => {
        const friend = friends.find(f => f.friend_uid === uid);
        const name = friend ? (friend.friend_name || ('用户' + uid)) : ('用户' + uid);
        return '<span class="selected-tag" data-uid="' + uid + '">' +
            escapeHtml(name) +
            '<span class="selected-tag-remove" data-uid="' + uid + '">&times;</span>' +
        '</span>';
    }).join('');

    // 绑定移除事件
    container.querySelectorAll('.selected-tag-remove').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const uid = parseInt(btn.dataset.uid);
            const friend = friends.find(f => f.friend_uid === uid);
            const name = friend ? (friend.friend_name || ('用户' + uid)) : ('用户' + uid);
            toggleMember(uid, name);
        });
    });
}

// 更新创建按钮状态
function updateCreateButton() {
    const btn = document.getElementById('btnCreate');
    const groupName = document.getElementById('groupName').value.trim();
    btn.disabled = !groupName || selectedUids.size === 0;
}

function getAvatarText(name) {
    if (!name) return 'U';
    return String(name).charAt(0).toUpperCase();
}

// 设置事件监听
function setupEventListeners() {
    document.getElementById('btnBack').addEventListener('click', () => {
        window.history.back();
    });

    document.getElementById('groupName').addEventListener('input', updateCreateButton);

    document.getElementById('btnCreate').addEventListener('click', createGroup);
}

// 创建群聊
async function createGroup() {
    const groupName = document.getElementById('groupName').value.trim();
    if (!groupName) {
        showToast('请输入群名称', { type: 'warning' });
        return;
    }
    if (selectedUids.size === 0) {
        showToast('请选择群成员', { type: 'warning' });
        return;
    }

    showLoading();
    try {
        const result = await fetchChatApi('createGroup', {
            group_name: groupName,
            member_uids: Array.from(selectedUids)
        });
        const chatId = result.data.chat_id;
        showToast('群聊创建成功', { type: 'success' });
        window.location.href = '/static/long-chat/chat/index.html?chat_id=' + chatId + '&chat_type=2';
    } catch (error) {
        showToast(error.message || '创建失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}
