import { Auth } from '/static/_common/auth.js';
import { showToast } from '/static/_common/ui.js';
import { renderMarkdown } from '/static/_common/md.js';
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
let auditSuccessData = [];
let auditRejectData = [];
let workList = [];

// ========== 工具 ==========

async function api(action, params = {}) {
  return Auth.fetchApi(API_BASE, action, params);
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
  tbody.innerHTML = '';
  incentiveData.forEach(function(item, i) {
    const tr = document.createElement('tr');

    const tdStart = document.createElement('td');
    tdStart.style.padding = '4px';
    const inpStart = document.createElement('input');
    inpStart.type = 'date';
    inpStart.value = item.start_date || '';
    inpStart.style.cssText = 'width:120px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpStart.addEventListener('change', function() { incentiveData[i].start_date = this.value; });
    tdStart.appendChild(inpStart);

    const tdEnd = document.createElement('td');
    tdEnd.style.padding = '4px';
    const inpEnd = document.createElement('input');
    inpEnd.type = 'date';
    inpEnd.value = item.end_date || '';
    inpEnd.style.cssText = 'width:120px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpEnd.addEventListener('change', function() { incentiveData[i].end_date = this.value; });
    tdEnd.appendChild(inpEnd);

    const tdCycle = document.createElement('td');
    tdCycle.style.padding = '4px';
    const inpCycle = document.createElement('input');
    inpCycle.type = 'number';
    inpCycle.value = item.cycle_days || 0;
    inpCycle.style.cssText = 'width:60px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpCycle.addEventListener('change', function() { incentiveData[i].cycle_days = parseInt(this.value) || 0; });
    tdCycle.appendChild(inpCycle);

    const tdCount = document.createElement('td');
    tdCount.style.padding = '4px';
    const inpCount = document.createElement('input');
    inpCount.type = 'number';
    inpCount.value = item.count || 0;
    inpCount.style.cssText = 'width:60px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpCount.addEventListener('change', function() { incentiveData[i].count = parseInt(this.value) || 0; });
    tdCount.appendChild(inpCount);

    const tdType = document.createElement('td');
    tdType.style.padding = '4px';
    const selType = document.createElement('select');
    selType.style.cssText = 'padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    const opt0 = document.createElement('option');
    opt0.value = '0'; opt0.textContent = '每条加成';
    if (item.bonus_type === 0) opt0.selected = true;
    const opt1 = document.createElement('option');
    opt1.value = '1'; opt1.textContent = '一次性奖励';
    if (item.bonus_type === 1) opt1.selected = true;
    selType.appendChild(opt0);
    selType.appendChild(opt1);
    selType.addEventListener('change', function() { incentiveData[i].bonus_type = parseInt(this.value); });
    tdType.appendChild(selType);

    const tdBonus = document.createElement('td');
    tdBonus.style.padding = '4px';
    const inpBonus = document.createElement('input');
    inpBonus.type = 'text';
    inpBonus.value = ((item.bonus || 0) / 100).toFixed(2);
    inpBonus.style.cssText = 'width:70px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpBonus.addEventListener('change', function() { incentiveData[i].bonus = Math.round(parseFloat(this.value || '0') * 100); });
    tdBonus.appendChild(inpBonus);

    const tdGroup = document.createElement('td');
    tdGroup.style.padding = '4px';
    const inpGroup = document.createElement('input');
    inpGroup.type = 'number';
    inpGroup.value = item.group || 0;
    inpGroup.style.cssText = 'width:50px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpGroup.addEventListener('change', function() { incentiveData[i].group = parseInt(this.value) || 0; });
    tdGroup.appendChild(inpGroup);

    const tdDel = document.createElement('td');
    tdDel.style.padding = '4px';
    const btnDel = document.createElement('button');
    btnDel.className = 'btn btn-danger btn-sm';
    btnDel.textContent = '删除';
    btnDel.addEventListener('click', function() { incentiveData.splice(i, 1); renderIncentiveRows(); });
    tdDel.appendChild(btnDel);

    tr.appendChild(tdStart);
    tr.appendChild(tdEnd);
    tr.appendChild(tdCycle);
    tr.appendChild(tdCount);
    tr.appendChild(tdType);
    tr.appendChild(tdBonus);
    tr.appendChild(tdGroup);
    tr.appendChild(tdDel);
    tbody.appendChild(tr);
  });
}

window.addIncentiveRow = function() {
  incentiveData.push({ start_date: '', end_date: '', cycle_days: 0, count: 0, bonus_type: 0, bonus: 0, group: 0 });
  renderIncentiveRows();
};

// ========== 审核配置 ==========

function renderAuditRows(containerId, data) {
  const container = document.getElementById(containerId);
  container.innerHTML = '';
  data.forEach(function(item, i) {
    const row = document.createElement('div');
    row.style.cssText = 'display:flex;gap:6px;margin-bottom:6px;align-items:center';

    const inpField = document.createElement('input');
    inpField.type = 'text';
    inpField.value = item.field || '';
    inpField.placeholder = '字段名';
    inpField.style.cssText = 'flex:1;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpField.addEventListener('change', function() { data[i].field = this.value; });

    const inpValue = document.createElement('input');
    inpValue.type = 'text';
    inpValue.value = item.value || '';
    inpValue.placeholder = '值';
    inpValue.style.cssText = 'flex:1;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpValue.addEventListener('change', function() { data[i].value = this.value; });

    // 理由字段（可选），用于驳回时读取记录中的理由
    const inpReasonField = document.createElement('input');
    inpReasonField.type = 'text';
    inpReasonField.value = item.reason_field || '';
    inpReasonField.placeholder = '理由字段';
    inpReasonField.style.cssText = 'flex:1;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    inpReasonField.addEventListener('change', function() { data[i].reason_field = this.value; });

    const selCondition = document.createElement('select');
    selCondition.style.cssText = 'width:70px;padding:4px 6px;border:1px solid var(--border-color);border-radius:var(--radius-sm);font-size:12px';
    const optAnd = document.createElement('option');
    optAnd.value = 'and'; optAnd.textContent = 'AND';
    if (item.condition !== 'or') optAnd.selected = true;
    const optOr = document.createElement('option');
    optOr.value = 'or'; optOr.textContent = 'OR';
    if (item.condition === 'or') optOr.selected = true;
    selCondition.appendChild(optAnd);
    selCondition.appendChild(optOr);
    selCondition.addEventListener('change', function() { data[i].condition = this.value; });

    const btnDel = document.createElement('button');
    btnDel.className = 'btn btn-danger btn-sm';
    btnDel.textContent = '删除';
    btnDel.addEventListener('click', function() { data.splice(i, 1); renderAuditRows(containerId, data); });

    row.appendChild(inpField);
    row.appendChild(inpValue);
    row.appendChild(inpReasonField);
    row.appendChild(selCondition);
    row.appendChild(btnDel);
    container.appendChild(row);
  });
}

function addAuditRow(data, containerId) {
  data.push({ field: '', value: '', condition: 'and', reason_field: '' });
  renderAuditRows(containerId, data);
}

document.getElementById('btnAddAuditSuccess').addEventListener('click', function() {
  addAuditRow(auditSuccessData, 'auditSuccessContainer');
});
document.getElementById('btnAddAuditReject').addEventListener('click', function() {
  addAuditRow(auditRejectData, 'auditRejectContainer');
});

// ========== 新建/编辑 ==========

window.openModal = function(work) {
  document.getElementById('modalTitle').textContent = work ? '编辑工作' : '新建工作';
  document.getElementById('editWorkId').value = work ? (work.work_id || '') : '';
  document.getElementById('editName').value = work ? (work.name || '') : '';
  document.getElementById('editHome').value = work ? (work.home || '') : '';
  document.getElementById('editBasePrice').value = work ? (work.base_price / 100).toFixed(2) : '';
  document.getElementById('editRealPrice').value = work ? (work.real_price / 100).toFixed(2) : '';
  document.getElementById('editDailyTotal').value = work ? (work.daily_total_limit || 0) : 0;
  document.getElementById('editDailyUid').value = work ? (work.daily_uid_limit || 0) : 0;
  document.getElementById('editNeedTrial').value = work ? (work.need_trial || 0) : 0;
  document.getElementById('editStatus').value = work ? (work.status || 0) : 0;
  document.getElementById('editFeishuToken').value = work && work.remote_table ? (work.remote_table.token || '') : '';
  document.getElementById('editFeishuTable').value = work && work.remote_table ? (work.remote_table.table_id || '') : '';

  // 审核配置回填
  auditSuccessData = work && work.remote_table && work.remote_table.audit_success ? JSON.parse(JSON.stringify(work.remote_table.audit_success)) : [];
  auditRejectData = work && work.remote_table && work.remote_table.audit_reject ? JSON.parse(JSON.stringify(work.remote_table.audit_reject)) : [];
  renderAuditRows('auditSuccessContainer', auditSuccessData);
  renderAuditRows('auditRejectContainer', auditRejectData);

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
    home: document.getElementById('editHome').value.trim(),
    base_price: Math.round(parseFloat(document.getElementById('editBasePrice').value || '0') * 100),
    real_price: Math.round(parseFloat(document.getElementById('editRealPrice').value || '0') * 100),
    daily_total_limit: parseInt(document.getElementById('editDailyTotal').value) || 0,
    daily_uid_limit: parseInt(document.getElementById('editDailyUid').value) || 0,
    need_trial: parseInt(document.getElementById('editNeedTrial').value) || 0,
    status: parseInt(document.getElementById('editStatus').value) || 0,
    remote_table: {
      token: document.getElementById('editFeishuToken').value.trim(),
      table_id: document.getElementById('editFeishuTable').value.trim(),
      audit_success: auditSuccessData.length ? auditSuccessData : null,
      audit_reject: auditRejectData.length ? auditRejectData : null,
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

  window.switchMdTab = async function(tab) {
    var editor = document.getElementById('descEditor');
    var preview = document.getElementById('descPreview');
    var editTab = document.getElementById('mdEditTab');
    var previewTab = document.getElementById('mdPreviewTab');
    if (tab === 'preview') {
      editor.style.display = 'none';
      preview.style.display = '';
      editTab.classList.remove('active');
      previewTab.classList.add('active');
      await renderMarkdown(preview, editor.value || '');
    } else {
      editor.style.display = '';
      preview.style.display = 'none';
      editTab.classList.add('active');
      previewTab.classList.remove('active');
    }
  };
});
