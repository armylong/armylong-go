const PERMISSION = {
    SUPER_ADMIN: 1,
    ADMIN: 2,
    NORMAL: 0
};

const Auth = {
    getToken() {
        return localStorage.getItem('auth_token');
    },

    setToken(token) {
        if (token) {
            localStorage.setItem('auth_token', token);
        } else {
            localStorage.removeItem('auth_token');
        }
    },

    clearToken() {
        localStorage.removeItem('auth_token');
    },

    isAuthenticated() {
        return !!this.getToken();
    },

    decodeToken() {
        const token = this.getToken();
        if (!token) return null;
        try {
            const parts = token.split('.');
            if (parts.length !== 3) return null;
            const payload = parts[1];
            const base64 = payload.replace(/-/g, '+').replace(/_/g, '/');
            const jsonStr = decodeURIComponent(atob(base64).split('').map(function(c) {
                return '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2);
            }).join(''));
            return JSON.parse(jsonStr);
        } catch (e) {
            return null;
        }
    },

    getUserPermission() {
        const decoded = this.decodeToken();
        if (!decoded) return PERMISSION.NORMAL;
        return decoded.user_permission !== undefined ? decoded.user_permission : PERMISSION.NORMAL;
    },

    isSuperAdmin() {
        return this.getUserPermission() === PERMISSION.SUPER_ADMIN;
    },

    isAdmin() {
        const p = this.getUserPermission();
        return p === PERMISSION.ADMIN || p === PERMISSION.SUPER_ADMIN;
    },

    requirePermission(requiredPermission) {
        const userPermission = this.getUserPermission();
        let hasPermission = false;

        if (requiredPermission === PERMISSION.SUPER_ADMIN) {
            hasPermission = userPermission === PERMISSION.SUPER_ADMIN;
        } else if (requiredPermission === PERMISSION.ADMIN) {
            hasPermission = userPermission === PERMISSION.ADMIN || userPermission === PERMISSION.SUPER_ADMIN;
        } else {
            hasPermission = true;
        }

        if (!hasPermission) {
            const msg = requiredPermission === PERMISSION.SUPER_ADMIN ? '仅超级管理员可访问' : '仅管理员可访问';
            if (typeof alert !== 'undefined') {
                alert(msg);
            }
            if (window.history.length > 1) {
                window.history.back();
            } else {
                window.location.href = '/';
            }
            return false;
        }
        return true;
    },

    fetchWithAuth(url, options = {}) {
        const headers = options.headers || {};
        const token = this.getToken();
        if (token) {
            headers['Authorization'] = token;
        }
        return fetch(url, { ...options, headers, credentials: 'include' });
    },

    async fetchApi(baseUrl, action, params = {}, options = {}) {
        const url = `${baseUrl}/${action}`;
        const fetchOptions = {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            body: JSON.stringify(params),
            ...options
        };

        const response = await this.fetchWithAuth(url, fetchOptions);
        const result = await response.json();

        if (result.code === -401) {
            this.clearToken();
            window.location.href = '/';
            throw new Error(result.message || '请先登录');
        }

        if (result.code === -403) {
            alert(result.message || '无访问权限');
            if (window.history.length > 1) {
                window.history.back();
            } else {
                window.location.href = '/';
            }
            throw new Error(result.message || '无访问权限');
        }

        if (result.code < 0) {
            throw new Error(result.message || '请求失败');
        }

        return result;
    },

    async getUserInfo() {
        if (!this.getToken()) {
            return null;
        }
        try {
            const result = await this.fetchApi('/index', 'desktopOs', {});
            return result.data.user;
        } catch (e) {
            return null;
        }
    }
};
