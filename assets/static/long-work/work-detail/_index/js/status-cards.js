import { StatusCards } from '/static/long-work/_common/status-cards.js';

// 从 URL 获取 workId
const params = new URLSearchParams(window.location.search);
const workId = parseInt(params.get('work_id')) || 0;

const statusCards = new StatusCards({
  mountTo: document.getElementById('statusBarContainer'),
  workId,
  onStatusChange: (ok) => {
    // 后续：控制任务区按钮显隐等
    console.log(ok ? '✅ 已就绪' : '❌ 授权不完整');
  },
});

export { statusCards };
