import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar, refreshSidebar } from '/static/github/_index/js/sidebar.js';
import { fetchRepoDetail, fetchRepoContent, fetchRepoLanguages, getCachedAuth, fetchGhConfig, deleteRepo } from '/static/github/_index/js/github-api.js';

// 代码树展开状态缓存
const expandedDirs = new Set();
// 当前文件内容
let currentFile = null;
let currentRepo = null;
let currentLanguages = null;

document.addEventListener('DOMContentLoaded', () => {
    if (!Auth.isAuthenticated()) {
        requireLogin(function() { location.reload(); }, { closable: false });
        return;
    }
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }
    loadRepoDetail();
});

async function loadRepoDetail() {
    const params = new URLSearchParams(window.location.search);
    const fullName = params.get('full_name');

    if (!fullName) {
        document.getElementById('repoDetailContent').innerHTML = '<div class="repo-error">缺少仓库参数</div>';
        return;
    }

    // 检查授权
    let isAuthorized = getCachedAuth();
    if (isAuthorized === null) {
        try {
            await fetchGhConfig();
            isAuthorized = getCachedAuth();
        } catch (error) {
            console.error('获取GitHub配置失败:', error);
        }
    }

    if (!isAuthorized) {
        window.location.href = '/static/github/';
        return;
    }

    // 先渲染侧边栏，跟飞书一样侧边栏不阻塞
    await renderSidebar();

    const [owner, repo] = fullName.split('/');
    if (!owner || !repo) {
        document.getElementById('repoDetailContent').innerHTML = '<div class="repo-error">仓库参数格式错误</div>';
        return;
    }

    // 主内容区显示加载骨架
    showContentLoading();

    try {
        // 并行获取仓库详情、根目录内容、语言统计
        const [repoData, rootContent, languages] = await Promise.all([
            fetchRepoDetail(owner, repo).catch(e => { console.error('获取仓库详情失败:', e); return null; }),
            fetchRepoContent(owner, repo, '').catch(e => { console.error('获取根目录失败:', e); return []; }),
            fetchRepoLanguages(owner, repo).catch(e => { console.error('获取语言统计失败:', e); return {}; }),
        ]);

        currentRepo = repoData;
        currentLanguages = languages;

        renderRepoPage(repoData, Array.isArray(rootContent) ? rootContent : [], languages);
    } catch (error) {
        console.error('加载仓库详情失败:', error);
        document.getElementById('repoDetailContent').innerHTML = `<div class="repo-error">加载失败: ${escapeHtml(error.message)}</div>`;
    }
}

// 主内容区加载骨架，跟飞书一样不遮盖侧边栏
function showContentLoading() {
    document.getElementById('repoDetailContent').innerHTML = `
        <div class="repo-loading-skeleton">
            <div class="skeleton-line"></div>
            <div class="skeleton-line short"></div>
            <div class="skeleton-line"></div>
            <div class="skeleton-line short"></div>
        </div>
    `;
}

function renderRepoPage(repo, rootContent, languages) {
    const container = document.getElementById('repoDetailContent');

    // 仓库基本信息
    const langBadges = Object.entries(languages || {}).slice(0, 5).map(([lang, bytes]) => {
        const totalBytes = Object.values(languages).reduce((a, b) => a + b, 0);
        const percent = totalBytes > 0 ? Math.round(bytes / totalBytes * 100) : 0;
        return `<span class="lang-badge" data-lang="${escapeHtml(lang)}">${escapeHtml(lang)} ${percent}%</span>`;
    }).join('');

    container.innerHTML = `
        <div class="repo-header">
            <div class="repo-header-main">
                <h1 class="repo-title">
                    <a href="${escapeHtml(repo.html_url || '#')}" target="_blank" class="repo-link">${escapeHtml(repo.full_name || '')}</a>
                </h1>
                <p class="repo-desc">${escapeHtml(repo.description || '暂无描述')}</p>
                <div class="repo-meta">
                    ${repo.private ? '<span class="meta-tag meta-private">私有</span>' : '<span class="meta-tag meta-public">公开</span>'}
                    ${repo.language ? `<span class="meta-tag meta-lang">${escapeHtml(repo.language)}</span>` : ''}
                    ${repo.default_branch ? `<span class="meta-item">默认分支: <strong>${escapeHtml(repo.default_branch)}</strong></span>` : ''}
                    ${repo.created_at ? `<span class="meta-item">创建于: ${formatDate(repo.created_at)}</span>` : ''}
                    ${repo.updated_at ? `<span class="meta-item">更新于: ${formatDate(repo.updated_at)}</span>` : ''}
                </div>
                <div class="repo-clone">
                    <div class="clone-item">
                        <span class="clone-label">HTTPS</span>
                        <code class="clone-url">${escapeHtml(repo.clone_url || '')}</code>
                        <button class="btn-copy-clone" onclick="copyCloneUrl(this, '${escapeHtml(repo.clone_url || '')}')">复制</button>
                    </div>
                    <div class="clone-item">
                        <span class="clone-label">SSH</span>
                        <code class="clone-url">${escapeHtml(repo.ssh_url || '')}</code>
                        <button class="btn-copy-clone" onclick="copyCloneUrl(this, '${escapeHtml(repo.ssh_url || '')}')">复制</button>
                    </div>
                </div>
            </div>
            <div class="repo-header-stats">
                <span class="repo-stat">⭐ ${repo.stargazers_count || 0}</span>
                <span class="repo-stat">🍴 ${repo.forks_count || 0}</span>
                <span class="repo-stat">👁 ${repo.watchers_count || 0}</span>
                <span class="repo-stat">📋 ${repo.open_issues_count || 0}</span>
                <button class="btn-delete-repo" onclick="showDeleteRepoModal()">🗑 删除仓库</button>
            </div>
        </div>
        <div class="repo-languages">${langBadges}</div>
        <div class="repo-body">
            <div class="code-tree" id="codeTree">
                ${renderTreeItems(rootContent, '')}
            </div>
            <div class="code-editor" id="codeEditor">
                <div class="editor-placeholder">点击左侧文件查看代码</div>
            </div>
        </div>
    `;
}

// 渲染代码树条目
function renderTreeItems(items, parentPath) {
    if (!items || items.length === 0) {
        return '<div class="tree-empty">空目录</div>';
    }

    // 排序：目录在前，文件在后，按名称排序
    const sorted = [...items].sort((a, b) => {
        if (a.type === 'dir' && b.type !== 'dir') return -1;
        if (a.type !== 'dir' && b.type === 'dir') return 1;
        return (a.name || '').localeCompare(b.name || '');
    });

    return sorted.map(item => {
        const icon = item.type === 'dir' ? '📁' : getFileIcon(item.name);
        const itemPath = parentPath ? `${parentPath}/${item.name}` : item.name;

        if (item.type === 'dir') {
            const isExpanded = expandedDirs.has(itemPath);
            return `
                <div class="tree-item tree-dir" data-path="${escapeHtml(itemPath)}">
                    <div class="tree-item-row" onclick="window._githubRepo.toggleDir('${escapeHtml(itemPath)}', '${escapeHtml(currentRepo.full_name)}')">
                        <span class="tree-arrow">${isExpanded ? '▼' : '▶'}</span>
                        <span class="tree-icon">${icon}</span>
                        <span class="tree-name">${escapeHtml(item.name)}</span>
                    </div>
                    <div class="tree-children ${isExpanded ? 'expanded' : ''}" id="tree-children-${escapeHtml(itemPath)}">
                        ${isExpanded ? '<div class="tree-loading">加载中...</div>' : ''}
                    </div>
                </div>
            `;
        }

        return `
            <div class="tree-item tree-file" data-path="${escapeHtml(itemPath)}">
                <div class="tree-item-row" onclick="window._githubRepo.clickFile('${escapeHtml(itemPath)}', '${escapeHtml(currentRepo.full_name)}')">
                    <span class="tree-arrow-space"></span>
                    <span class="tree-icon">${icon}</span>
                    <span class="tree-name">${escapeHtml(item.name)}</span>
                </div>
            </div>
        `;
    }).join('');
}

// 展开/收起目录
async function toggleDir(dirPath, fullName) {
    const [owner, repo] = fullName.split('/');
    const childrenEl = document.getElementById(`tree-children-${dirPath}`);
    const arrowEl = childrenEl ? childrenEl.previousElementSibling?.querySelector('.tree-arrow') : null;

    if (!childrenEl) return;

    if (expandedDirs.has(dirPath)) {
        // 收起
        expandedDirs.delete(dirPath);
        childrenEl.classList.remove('expanded');
        if (arrowEl) arrowEl.textContent = '▶';
        return;
    }

    // 展开
    expandedDirs.add(dirPath);
    childrenEl.classList.add('expanded');
    if (arrowEl) arrowEl.textContent = '▼';

    // 加载子目录内容
    childrenEl.innerHTML = '<div class="tree-loading">加载中...</div>';
    try {
        const content = await fetchRepoContent(owner, repo, dirPath);
        if (Array.isArray(content)) {
            childrenEl.innerHTML = renderTreeItems(content, dirPath);
        } else {
            childrenEl.innerHTML = '<div class="tree-empty">无法加载</div>';
        }
    } catch (error) {
        console.error('加载目录失败:', error);
        childrenEl.innerHTML = '<div class="tree-error">加载失败</div>';
    }
}

// 点击文件
async function clickFile(filePath, fullName) {
    const [owner, repo] = fullName.split('/');
    const editor = document.getElementById('codeEditor');

    // 高亮当前选中文件
    document.querySelectorAll('.tree-file .tree-item-row').forEach(el => el.classList.remove('active'));
    const fileEl = document.querySelector(`.tree-file[data-path="${filePath}"] .tree-item-row`);
    if (fileEl) fileEl.classList.add('active');

    editor.innerHTML = '<div class="editor-loading">加载中...</div>';

    try {
        const data = await fetchRepoContent(owner, repo, filePath);

        if (data.type === 'file' && data.content) {
            // base64解码，正确处理UTF-8编码
            const binaryStr = atob(data.content.replace(/\n/g, ''));
            const bytes = new Uint8Array(binaryStr.length);
            for (let i = 0; i < binaryStr.length; i++) {
                bytes[i] = binaryStr.charCodeAt(i);
            }
            const content = new TextDecoder('utf-8').decode(bytes);
            const sizeKB = ((data.size || 0) / 1024).toFixed(1);
            const lang = getLanguageByExtension(data.name);

            currentFile = { name: data.name, path: data.path, content, language: lang };

            editor.innerHTML = `
                <div class="editor-header">
                    <span class="editor-filename">${escapeHtml(data.name)}</span>
                    <span class="editor-meta">${escapeHtml(filePath)} · ${sizeKB} KB</span>
                </div>
                <div class="editor-body">
                    <pre class="editor-code"><code>${escapeHtml(content)}</code></pre>
                </div>
            `;
        } else if (data.type === 'file' && data.size > 1000000) {
            editor.innerHTML = `
                <div class="editor-header">
                    <span class="editor-filename">${escapeHtml(data.name || filePath)}</span>
                </div>
                <div class="editor-body">
                    <div class="editor-placeholder">文件过大，无法预览（超过1MB）</div>
                </div>
            `;
        } else {
            editor.innerHTML = `
                <div class="editor-header">
                    <span class="editor-filename">${escapeHtml(filePath)}</span>
                </div>
                <div class="editor-body">
                    <div class="editor-placeholder">无法预览此文件</div>
                </div>
            `;
        }
    } catch (error) {
        console.error('加载文件失败:', error);
        editor.innerHTML = `<div class="editor-placeholder">加载失败: ${escapeHtml(error.message)}</div>`;
    }
}

// 根据文件扩展名获取图标
function getFileIcon(name) {
    if (!name) return '📄';
    const ext = name.split('.').pop().toLowerCase();
    const iconMap = {
        js: '🟨', ts: '🔷', jsx: '⚛️', tsx: '⚛️',
        py: '🐍', go: '🔵', rs: '🦀', java: '☕',
        html: '🌐', css: '🎨', scss: '🎨', less: '🎨',
        json: '📋', yaml: '📋', yml: '📋', toml: '📋',
        md: '📝', txt: '📝', sql: '🗃️',
        sh: '🖥️', bash: '🖥️', zsh: '🖥️',
        dockerfile: '🐳',
        gitignore: '🙈',
        lock: '🔒',
        png: '🖼️', jpg: '🖼️', jpeg: '🖼️', gif: '🖼️', svg: '🖼️', ico: '🖼️',
        zip: '📦', tar: '📦', gz: '📦',
    };
    return iconMap[ext] || '📄';
}

// 根据文件扩展名获取语言
function getLanguageByExtension(name) {
    if (!name) return 'text';
    const ext = name.split('.').pop().toLowerCase();
    const langMap = {
        js: 'javascript', ts: 'typescript', jsx: 'javascript', tsx: 'typescript',
        py: 'python', go: 'go', rs: 'rust', java: 'java',
        html: 'html', css: 'css', scss: 'scss', less: 'less',
        json: 'json', yaml: 'yaml', yml: 'yaml', toml: 'toml',
        md: 'markdown', txt: 'text', sql: 'sql',
        sh: 'bash', bash: 'bash', zsh: 'bash',
        c: 'c', cpp: 'cpp', h: 'c', hpp: 'cpp',
        rb: 'ruby', php: 'php', swift: 'swift', kt: 'kotlin',
        xml: 'xml', svg: 'xml',
    };
    return langMap[ext] || 'text';
}

// 格式化日期
function formatDate(dateStr) {
    if (!dateStr) return '';
    const d = new Date(dateStr);
    return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

// 复制clone地址
function copyCloneUrl(btn, url) {
    navigator.clipboard.writeText(url).then(() => {
        btn.textContent = '已复制';
        setTimeout(() => { btn.textContent = '复制'; }, 1500);
    }).catch(() => {
        const ta = document.createElement('textarea');
        ta.value = url;
        document.body.appendChild(ta);
        ta.select();
        document.execCommand('copy');
        document.body.removeChild(ta);
        btn.textContent = '已复制';
        setTimeout(() => { btn.textContent = '复制'; }, 1500);
    });
}

// 暴露全局函数
window._githubRepo = {
    toggleDir,
    clickFile,
};
window.copyCloneUrl = copyCloneUrl;

// ========== 删除仓库 ==========

function showDeleteRepoModal() {
    if (!currentRepo || !currentRepo.full_name) return;
    document.getElementById('deleteRepoFullName').textContent = currentRepo.full_name;
    document.getElementById('deleteRepoConfirmInput').value = '';
    document.getElementById('btnConfirmDelete').disabled = true;
    document.getElementById('deleteRepoModal').classList.add('show');
}

function closeDeleteRepoModal() {
    document.getElementById('deleteRepoModal').classList.remove('show');
}

// 监听输入，只有输入完全匹配才启用删除按钮
document.addEventListener('DOMContentLoaded', function() {
    const input = document.getElementById('deleteRepoConfirmInput');
    if (input) {
        input.addEventListener('input', function() {
            const btn = document.getElementById('btnConfirmDelete');
            const fullName = document.getElementById('deleteRepoFullName').textContent;
            btn.disabled = this.value !== fullName;
        });
    }
});

async function confirmDeleteRepo() {
    if (!currentRepo || !currentRepo.full_name) return;

    const input = document.getElementById('deleteRepoConfirmInput');
    const fullName = document.getElementById('deleteRepoFullName').textContent;
    if (input.value !== fullName) {
        showToast('输入的仓库名称不匹配', 'error');
        return;
    }

    const [owner, repo] = currentRepo.full_name.split('/');
    if (!owner || !repo) return;

    closeDeleteRepoModal();
    try {
        await deleteRepo(owner, repo);
        await refreshSidebar();
        showToast('仓库已删除', 'success');
        // 跳转回概览页
        window.location.href = '/static/github/';
    } catch (error) {
        console.error('删除仓库失败:', error);
        showToast('删除失败: ' + error.message, 'error');
    }
}

window.showDeleteRepoModal = showDeleteRepoModal;
window.closeDeleteRepoModal = closeDeleteRepoModal;
window.confirmDeleteRepo = confirmDeleteRepo;
