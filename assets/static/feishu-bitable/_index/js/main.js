import { Auth, PERMISSION } from '/static/_common/auth.js';
import { showLoading, hideLoading, showToast, escapeHtml } from '/static/_common/ui.js';
import { requireLogin } from '/static/_common/login-modal.js';
import { renderSidebar, refreshSidebar } from './sidebar.js';
import { fetchFsConfig, fetchBitableList, fetchBitableMetadata, getFeishuAuthScopeString } from './feishu-api.js';

const FEISHU_CONFIG_API_BASE = '/feishu_config';
const FEISHU_BITABLE_CONFIG_API_BASE = '/feishu_bitable_config';
const CALLBACK_URL = `${window.location.origin}/static/feishu-bitable/callback`;
const FEISHU_OPEN_URL = 'https://open.feishu.cn/app';
const FEISHU_AUTH_MESSAGE_TYPE = 'feishu_auth_result';

const STEP1_IMAGES = [
    { src: '_index/assets/images/feishu_robot_1.png', desc: '创建企业自建应用(机器人)' },
    { src: '_index/assets/images/feishu_robot_2.png', desc: '填写应用名称和描述(随意填写)' },
    { src: '_index/assets/images/feishu_robot_3.png', desc: '添加身份验证权限(全选,目前就一个)' },
    { src: '_index/assets/images/feishu_robot_4.png', desc: '添加云文档读写权限(全选)' },
    { src: '_index/assets/images/feishu_robot_5.png', desc: '填写获取授权的回调地址' },
    { src: '_index/assets/images/feishu_robot_6.png', desc: '回调添加成功后的样式' },
    { src: '_index/assets/images/feishu_robot_7.png', desc: '点击进入发布应用入口' },
    { src: '_index/assets/images/feishu_robot_8.png', desc: '点击保存发布应用' },
    { src: '_index/assets/images/feishu_robot_9.png', desc: '点击确认发布' },
];

const STEP2_IMAGES = [
    { src: '_index/assets/images/feishu_robot_10.png', desc: '从凭证与基础信息页面获取 App ID 和 App Secret' },
];
const STEP_QUERY_KEY = 'step';

let fsConfig = null;
let bitableConfigList = [];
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
    bindFeishuAuthMessage();
    bindImagePreviewKeyboard();
    window._feishuSidebar.showAddBitableModal = showAddBitableModal;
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
    const maxStep = fsConfig && fsConfig.app_id ? 3 : 2;
    return Math.min(Math.max(step || 1, 1), maxStep);
}

async function loadBitableConfigList() {
    if (!fsConfig || !fsConfig.is_valid || !fsConfig.has_token) {
        bitableConfigList = [];
        return;
    }

    try {
        bitableConfigList = await fetchBitableList({ status: 1 });
    } catch (error) {
        console.error('加载表格列表失败:', error);
        bitableConfigList = [];
    }
}

async function loadOverviewData() {
    fsConfig = await fetchFsConfig();
    await loadBitableConfigList();
}

function bindFeishuAuthMessage() {
    window.addEventListener('message', async (event) => {
        if (event.origin !== window.location.origin) {
            return;
        }
        if (!event.data || event.data.type !== FEISHU_AUTH_MESSAGE_TYPE) {
            return;
        }

        const success = !!event.data.success;
        const message = event.data.message || (success ? '飞书授权成功' : '飞书授权失败');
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

function switchPage(pageName) {
    document.querySelectorAll('.nav-item, .nav-group-header, .nav-child').forEach(item => {
        item.classList.remove('active');
    });
    const navItem = document.querySelector(`[data-page="${pageName}"]`);
    if (navItem) navItem.classList.add('active');

    document.querySelectorAll('.page-content').forEach(page => {
        page.classList.remove('active');
    });
    const pageEl = document.getElementById(`page-${pageName}`);
    if (pageEl) pageEl.classList.add('active');
}

async function loadOverview() {
    showLoading();
    try {
        await loadOverviewData();
        renderOverview();
    } catch (error) {
        console.error('加载概览失败:', error);
        fsConfig = null;
        bitableConfigList = [];
        renderOverview();
    } finally {
        hideLoading();
    }
}

function maybeOpenAddBitableModalFromUrl() {
    const url = new URL(window.location.href);
    if (url.searchParams.get('open_add_bitable') !== '1') {
        return;
    }
    url.searchParams.delete('open_add_bitable');
    window.history.replaceState({}, '', url.toString());
    showAddBitableModal();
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

    if (!fsConfig || !fsConfig.app_id || !fsConfig.is_valid) {
        currentStep = 1;
        carouselIndex = 0;
        syncStepToUrl(currentStep);
        renderSetup(container);
        return;
    }

    if (!fsConfig.has_token) {
        currentStep = 3;
        carouselIndex = 0;
        syncStepToUrl(currentStep);
        renderSetup(container);
        return;
    }

    clearStepFromUrl();
    renderConfigured(container);
    maybeOpenAddBitableModalFromUrl();
}

function renderSetup(container) {
    container.innerHTML = `
        <div class="setup-container">
            <div class="setup-header">
                <h2>配置飞书多维表格接入能力</h2>
                <p>接入后可管理多维表格的表和记录</p>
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
        { num: 1, label: '配置机器人' },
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
        <div class="step-content-title">配置飞书机器人</div>
        <div class="step-content-desc">
            前往飞书开放平台创建企业自建应用，并配置相关权限和回调地址。
            <a class="external-link" href="${FEISHU_OPEN_URL}" target="_blank">前往飞书后台</a>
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
        <div class="step-content-title">填写机器人凭证</div>
        <div class="step-content-desc">
            在飞书后台的「凭证与基础信息」页面获取 App ID 和 App Secret。
            <a class="external-link" href="${FEISHU_OPEN_URL}" target="_blank">前往飞书后台</a>
        </div>
        <div class="carousel" id="carousel"></div>
        <div class="step-form">
            <div class="form-row">
                <label>App ID</label>
                <input type="text" id="inputAppId" placeholder="cli_xxxxxxxxxxxxxxxx">
            </div>
            <div class="form-row">
                <label>App Secret</label>
                <input type="password" id="inputAppSecret" placeholder="应用密钥">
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
    const hasToken = fsConfig && fsConfig.has_token;
    const isValid = fsConfig && fsConfig.is_valid;

    if (hasToken && isValid) {
        content.innerHTML = `
            <div class="step-complete-layout">
                <div class="step-complete-main">
                    <div class="complete-icon success">✓</div>
                    <div class="complete-title">授权完成</div>
                    <div class="complete-desc">系统已成功获取 user_access_token，飞书多维表格接入能力已经就绪。</div>
                </div>
                <div class="step-actions">
                    <button class="btn btn-secondary" onclick="goToStep(2)">上一步</button>
                    <button class="btn btn-primary" id="completeSetupBtn" onclick="completeSetup()">完成 3</button>
                </div>
            </div>
        `;
        startCompleteCountdown();
        return;
    }

    const reason = !isValid ? '当前机器人凭证校验失败，请先返回上一步检查 App ID 和 App Secret。' : '点击下方按钮，在飞书授权页面完成授权。授权页处理完成后会通知当前页面，并自动关闭回到这里。';

    content.innerHTML = `
        <div class="step-content-title">授权机器人读写飞书能力</div>
        <div class="step-content-desc">${reason}</div>
        <div class="auth-link-box">
            <button class="btn-auth" type="button" onclick="openFeishuAuth()">🔑 前往授权</button>
        </div>
        <div class="step-actions">
            <button class="btn btn-secondary" onclick="goToStep(2)">上一步</button>
        </div>
    `;
}

function clearCompleteCountdown() {
    if (!completeCountdownTimer) {
        return;
    }
    window.clearInterval(completeCountdownTimer);
    completeCountdownTimer = null;
}

function startCompleteCountdown() {
    clearCompleteCountdown();
    let seconds = 3;
    const completeBtn = document.getElementById('completeSetupBtn');
    if (!completeBtn) {
        return;
    }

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

function openFeishuAuth() {
    const appId = fsConfig ? fsConfig.app_id : '';
    if (!appId) {
        showToast('缺少 App ID，请先完成第二步配置', 'error');
        return;
    }

    const scope = getFeishuAuthScopeString();
    const authUrl = `https://accounts.feishu.cn/open-apis/authen/v1/authorize?client_id=${encodeURIComponent(appId)}&redirect_uri=${encodeURIComponent(CALLBACK_URL)}&scope=${encodeURIComponent(scope)}`;
    const authWindow = window.open(authUrl, 'feishuAuthWindow');
    if (!authWindow) {
        showToast('授权窗口打开失败，请检查浏览器是否拦截了弹窗', 'error');
        return;
    }
    authWindow.focus();
}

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
    const callbackBox = currentStep === 1 && carouselIndex === 4 ? `
        <div class="callback-box callback-box-inline">
            <span class="callback-url">${CALLBACK_URL}</span>
            <button class="btn-copy" onclick="copyCallbackUrl(this)">复制</button>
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

function bindImagePreviewKeyboard() {
    document.addEventListener('keydown', function(event) {
        if (!isImagePreviewOpen()) {
            return;
        }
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
    if (currentStep !== 1 && currentStep !== 2) {
        return;
    }

    const images = getCarouselImages();
    const img = images[carouselIndex];
    if (!img) {
        return;
    }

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
            if (event.target === overlay) {
                closeImagePreview();
            }
        });
        const previewDialog = overlay.querySelector('.image-preview-dialog');
        const previewStage = overlay.querySelector('#imagePreviewStage');
        if (previewDialog) {
            previewDialog.addEventListener('click', function(event) {
                if (event.target === previewDialog) {
                    closeImagePreview();
                }
            });
        }
        if (previewStage) {
            previewStage.addEventListener('click', function(event) {
                if (event.target === previewStage) {
                    closeImagePreview();
                }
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
    if (!img || !previewImage || !previewStage || !previewDesc) {
        return;
    }

    previewImage.src = img.src;
    previewImage.alt = img.desc;
    previewStage.scrollTop = 0;
    previewStage.scrollLeft = 0;
    previewDesc.textContent = img.desc;
    if (prevBtn) {
        prevBtn.disabled = carouselIndex <= 0;
    }
    if (nextBtn) {
        nextBtn.disabled = carouselIndex >= images.length - 1;
    }
    renderCarousel(images);
}

function navigateImagePreview(direction, event) {
    if (event) {
        event.stopPropagation();
    }
    const images = getCarouselImages();
    if (!images.length) {
        return;
    }

    const nextIndex = carouselIndex + direction;
    if (nextIndex < 0 || nextIndex >= images.length) {
        return;
    }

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
    if (!overlay) {
        return;
    }
    if (previewStage) {
        previewStage.scrollTop = 0;
        previewStage.scrollLeft = 0;
    }
    overlay.classList.remove('show');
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
    const appId = document.getElementById('inputAppId').value.trim();
    const appSecret = document.getElementById('inputAppSecret').value.trim();

    if (!appId) {
        showToast('请输入 App ID', 'error');
        return;
    }
    if (!appSecret) {
        showToast('请输入 App Secret', 'error');
        return;
    }

    showLoading();
    try {
        await Auth.fetchApi(FEISHU_CONFIG_API_BASE, 'saveConfig', { app_id: appId, app_secret: appSecret });
        fsConfig = await fetchFsConfig();
        showToast('凭证保存成功', 'success');
        goToStep(3);
    } catch (error) {
        console.error('保存凭证失败:', error);
        showToast('保存失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function copyCallbackUrl(btn) {
    navigator.clipboard.writeText(CALLBACK_URL).then(() => {
        btn.textContent = '已复制';
        btn.classList.add('copied');
        setTimeout(() => {
            btn.textContent = '复制';
            btn.classList.remove('copied');
        }, 2000);
    }).catch(() => {
        const textarea = document.createElement('textarea');
        textarea.value = CALLBACK_URL;
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand('copy');
        document.body.removeChild(textarea);
        btn.textContent = '已复制';
        btn.classList.add('copied');
        setTimeout(() => {
            btn.textContent = '复制';
            btn.classList.remove('copied');
        }, 2000);
    });
}

function renderConfigured(container) {
    const isValid = fsConfig.is_valid;
    const hasToken = fsConfig.has_token;
    const bitableList = Array.isArray(bitableConfigList) ? bitableConfigList : [];
    const tokenStatus = hasToken
        ? '<span class="token-status valid">✓ 有效</span>'
        : '<span class="token-status expired">⚠ 未授权</span>';
    const bitableListHtml = bitableList.length ? bitableList.map((item, index) => `
        <div class="configured-info-item configured-info-item-clickable" onclick="window.location.href='/static/feishu-bitable/bitable-detail/?app_token=${encodeURIComponent(item.app_token)}'">
            <span class="configured-info-label">表格 ${index + 1}</span>
            <span class="configured-info-value">${escapeHtml(item.alias || item.app_token || '未命名表格')} →</span>
        </div>
    `).join('') : `
        <div class="configured-empty-state">
            <div class="configured-empty-title">当前暂无多维表格</div>
            <div class="configured-empty-desc">完成飞书接入后，可在这里查看当前已接入的表格概览。</div>
        </div>
    `;

    container.innerHTML = `
        <div class="configured-container configured-container-wide">
            <div class="configured-grid">
                <div class="configured-card configured-card-status">
                    <div class="configured-section-head">
                        <div class="configured-icon">✓</div>
                        <div>
                            <div class="configured-title">凭证与授权状态</div>
                            <div class="configured-subtitle">当前飞书应用接入状态总览</div>
                        </div>
                    </div>
                    <div class="configured-info">
                        <div class="configured-info-item">
                            <span class="configured-info-label">App ID</span>
                            <span class="configured-info-value">${escapeHtml(fsConfig.app_id)}</span>
                        </div>
                        <div class="configured-info-item">
                            <span class="configured-info-label">App Secret</span>
                            <span class="configured-info-value">${escapeHtml(fsConfig.app_secret_masked)}</span>
                        </div>
                        <div class="configured-info-item">
                            <span class="configured-info-label">凭证状态</span>
                            <span class="configured-info-value">${isValid ? '✅ 有效' : '❌ 无效'}</span>
                        </div>
                        <div class="configured-info-item">
                            <span class="configured-info-label">授权状态</span>
                            <span class="configured-info-value">${tokenStatus}</span>
                        </div>
                    </div>
                    <div class="configured-actions">
                        <button class="btn-delete-config" onclick="deleteConfig()">删除配置</button>
                    </div>
                </div>
                <div class="configured-card configured-card-bitable">
                    <div class="configured-section-head configured-section-head-simple">
                        <div>
                            <div class="configured-title">表格概览</div>
                            <div class="configured-subtitle">当前已接入的多维表格信息</div>
                        </div>
                        <div class="configured-summary-badge">${bitableList.length} 个表格</div>
                    </div>
                    <div class="configured-info configured-info-bitable">
                        ${bitableListHtml}
                    </div>
                </div>
            </div>
        </div>
    `;
}

async function deleteConfig() {
    if (!confirm('确定要删除飞书配置吗？删除后需要重新配置。')) {
        return;
    }

    showLoading();
    try {
        await Auth.fetchApi(FEISHU_CONFIG_API_BASE, 'deleteConfig');
        fsConfig = null;
        bitableConfigList = [];
        showToast('配置已删除', 'success');
        renderOverview();
    } catch (error) {
        console.error('删除配置失败:', error);
        showToast('删除失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
}

function normalizeFeishuUrl(rawUrl) {
    const value = String(rawUrl || '').trim();
    if (!value) {
        throw new Error('请输入飞书链接');
    }
    if (/^https?:\/\//i.test(value)) {
        return new URL(value);
    }
    return new URL(`https://${value}`);
}

function parseBitableLink(rawUrl) {
    const url = normalizeFeishuUrl(rawUrl);
    const parts = url.pathname.split('/').filter(Boolean);
    const typeIndex = parts.findIndex(part => part === 'base' || part === 'wiki');
    if (typeIndex < 0 || !parts[typeIndex + 1]) {
        throw new Error('仅支持飞书多维表格(base)或 Wiki 链接');
    }
    return {
        token: parts[typeIndex + 1],
    };
}

async function resolveFinalAppToken(rawUrl) {
    const parsed = parseBitableLink(rawUrl);
    const meta = await fetchBitableMetadata(parsed.token);
    const finalAppToken = String(meta?.app_token || '').trim();
    if (!finalAppToken) {
        throw new Error('元数据接口未返回有效的 App Token');
    }
    return finalAppToken;
}

function showAddBitableModal() {
    document.getElementById('bitableUrl').value = '';
    document.getElementById('addBitableModal').classList.add('show');
}

function closeAddBitableModal() {
    document.getElementById('addBitableModal').classList.remove('show');
}

async function submitAddBitable(event) {
    event.preventDefault();

    const bitableUrl = document.getElementById('bitableUrl').value.trim();
    if (!bitableUrl) {
        showToast('请填写飞书链接', 'error');
        return false;
    }

    showLoading();
    try {
        const appToken = await resolveFinalAppToken(bitableUrl);
        await Auth.fetchApi(FEISHU_BITABLE_CONFIG_API_BASE, 'create', {
            app_token: appToken,
            alias: '',
        });
        await loadOverviewData();
        closeAddBitableModal();
        await refreshSidebar();
        await renderOverview();
        showToast('表格添加成功', 'success');
    } catch (error) {
        console.error('添加表格失败:', error);
        showToast('添加失败: ' + error.message, 'error');
    } finally {
        hideLoading();
    }
    return false;
}

document.addEventListener('click', function(e) {
    if (e.target.classList.contains('modal')) {
        closeAddBitableModal();
    }
});

window.switchPage = switchPage;
window.goToStep = goToStep;
window.completeSetup = completeSetup;
window.submitStep2 = submitStep2;
window.copyCallbackUrl = copyCallbackUrl;
window.deleteConfig = deleteConfig;
window.showAddBitableModal = showAddBitableModal;
window.closeAddBitableModal = closeAddBitableModal;
window.submitAddBitable = submitAddBitable;
window.handleStep1PrimaryAction = handleStep1PrimaryAction;
window.openFeishuAuth = openFeishuAuth;
window.selectCarouselStep = selectCarouselStep;
window.openImagePreview = openImagePreview;
window.navigateImagePreview = navigateImagePreview;
window.closeImagePreview = closeImagePreview;
