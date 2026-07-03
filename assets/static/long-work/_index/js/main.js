import { Auth } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast } from '/static/_common/ui.js';
import { SessionData } from '/static/_common/session-data.js';
import { longCliClient, CLI_STATUS } from '/static/_common/long-cli/client.js';
import { sidebar } from './sidebar.js';

const API_BASE = '/long_work';

// 状态记录，用于判断状态变化
let prevCliStatus = null;

document.addEventListener('DOMContentLoaded', () => {
    // 连接CLI SharedWorker
    longCliClient.connect();
    longCliClient.onStatusChange(onCliStatusChange);

    // 加载用户状态（账号 + 飞书授权判断）
    loadUserStatus();
});

async function fetchApi(action, params = {}) {
    return Auth.fetchApi(API_BASE, action, params);
}

// ========== 状态加载 ==========

// 加载用户状态（账号 + 飞书授权判断）
async function loadUserStatus() {
    showLoading();
    try {
        const result = await fetchApi('workUser', {});
        const user = result.data;

        // 检查封禁
        if (user.status === 2) {
            hideCard('feishu');
            hideRequirement('feishu');
            showBanModal();
            return;
        }

        // 账号卡片标题：优先real_name，否则用session_data的name+phone
        const accountTitle = await getAccountTitle(user);
        updateCard('account', 'ok', accountTitle, '账号正常');

        // 飞书授权判断：token_uid === uid 需要用户自己的飞书授权，需要引导
        // token_uid !== uid 说明用系统共享token，不需要飞书卡片
        if (user.token_uid && user.token_uid === user.uid) {
            await loadFeishuAuthStatus();
        } else {
            hideCard('feishu');
            hideRequirement('feishu');
        }
    } catch (e) {
        // 用户不存在说明还没注册
        const accountTitle = await getAccountTitle(null);
        updateCard('account', 'ok', accountTitle, '已注册');
        hideCard('feishu');
        hideRequirement('feishu');
    } finally {
        hideLoading();
    }
}

// 获取账号卡片标题：workUser.real_name > session_data.name + phone
async function getAccountTitle(workUser) {
    if (workUser && workUser.real_name) {
        return workUser.real_name;
    }
    // 从session_data获取用户信息
    const data = await SessionData.fetch(['user']);
    if (data.user) {
        const name = data.user.name || '';
        const phone = data.user.phone || '';
        // name和phone相同则只显示一个
        if (name && name === phone) return name;
        if (name && phone) return `${name} ${phone}`;
        return name || phone || '已注册';
    }
    return '已注册';
}

// 获取飞书实际授权状态
async function loadFeishuAuthStatus() {
    try {
        const result = await Auth.fetchApi('/feishu_config', 'getConfig', {});
        const config = result.data;
        if (config.has_token && config.is_valid) {
            updateCard('feishu', 'ok', '已授权', '飞书数据接入正常', '前往管理', () => {
                window.open('/static/feishu-bitable/', '_blank');
            });
        } else if (config.app_id) {
            updateCard('feishu', 'warn', '未完成授权', '请完成飞书授权', '前往授权', () => {
                window.open('/static/feishu-bitable/', '_blank');
            });
        } else {
            updateCard('feishu', 'warn', '未配置', '请先配置飞书应用', '前往配置', () => {
                window.open('/static/feishu-bitable/', '_blank');
            });
        }
    } catch (e) {
        updateCard('feishu', 'warn', '检测失败', '无法获取飞书配置', '前往配置', () => {
            window.open('/static/feishu-bitable/', '_blank');
        });
    }
}

// CLI状态变化回调
async function onCliStatusChange(status, agentInfo) {
    if (status === CLI_STATUS.ONLINE) {
        const info = agentInfo || longCliClient.agentInfo;
        const desc = info
            ? `${info.os || ''}/${info.arch || ''}  v${info.version || ''}`
            : '已连接';
        updateCard('cli', 'ok', '已连接', desc, '前往测试', () => {
            window.open('/static/long-cli/', '_blank');
        });

        // CLI上线时检查设备封禁
        if (info && info.os) {
            await checkDeviceBan(info);
        }
    } else if (status === CLI_STATUS.UPDATING) {
        updateCard('cli', 'warn', '更新中', 'Agent正在更新');
    } else {
        updateCard('cli', 'warn', '未连接', '请安装并运行 CLI 工具', '前往配置', () => {
            window.open('/static/long-cli/', '_blank');
        });
    }

    // CLI状态变化时刷新侧边栏
    if (prevCliStatus !== null && prevCliStatus !== status) {
        refreshSidebar();
    }
    prevCliStatus = status;
}

// 检查设备封禁
async function checkDeviceBan(agentInfo) {
    try {
        const result = await fetchApi('checkBanStatus', {
            os: agentInfo.os || '',
            machine_id: agentInfo.machine_id || ''
        });
        if (result.data.banned) {
            showDeviceBanModal(result.data.reason);
        }
    } catch (e) {
        console.error('设备封禁检查失败:', e);
    }
}

// ========== 卡片UI更新 ==========

function updateCard(type, state, title, desc, btnText, btnAction) {
    const cardEl = document.getElementById(`card${capitalize(type)}`);
    if (!cardEl) return;

    const iconEl = document.getElementById(`card${capitalize(type)}Icon`);
    const titleEl = document.getElementById(`card${capitalize(type)}Title`);
    const descEl = document.getElementById(`card${capitalize(type)}Desc`);
    const btnEl = document.getElementById(`card${capitalize(type)}Btn`);

    // 显示卡片
    cardEl.style.display = '';

    // 状态图标
    const icons = { ok: '✅', warn: '⬜', error: '❌' };
    iconEl.textContent = icons[state] || '⏳';

    // 卡片样式
    cardEl.className = 'status-card' + (state === 'error' ? ' status-card-error' : state === 'ok' ? ' status-card-ok' : ' status-card-warn');

    // 标题
    if (titleEl) titleEl.textContent = title;

    // 描述
    if (descEl) descEl.textContent = desc;

    // 按钮
    if (btnText && btnAction) {
        btnEl.textContent = btnText;
        btnEl.style.display = '';
        btnEl.onclick = btnAction;
    } else if (state === 'ok') {
        btnEl.style.display = 'none';
    } else {
        btnEl.style.display = 'none';
    }
}

// 隐藏卡片
function hideCard(type) {
    const cardEl = document.getElementById(`card${capitalize(type)}`);
    if (cardEl) {
        cardEl.style.display = 'none';
    }
}

// 隐藏对应使用要求
function hideRequirement(type) {
    const el = document.getElementById(`requirement${capitalize(type)}`);
    if (el) {
        el.style.display = 'none';
    }
}

function capitalize(s) {
    return s.charAt(0).toUpperCase() + s.slice(1);
}

// ========== 封禁弹窗 ==========

function showBanModal() {
    const overlay = document.createElement('div');
    overlay.className = 'ban-overlay';
    overlay.innerHTML = `
        <div class="ban-card">
            <div class="ban-card-icon">🚫</div>
            <h2>账号已被封禁</h2>
            <p>您的账号因违反平台规则已被封禁，<br>如有疑问请联系管理员。</p>
            <button onclick="closeBanModal()">我知道了</button>
        </div>
    `;
    document.body.appendChild(overlay);
}

function showDeviceBanModal(reason) {
    const overlay = document.createElement('div');
    overlay.className = 'ban-overlay';
    overlay.innerHTML = `
        <div class="ban-card">
            <div class="ban-card-icon">🚫</div>
            <h2>设备已被封禁</h2>
            <p>${reason || '您的设备因违规已被封禁，如有疑问请联系管理员。'}</p>
            <button onclick="closeBanModal()">我知道了</button>
        </div>
    `;
    document.body.appendChild(overlay);
}

window.closeBanModal = function() {
    window.close();
    setTimeout(() => { window.location.href = '/'; }, 300);
};

// ========== 侧边栏刷新 ==========

function refreshSidebar() {
    if (sidebar && typeof sidebar.refresh === 'function') {
        sidebar.refresh('work-list');
    }
}
