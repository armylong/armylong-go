import { Auth } from '/static/_common/auth.js';
import { SessionData } from '/static/_common/session-data.js';
import { showLoading, hideLoading } from '/static/_common/ui.js';
import { longCliClient, CLI_STATUS } from '/static/_common/long-cli/client.js';

const API_BASE = '/long_work';

// 授权卡片配置
const AUTH_CARDS = {
  cli: {
    icon: '🔗',
    label: 'CLI 连接',
    okDesc: '已连接',
    okBtn: '前往测试',
    okLink: '/static/long-cli/',
    warnDesc: '未连接',
    warnBtn: '前往配置',
    warnLink: '/static/long-cli/',
  },
  feishu: {
    icon: '📘',
    label: '飞书授权',
    okDesc: '已授权',
    okBtn: '前往管理',
    okLink: '/static/feishu-bitable/',
    warnDesc: '未完成授权',
    warnBtn: '前往授权',
    warnLink: '/static/feishu-bitable/',
  },
  github: {
    icon: '🐙',
    label: 'GitHub 授权',
    okDesc: '已授权',
    okBtn: '前往管理',
    okLink: '/static/github/',
    warnDesc: '未完成授权',
    warnBtn: '前往授权',
    warnLink: '/static/github/',
  },
};

class StatusCards {
  constructor(config) {
    this.config = {
      workId: 0,
      onStatusChange: null,
      businessCards: [],
      ...config,
    };

    this.statusBarEl = null;
    this._accountState = null; // 'ok' | 'error' | null
    this._injectCSS();
    this._createContainer();
    this._initCLI();
    this._initAccount();
    this._initAuth();
    this._renderBusinessCards();
  }

  _injectCSS() {
    if (document.querySelector('link[href="/static/long-work/_common/status-cards.css"]')) return;
    const link = document.createElement('link');
    link.rel = 'stylesheet';
    link.href = '/static/long-work/_common/status-cards.css';
    document.head.appendChild(link);
  }

  _createContainer() {
    // mountTo 必填：直接使用调用方传入的容器元素，不再创建中间层、不查找 main
    const container = this.config.mountTo;
    if (!container) return;
    this.statusBarEl = container;
    container.classList.add('status-bar-container');
  }

  // ========== 账号卡片 ==========

  async _initAccount() {
    showLoading();
    try {
      const result = await Auth.fetchApi(API_BASE, 'workUser', {});
      const user = result.data;

      if (user.status === 2) {
        this._accountState = 'error';
        this._renderCard('account', 'error', '账号已被封禁', '请联系管理员');
        this._checkTotalStatus();
        this._showBanModal();
        return;
      }

      const title = await this._getAccountTitle(user);
      this._accountState = 'ok';
      this._renderCard('account', 'ok', title, '账号正常');
      this._checkTotalStatus();
    } catch (e) {
      // 用户不存在
      const title = await this._getAccountTitle(null);
      this._accountState = 'ok';
      this._renderCard('account', 'ok', title, '已注册');
    } finally {
      hideLoading();
    }
  }

  async _getAccountTitle(workUser) {
    if (workUser && workUser.real_name) {
      return workUser.real_name;
    }
    const data = await SessionData.fetch(['user']);
    if (data.user) {
      const name = data.user.name || '';
      const phone = data.user.phone || '';
      if (name && name === phone) return name;
      if (name && phone) return name + ' ' + phone;
      return name || phone || '已注册';
    }
    return '已注册';
  }

  // ========== 封禁弹窗 ==========

  _showBanModal() {
    const overlay = document.createElement('div');
    overlay.className = 'ban-overlay';
    overlay.innerHTML =
      '<div class="ban-card">' +
        '<div class="ban-card-icon">🚫</div>' +
        '<h2>账号已被封禁</h2>' +
        '<p>您的账号因违反平台规则已被封禁，<br>如有疑问请联系管理员。</p>' +
        '<button onclick="this.closest(\'.ban-overlay\').remove();window.close();setTimeout(function(){window.location.href=\'/\';},300)">我知道了</button>' +
      '</div>';
    document.body.appendChild(overlay);
  }

  // ========== CLI 卡片 ==========

  _initCLI() {
    longCliClient.connect();
    longCliClient.onStatusChange((status) => {
      this._updateCLICard(status);
      this._checkTotalStatus();
    });
  }

  _updateCLICard(status) {
    const card = AUTH_CARDS.cli;
    if (status === CLI_STATUS.ONLINE) {
      this._renderCard('cli', 'ok', card.label, card.okDesc, card.okBtn, () => {
        window.open(card.okLink, '_blank');
      });
    } else if (status === CLI_STATUS.UPDATING) {
      this._renderCard('cli', 'warn', card.label, '更新中');
    } else {
      this._renderCard('cli', 'warn', card.label, card.warnDesc, card.warnBtn, () => {
        window.open(card.warnLink, '_blank');
      });
    }
  }

  // ========== 授权卡片 ==========

  async _initAuth() {
    try {
      const result = await Auth.fetchApi(API_BASE, 'getUserAccess', { work_id: this.config.workId });
      const data = result.data || result;

      if (data.feishu_configured === 1) {
        this._renderCard('feishu', 'ok', AUTH_CARDS.feishu.label, AUTH_CARDS.feishu.okDesc, AUTH_CARDS.feishu.okBtn, () => {
          window.open(AUTH_CARDS.feishu.okLink, '_blank');
        });
      } else if (data.feishu_configured === 2) {
        this._renderCard('feishu', 'warn', AUTH_CARDS.feishu.label, AUTH_CARDS.feishu.warnDesc, AUTH_CARDS.feishu.warnBtn, () => {
          window.open(AUTH_CARDS.feishu.warnLink, '_blank');
        });
      }

      if (data.github_configured === 1) {
        this._renderCard('github', 'ok', AUTH_CARDS.github.label, AUTH_CARDS.github.okDesc, AUTH_CARDS.github.okBtn, () => {
          window.open(AUTH_CARDS.github.okLink, '_blank');
        });
      } else if (data.github_configured === 2) {
        this._renderCard('github', 'warn', AUTH_CARDS.github.label, AUTH_CARDS.github.warnDesc, AUTH_CARDS.github.warnBtn, () => {
          window.open(AUTH_CARDS.github.warnLink, '_blank');
        });
      }

      this._checkTotalStatus();
    } catch (e) {
      console.error('[status-cards] 加载授权状态失败:', e);
    }
  }

  // ========== 总状态 ==========

  _checkTotalStatus() {
    if (!this.config.onStatusChange) return;

    // 账号
    const accountOk = this._accountState === 'ok';

    // CLI
    const cliOk = longCliClient.status === CLI_STATUS.ONLINE;

    // 授权卡片
    const authCards = this.statusBarEl.querySelectorAll('.status-card-auth');
    let authOk = true;
    authCards.forEach((el) => {
      if (!el.classList.contains('status-card-ok')) {
        authOk = false;
      }
    });

    this.config.onStatusChange(accountOk && cliOk && authOk);
  }

  // ========== 业务卡片 ==========

  _renderBusinessCards() {
    (this.config.businessCards || []).forEach((card, i) => {
      const id = 'biz_' + i;
      if (card.btnLink) {
        this._renderCard(id, 'ok', card.label, card.value, card.btnText || '详情', () => {
          if (card.btnLink) window.open(card.btnLink, '_blank');
        }, card.icon);
      } else {
        this._renderCard(id, 'ok', card.label, card.value, null, null, card.icon);
      }
    });
  }

  // ========== 通用卡片渲染 ==========

  _renderCard(id, state, title, desc, btnText, btnAction, cardIcon) {
    let el = this.statusBarEl.querySelector('#card-' + id);

    if (!el) {
      el = document.createElement('div');
      el.className = 'status-card';
      el.id = 'card-' + id;
      el.innerHTML =
        '<div class="status-card-icon"></div>' +
        '<div class="status-card-body">' +
          '<div class="status-card-title"></div>' +
          '<div class="status-card-desc"></div>' +
        '</div>' +
        '<button class="status-card-btn" style="display:none"></button>';
      // 按固定顺序插入授权卡片，业务卡片追加到末尾
      const order = ['account', 'cli', 'feishu', 'github'];
      const idx = order.indexOf(id);
      if (idx >= 0) {
        const children = this.statusBarEl.children;
        let inserted = false;
        for (let i = 0; i < children.length; i++) {
          const childId = children[i].id.replace('card-', '');
          const childIdx = order.indexOf(childId);
          if (childIdx > idx) {
            this.statusBarEl.insertBefore(el, children[i]);
            inserted = true;
            break;
          }
        }
        if (!inserted) this.statusBarEl.appendChild(el);
      } else {
        this.statusBarEl.appendChild(el);
      }
    }

    // 标记是否为授权卡片（账号和业务卡片不算）
    if (id !== 'account' && !id.startsWith('biz_')) {
      el.classList.add('status-card-auth');
    }

    // 图标：业务卡片用传入图标，授权区统一 ✅/❌
    const iconEl = el.querySelector('.status-card-icon');
    iconEl.textContent = cardIcon || (state === 'ok' ? '✅' : '❌');

    // 样式
    el.className = 'status-card' +
      (state === 'error' ? ' status-card-error' : state === 'ok' ? ' status-card-ok' : ' status-card-warn');
    if (id !== 'account' && !id.startsWith('biz_')) {
      el.classList.add('status-card-auth');
    }

    // 标题
    // 标题：title (desc)，不再单独渲染desc节点
    const titleEl = el.querySelector('.status-card-title');
    titleEl.textContent = desc ? `${title} (${desc})` : title;

    // 按钮
    const btnEl = el.querySelector('.status-card-btn');
    if (btnText && btnAction) {
      btnEl.textContent = btnText;
      btnEl.style.display = '';
      btnEl.onclick = btnAction;
    } else {
      btnEl.style.display = 'none';
      btnEl.onclick = null;
    }
  }
}

export { StatusCards };
