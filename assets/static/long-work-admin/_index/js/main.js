import { sidebar } from './sidebar.js';
import { Auth } from '/static/_common/auth.js';

const API_BASE = '/long_work/admin';

async function fetchApi(action, params = {}) {
  const res = await Auth.fetchApi(API_BASE, action, params);
  return res.data || res;
}

// 加载欢迎页统计
async function loadStats() {
  const statEls = document.querySelectorAll('.welcome-stat-num');
  if (!statEls.length) return;
  try {
    const [userRes, workRes] = await Promise.all([
      fetchApi('userList', { page: 1, limit: 1 }),
      fetchApi('workList', { page: 1, limit: 100 }),
    ]);
    statEls[0].textContent = userRes.total || 0;
    statEls[1].textContent = workRes.total || 0;
    const running = (workRes.list || []).filter(w => w.status === 1).length;
    statEls[2].textContent = running;
    if (userRes.total > 0) {
      const all = await fetchApi('userList', { page: 1, limit: userRes.total });
      statEls[3].textContent = (all.list || []).filter(u => u.status === 2).length;
    }
  } catch (e) {
    console.error('加载统计失败:', e);
  }
}

document.addEventListener('DOMContentLoaded', loadStats);
