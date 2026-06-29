import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { ws, WS_STATUS, WS_PATH } from '/static/_common/ws.js';

const API_MESSAGE = '/long_chat/message';

let chatId = '';
let chatType = 1;
let messages = [];
let currentUid = null;
let sending = false;
let sendingTimers = {}; // 临时消息超时定时器

document.addEventListener('DOMContentLoaded', async () => {
    const params = new URLSearchParams(window.location.search);
    chatId = params.get('chat_id') || '';
    chatType = parseInt(params.get('chat_type') || '1');

    if (!chatId) {
        showToast('缺少聊天ID', { type: 'error' });
        return;
    }

    setupEventListeners();
    initWebSocket();

    await loadMessages();
    await clearUnread();
    scrollToBottom();
});

async function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_MESSAGE, action, params);
}

// 初始化WebSocket
function initWebSocket() {
    ws.on('long_chat', onNewMessage);

    if (!ws.status || ws.status === WS_STATUS.CLOSED) {
        ws.connect(WS_PATH.LONG_CHAT);
    }
}

// 收到新消息
function onNewMessage(msg) {
    const data = msg.data;
    if (!data || data.chat_id !== chatId) return;

    // 自己发的消息：找到临时消息，去掉发送中状态
    if (data.from_uid === currentUid) {
        const tempIdx = messages.findIndex(m => m._sending && m.content === data.content);
        if (tempIdx >= 0) {
            // 清除超时定时器
            const tempId = messages[tempIdx].msg_id;
            if (sendingTimers[tempId]) {
                clearTimeout(sendingTimers[tempId]);
                delete sendingTimers[tempId];
            }

            messages[tempIdx] = {
                msg_id: data.msg_id,
                from_uid: data.from_uid,
                sender_name: data.sender_name,
                msg_type: data.msg_type,
                content: data.content,
                created_at: data.created_at
            };
            renderMessages();
        }
        return;
    }

    messages.push({
        msg_id: data.msg_id,
        from_uid: data.from_uid,
        sender_name: data.sender_name,
        msg_type: data.msg_type,
        content: data.content,
        created_at: data.created_at
    });

    renderMessages();
    scrollToBottom();
    clearUnread();
}

// 加载历史消息
async function loadMessages() {
    showLoading();
    try {
        const result = await fetchApi('listMessages', { chat_id: chatId, limit: 50, offset: 0 });
        messages = (result.data.list || []).reverse();
        currentUid = result.data.uid || null;

        // 设置标题
        const chatName = result.data.chat_name || '聊天';
        document.getElementById('chatTitle').textContent = chatName;
        document.title = chatName;

        renderMessages();
    } catch (error) {
        showToast(error.message || '加载消息失败', { type: 'error' });
    } finally {
        hideLoading();
    }
}

// 清零未读
async function clearUnread() {
    try {
        await fetchApi('clearUnread', { chat_id: chatId });
    } catch (e) {}
}

// 渲染消息列表
function renderMessages() {
    const container = document.getElementById('messageList');

    if (!messages || messages.length === 0) {
        container.innerHTML = '<div class="empty-messages">暂无消息，发送第一条吧</div>';
        return;
    }

    let html = '';
    let lastTime = '';

    messages.forEach((msg, index) => {
        // 时间分隔线：超过5分钟显示
        const msgTime = msg.created_at || '';
        if (msgTime && shouldShowTimeDivider(lastTime, msgTime)) {
            html += '<div class="msg-time-divider">' + formatMsgTime(msgTime) + '</div>';
        }
        lastTime = msgTime;

        const isSelf = msg.from_uid === currentUid;
        const cls = isSelf ? 'msg-item self' : 'msg-item';
        const avatarText = getAvatarText(msg.sender_name || '');

        // 发送状态图标
        let statusIcon = '';
        if (isSelf) {
            if (msg._sending) {
                statusIcon = '<span class="msg-status sending"></span>';
            } else if (msg._failed) {
                statusIcon = '<span class="msg-status failed">!</span>';
            }
        }

        html += '<div class="' + cls + '" data-msg-id="' + msg.msg_id + '">' +
            '<div class="msg-avatar">' + avatarText + '</div>' +
            statusIcon +
            '<div class="msg-bubble">' +
                (isSelf ? '' : '<div class="msg-sender">' + escapeHtml(msg.sender_name || '用户') + '</div>') +
                '<div class="msg-content">' + escapeHtml(msg.content || '') + '</div>' +
                '<div class="msg-time">' + formatMsgTimeShort(msgTime) + '</div>' +
            '</div>' +
        '</div>';
    });

    container.innerHTML = html;
}

// 是否显示时间分隔线
function shouldShowTimeDivider(prevTime, currentTime) {
    if (!prevTime) return true;
    try {
        const prev = new Date(prevTime).getTime();
        const curr = new Date(currentTime).getTime();
        return (curr - prev) > 5 * 60 * 1000;
    } catch (e) {
        return false;
    }
}

// 格式化消息时间
function formatMsgTime(timeStr) {
    if (!timeStr) return '';
    try {
        const date = new Date(timeStr);
        const now = new Date();
        const isToday = date.toDateString() === now.toDateString();
        const time = padZero(date.getHours()) + ':' + padZero(date.getMinutes());

        if (isToday) return time;

        const yesterday = new Date(now);
        yesterday.setDate(yesterday.getDate() - 1);
        if (date.toDateString() === yesterday.toDateString()) {
            return '昨天 ' + time;
        }

        return (date.getMonth() + 1) + '月' + date.getDate() + '日 ' + time;
    } catch (e) {
        return '';
    }
}

function formatMsgTimeShort(timeStr) {
    if (!timeStr) return '';
    try {
        const date = new Date(timeStr);
        return padZero(date.getHours()) + ':' + padZero(date.getMinutes());
    } catch (e) {
        return '';
    }
}

function getAvatarText(name) {
    if (!name) return 'U';
    return name.charAt(0).toUpperCase();
}

function padZero(n) {
    return n < 10 ? '0' + n : '' + n;
}

// 滚动到底部
function scrollToBottom() {
    const container = document.getElementById('messageList');
    requestAnimationFrame(() => {
        container.scrollTop = container.scrollHeight;
    });
}

// 设置事件监听
function setupEventListeners() {
    // 返回按钮
    document.getElementById('btnBack').addEventListener('click', () => {
        window.location.href = '/static/long-chat/';
    });

    // 发送消息
    document.getElementById('btnSend').addEventListener('click', sendMessage);
    document.getElementById('msgInput').addEventListener('keydown', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    });
}

// 发送消息
async function sendMessage() {
    const input = document.getElementById('msgInput');
    const content = input.value.trim();
    if (!content || sending) return;

    sending = true;
    document.getElementById('btnSend').disabled = true;

    // 本地先添加消息，标记为发送中
    const tempMsg = {
        msg_id: 'temp_' + Date.now(),
        from_uid: currentUid,
        msg_type: 'text',
        content: content,
        created_at: new Date().toISOString(),
        _sending: true
    };
    messages.push(tempMsg);
    renderMessages();
    scrollToBottom();
    input.value = '';

    // 20秒超时，未收到WebSocket推送则标记失败
    sendingTimers[tempMsg.msg_id] = setTimeout(() => {
        delete sendingTimers[tempMsg.msg_id];
        const idx = messages.findIndex(m => m.msg_id === tempMsg.msg_id);
        if (idx >= 0 && messages[idx]._sending) {
            messages[idx]._failed = true;
            messages[idx]._sending = false;
            renderMessages();
            showToast('消息发送超时', { type: 'error' });
        }
    }, 20000);

    try {
        await fetchApi('sendMessage', {
            chat_id: chatId,
            msg_type: 'text',
            content: content
        });
        // 服务端确认由WebSocket推送处理，这里不替换
    } catch (error) {
        // 清除超时定时器
        if (sendingTimers[tempMsg.msg_id]) {
            clearTimeout(sendingTimers[tempMsg.msg_id]);
            delete sendingTimers[tempMsg.msg_id];
        }
        showToast(error.message || '发送失败', { type: 'error' });
        // 标记为发送失败
        const idx = messages.findIndex(m => m.msg_id === tempMsg.msg_id);
        if (idx >= 0) {
            messages[idx]._failed = true;
            messages[idx]._sending = false;
            renderMessages();
        }
        input.value = content;
    } finally {
        sending = false;
        document.getElementById('btnSend').disabled = false;
        input.focus();
    }
}

// 页面离开时取消监听
window.addEventListener('beforeunload', () => {
    ws.off('long_chat', onNewMessage);
});
