import { StatusCards } from '/static/long-work/_common/status-cards.js';
import { sidebar } from './sidebar.js';

// 创建状态栏实例
const statusCards = new StatusCards({
  workId: 0,
  onStatusChange: (allOk) => {
    if (allOk) sidebar.refresh('work-list');
  },
  onBanned: () => {
    showBanModal();
  },
});

export { statusCards };

// 封禁弹窗
function showBanModal() {
  const overlay = document.createElement('div');
  overlay.className = 'ban-overlay';
  overlay.innerHTML =
    '<div class="ban-card">' +
      '<div class="ban-card-icon">🚫</div>' +
      '<h2>账号已被封禁</h2>' +
      '<p>您的账号因违反平台规则已被封禁，<br>如有疑问请联系管理员。</p>' +
      '<button onclick="closeBanModal()">我知道了</button>' +
    '</div>';
  document.body.appendChild(overlay);
}
