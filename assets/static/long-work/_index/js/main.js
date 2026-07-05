import { showToast } from '/static/_common/ui.js';
import './status-cards.js';

document.addEventListener('DOMContentLoaded', () => {
  // 欢迎页欢迎内容，暂无额外逻辑
});

// 封禁弹窗（由 status-cards.js 的 onBanned 回调触发）
window.closeBanModal = function() {
  window.close();
  setTimeout(() => { window.location.href = '/'; }, 300);
};
