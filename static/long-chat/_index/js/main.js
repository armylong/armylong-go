import { Auth } from '/static/_common/auth.js';
import { SessionData } from '/static/_common/session-data.js';
import { showToast } from '/static/_common/ui.js';
import { renderTabNav } from '../_common/tab-nav.js';
import { ws } from '/static/_common/ws.js';

let chatList = [];

async function initPage() {
    renderTabNav('chat');
    loadChatList();
    ws.on('long_chat', onNewMessage);
    ws.connect();
}

async function loadChatList() {
    if (!Auth.isAuthenticated()) {
        showEmpty();
        return;
    }
    try {
        const result = await Auth.fetchApi('/long-chat', 'getChatList', {});
        chatList = result.data || [];
        renderChatList();
    } catch (e) {
        showEmpty();
    }
}

function renderChatList() {
    const listEl = document.getElementById('chatList');
    const emptyEl = document.getElementById('chatEmpty');

    if (!chatList.length) {
        listEl.classList.add('hidden');
        emptyEl.classList.remove('hidden');
        return;
    }

    emptyEl.classList.add('hidden');
    listEl.classList.remove('hidden');

    listEl.innerHTML = chatList.map(function(item) {
        const avatarClass = item.is_group ? 'chat-avatar group' : 'chat-avatar';
        const avatarText = item.is_group ? '👥' : (item.name || '?').charAt(0).toUpperCase();
        const avatarHtml = item.avatar
            ? '<img src="' + item.avatar + '" alt="">'
            : avatarText;
        const badgeHtml = item.unread > 0
            ? '<span class="chat-badge">' + item.unread + '</span>'
            : '';
        const href = '/static/long-chat/chat/?chat_id=' + item.chat_id + '&is_group=' + (item.is_group ? '1' : '0');

        return '<a class="chat-item" href="' + href + '">' +
            '<div class="chat-avatar-wrap">' +
                '<div class="' + avatarClass + '">' + avatarHtml + '</div>' +
                badgeHtml +
            '</div>' +
            '<div class="chat-info">' +
                '<div class="chat-info-top">' +
                    '<span class="chat-name">' + escapeHtml(item.name || '') + '</span>' +
                    '<span class="chat-time">' + formatTime(item.last_msg_time) + '</span>' +
                '</div>' +
                '<div class="chat-info-bottom">' +
                    '<span class="chat-last-msg">' + escapeHtml(item.last_msg || '') + '</span>' +
                '</div>' +
            '</div>' +
        '</a>';
    }).join('');
}

function onNewMessage(data) {
    const existing = chatList.find(function(c) { return c.chat_id === data.chat_id; });
    if (existing) {
        existing.last_msg = data.content;
        existing.last_msg_time = data.created_at;
        if (!data.is_self) {
            existing.unread = (existing.unread || 0) + 1;
        }
        const idx = chatList.indexOf(existing);
        chatList.splice(idx, 1);
        chatList.unshift(existing);
    } else {
        chatList.unshift({
            chat_id: data.chat_id,
            name: data.chat_name || '',
            is_group: data.is_group,
            last_msg: data.content,
            last_msg_time: data.created_at,
            unread: data.is_self ? 0 : 1
        });
    }
    renderChatList();
}

function showEmpty() {
    document.getElementById('chatList').classList.add('hidden');
    document.getElementById('chatEmpty').classList.remove('hidden');
}

function formatTime(timestamp) {
    if (!timestamp) return '';
    const date = new Date(timestamp * 1000);
    const now = new Date();
    const diff = now - date;
    if (diff < 60000) return '刚刚';
    if (diff < 3600000) return Math.floor(diff / 60000) + '分钟前';
    if (diff < 86400000) return padZero(date.getHours()) + ':' + padZero(date.getMinutes());
    if (diff < 172800000) return '昨天';
    return (date.getMonth() + 1) + '/' + date.getDate();
}

function padZero(n) {
    return n < 10 ? '0' + n : '' + n;
}

function escapeHtml(text) {
    var div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

initPage();
