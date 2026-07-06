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
  } catch (e) {
    showToast(e.message || '加载失败');
  }
}

loadWork();
