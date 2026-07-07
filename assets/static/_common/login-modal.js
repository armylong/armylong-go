import { Auth } from '/static/_common/auth.js';
import { SessionData } from '/static/_common/session-data.js';
import { showLoading, hideLoading, showToast } from '/static/_common/ui.js';

let pendingCallback = null;
let modalOptions = {};
let overlayEl = null;
let _authResolve = null;
let _authReject = null;
let countdownTimer = null;
let countdownSeconds = 0;

// 注册401自动登录回调
Auth.setOnUnauthorized(function(resolve, reject) {
    _authResolve = resolve;
    _authReject = reject;
    showLoginModal(function() {
        _authResolve = null;
        _authReject = null;
        resolve();
    }, { closable: true });
});

// 弹出登录注册弹窗
export function showLoginModal(callback, options) {
    pendingCallback = callback || null;
    modalOptions = Object.assign({ closable: true }, options || {});
    render();
    requestAnimationFrame(function() {
        if (overlayEl) overlayEl.classList.add('show');
    });
}

// 关闭弹窗
export function closeLoginModal() {
    stopCountdown();
    if (!overlayEl) return;
    overlayEl.classList.remove('show');
    setTimeout(function() {
        if (overlayEl) {
            overlayEl.remove();
            overlayEl = null;
        }
    }, 300);
    if (_authReject) {
        _authReject(new Error('用户取消登录'));
        _authResolve = null;
        _authReject = null;
    }
}

// 需要登录才能执行的操作，未登录则弹出登录框
export function requireLogin(callback, options) {
    if (Auth.isAuthenticated()) {
        if (callback) callback();
        return;
    }
    showLoginModal(callback, options);
}

function render() {
    if (overlayEl) overlayEl.remove();

    overlayEl = document.createElement('div');
    overlayEl.className = 'lm-overlay';

    if (!modalOptions.closable) {
        overlayEl.classList.add('lm-overlay-unclosable');
    } else {
        overlayEl.addEventListener('click', function(e) {
            if (e.target === overlayEl) closeLoginModal();
        });
    }

    var card = document.createElement('div');
    card.className = 'lm-card';
    card.innerHTML = buildCardHTML();
    overlayEl.appendChild(card);
    document.body.appendChild(overlayEl);
    bindCardEvents(card);
}

function buildCardHTML() {
    var closeBtn = modalOptions.closable
        ? '<button class="lm-close">&times;</button>'
        : '';

    return closeBtn +
        '<div class="lm-header">' +
            '<div class="lm-title">欢迎回来</div>' +
            '<div class="lm-desc">短信验证码登录/注册</div>' +
        '</div>' +
        '<form class="lm-form" id="lmForm">' +
            '<div class="lm-field">' +
                '<input type="tel" id="lmPhone" placeholder="请输入手机号" autocomplete="tel">' +
            '</div>' +
            '<div class="lm-field">' +
                '<div class="lm-input-wrap">' +
                    '<input type="text" id="lmCode" placeholder="请输入验证码" inputmode="numeric" autocomplete="one-time-code" maxlength="6">' +
                    '<button type="button" class="lm-send-code" id="lmSendCodeBtn">获取验证码</button>' +
                '</div>' +
            '</div>' +
            '<button type="submit" class="lm-submit">登录 / 注册</button>' +
        '</form>';
}

function bindCardEvents(card) {
    var closeBtn = card.querySelector('.lm-close');
    if (closeBtn) {
        closeBtn.addEventListener('click', closeLoginModal);
    }

    var form = card.querySelector('#lmForm');
    if (form) {
        form.addEventListener('submit', handleSubmit);
    }

    var sendCodeBtn = card.querySelector('#lmSendCodeBtn');
    if (sendCodeBtn) {
        sendCodeBtn.addEventListener('click', handleSendCode);
    }

    // 手机号失焦时实时校验
    var phoneInput = card.querySelector('#lmPhone');
    if (phoneInput) {
        phoneInput.addEventListener('blur', function() {
            var val = (this.value || '').trim();
            if (val && !/^1[3-9]\d{9}$/.test(val)) {
                this.classList.remove('lm-error');
                var oldMsg = this.parentNode.querySelector('.lm-error-msg');
                if (oldMsg) oldMsg.remove();
                showFieldError('lmPhone', '请输入正确的手机号');
            }
        });
    }
}

// 发送验证码
async function handleSendCode() {
    var phone = (document.getElementById('lmPhone') || {}).value;
    phone = (phone || '').trim();

    if (!/^1[3-9]\d{9}$/.test(phone)) {
        showFieldError('lmPhone', '请输入正确的手机号');
        return;
    }

    var btn = document.getElementById('lmSendCodeBtn');
    if (!btn || btn.disabled) return;

    btn.disabled = true;
    btn.textContent = '发送中...';

    try {
        var result = await Auth.fetchApi('/auth', 'sendSmsVerifyCode', {
            phone: phone
        }, { _noAuthRetry: true });

        if (result.code >= 0) {
            showToast('验证码已发送', { type: 'success' });
            startCountdown(60);
        } else {
            btn.disabled = false;
            btn.textContent = '获取验证码';
            showToast(result.message || '发送失败', { type: 'error' });
        }
    } catch (error) {
        btn.disabled = false;
        btn.textContent = '获取验证码';
        showToast(error.message || '发送失败', { type: 'error' });
    }
}

// 倒计时
function startCountdown(seconds) {
    stopCountdown();
    countdownSeconds = seconds;
    var btn = document.getElementById('lmSendCodeBtn');
    if (btn) {
        btn.textContent = countdownSeconds + 's后重试';
    }
    countdownTimer = setInterval(function() {
        countdownSeconds--;
        var btn = document.getElementById('lmSendCodeBtn');
        if (btn) {
            btn.textContent = countdownSeconds + 's后重试';
        }
        if (countdownSeconds <= 0) {
            stopCountdown();
            if (btn) {
                btn.disabled = false;
                btn.textContent = '获取验证码';
            }
        }
    }, 1000);
}

function stopCountdown() {
    if (countdownTimer) {
        clearInterval(countdownTimer);
        countdownTimer = null;
    }
    countdownSeconds = 0;
}

// 显示字段错误提示
function showFieldError(fieldId, message) {
    var input = document.getElementById(fieldId);
    if (!input) return;
    input.classList.add('lm-error');
    var msgEl = document.createElement('div');
    msgEl.className = 'lm-error-msg';
    msgEl.textContent = message;
    input.parentNode.appendChild(msgEl);
    // 输入时自动清除错误状态
    input.addEventListener('input', function handler() {
        input.classList.remove('lm-error');
        var msg = input.parentNode.querySelector('.lm-error-msg');
        if (msg) msg.remove();
        input.removeEventListener('input', handler);
    });
}

// 清除所有字段错误状态
function clearFieldErrors() {
    var errors = document.querySelectorAll('.lm-error');
    errors.forEach(function(el) { el.classList.remove('lm-error'); });
    var msgs = document.querySelectorAll('.lm-error-msg');
    msgs.forEach(function(el) { el.remove(); });
}

async function handleSubmit(e) {
    e.preventDefault();

    clearFieldErrors();

    var phone = (document.getElementById('lmPhone') || {}).value;
    phone = (phone || '').trim();
    var code = (document.getElementById('lmCode') || {}).value;
    code = (code || '').trim();

    // 手机号格式校验
    if (!/^1[3-9]\d{9}$/.test(phone)) {
        showFieldError('lmPhone', '请输入正确的手机号');
        return;
    }

    if (!code) {
        showFieldError('lmCode', '请输入验证码');
        return;
    }

    showLoading();

    try {
        var result = await Auth.fetchApi('/auth', 'loginRegister', {
            phone: phone,
            code: code,
            device_type: 'web'
        }, { _noAuthRetry: true });

        var data = result.data;
        if (data && data.token) {
            Auth.setToken(data.token);
            await SessionData.refresh(['user']);
            hideLoading();
            if (pendingCallback) {
                var cb = pendingCallback;
                pendingCallback = null;
                _authResolve = null;
                _authReject = null;
                cb();
            }
            closeLoginModal();
        } else {
            hideLoading();
            showToast(result.message || '操作失败', { type: 'error' });
        }
    } catch (error) {
        hideLoading();
        showToast(error.message || '操作失败', { type: 'error' });
    }
}

// 退出登录
export async function logout(callback) {
    try {
        await Auth.fetchApi('/auth', 'logout');
    } catch (error) {
        console.error('登出接口调用失败:', error);
    }
    Auth.clearToken();
    SessionData.clear();
    if (callback) {
        callback();
    } else {
        location.reload();
    }
}
