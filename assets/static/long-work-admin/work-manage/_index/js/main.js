import { Auth } from '/static/_common/auth.js';
import { showToast } from '/static/_common/ui.js';
import { sidebar } from '/static/long-work-admin/_index/js/sidebar.js';

const API_BASE = '/long_work/admin';

const ACCESS_LABELS = { github: 'GitHub' };

function renderAccessTags(access) {
  if (!access || !access.length) return '<span class="status-tag" style="background:var(--bg-secondary);color:var(--text-muted)">-</span>';
  return access.map(function(a) { return '<span class="status-tag status-tag-running">' + (ACCESS_LABELS[a] || a) + '</span>'; }).join(' ');
}
let currentPage = 1;
const PAGE_SIZE = 20;
let totalCount = 0;
let incentiveData = [];
let workList = [];

// ========== 工具 ==========

async function api(action, params = {}) {
  return Auth.fetchApi(API_BASE, action, params);
}

function loadScript(url) {
  return new Promise((resolve, reject) => {
    const s = document.createElement('script');
    s.src = url;
    s.onload = resolve;
    s.onerror = reject;
    document.head.appendChild(s);
  });
}


// ========== 列表 ==========

async function loadList(page) {
  currentPage = page;
  const tbody = document.getElementById('tableBody');
  tbody.innerHTML = '<tr class="loading-row"><td colspan="11">加载中...</td></tr>';

  try {
    const res = await api('workList', { page, limit: PAGE_SIZE });
    totalCount = (res.data && res.data.total) || 0;
    workList = (res.data && res.data.list) || [];

    document.getElementById('totalInfo').textContent = '共 ' + totalCount + ' 条';

    if (!workList.length) {
      tbody.innerHTML = '<tr><td colspan="11" class="empty-state">暂无数据</td></tr>';
    } else {
      const statusMap = { 0: '等待开始', 1: '进行中', 2: '工作已结束', 3: '已打款并封存' };
      const statusClsMap = { 0: '', 1: 'status-tag-running', 2: 'status-tag-ended', 3: '' };
      tbody.innerHTML = workList.map(w => {
        const label = statusMap[w.status] || '未知';
        const cls = statusClsMap[w.status] || '';
        const date = w.updated_at ? new Date(w.updated_at).toLocaleString('zh-CN') : '-';
        return '<tr>' +
          '<td>' + w.work_id + '</td>' +
          '<td><strong>' + (w.name || '-') + '</strong></td>' +
          '<td>' + (w.base_price / 100).toFixed(2) + '</td>' +
          '<td>' + (w.real_price / 100).toFixed(2) + '</td>' +
          '<td>' + (w.daily_total_limit || 0) + '</td>' +
          '<td>' + (w.daily_uid_limit || 0) + '</td>' +
          '<td>' + (w.need_trial ? '<span class="status-tag status-tag-running">试标</span>' : '<span class="status-tag" style="background:var(--bg-secondary);color:var(--text-muted)">否</span>') + '</td>' +
          '<td>' + renderAccessTags(w.need_access) + '</td>' +
          '<td>' + (cls ? '<span class="status-tag ' + cls + '">' + label + '</span>' : label) + '</td>' +
          '<td style="white-space:nowrap;font-size:12px">' + date + '</td>' +
          '<td><button class="btn btn-primary btn-sm" onclick="editWork(' + w.work_id + ')">编辑</button></td>' +
          '</tr>';
      }).join('');
    }
    renderPagination();
  } catch (e) {
    tbody.innerHTML = '<tr><td colspan="11" class="empty-state">加载失败: ' + e.message + '</td></tr>';
  }
}

function renderPagination() {
  const totalPages = Math.max(1, Math.ceil(totalCount / PAGE_SIZE));
  const el = document.getElementById('pagination');
  if (totalPages <= 1) { el.innerHTML = ''; return; }
  let html = '<button ' + (currentPage <= 1 ? 'disabled' : '') + ' onclick="loadList(' + (currentPage - 1) + ')">‹</button>';
  for (let i = 1; i <= totalPages; i++) {
    if (i === 1 || i === totalPages || Math.abs(i - currentPage) <= 2) {
      html += '<button class="' + (i === currentPage ? 'active' : '') + '" onclick="loadList(' + i + ')">' + i + '</button>';
    } else if (Math.abs(i - currentPage) === 3) {
      html += '<button disabled>…</button>';
    }
  }
  html += '<button ' + (currentPage >= totalPages ? 'disabled' : '') + ' onclick="loadList(' + (currentPage + 1) + ')">›</button>';
  el.innerHTML = html;
}

// ========== 激励策略 ==========

function renderIncentiveRows() {
  const tbody = document.getElementById('incentiveRows');
  if (!incentiveData.length) {
    tbody.innerHTML = '<tr><td colspan="8" style="padding:16px;text-align:center;color:var(--text-secondary);font-size:13px">暂无激励策略，点击下方添加</td></tr>';
    return;
  }
  tbody.innerHTML = incentiveData.map(function(item, i) {
    return '<tr>' +
      '<td style="padding:4px"><input type="date" value="' + (item.start_date || '') + '" onchange="incentiveData[' + i + '].start_date=this.value" style="width:120px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px"></td>' +
      '<td style="padding:4px"><input type="date" value="' + (item.end_date || '') + '" onchange="incentiveData[' + i + '].end_date=this.value" style="width:120px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px"></td>' +
      '<td style="padding:4px"><input type="number" value="' + (item.cycle_days || 0) + '" onchange="incentiveData[' + i + '].cycle_days=parseInt(this.value)||0" style="width:60px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px"></td>' +
      '<td style="padding:4px"><input type="number" value="' + (item.count || 0) + '" onchange="incentiveData[' + i + '].count=parseInt(this.value)||0" style="width:60px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px"></td>' +
      '<td style="padding:4px"><select onchange="incentiveData[' + i + '].bonus_type=parseInt(this.value)" style="padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px">' +
        '<option value="0"' + (item.bonus_type === 0 ? ' selected' : '') + '>每条加成</option>' +
        '<option value="1"' + (item.bonus_type === 1 ? ' selected' : '') + '>一次性奖励</option>' +
      '</select></td>' +
      '<td style="padding:4px"><input type="text" value="' + ((item.bonus || 0) / 100).toFixed(2) + '" onchange="incentiveData[' + i + '].bonus=Math.round(parseFloat(this.value||\'0\')*100)" style="width:70px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px"></td>' +
      '<td style="padding:4px"><input type="number" value="' + (item.group || 0) + '" onchange="incentiveData[' + i + '].group=parseInt(this.value)||0" style="width:50px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px"></td>' +
      '<td style="padding:4px"><button class="btn btn-danger btn-sm" onclick="incentiveData.splice(' + i + ',1);renderIncentiveRows()">删除</button></td>' +
      '</tr>';
  }).join('');
}

window.addIncentiveRow = function() {
  incentiveData.push({ start_date: '', end_date: '', cycle_days: 0, count: 0, bonus_type: 0, bonus: 0, group: 0 });
  renderIncentiveRows();
};

// ========== 新建/编辑 ==========

window.openModal = function(work) {
  document.getElementById('modalTitle').textContent = work ? '编辑工作' : '新建工作';
  document.getElementById('editWorkId').value = work ? (work.work_id || '') : '';
  document.getElementById('editName').value = work ? (work.name || '') : '';
  document.getElementById('editBasePrice').value = work ? (work.base_price / 100).toFixed(2) : '';
  document.getElementById('editRealPrice').value = work ? (work.real_price / 100).toFixed(2) : '';
  document.getElementById('editDailyTotal').value = work ? (work.daily_total_limit || 0) : 0;
  document.getElementById('editDailyUid').value = work ? (work.daily_uid_limit || 0) : 0;
  document.getElementById('editNeedTrial').value = work ? (work.need_trial || 0) : 0;
  document.getElementById('editStatus').value = work ? (work.status || 0) : 0;
  document.getElementById('editFeishuToken').value = work && work.remote_table ? (work.remote_table.token || '') : '';
  document.getElementById('editFeishuTable').value = work && work.remote_table ? (work.remote_table.table_id || '') : '';

  // 依赖组件
  const needAccess = work && work.need_access ? work.need_access : [];
  document.getElementById('editNeedGithub').checked = needAccess.indexOf('github') !== -1;

  if (work && work.incentive_policy && work.incentive_policy.length) {
    incentiveData = JSON.parse(JSON.stringify(work.incentive_policy));
  } else {
    incentiveData = [];
  }
  renderIncentiveRows();

  document.getElementById('descEditor').value = work ? (work.description || '') : '';
  document.getElementById('descPreview').style.display = 'none';
  document.getElementById('descEditor').style.display = '';
  document.getElementById('mdEditTab').classList.add('active');
  document.getElementById('mdPreviewTab').classList.remove('active');
  document.getElementById('modal').style.display = '';
};

window.closeModal = function() {
  document.getElementById('modal').style.display = 'none';
};

window.editWork = function(workId) {
  const work = workList.find(w => w.work_id === workId);
  if (work) openModal(work);
  else showToast('未找到该工作', 'error');
};

window.saveWork = async function() {
  const work = {
    work_id: parseInt(document.getElementById('editWorkId').value) || 0,
    name: document.getElementById('editName').value.trim(),
    base_price: Math.round(parseFloat(document.getElementById('editBasePrice').value || '0') * 100),
    real_price: Math.round(parseFloat(document.getElementById('editRealPrice').value || '0') * 100),
    daily_total_limit: parseInt(document.getElementById('editDailyTotal').value) || 0,
    daily_uid_limit: parseInt(document.getElementById('editDailyUid').value) || 0,
    need_trial: parseInt(document.getElementById('editNeedTrial').value) || 0,
    status: parseInt(document.getElementById('editStatus').value) || 0,
    remote_table: {
      token: document.getElementById('editFeishuToken').value.trim(),
      table_id: document.getElementById('editFeishuTable').value.trim(),
    },
    incentive_policy: incentiveData.length ? incentiveData : null,
    need_access: document.getElementById('editNeedGithub').checked ? ['github'] : null,
    description: document.getElementById('descEditor').value,
  };

  if (!work.name) { showToast('工作名称不能为空', 'error'); return; }

  try {
    await api('saveWork', { work });
    showToast('保存成功');
    closeModal();
    loadList(currentPage);
  } catch (e) {
    showToast(e.message, 'error');
  }
};

// ========== 初始化 ==========

document.addEventListener('DOMContentLoaded', async function() {
  loadList(1);

  await loadScript('https://cdn.jsdelivr.net/npm/marked/marked.min.js');
  window.switchMdTab = function(tab) {
    var editor = document.getElementById('descEditor');
    var preview = document.getElementById('descPreview');
    var editTab = document.getElementById('mdEditTab');
    var previewTab = document.getElementById('mdPreviewTab');
    if (tab === 'preview') {
      preview.innerHTML = marked.parse(editor.value || '');
      editor.style.display = 'none';
      preview.style.display = '';
      editTab.classList.remove('active');
      previewTab.classList.add('active');
    } else {
      editor.style.display = '';
      preview.style.display = 'none';
      editTab.classList.add('active');
      previewTab.classList.remove('active');
    }
  };
});
