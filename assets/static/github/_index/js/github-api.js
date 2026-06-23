import { Auth } from '/static/_common/auth.js';

const GITHUB_CONFIG_API_BASE = '/github_config';
const GITHUB_API_BASE = '/github';

// sessionStorage缓存key
const CACHE_AUTH = 'github_cache_auth';
const CACHE_REPOS = 'github_cache_repos';

// GitHub API接口配置
export const GITHUB_API_CONFIG = {
    // 用户信息
    userInfo: {
        method: 'GET',
        path: '/user',
    },
    // 用户仓库列表
    userRepos: {
        method: 'GET',
        path: '/user/repos',
    },
    // 仓库详情
    repoDetail: {
        method: 'GET',
        path: '/repos/{owner}/{repo}',
    },
    // 仓库内容（目录或文件）
    repoContent: {
        method: 'GET',
        path: '/repos/{owner}/{repo}/contents/{path}',
    },
    // 仓库README
    repoReadme: {
        method: 'GET',
        path: '/repos/{owner}/{repo}/readme',
    },
    // 仓库分支列表
    repoBranches: {
        method: 'GET',
        path: '/repos/{owner}/{repo}/branches',
    },
    // 仓库语言
    repoLanguages: {
        method: 'GET',
        path: '/repos/{owner}/{repo}/languages',
    },
    // 文件内容（获取单个文件）
    fileContent: {
        method: 'GET',
        path: '/repos/{owner}/{repo}/contents/{path}',
    },
    // 创建仓库
    createRepo: {
        method: 'POST',
        path: '/user/repos',
    },
    // 删除仓库
    deleteRepo: {
        method: 'DELETE',
        path: '/repos/{owner}/{repo}',
    },
};

// 构建API路径，替换路径参数
export function buildGithubApiPath(pathTemplate, pathParams = {}) {
    return String(pathTemplate || '').replace(/\{([^}]+)\}/g, (_, key) => {
        const value = pathParams[key];
        if (value === undefined || value === null) {
            throw new Error(`缺少路径参数: ${key}`);
        }
        return encodeURIComponent(String(value));
    });
}

// 获取GitHub API配置
export function getGithubApiConfig(apiName, pathParams = {}) {
    const config = GITHUB_API_CONFIG[apiName];
    if (!config) {
        throw new Error(`未找到GitHub接口配置: ${apiName}`);
    }
    return {
        api_name: apiName,
        method: String(config.method || 'GET').toUpperCase(),
        path: buildGithubApiPath(config.path || '', pathParams),
    };
}

// 构建GitHub代理请求参数
export function buildGithubProxyRequest(apiName, options = {}) {
    const { pathParams = {}, query, body, header } = options;
    const config = getGithubApiConfig(apiName, pathParams);
    return {
        api_path: config.path,
        http_method: config.method,
        ...(query ? { query } : {}),
        ...(body !== undefined ? { body } : {}),
        ...(header ? { header } : {}),
    };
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

// 获取GitHub配置（授权状态等）
export async function fetchGhConfig() {
    try {
        const result = await Auth.fetchApi(GITHUB_CONFIG_API_BASE, 'getConfig');
        const ghConfig = result.data || {};
        const isAuthorized = ghConfig.is_valid && ghConfig.has_token;
        setCache(CACHE_AUTH, { config: ghConfig, isAuthorized });
        return ghConfig;
    } catch (error) {
        console.error('获取GitHub配置失败:', error);
        throw error;
    }
}

// 从缓存读取GitHub配置
export function getCachedGhConfig() {
    const cached = getCache(CACHE_AUTH);
    return cached ? cached.config : null;
}

// 从缓存读取授权状态
export function getCachedAuth() {
    const cached = getCache(CACHE_AUTH);
    return cached ? cached.isAuthorized : null;
}

// GitHub代理请求
async function fetchGithubProxy(params) {
    const result = await Auth.fetchApi(GITHUB_API_BASE, 'githubProxy', params);
    // GitHub API通过HTTP状态码判断成功，2xx为成功
    if (result._httpStatus < 200 || result._httpStatus >= 300) {
        throw new Error(result.message || 'GitHub接口请求失败');
    }
    // 移除框架注入的_httpStatus，返回纯净的GitHub数据
    delete result._httpStatus;
    return result;
}

// 获取用户仓库列表
export async function fetchUserRepos(params = {}) {
    try {
        const data = await fetchGithubProxy(buildGithubProxyRequest('userRepos', {
            query: {
                sort: 'updated',
                per_page: 100,
                ...params,
            },
        }));
        const items = Array.isArray(data) ? data : [];
        setCache(CACHE_REPOS, items);
        return items;
    } catch (error) {
        console.error('获取仓库列表失败:', error);
        throw error;
    }
}

// 从缓存读取仓库列表
export function getCachedUserRepos() {
    return getCache(CACHE_REPOS) || [];
}

// 获取仓库内容（目录或文件）
export async function fetchRepoContent(owner, repo, path = '', params = {}) {
    const pathParams = { owner, repo, path: path || '' };
    return fetchGithubProxy(buildGithubProxyRequest('repoContent', {
        pathParams,
        query: params,
    }));
}

// 获取仓库详情
export async function fetchRepoDetail(owner, repo) {
    return fetchGithubProxy(buildGithubProxyRequest('repoDetail', {
        pathParams: { owner, repo },
    }));
}

// 获取仓库语言统计
export async function fetchRepoLanguages(owner, repo) {
    return fetchGithubProxy(buildGithubProxyRequest('repoLanguages', {
        pathParams: { owner, repo },
    }));
}

// 创建仓库
export async function createRepo(name, description = '', isPrivate = true) {
    return fetchGithubProxy(buildGithubProxyRequest('createRepo', {
        body: {
            name,
            description,
            private: isPrivate,
            auto_init: true,
        },
    }));
}

// 删除仓库
export async function deleteRepo(owner, repo) {
    return fetchGithubProxy(buildGithubProxyRequest('deleteRepo', {
        pathParams: { owner, repo },
    }));
}

// 清空所有缓存
export function clearGithubCache() {
    sessionStorage.removeItem(CACHE_AUTH);
    sessionStorage.removeItem(CACHE_REPOS);
}
