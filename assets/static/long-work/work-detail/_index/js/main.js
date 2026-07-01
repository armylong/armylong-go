import '/static/long-work/_index/js/sidebar.js';

document.addEventListener('DOMContentLoaded', () => {
  const params = new URLSearchParams(window.location.search);
  const workId = params.get('work_id');
  if (workId) {
    document.getElementById('work-id').textContent = workId;
  }
});