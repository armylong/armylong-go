import { sidebar } from './sidebar.js';

const API_BASE = '/long_work/admin';

async function fetchApi(action, params = {}) {
  const token = localStorage.getItem('auth_token');
  const resp = await fetch(`${API_BASE}/${action}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'Authorization': token || '' },
    body: JSON.stringify(params),
  });
  const data = await resp.json();
  if (data.code !== 0) throw new Error(data.message || '请求失败');
  return data.data;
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
    const banned = (userRes.list || []).filter(u => u.status === 2).length;
    // 需要查所有用户才能统计封禁数，简化处理
    if (userRes.total > 0) {
      const all = await fetchApi('userList', { page: 1, limit: userRes.total });
      statEls[3].textContent = (all.list || []).filter(u => u.status === 2).length;
    }
  } catch (e) {
    console.error('加载统计失败:', e);
  }
}

document.addEventListener('DOMContentLoaded', loadStats);
