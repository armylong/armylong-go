import '/static/long-work/_index/js/sidebar.js';
import './status-cards.js';
import { Auth } from '/static/_common/auth.js';
import { showToast } from '/static/_common/ui.js';
import { renderMarkdown } from '/static/_common/md.js';

const params = new URLSearchParams(window.location.search);
const workId = parseInt(params.get('work_id')) || 0;

// 工作状态 -> 徽章文案/样式
const STATUS_MAP = {
  0: { text: '待开始', cls: 'status-waiting' },
  1: { text: '进行中', cls: 'status-running' },
  2: { text: '已结束', cls: 'status-finished' },
  3: { text: '已封存', cls: 'status-archived' },
};

// ========== 信息区 收起 ==========
const infoArea = document.getElementById('infoArea');
const infoCollapse = document.getElementById('infoCollapse');
const COLLAPSE_KEY = 'long-work-info-collapsed';
if (localStorage.getItem(COLLAPSE_KEY) === '1') infoArea.classList.add('collapsed');
infoCollapse.addEventListener('click', () => {
  infoArea.classList.toggle('collapsed');
  localStorage.setItem(COLLAPSE_KEY, infoArea.classList.contains('collapsed') ? '1' : '0');
});

// ========== 工作手册 抽屉 ==========
const descDrawer = document.getElementById('descDrawer');
const drawerOverlay = document.getElementById('drawerOverlay');
const drawerBody = document.getElementById('drawerBody');
const drawerClose = document.getElementById('drawerClose');
const drawerResizeHandle = document.getElementById('drawerResizeHandle');
const descBtn = document.getElementById('descBtn');

let descText = '';

function closeDrawer() {
  descDrawer.classList.remove('open');
  drawerOverlay.classList.remove('open');
}

descBtn.addEventListener('click', async () => {
  if (!descText) return;
  // 先把 body 宽设为 80vw(md 组件的上限),渲染好再滑入,避免宽度跳变
  drawerOverlay.classList.add('open');
  drawerBody.style.width = (window.innerWidth * 0.8) + 'px';
  drawerBody.innerHTML = '';
  await renderMarkdown(drawerBody, descText);   // body 宽 = min(80vw, 文档最宽)
  descDrawer.classList.add('open');
});

drawerClose.addEventListener('click', closeDrawer);
drawerOverlay.addEventListener('click', closeDrawer);

// 抽屉左缘拖拽调宽(不持久化,内容动态换行)
drawerResizeHandle.addEventListener('mousedown', (e) => {
  e.preventDefault();
  drawerResizeHandle.classList.add('active');
  const startX = e.clientX;
  const startWidth = drawerBody.offsetWidth;
  const maxWidth = window.innerWidth * 0.8;
  const onMouseMove = (ev) => {
    const diff = startX - ev.clientX;            // 往左拖 = 变宽
    const w = Math.max(320, Math.min(maxWidth, startWidth + diff));
    drawerBody.style.width = w + 'px';           // 面板 max-content 跟随,内容回流换行
  };
  const onMouseUp = () => {
    drawerResizeHandle.classList.remove('active');
    document.removeEventListener('mousemove', onMouseMove);
    document.removeEventListener('mouseup', onMouseUp);
  };
  document.addEventListener('mousemove', onMouseMove);
  document.addEventListener('mouseup', onMouseUp);
});

// ========== 拉详情 填 header ==========
async function loadWork() {
  if (!workId) { showToast('缺少 work_id'); return; }
  try {
    const res = await Auth.fetchApi('/long_work', 'workDetail', { work_id: workId });
    const work = res.data && res.data.work;
    if (!work) { showToast('工作不存在'); return; }

    document.getElementById('workName').textContent = work.name || '';

    const badge = document.getElementById('statusBadge');
    const st = STATUS_MAP[work.status] || STATUS_MAP[0];
    badge.textContent = st.text;
    badge.className = 'status-badge ' + st.cls;

    if (work.description) {
      descText = work.description;
      descBtn.hidden = false;
    } else {
      descText = '';
      descBtn.hidden = true;
    }

    renderPricingCard(work);

    // 进度卡 / 数据卡 / 结算卡 / 排行榜：nil 或空则隐藏卡片
    const cards = document.querySelectorAll('.card-grid .card');
    // cards[0]=定价(已渲染), [1]=进度, [2]=数据, [3]=结算, [4]=排行榜

    const progress = res.data && res.data.progress;
    if (progress) {
      renderProgressCard(progress, cards[1]);
    } else {
      cards[1].style.display = 'none';
    }

    const taskStats = res.data && res.data.task_stats;
    if (taskStats) {
      renderTaskStatsCard(taskStats, cards[2]);
    } else {
      cards[2].style.display = 'none';
    }
    if (!(res.data && res.data.settlement)) cards[3].style.display = 'none';
    if (!(res.data && res.data.leaderboard && res.data.leaderboard.length)) cards[4].style.display = 'none';
  } catch (e) {
    showToast(e.message || '加载失败');
  }
}

// ========== 定价卡片 ==========
function renderPricingCard(work) {
  const card = document.querySelector('.card-grid .card:nth-child(1)');
  if (!card) return;
  card.innerHTML = '';

  const title = document.createElement('div');
  title.className = 'card-title';
  title.textContent = '定价';
  card.appendChild(title);

  // 基础价
  const baseRow = document.createElement('div');
  baseRow.className = 'pricing-base';
  baseRow.textContent = `基础  ¥${(work.base_price / 100).toFixed(2)}/条`;
  card.appendChild(baseRow);

  // 激励档位
  const policy = work.incentive_policy;
  if (policy && policy.length) {
    const divider = document.createElement('div');
    divider.className = 'pricing-divider';
    divider.textContent = '激励档位';
    card.appendChild(divider);

    policy.forEach(item => {
      const row = document.createElement('div');
      row.className = 'pricing-tier';

      // 周期括号
      let cycle = '';
      if (item.cycle_days === 1) cycle = '（每天）';
      else if (item.cycle_days > 1) cycle = `（每${item.cycle_days}天）`;

      // 奖励类型
      if (item.bonus_type === 1) {
        row.textContent = `满 ${item.count}条${cycle}（总计）  +¥${(item.bonus / 100).toFixed(2)}`;
      } else {
        row.textContent = `满 ${item.count}条${cycle}  +¥${(item.bonus / 100).toFixed(2)}/条`;
      }
      card.appendChild(row);
    });
  }
}

// ========== 收益卡片 ==========
function renderProgressCard(progress, card) {
  if (!card) return;
  card.innerHTML = '';

  const title = document.createElement('div');
  title.className = 'card-title';
  title.textContent = '我的收益';
  card.appendChild(title);

  // 累计预估
  if (progress.total_estimate !== undefined) {
    const totalRow = document.createElement('div');
    totalRow.className = 'progress-estimate';
    totalRow.textContent = `累计预估  ¥${(progress.total_estimate / 100).toFixed(2)}`;
    card.appendChild(totalRow);

    if (progress.total_estimate_formula) {
      const totalFormula = document.createElement('div');
      totalFormula.className = 'progress-formula';
      totalFormula.textContent = progress.total_estimate_formula;
      card.appendChild(totalFormula);
    }
  }

  // 分割线
  const divider = document.createElement('div');
  divider.className = 'progress-divider';
  card.appendChild(divider);

  // 今日预估
  const todayRow = document.createElement('div');
  todayRow.className = 'progress-estimate';
  todayRow.textContent = `今日预估  ¥${(progress.today_estimate / 100).toFixed(2)}`;
  card.appendChild(todayRow);

  if (progress.today_estimate_formula) {
    const todayFormula = document.createElement('div');
    todayFormula.className = 'progress-formula';
    todayFormula.textContent = progress.today_estimate_formula;
    card.appendChild(todayFormula);
  }

  // 配额条
  if (progress.my_quota) {
    card.appendChild(createQuotaBar('今日提交上限', progress.my_quota));
  }
  if (progress.global_quota) {
    card.appendChild(createQuotaBar('今日池子额度', progress.global_quota));
  }
}

function createQuotaBar(label, quota) {
  const wrap = document.createElement('div');
  wrap.className = 'quota-bar';

  const head = document.createElement('div');
  head.className = 'quota-bar-head';
  const pct = quota.total > 0 ? Math.min(100, Math.round(quota.used / quota.total * 100)) : 0;
  const exhausted = quota.total > 0 && quota.used >= quota.total;
  head.innerHTML = `<span class="quota-bar-label">${label}</span><span class="quota-bar-num${exhausted ? ' exhausted' : ''}">${quota.used}/${quota.total}</span>`;
  wrap.appendChild(head);

  const track = document.createElement('div');
  track.className = 'quota-bar-track';
  const fill = document.createElement('div');
  fill.className = 'quota-bar-fill' + (exhausted ? ' exhausted' : '');
  fill.style.width = pct + '%';
  track.appendChild(fill);
  wrap.appendChild(track);

  return wrap;
}

// ========== 工作数据卡片 ==========
function renderTaskStatsCard(stats, card) {
  if (!card) return;
  card.innerHTML = '';

  const title = document.createElement('div');
  title.className = 'card-title';
  title.textContent = '我的工作数据';
  card.appendChild(title);

  // 累计提交
  const totalRow = document.createElement('div');
  totalRow.className = 'stats-highlight';
  totalRow.innerHTML = `累计提交  <strong>${stats.total}</strong>`;
  card.appendChild(totalRow);

  // 通过率
  const rateRow = document.createElement('div');
  rateRow.className = 'stats-highlight';
  rateRow.innerHTML = `通过率  <strong>${stats.pass_rate}%</strong>`;
  card.appendChild(rateRow);

  // 分割线
  const divider = document.createElement('div');
  divider.className = 'progress-divider';
  card.appendChild(divider);

  // 明细
  const items = [
    { label: '审核通过', value: stats.passed, cls: 'stats-passed' },
    { label: '审核驳回', value: stats.rejected, cls: 'stats-rejected' },
    { label: '待审', value: stats.pending, cls: 'stats-pending' },
    { label: '废弃', value: stats.discarded, cls: 'stats-discarded' },
  ];
  items.forEach(item => {
    const row = document.createElement('div');
    row.className = 'stats-row ' + item.cls;
    row.innerHTML = `<span class="stats-label">${item.label}</span><span class="stats-value">${item.value}</span>`;
    card.appendChild(row);
  });
}

loadWork();

// ========== 任务列表 ==========
// 任务状态 -> 文案/样式（0待提交 1用户提交 2系统提交 3通过 4驳回 5废弃；
// 1/2 对工人都显"待审核"）
const TASK_STATUS_MAP = {
  0: { text: '待提交', cls: 'st-new' },
  1: { text: '待审核', cls: 'st-submit' },
  2: { text: '待审核', cls: 'st-submit' },
  3: { text: '审核通过', cls: 'st-passed' },
  4: { text: '审核驳回', cls: 'st-rejected' },
  5: { text: '已废弃', cls: 'st-discarded' },
};

const taskList = document.getElementById('taskList');
const createTaskBtn = document.getElementById('createTaskBtn');

// 时间格式化：submitted_at 优先（Go 零值 "0001-..." 退回 created_at），MM-DD HH:mm
function fmtTaskTime(task) {
  const sub = task.submitted_at;
  const raw = (sub && !sub.startsWith('0001-')) ? sub : task.created_at;
  if (!raw) return '';
  const d = new Date(raw);
  if (isNaN(d.getTime())) return '';
  const p = n => String(n).padStart(2, '0');
  return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`;
}

// 复制到剪贴板：优先 navigator.clipboard，http 非安全上下文退回 execCommand
async function copyText(text) {
  try {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch (e) { /* 落到 fallback */ }
  try {
    const ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.select();
    const ok = document.execCommand('copy');
    document.body.removeChild(ta);
    return ok;
  } catch (e) {
    return false;
  }
}

// 格式化单元格值：对象/数组转 JSON 字符串，其他直接转字符串
function formatCellValue(v) {
  if (v === null || v === undefined) return '';
  if (typeof v === 'object') return JSON.stringify(v);
  return String(v);
}

// 渲染单张任务卡
function renderTaskCard(task) {
  const st = TASK_STATUS_MAP[task.status] || TASK_STATUS_MAP[0];
  const reject = task.reject_count || 0;

  const card = document.createElement('div');
  card.className = 'task-card';
  card.innerHTML = `
    <div class="task-card-header">
      <span class="task-id">#${task.task_id}</span>
      <span class="task-status ${st.cls}">${st.text}</span>
      <span class="task-reject ${reject > 0 ? 'has-reject' : 'no-reject'}">驳回 ${reject} 次</span>
      <span class="task-home">
        <span class="task-home-label">工作目录:</span>
        <span class="task-home-path"></span>
        <button class="task-home-copy" type="button" title="复制路径">复制</button>
      </span>
      <span class="task-time">${fmtTaskTime(task)}</span>
      <button class="btn btn-success btn-sm collect-btn">收集数据并提交</button>
      <button class="btn btn-danger btn-sm delete-btn" title="删除任务">删除</button>
    </div>
    <div class="task-data"></div>
  `;

  // 有审核理由时：hover 用原生 title 预览，点击弹窗查看完整理由
  const statusEl = card.querySelector('.task-status');
  const auditReason = (task.audit_reason || '').trim();
  if ((task.status === 3 || task.status === 4) && auditReason) {
    statusEl.classList.add('has-reason');
    statusEl.title = auditReason;   // 鼠标悬停预览理由
    statusEl.addEventListener('click', () => openReasonModal(task));
  }

  // 任务目录 chip：路径 + 复制按钮（点击复制 -> ✓ 变绿 -> 切回 📋）
  const homeEl = card.querySelector('.task-home');
  const home = task.local_path || '';
  if (home) {
    card.querySelector('.task-home-path').textContent = home;
    homeEl.title = home;                 // hover 路径区看完整路径
    const copyBtn = card.querySelector('.task-home-copy');
    copyBtn.addEventListener('click', async () => {
      const ok = await copyText(home);   // 只复制 path，不含"工作目录:"
      copyBtn.textContent = ok ? '✓' : '✗';
      copyBtn.classList.toggle('copied', ok);
      setTimeout(() => {
        copyBtn.textContent = '复制';
        copyBtn.classList.remove('copied');
      }, 1500);
    });
  } else {
    homeEl.style.display = 'none';
  }

  // 收集数据并提交
  card.querySelector('.collect-btn').addEventListener('click', async () => {
    const btn = card.querySelector('.collect-btn');
    btn.disabled = true;
    btn.innerHTML = '<span class="btn-spinner"></span>提交中...';
    try {
      const result = await Auth.fetchApi('/long_work', 'preSubmitTask', {
        work_id: workId,
        task_id: task.task_id,
      });
      showToast(result.message || '提交成功', { duration: 0, closable: true });
      await loadTasks();
    } catch (e) {
      showToast(e.message || '提交失败', { duration: 0, closable: true, type: 'error' });
    } finally {
      btn.disabled = false;
      btn.textContent = '收集数据并提交';
    }
  });

  // 删除任务：打开确认模态框
  card.querySelector('.delete-btn').addEventListener('click', () => {
    openDeleteModal(task.task_id);
  });

  const dataWrap = card.querySelector('.task-data');
  const data = task.data;
  if (!Array.isArray(data) || data.length === 0) {
    dataWrap.innerHTML = '<div class="task-data-empty">暂无数据</div>';
    return card;
  }

  // 表头 = 所有行 key 的并集（保序，按首次出现）
  const keys = [];
  data.forEach(row => {
    if (row && typeof row === 'object') {
      Object.keys(row).forEach(k => { if (!keys.includes(k)) keys.push(k); });
    }
  });

  const scroll = document.createElement('div');
  scroll.className = 'task-data-scroll';
  const table = document.createElement('table');
  table.className = 'task-data-table';

  const thead = document.createElement('thead');
  const headTr = document.createElement('tr');
  const seqTh = document.createElement('th');
  seqTh.textContent = '#';
  seqTh.className = 'task-data-seq';
  headTr.appendChild(seqTh);
  keys.forEach(k => {
    const th = document.createElement('th');
    th.textContent = k;
    headTr.appendChild(th);
  });
  thead.appendChild(headTr);
  table.appendChild(thead);

  const tbody = document.createElement('tbody');
  data.forEach((row, idx) => {
    const isObj = row && typeof row === 'object';
    const tr = document.createElement('tr');
    const seqTd = document.createElement('td');
    seqTd.textContent = idx + 1;
    seqTd.className = 'task-data-seq';
    tr.appendChild(seqTd);
    keys.forEach(k => {
      const td = document.createElement('td');
      const v = isObj ? row[k] : row;
      td.textContent = formatCellValue(v);
      tr.appendChild(td);
    });
    tbody.appendChild(tr);
  });
  table.appendChild(tbody);
  scroll.appendChild(table);
  dataWrap.appendChild(scroll);

  // 底部轻量汇总行：数据条数
  const footer = document.createElement('div');
  footer.className = 'task-data-footer';
  footer.textContent = `共 ${data.length} 条`;
  dataWrap.appendChild(footer);

  return card;
}

async function loadTasks() {
  if (!workId) return;
  taskList.innerHTML = '<div class="task-empty">加载中…</div>';
  try {
    const res = await Auth.fetchApi('/long_work', 'getWorkTasks', { work_id: workId });
    const list = (res.data && res.data.list) || [];
    taskList.innerHTML = '';
    if (list.length === 0) {
      taskList.innerHTML = '<div class="task-empty">还没有任务，点击「新建任务」开始</div>';
      return;
    }
    list.forEach(t => taskList.appendChild(renderTaskCard(t)));
  } catch (e) {
    taskList.innerHTML = `<div class="task-empty">${e.message || '加载失败'}</div>`;
  }
}

// 新建任务：建空任务卡（Status=0，无 data），成功后重载列表
createTaskBtn.addEventListener('click', async () => {
  if (createTaskBtn.disabled) return;
  createTaskBtn.disabled = true;
  try {
    await Auth.fetchApi('/long_work', 'createTask', { work_id: workId });
    showToast('已新建任务');
    await loadTasks();
  } catch (e) {
    showToast(e.message || '新建失败');
  } finally {
    createTaskBtn.disabled = false;
  }
});

// ========== 审核理由查看模态框 ==========
const reasonModal = document.getElementById('reasonModal');
const reasonModalClose = document.getElementById('reasonModalClose');
const reasonModalTitle = document.getElementById('reasonModalTitle');
const reasonModalText = document.getElementById('reasonModalText');

// 打开审核理由弹窗：标题带任务号和状态文案
function openReasonModal(task) {
  const st = TASK_STATUS_MAP[task.status] || {};
  reasonModalTitle.textContent = `#${task.task_id} ${st.text || ''}理由`;
  reasonModalText.textContent = task.audit_reason || '';
  reasonModal.classList.add('open');
}

// 关闭弹窗
function closeReasonModal() {
  reasonModal.classList.remove('open');
}

reasonModalClose.addEventListener('click', closeReasonModal);
// 点遮罩关闭
reasonModal.addEventListener('click', (e) => {
  if (e.target === reasonModal) closeReasonModal();
});

// ========== 删除任务模态框 ==========
const deleteModal = document.getElementById('deleteModal');
const deleteModalClose = document.getElementById('deleteModalClose');
const deleteCancelBtn = document.getElementById('deleteCancelBtn');
const deleteConfirmBtn = document.getElementById('deleteConfirmBtn');
const deleteLocalDir = document.getElementById('deleteLocalDir');

let deleteTaskId = 0;   // 当前待删除的任务ID

// 打开删除确认模态框
function openDeleteModal(taskId) {
  deleteTaskId = taskId;
  deleteLocalDir.checked = false;   // 复选框默认不勾
  deleteModal.classList.add('open');
}

// 关闭模态框
function closeDeleteModal() {
  deleteModal.classList.remove('open');
  deleteTaskId = 0;
}

deleteModalClose.addEventListener('click', closeDeleteModal);
deleteCancelBtn.addEventListener('click', closeDeleteModal);
// 点遮罩关闭
deleteModal.addEventListener('click', (e) => {
  if (e.target === deleteModal) closeDeleteModal();
});

// 确认删除：调用接口
deleteConfirmBtn.addEventListener('click', async () => {
  if (!deleteTaskId) return;
  deleteConfirmBtn.disabled = true;
  try {
    await Auth.fetchApi('/long_work', 'deleteTask', {
      work_id: workId,
      task_id: deleteTaskId,
      local_delete: deleteLocalDir.checked,
    });
    showToast('已删除任务');
    closeDeleteModal();
    await loadTasks();
  } catch (e) {
    showToast(e.message || '删除失败');
  } finally {
    deleteConfirmBtn.disabled = false;
  }
});

loadTasks();
