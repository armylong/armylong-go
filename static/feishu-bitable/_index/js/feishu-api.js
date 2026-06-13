import { Auth } from '/static/_common/auth.js';

const FEISHU_CONFIG_API_BASE = '/feishu_config';
const FEISHU_BITABLE_CONFIG_API_BASE = '/feishu_bitable_config';
const FEISHU_BITABLE_API_BASE = '/feishu';

// sessionStorage缓存key
const CACHE_AUTH = 'feishu_cache_auth';
const CACHE_LIST = 'feishu_cache_bitable_list';
const CACHE_TABLES = 'feishu_cache_tables';
const CACHE_BITABLE_META = 'feishu_cache_bitable_meta';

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
    const result = await Auth.fetchApi(FEISHU_BITABLE_API_BASE, 'feishuProxy', params);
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

    const data = await fetchFeishuProxy({
        api_path: `/open-apis/bitable/v1/apps/${encodeURIComponent(token)}`,
        http_method: 'GET',
    });
    const meta = normalizeBitableMetadata(data);
    return updateBitableMetadataCache(token, meta);
}

// 获取远程数据表列表（listTables）
// 每次调用都请求接口并更新缓存
export async function fetchRemoteTables(appToken) {
    try {
        const data = await fetchFeishuProxy({
            api_path: `/open-apis/bitable/v1/apps/${appToken}/tables`,
            http_method: 'GET',
            query: { page_size: 100 },
        });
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
