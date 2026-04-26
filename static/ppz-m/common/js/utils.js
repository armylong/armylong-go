const USER_API_BASE = '/user';
const AUTH_API_BASE = '/auth';
const PPZ_API_BASE = '/ppz';

let currentUser = null;
let isCertifiedDriver = false;

const Auth = {
    TOKEN_KEY: 'auth_token',

    getToken() {
        return localStorage.getItem(this.TOKEN_KEY);
    },

    setToken(token) {
        localStorage.setItem(this.TOKEN_KEY, token);
    },

    clearToken() {
        localStorage.removeItem(this.TOKEN_KEY);
    },

    isAuthenticated() {
        const token = this.getToken();
        return token !== null && token !== undefined && token !== '';
    }
};

async function fetchApi(base, action, data) {
    const url = `${base}/${action}`;
    
    const headers = {
        'Content-Type': 'application/json',
    };

    const token = Auth.getToken();
    if (token) {
        headers['Authorization'] = token;
    }

    const response = await fetch(url, {
        method: 'POST',
        headers: headers,
        body: JSON.stringify(data),
        credentials: 'include'
    });

    if (!response.ok) {
        if (response.status === 401) {
            Auth.clearToken();
            throw new Error('请先登录');
        }
        throw new Error('请求失败: ' + response.status);
    }

    const result = await response.json();
    
    if (result.errorCode !== 0) {
        throw new Error(result.errorMsg || '请求失败');
    }

    return result.responseData;
}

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
