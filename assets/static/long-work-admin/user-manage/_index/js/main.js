import { sidebar } from '/static/long-work-admin/_index/js/sidebar.js';
import { Auth } from '/static/_common/auth.js';
import { showToast } from '/static/_common/ui.js';
import { longCliClient, CLI_STATUS } from '/static/_common/long-cli/client.js';

const API_BASE = '/long_work/admin';
let currentPage = 1;
const PAGE_SIZE = 20;
let totalCount = 0;
let currentTargetUid = 0;

longCliClient.connect();

// ========== API ==========

async function api(action, params = {}) {
  return Auth.fetchApi(API_BASE, action, params);
}

// ========== 渲染 ==========

function renderPayConfig(pc) {
  if (!pc) return '-';
  var parts = [];
  if (pc.bank_card) parts.push('银行卡: ' + pc.bank_card);
  if (pc.alipay) parts.push('支付宝: ' + pc.alipay);
  if (pc.wechat) parts.push('微信: ' + pc.wechat);
  return parts.join('<br>') || '-';
}

async function loadList(page) {
  currentPage = page;
  const tbody = document.getElementById('tableBody');
  tbody.innerHTML = '<tr class="loading-row"><td colspan="10">加载中...</td></tr>';

  try {
    const res = await api('userList', { page, limit: PAGE_SIZE });
    totalCount = (res.data && res.data.total) || 0;
    const list = (res.data && res.data.list) || [];

    document.getElementById('totalInfo').textContent = '共 ' + totalCount + ' 条';

    if (!list.length) {
      tbody.innerHTML = '<tr><td colspan="10" class="empty-state">暂无数据</td></tr>';
    } else {
      tbody.innerHTML = list.map(u => {
        const wu = u.work_user || {};
        const user = u.user || {};
        const statusLabel = wu.status === 2 ? '封禁' : '正常';
        const statusCls = wu.status === 2 ? 'status-tag-banned' : 'status-tag-normal';
        const agent = u.agent || {};
        const isOnline = agent.status === 'online';
        const terminalBtn = isOnline ? '<button class="btn btn-primary btn-sm" style="margin-right:4px" onclick="openTerminal(' + wu.uid + ')">终端</button>' : '';
        const banBtn = wu.status === 2
          ? terminalBtn + '<button class="btn btn-success btn-sm" onclick="toggleBan(' + wu.uid + ', 1)">解封</button>'
          : terminalBtn + '<button class="btn btn-danger btn-sm" onclick="toggleBan(' + wu.uid + ', 2)">封禁</button>';
        const date = wu.created_at ? new Date(wu.created_at).toLocaleString('zh-CN') : '-';
        const agentStatus = agent.status === 'online' ? '<span class="status-tag status-tag-normal">在线</span>' : '<span class="status-tag status-tag-banned">离线</span>';
        const agentInfo = agent.os ? agent.os + '/' + agent.arch + ' v' + (agent.version || '') : '-';
        return '<tr>' +
          '<td>' + wu.uid + '</td>' +
          '<td>' + (user.name || '-') + '</td>' +
          '<td>' + (user.phone || '-') + '</td>' +
          '<td>' + (wu.real_name || '-') + '</td>' +
          '<td>' + (wu.id_card || '-') + '</td>' +
          '<td>' + renderPayConfig(wu.pay_config) + '</td>' +
          '<td><span class="status-tag ' + statusCls + '">' + statusLabel + '</span></td>' +
          '<td style="white-space:nowrap">' + date + '</td>' +
          '<td style="white-space:nowrap">' + agentStatus + ' ' + agentInfo + '</td>' +
          '<td>' + banBtn + '</td>' +
          '</tr>';
      }).join('');
    }
    renderPagination();
  } catch (e) {
    tbody.innerHTML = '<tr><td colspan="10" class="empty-state">加载失败: ' + e.message + '</td></tr>';
  }
}

function renderPagination() {
  const totalPages = Math.max(1, Math.ceil(totalCount / PAGE_SIZE));
  const el = document.getElementById('pagination');
  if (totalPages <= 1) { el.innerHTML = ''; return; }
  var html = '<button ' + (currentPage <= 1 ? 'disabled' : '') + ' onclick="loadList(' + (currentPage - 1) + ')">‹</button>';
  for (var i = 1; i <= totalPages; i++) {
    if (i === 1 || i === totalPages || Math.abs(i - currentPage) <= 2) {
      html += '<button class="' + (i === currentPage ? 'active' : '') + '" onclick="loadList(' + i + ')">' + i + '</button>';
    } else if (Math.abs(i - currentPage) === 3) {
      html += '<button disabled>…</button>';
    }
  }
  html += '<button ' + (currentPage >= totalPages ? 'disabled' : '') + ' onclick="loadList(' + (currentPage + 1) + ')">›</button>';
  el.innerHTML = html;
}

// ========== 封禁 ==========

window.toggleBan = async function(uid, ban) {
  if (!confirm('确定' + (ban === 2 ? '封禁' : '解封') + '该用户吗？')) return;
  try {
    await api('banUser', { uid, ban });
    showToast(ban === 2 ? '已封禁' : '已解封');
    loadList(currentPage);
  } catch (e) {
    showToast(e.message, 'error');
  }
};

// ========== 终端 ==========

window.openTerminal = function(uid) {
  currentTargetUid = uid;
  document.getElementById('terminalTitle').textContent = '终端 - UID: ' + uid;
  document.getElementById('terminalInput').value = '';
  document.getElementById('terminalOutput').textContent = '';
  document.getElementById('terminalModal').style.display = '';
  setTimeout(function() { document.getElementById('terminalInput').focus(); }, 100);
};

window.closeTerminal = function() {
  document.getElementById('terminalModal').style.display = 'none';
};

document.addEventListener('keydown', function(e) {
  var modal = document.getElementById('terminalModal');
  var input = document.getElementById('terminalInput');
  if (modal.style.display !== 'none') {
    if (e.key === 'Escape') { closeTerminal(); return; }
    if (e.ctrlKey || e.metaKey) return;
    if (document.activeElement !== input) input.focus();
  }
});

window.runCommand = async function() {
  var input = document.getElementById('terminalInput');
  var output = document.getElementById('terminalOutput');
  var cmd = input.value.trim();
  if (!cmd) return;

  input.disabled = true;
  output.textContent = '';

  try {
    var result = await longCliClient.sendCommand(cmd, currentTargetUid);
    output.textContent = result.output;
    output.textContent += '\n[退出码: ' + result.exit_code + ']';
  } catch (e) {
    output.textContent = '\n[错误] ' + e.message;
  }

  input.value = '';
  input.disabled = false;
  input.focus();
  output.scrollTop = output.scrollHeight;
};

// ========== 初始化 ==========

document.addEventListener('DOMContentLoaded', function() {
  loadList(1);
});
