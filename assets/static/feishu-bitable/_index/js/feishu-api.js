import { Auth } from '/static/_common/auth.js';

const FEISHU_CONFIG_API_BASE = '/feishu_config';
const FEISHU_BITABLE_CONFIG_API_BASE = '/feishu_bitable_config';
const FEISHU_BITABLE_API_BASE = '/remote_table';

// sessionStorage缓存key
const CACHE_AUTH = 'feishu_cache_auth';
const CACHE_LIST = 'feishu_cache_bitable_list';
const CACHE_TABLES = 'feishu_cache_tables';
const CACHE_BITABLE_META = 'feishu_cache_bitable_meta';

// 飞书接口
export const FEISHU_AUTH_BASE_SCOPES = ['bitable:app', 'offline_access'];

export const FEISHU_API_CONFIG = {
    bitableAppMeta: {  // 获取多维表格元数据 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app/get
        method: 'GET',
        path: '/open-apis/bitable/v1/apps/{app_token}',
        scopes: ['bitable:app'],
    },
    bitableTableList: {  // 列出数据表 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table/list
        method: 'GET',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables',
        scopes: ['bitable:app'],
    },
    bitableFieldList: {  // 列出字段 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table-field/list
        method: 'GET',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/fields',
        scopes: ['bitable:app'],
    },
    bitableRecordBatchGet: {  // 批量获取记录 https://open.feishu.cn/document/docs/bitable-v1/app-table-record/batch_get
        method: 'POST',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/records/batch_get',
        scopes: ['bitable:app', 'contact:user.base:readonly'],
    },
    bitableRecordSearch: {  // 查询记录 https://open.feishu.cn/document/docs/bitable-v1/app-table-record/search
        method: 'POST',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/records/search',
        scopes: ['bitable:app', 'contact:user.base:readonly', 'contact:user.employee_id:readonly'],
    },
    bitableRecordCreate: {  // 新增记录 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table-record/create
        method: 'POST',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/records',
        scopes: ['bitable:app', 'contact:user.base:readonly', 'contact:user.employee_id:readonly'],
    },
    bitableRecordUpdate: {  // 更新记录 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table-record/update
        method: 'PUT',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/records/{record_id}',
        scopes: ['bitable:app', 'contact:user.base:readonly', 'contact:user.employee_id:readonly'],
    },
    bitableRecordDelete: {  // 删除记录 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table-record/delete
        method: 'DELETE',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/records/{record_id}',
        scopes: ['bitable:app'],
    },
    bitableRecordBatchDelete: {  // 批量删除记录 https://open.feishu.cn/document/server-docs/docs/bitable-v1/app-table-record/batch_delete
        method: 'POST',
        path: '/open-apis/bitable/v1/apps/{app_token}/tables/{table_id}/records/batch_delete',
        scopes: ['bitable:app'],
    },
    driveMediaUploadPrepare: {  // 分片上传预上传 https://open.feishu.cn/document/server-docs/docs/drive-v1/media/multipart-upload-media/upload_prepare
        method: 'POST',
        path: '/open-apis/drive/v1/medias/upload_prepare',
        scopes: ['bitable:app'],
    },
    contactUserSearch: {  // 搜索用户 https://open.feishu.cn/document/server-docs/contact-v3/user/search-users
        method: 'GET',
        path: '/open-apis/search/v1/user',
        scopes: ['contact:user:search', 'contact:user.employee_id:readonly'],
    },
};

export function buildFeishuApiPath(pathTemplate, pathParams = {}) {
    return String(pathTemplate || '').replace(/\{([^}]+)\}/g, (_, key) => {
        const value = pathParams[key];
        if (value === undefined || value === null || value === '') {
            throw new Error(`缺少路径参数: ${key}`);
        }
        return encodeURIComponent(String(value));
    });
}

export function getFeishuApiConfig(apiName, pathParams = {}) {
    const config = FEISHU_API_CONFIG[apiName];
    if (!config) {
        throw new Error(`未找到飞书接口配置: ${apiName}`);
    }
    return {
        api_name: apiName,
        method: String(config.method || 'GET').toUpperCase(),
        path: buildFeishuApiPath(config.path || '', pathParams),
        scopes: Array.isArray(config.scopes) ? [...config.scopes] : [],
    };
}

export function buildFeishuProxyRequest(apiName, options = {}) {
    const { pathParams = {}, query, body, header } = options;
    const config = getFeishuApiConfig(apiName, pathParams);
    return {
        api_path: config.path,
        http_method: config.method,
        ...(query ? { query } : {}),
        ...(body !== undefined ? { body } : {}),
        ...(header ? { header } : {}),
    };
}

export function getFeishuAuthScopes() {
    const scopeSet = new Set();
    FEISHU_AUTH_BASE_SCOPES.forEach(scope => {
        const trimmedScope = String(scope || '').trim();
        if (trimmedScope) {
            scopeSet.add(trimmedScope);
        }
    });
    Object.values(FEISHU_API_CONFIG).forEach(config => {
        const scopes = Array.isArray(config?.scopes) ? config.scopes : [];
        scopes.forEach(scope => {
            const trimmedScope = String(scope || '').trim();
            if (trimmedScope) {
                scopeSet.add(trimmedScope);
            }
        });
    });
    return Array.from(scopeSet);
}

export function getFeishuAuthScopeString() {
    return getFeishuAuthScopes().join(' ');
}

// 缓存读写
function getCache(key) {
    try {
        const raw = sessionStorage.getItem(key);
        return raw ? JSON.parse(raw) : null;
    } catch {
        return null;
    }
}

function setCache(key, data) {
    try {
        sessionStorage.setItem(key, JSON.stringify(data));
    } catch {}
}

// 获取飞书配置（授权状态等）
// 每次调用都请求接口并更新缓存
export async function fetchFsConfig() {
    try {
        const result = await Auth.fetchApi(FEISHU_CONFIG_API_BASE, 'getConfig');
        const fsConfig = result.data || {};
        const isAuthorized = fsConfig.is_valid && fsConfig.has_token;
        setCache(CACHE_AUTH, { config: fsConfig, isAuthorized });
        return fsConfig;
    } catch (error) {
        console.error('获取飞书配置失败:', error);
        throw error;
    }
}

// 从缓存读取飞书配置（不请求接口）
export function getCachedFsConfig() {
    const cached = getCache(CACHE_AUTH);
    return cached ? cached.config : null;
}

// 从缓存读取授权状态（不请求接口）
export function getCachedAuth() {
    const cached = getCache(CACHE_AUTH);
    return cached ? cached.isAuthorized : null;
}

// 获取表格配置列表
// 每次调用都请求接口并更新缓存
export async function fetchBitableList(params) {
    try {
        const result = await Auth.fetchApi(FEISHU_BITABLE_CONFIG_API_BASE, 'list', {
            page: 1,
            page_size: 100,
            status: 1,
            ...params,
        });
        const list = result.data && Array.isArray(result.data.list) ? result.data.list : [];
        setCache(CACHE_LIST, list);
        return list;
    } catch (error) {
        console.error('获取表格列表失败:', error);
        throw error;
    }
}

// 从缓存读取表格列表（不请求接口）
export function getCachedBitableList() {
    return getCache(CACHE_LIST) || [];
}

async function fetchFeishuProxy(params) {
    const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'tableProxy', params);
    if (result.code !== 0) {
        throw new Error((result.error && result.error.message) || result.msg || '飞书接口请求失败');
    }
    return result.data || {};
}

function normalizeBitableMetadata(data) {
    return data && typeof data.app === 'object' ? data.app : (data || {});
}

function updateBitableMetadataCache(appToken, meta) {
    const token = String(appToken || '').trim();
    if (!token) {
        return meta || {};
    }
    const allMeta = getCache(CACHE_BITABLE_META) || {};
    delete allMeta[token];
    allMeta[token] = meta || {};
    setCache(CACHE_BITABLE_META, allMeta);
    return allMeta[token];
}

export function getCachedBitableMetadata(appToken) {
    const token = String(appToken || '').trim();
    if (!token) {
        return null;
    }
    const allMeta = getCache(CACHE_BITABLE_META) || {};
    return allMeta[token] || null;
}

export async function fetchBitableMetadata(appToken) {
    const token = String(appToken || '').trim();
    if (!token) {
        throw new Error('App Token不能为空');
    }

    const data = await fetchFeishuProxy(buildFeishuProxyRequest('bitableAppMeta', {
        pathParams: { app_token: token },
    }));
    const meta = normalizeBitableMetadata(data);
    return updateBitableMetadataCache(token, meta);
}

// 获取远程数据表列表（listTables）
// 每次调用都请求接口并更新缓存
export async function fetchRemoteTables(appToken) {
    try {
        const data = await fetchFeishuProxy(buildFeishuProxyRequest('bitableTableList', {
            pathParams: { app_token: appToken },
            query: { page_size: 100 },
        }));
        const items = Array.isArray(data.items) ? data.items : [];
        const allTables = getCache(CACHE_TABLES) || {};
        allTables[appToken] = items;
        setCache(CACHE_TABLES, allTables);
        return items;
    } catch (error) {
        console.error('获取数据表列表失败:', error);
        throw error;
    }
}

// 从缓存读取远程数据表列表（不请求接口）
export function getCachedRemoteTables(appToken) {
    const allTables = getCache(CACHE_TABLES) || {};
    return allTables[appToken] || null;
}

// 清空所有缓存
export function clearFeishuCache() {
    sessionStorage.removeItem(CACHE_AUTH);
    sessionStorage.removeItem(CACHE_LIST);
    sessionStorage.removeItem(CACHE_TABLES);
    sessionStorage.removeItem(CACHE_BITABLE_META);
}
