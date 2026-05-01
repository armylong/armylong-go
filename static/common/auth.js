export const PERMISSION = {
    NORMAL: 0,
    ADMIN: 1,
    SUPER_ADMIN: 2
};

export const PERMISSION_LABELS = {
    [PERMISSION.NORMAL]: '所有人可见',
    [PERMISSION.ADMIN]: '仅管理员可见',
    [PERMISSION.SUPER_ADMIN]: '仅超级管理员可见'
};

export const PERMISSION_NAMES = {
    [PERMISSION.NORMAL]: '普通用户',
    [PERMISSION.ADMIN]: '管理员',
    [PERMISSION.SUPER_ADMIN]: '超级管理员'
};

export const PERMISSION_ACCESS_MSG = {
    [PERMISSION.ADMIN]: '仅管理员可访问',
    [PERMISSION.SUPER_ADMIN]: '仅超级管理员可访问'
};

export const RESPONSE_CODE = {
    UNAUTHORIZED: -401,
    FORBIDDEN: -403
};

export const Auth = {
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
        return this.getUserPermission() >= PERMISSION.SUPER_ADMIN;
    },

    isAdmin() {
        return this.getUserPermission() >= PERMISSION.ADMIN;
    },

    requirePermission(requiredPermission) {
        const userPermission = this.getUserPermission();
        if (userPermission < requiredPermission) {
            const msg = PERMISSION_ACCESS_MSG[requiredPermission] || '权限不足';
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

        if (result.code === RESPONSE_CODE.UNAUTHORIZED) {
            this.clearToken();
            window.location.href = '/';
            throw new Error(result.message || '请先登录');
        }

        if (result.code === RESPONSE_CODE.FORBIDDEN) {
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

    async fetchInit() {
        const cached = localStorage.getItem('init_data');
        if (cached) {
            try {
                return JSON.parse(cached);
            } catch (e) {
                localStorage.removeItem('init_data');
            }
        }

        if (!this.getToken()) {
            return null;
        }

        try {
            const result = await this.fetchApi('/init', 'init', {});
            const data = result.data;
            if (data) {
                localStorage.setItem('init_data', JSON.stringify(data));
            }
            return data;
        } catch (e) {
            return null;
        }
    },

    clearInit() {
        localStorage.removeItem('init_data');
    },

    async refreshInit() {
        this.clearInit();
        return this.fetchInit();
    },

    getUser() {
        const cached = localStorage.getItem('init_data');
        if (!cached) return null;
        try {
            const data = JSON.parse(cached);
            return data.user || null;
        } catch (e) {
            return null;
        }
    },

    getPpzUser() {
        const cached = localStorage.getItem('init_data');
        if (!cached) return null;
        try {
            const data = JSON.parse(cached);
            return data.ppz_user || null;
        } catch (e) {
            return null;
        }
    },

    isDriver() {
        const ppzUser = this.getPpzUser();
        return ppzUser ? (ppzUser.car_count || 0) > 0 : false;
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
