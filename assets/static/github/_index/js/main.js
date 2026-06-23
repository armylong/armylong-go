import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar, refreshSidebar } from './sidebar.js';
import { fetchGhConfig, getCachedAuth, getCachedUserRepos, fetchUserRepos, clearGithubCache, createRepo } from './github-api.js';

const GITHUB_CONFIG_API_BASE = '/github_config';
const CALLBACK_URL = `${window.location.origin}/static/github/callback`;
const GITHUB_SETTINGS_URL = 'https://github.com/settings/developers';
const GITHUB_AUTH_MESSAGE_TYPE = 'github_auth_result';

const STEP1_IMAGES = [
    { src: '_index/assets/images/github_auth_1.png', desc: '点击创建GitHub OAuth App' },
    { src: '_index/assets/images/github_auth_2.png', desc: '填写应用名称(随意)、主页地址和回调地址' },
];

const STEP2_IMAGES = [
    { src: '_index/assets/images/github_auth_3.png', desc: '从GitHub应用设置页面获取 Client ID 和 Client Secret 粘贴到此处' },
];

const STEP_QUERY_KEY = 'step';

let ghConfig = null;
let currentStep = 1;
let carouselIndex = 0;
let completeCountdownTimer = null;

document.addEventListener('DOMContentLoaded', () => {
    currentStep = getStepFromUrl();
    if (!Auth.isAuthenticated()) {
        requireLogin(function() { location.reload(); }, { closable: false });
        return;
    }
    if (!Auth.requirePermission(PERMISSION.ADMIN)) {
        return;
    }
    bindGithubAuthMessage();
    bindImagePreviewKeyboard();
    window._githubSidebar.showAddRepoModal = showAddRepoModal;
    loadOverview();
});

function getStepFromUrl() {
    const step = parseInt(new URLSearchParams(window.location.search).get(STEP_QUERY_KEY), 10);
    return Number.isNaN(step) ? 1 : step;
}

function syncStepToUrl(step) {
    const url = new URL(window.location.href);
    url.searchParams.set(STEP_QUERY_KEY, String(step));
    window.history.replaceState({}, '', url.toString());
}

function clearStepFromUrl() {
    const url = new URL(window.location.href);
    url.searchParams.delete(STEP_QUERY_KEY);
    window.history.replaceState({}, '', url.toString());
}

function normalizeStep(step) {
    const maxStep = ghConfig && ghConfig.client_id ? 3 : 2;
    return Math.min(Math.max(step || 1, 1), maxStep);
}

async function loadOverviewData() {
    ghConfig = await fetchGhConfig();
}

function bindGithubAuthMessage() {
    window.addEventListener('message', async (event) => {
        if (event.origin !== window.location.origin) {
            return;
        }
        if (!event.data || event.data.type !== GITHUB_AUTH_MESSAGE_TYPE) {
            return;
        }

        const success = !!event.data.success;
        const message = event.data.message || (success ? 'GitHub授权成功' : 'GitHub授权失败');
        currentStep = 3;
        carouselIndex = 0;
        syncStepToUrl(3);
        showLoading();
        try {
            await loadOverviewData();
            renderOverview();
        } catch (error) {
            console.error('授权后刷新配置失败:', error);
            renderOverview();
        } finally {
            hideLoading();
        }
        showToast(message, success ? 'success' : 'error');
    });
}

async function loadOverview() {
    showLoading();
    try {
        await loadOverviewData();
        renderOverview();
    } catch (error) {
        console.error('加载概览失败:', error);
        ghConfig = null;
        renderOverview();
    } finally {
        hideLoading();
    }
}

async function renderOverview() {
    const container = document.getElementById('overviewContent');
    const stepFromUrl = getStepFromUrl();

    await renderSidebar();

    if (stepFromUrl > 1) {
        currentStep = normalizeStep(stepFromUrl);
        carouselIndex = 0;
        renderSetup(container);
        return;
    }

    if (!ghConfig || !ghConfig.client_id || !ghConfig.is_valid) {
        currentStep = 1;
        carouselIndex = 0;
        syncStepToUrl(currentStep);
        renderSetup(container);
        return;
    }

    if (!ghConfig.has_token) {
        currentStep = 3;
        carouselIndex = 0;
        syncStepToUrl(currentStep);
        renderSetup(container);
        return;
    }

    clearStepFromUrl();
    renderConfigured(container);
}

// ========== 未配置：步骤引导 ==========

function renderSetup(container) {
    container.innerHTML = `
        <div class="setup-container">
            <div class="setup-header">
                <h2>配置GitHub仓库接入能力</h2>
                <p>接入后可浏览和管理你的GitHub仓库</p>
            </div>
            <div class="stepper" id="stepper"></div>
            <div class="step-content" id="stepContent"></div>
        </div>
    `;
    renderStepper();
    renderStepContent();
}

function renderStepper() {
    const stepper = document.getElementById('stepper');
    const steps = [
        { num: 1, label: '创建OAuth App' },
        { num: 2, label: '填写凭证' },
        { num: 3, label: '完成授权' },
    ];

    let html = '';
    steps.forEach((step, i) => {
        const cls = step.num < currentStep ? 'completed' : step.num === currentStep ? 'active' : '';
        const circleContent = step.num < currentStep ? '✓' : step.num;
        html += `<div class="step-item ${cls}">
            <div class="step-circle">${circleContent}</div>
            <div class="step-label">${step.label}</div>
        </div>`;
        if (i < steps.length - 1) {
            const lineCls = step.num < currentStep ? 'completed' : '';
            html += `<div class="step-line ${lineCls}"></div>`;
        }
    });
    stepper.innerHTML = html;
}

function renderStepContent() {
    clearCompleteCountdown();
    const content = document.getElementById('stepContent');
    switch (currentStep) {
        case 1: renderStep1(content); break;
        case 2: renderStep2(content); break;
        case 3: renderStep3(content); break;
    }
}

function renderStep1(content) {
    carouselIndex = 0;
    content.innerHTML = `
        <div class="step-content-title">创建GitHub OAuth App</div>
        <div class="step-content-desc">
            前往GitHub开发者设置页面, 按照下方指导创建OAuth App，并配置回调地址。
            <a class="external-link" href="${GITHUB_SETTINGS_URL}" target="_blank">前往GitHub设置</a>
        </div>
        <div class="carousel" id="carousel"></div>
        <div class="step-actions">
            <button class="btn btn-primary" id="step1PrimaryBtn" onclick="handleStep1PrimaryAction()">下一张</button>
        </div>
    `;
    renderCarousel(STEP1_IMAGES);
    updateStep1PrimaryButton();
}

function renderStep2(content) {
    carouselIndex = 0;
    content.innerHTML = `
        <div class="step-content-title">填写OAuth App凭证</div>
        <div class="step-content-desc">
            在GitHub应用设置页面获取 Client ID 和 Client Secret。
            <a class="external-link" href="${GITHUB_SETTINGS_URL}" target="_blank">前往GitHub设置</a>
        </div>
        <div class="carousel" id="carousel"></div>
        <div class="step-form">
            <div class="form-row">
                <label>Client ID</label>
                <input type="text" id="inputClientId" placeholder="Iv1.xxxxxxxxxxxxxxxx">
            </div>
            <div class="form-row">
                <label>Client Secret</label>
                <input type="password" id="inputClientSecret" placeholder="应用密钥">
            </div>
        </div>
        <div class="step-actions">
            <button class="btn btn-secondary" onclick="goToStep(1)">上一步</button>
            <button class="btn btn-primary" onclick="submitStep2()">保存并继续</button>
        </div>
    `;
    renderCarousel(STEP2_IMAGES);
}

function renderStep3(content) {
    const hasToken = ghConfig && ghConfig.has_token;
    const isValid = ghConfig && ghConfig.is_valid;

    if (hasToken && isValid) {
        content.innerHTML = `
            <div class="step-complete-layout">
                <div class="step-complete-main">
                    <div class="complete-icon success">✓</div>
                    <div class="complete-title">授权完成</div>
                    <div class="complete-desc">系统已成功获取 access_token，GitHub仓库接入能力已经就绪。</div>
                </div>
                <div class="step-actions">
                    <button class="btn btn-secondary" onclick="goToStep(2)">上一步</button>
                    <button class="btn btn-primary" id="completeSetupBtn" onclick="completeSetup()">完成 2</button>
                </div>
            </div>
        `;
        startCompleteCountdown();
        return;
    }

    const reason = !isValid ? '当前应用凭证校验失败，请先返回上一步检查 Client ID 和 Client Secret。' : '点击下方按钮，在GitHub授权页面完成授权。授权页处理完成后会通知当前页面，并自动关闭回到这里。';

    content.innerHTML = `
        <div class="step-content-title">授权GitHub访问权限</div>
        <div class="step-content-desc">${reason}</div>
        <div class="auth-link-box">
            <button class="btn-auth" type="button" onclick="openGithubAuth()">🔑 前往授权</button>
        </div>
        <div class="step-actions">
            <button class="btn btn-secondary" onclick="goToStep(2)">上一步</button>
        </div>
    `;
}

function clearCompleteCountdown() {
    if (!completeCountdownTimer) return;
    window.clearInterval(completeCountdownTimer);
    completeCountdownTimer = null;
}

function startCompleteCountdown() {
    clearCompleteCountdown();
    let seconds = 2;
    const completeBtn = document.getElementById('completeSetupBtn');
    if (!completeBtn) return;

    completeBtn.textContent = `完成 ${seconds}`;
    completeCountdownTimer = window.setInterval(() => {
        seconds -= 1;
        if (seconds <= 0) {
            clearCompleteCountdown();
            completeSetup();
            return;
        }
        completeBtn.textContent = `完成 ${seconds}`;
    }, 1000);
}

function openGithubAuth() {
    const clientId = ghConfig ? ghConfig.client_id : '';
    if (!clientId) {
        showToast('缺少 Client ID，请先完成第二步配置', 'error');
        return;
    }

    const scope = 'repo delete_repo user';
    const authUrl = `https://github.com/login/oauth/authorize?client_id=${encodeURIComponent(clientId)}&redirect_uri=${encodeURIComponent(CALLBACK_URL)}&scope=${encodeURIComponent(scope)}`;
    const authWindow = window.open(authUrl, 'githubAuthWindow');
    if (!authWindow) {
        showToast('授权窗口打开失败，请检查浏览器是否拦截了弹窗', 'error');
        return;
    }
    authWindow.focus();
}

// ========== 轮播图 ==========

function renderCarousel(images) {
    const carousel = document.getElementById('carousel');
    if (!carousel || !images.length) return;

    const img = images[carouselIndex];
    const enableImagePreview = currentStep === 1 || currentStep === 2;
    const imageClassName = enableImagePreview ? 'carousel-image clickable' : 'carousel-image';
    const imageAction = enableImagePreview ? 'onclick="openImagePreview()"' : '';
    const stepButtons = images.length > 1 ? images.map((_, index) => `
        <button
            class="carousel-step-btn ${index === carouselIndex ? 'active' : ''}"
            onclick="selectCarouselStep(${index})"
        >${index + 1}</button>
    `).join('') : '';
    const callbackBox = currentStep === 1 && carouselIndex === 1 ? `
        <div class="callback-box callback-box-inline">
            <div class="callback-item">
                <span class="callback-label">主页地址:</span>
                <span class="callback-url">${window.location.origin}</span>
                <button class="btn-copy" onclick="copyText(this, '${window.location.origin}')">复制</button>
            </div>
            <div class="callback-item">
                <span class="callback-label">回调地址:</span>
                <span class="callback-url">${CALLBACK_URL}</span>
                <button class="btn-copy" onclick="copyCallbackUrl(this)">复制</button>
            </div>
        </div>
    ` : '';
    const stepListHtml = images.length > 1 ? `<div class="carousel-step-list">${stepButtons}</div>` : '';

    carousel.innerHTML = `
        <div class="carousel-viewport">
            <img class="${imageClassName}" src="${img.src}" alt="${escapeHtml(img.desc)}" ${imageAction}>
        </div>
        <div class="carousel-nav">
            <div class="carousel-desc-row">
                <div class="carousel-desc">${escapeHtml(img.desc)}</div>
                ${callbackBox}
            </div>
            ${stepListHtml}
        </div>
    `;
}

function getCarouselImages() {
    if (currentStep === 1) return STEP1_IMAGES;
    if (currentStep === 2) return STEP2_IMAGES;
    return [];
}

function updateStep1PrimaryButton() {
    if (currentStep !== 1) return;
    const btn = document.getElementById('step1PrimaryBtn');
    if (!btn) return;
    btn.textContent = carouselIndex >= STEP1_IMAGES.length - 1 ? '进入第二步' : '下一张';
}

function handleStep1PrimaryAction() {
    if (carouselIndex < STEP1_IMAGES.length - 1) {
        carouselIndex++;
        renderCarousel(STEP1_IMAGES);
        updateStep1PrimaryButton();
        return;
    }
    goToStep(2);
}

function selectCarouselStep(index) {
    const images = getCarouselImages();
    if (index < 0 || index >= images.length) return;
    carouselIndex = index;
    renderCarousel(images);
    updateStep1PrimaryButton();
}

// ========== 图片预览 ==========

function bindImagePreviewKeyboard() {
    document.addEventListener('keydown', function(event) {
        if (!isImagePreviewOpen()) return;
        if (event.key === 'ArrowLeft') {
            event.preventDefault();
            navigateImagePreview(-1);
            return;
        }
        if (event.key === 'ArrowRight') {
            event.preventDefault();
            navigateImagePreview(1);
            return;
        }
        if (event.key === 'Escape') {
            event.preventDefault();
            closeImagePreview();
        }
    });
}

function openImagePreview() {
    if (currentStep !== 1 && currentStep !== 2) return;

    const images = getCarouselImages();
    const img = images[carouselIndex];
    if (!img) return;

    let overlay = document.getElementById('imagePreviewOverlay');
    if (!overlay) {
        overlay = document.createElement('div');
        overlay.id = 'imagePreviewOverlay';
        overlay.className = 'image-preview-overlay';
        overlay.innerHTML = `
            <div class="image-preview-dialog">
                <button class="image-preview-nav image-preview-nav-prev" onclick="navigateImagePreview(-1, event)">‹</button>
                <button class="image-preview-nav image-preview-nav-next" onclick="navigateImagePreview(1, event)">›</button>
                <div class="image-preview-stage" id="imagePreviewStage">
                    <img class="image-preview-image" id="imagePreviewImage" src="" alt="">
                </div>
                <div class="image-preview-desc" id="imagePreviewDesc"></div>
            </div>
        `;
        overlay.addEventListener('click', function(event) {
            if (event.target === overlay) closeImagePreview();
        });
        const previewDialog = overlay.querySelector('.image-preview-dialog');
        const previewStage = overlay.querySelector('#imagePreviewStage');
        if (previewDialog) {
            previewDialog.addEventListener('click', function(event) {
                if (event.target === previewDialog) closeImagePreview();
            });
        }
        if (previewStage) {
            previewStage.addEventListener('click', function(event) {
                if (event.target === previewStage) closeImagePreview();
            });
        }
        document.body.appendChild(overlay);
    }

    updateImagePreviewContent();
    overlay.classList.add('show');
}

function updateImagePreviewContent() {
    const images = getCarouselImages();
    const img = images[carouselIndex];
    const previewImage = document.getElementById('imagePreviewImage');
    const previewStage = document.getElementById('imagePreviewStage');
    const previewDesc = document.getElementById('imagePreviewDesc');
    const prevBtn = document.querySelector('.image-preview-nav-prev');
    const nextBtn = document.querySelector('.image-preview-nav-next');
    if (!img || !previewImage || !previewStage || !previewDesc) return;

    previewImage.src = img.src;
    previewImage.alt = img.desc;
    previewStage.scrollTop = 0;
    previewStage.scrollLeft = 0;
    previewDesc.textContent = img.desc;
    if (prevBtn) prevBtn.disabled = carouselIndex <= 0;
    if (nextBtn) nextBtn.disabled = carouselIndex >= images.length - 1;
    renderCarousel(images);
}

function navigateImagePreview(direction, event) {
    if (event) event.stopPropagation();
    const images = getCarouselImages();
    if (!images.length) return;

    const nextIndex = carouselIndex + direction;
    if (nextIndex < 0 || nextIndex >= images.length) return;

    carouselIndex = nextIndex;
    updateImagePreviewContent();
}

function isImagePreviewOpen() {
    const overlay = document.getElementById('imagePreviewOverlay');
    return !!(overlay && overlay.classList.contains('show'));
}

function closeImagePreview() {
    const overlay = document.getElementById('imagePreviewOverlay');
    const previewStage = document.getElementById('imagePreviewStage');
    if (!overlay) return;
    if (previewStage) {
        previewStage.scrollTop = 0;
        previewStage.scrollLeft = 0;
    }
    overlay.classList.remove('show');
}

// ========== 步骤导航 ==========

function goToStep(step) {
    currentStep = normalizeStep(step);
    carouselIndex = 0;
    syncStepToUrl(currentStep);
    renderStepper();
    renderStepContent();
}

async function completeSetup() {
    clearCompleteCountdown();
    currentStep = 1;
    carouselIndex = 0;
    clearStepFromUrl();
    await loadOverview();
}

async function submitStep2() {
    const clientId = document.getElementById('inputClientId').value.trim();
    const clientSecret = document.getElementById('inputClientSecret').value.trim();

    if (!clientId) {
        showToast('请输入 Client ID', 'error');
        return;
    }
    if (!clientSecret) {
        showToast('请输入 Client Secret', 'error');
        return;
    }

    showLoading();
    try {
        await Auth.fetchApi(GITHUB_CONFIG_API_BASE, 'saveConfig', { client_id: clientId, client_secret: clientSecret });
        ghConfig = await fetchGhConfig();
        currentStep = 3;
        carouselIndex = 0;
        syncStepToUrl(currentStep);
        renderStepper();
        renderStepContent();
        showToast('配置保存成功', 'success');
    } catch (error) {
        console.error('保存配置失败:', error);
        showToast(error.message || '保存配置失败', 'error');
    } finally {
        hideLoading();
    }
}

function copyCallbackUrl(btn) {
    copyText(btn, CALLBACK_URL);
}

function copyText(btn, text) {
    navigator.clipboard.writeText(text).then(() => {
        btn.textContent = '已复制';
        btn.classList.add('copied');
        setTimeout(() => {
            btn.textContent = '复制';
            btn.classList.remove('copied');
        }, 2000);
    }).catch(() => {
        showToast('复制失败，请手动复制', 'error');
    });
}

// ========== 已配置状态 ==========

async function renderConfigured(container) {
    let repos = [];
    try {
        repos = await fetchUserRepos();
        // 缓存更新后重新渲染侧边栏
        await renderSidebar();
    } catch (error) {
        console.error('加载仓库列表失败:', error);
        repos = getCachedUserRepos();
    }
    const repoCount = repos.length;

    container.innerHTML = `
        <div class="configured-container configured-container-wide">
            <div class="configured-grid">
                <div class="configured-card configured-card-status">
                    <div class="configured-section-head">
                        <div class="configured-icon">✓</div>
                        <div>
                            <div class="configured-title">GitHub已接入</div>
                            <div class="configured-subtitle">仓库管理功能已就绪</div>
                        </div>
                    </div>
                    <div class="configured-info">
                        <div class="configured-info-item">
                            <span class="configured-info-label">Client ID</span>
                            <span class="configured-info-value">${escapeHtml(ghConfig.client_id || '-')}</span>
                        </div>
                        <div class="configured-info-item">
                            <span class="configured-info-label">授权状态</span>
                            <span class="token-status valid">已授权</span>
                        </div>
                        <div class="configured-info-item">
                            <span class="configured-info-label">仓库数量</span>
                            <span class="configured-info-value configured-info-item-clickable" onclick="window._githubSidebar.navigateTo('./repo-detail/')">${repoCount}</span>
                        </div>
                    </div>
                    <div class="configured-actions">
                        <button class="btn-delete-config" onclick="deleteConfig()">删除配置</button>
                    </div>
                </div>
                <div class="configured-card configured-card-bitable">
                    <div class="configured-section-head configured-section-head-simple">
                        <div>
                            <div class="configured-title">我的仓库</div>
                            <div class="configured-subtitle">最近更新的仓库</div>
                        </div>
                        <span class="configured-summary-badge">${repoCount} 个仓库</span>
                    </div>
                    <div class="configured-info-bitable" id="repoListContainer">
                        ${renderRepoList(repos)}
                    </div>
                </div>
            </div>
        </div>
    `;
}

function renderRepoList(repos) {
    if (!repos || repos.length === 0) {
        return `
            <div class="configured-empty-state">
                <div class="configured-empty-title">暂无仓库</div>
                <div class="configured-empty-desc">GitHub账号下没有找到仓库</div>
            </div>
        `;
    }

    const displayRepos = repos;
    return displayRepos.map(item => `
        <div class="configured-info-item configured-info-item-clickable" onclick="window._githubSidebar.clickRepo('${escapeHtml(item.full_name)}')">
            <span class="configured-info-label">${escapeHtml(item.name || '')}</span>
            <span class="configured-info-value">→</span>
        </div>
    `).join('');
}

async function deleteConfig() {
    if (!confirm('确定要删除GitHub配置吗？删除后需要重新配置。')) return;

    showLoading();
    try {
        await Auth.fetchApi(GITHUB_CONFIG_API_BASE, 'deleteConfig');
        ghConfig = null;
        clearGithubCache();
        await refreshSidebar();
        renderOverview();
        showToast('配置已删除', 'success');
    } catch (error) {
        console.error('删除配置失败:', error);
        showToast(error.message || '删除配置失败', 'error');
    } finally {
        hideLoading();
    }
}

function showAddRepoModal() {
    document.getElementById('repoName').value = '';
    document.getElementById('repoDesc').value = '';
    document.getElementById('repoPrivate').checked = false;
    document.getElementById('addRepoModal').classList.add('show');
}

function closeAddRepoModal() {
    document.getElementById('addRepoModal').classList.remove('show');
}

async function submitAddRepo(event) {
    event.preventDefault();

    const name = document.getElementById('repoName').value.trim();
    if (!name) {
        showToast('请填写仓库名称', 'error');
        return false;
    }

    const description = document.getElementById('repoDesc').value.trim();
    const isPrivate = document.getElementById('repoPrivate').checked;

    closeAddRepoModal();
    showLoading();
    try {
        await createRepo(name, description, isPrivate);
        await refreshSidebar();
        await renderOverview();
        showToast('仓库创建成功', 'success');
    } catch (error) {
        console.error('创建仓库失败:', error);
        showToast('创建失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
    return false;
}

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal')) {
        closeAddRepoModal();
    }
});

// ========== 暴露全局函数 ==========

window.handleStep1PrimaryAction = handleStep1PrimaryAction;
window.selectCarouselStep = selectCarouselStep;
window.goToStep = goToStep;
window.submitStep2 = submitStep2;
window.completeSetup = completeSetup;
window.openGithubAuth = openGithubAuth;
window.copyCallbackUrl = copyCallbackUrl;
window.copyText = copyText;
window.deleteConfig = deleteConfig;
window.showAddRepoModal = showAddRepoModal;
window.closeAddRepoModal = closeAddRepoModal;
window.submitAddRepo = submitAddRepo;
window.openImagePreview = openImagePreview;
window.closeImagePreview = closeImagePreview;
window.navigateImagePreview = navigateImagePreview;
