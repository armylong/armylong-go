let currentUser = null;
let isCertifiedDriver = false;

function showLoading() {
    const loading = document.getElementById('loading');
    if (loading) {
        loading.classList.add('show');
    }
}

function hideLoading() {
    const loading = document.getElementById('loading');
    if (loading) {
        loading.classList.remove('show');
    }
}

function showToast(message, type = 'info') {
    const toast = document.getElementById('toast');
    if (!toast) {
        alert(message);
        return;
    }
    
    toast.textContent = message;
    toast.className = 'toast ' + type + ' show';
    
    setTimeout(() => {
        toast.classList.remove('show');
    }, 3000);
}

function getReviewStatusConfig(status) {
    const configs = {
        1: { text: '审核中', class: 'status-pending' },
        2: { text: '审核通过', class: 'status-approved' },
        3: { text: '审核拒绝', class: 'status-rejected' }
    };
    return configs[status] || { text: '未知', class: '' };
}

function getUrlParam(name) {
    const urlParams = new URLSearchParams(window.location.search);
    return urlParams.get(name);
}
