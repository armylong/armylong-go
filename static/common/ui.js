export function showLoading() {
    const el = document.getElementById('loading');
    if (el) el.classList.add('show');
}

export function hideLoading() {
    const el = document.getElementById('loading');
    if (el) el.classList.remove('show');
}

export function showToast(message, type = 'info') {
    const toast = document.getElementById('toast');
    if (!toast) {
        alert(message);
        return;
    }
    toast.textContent = message;
    toast.className = `toast ${type} show`;
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

export function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
