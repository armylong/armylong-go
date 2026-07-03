import { Auth } from '/static/_common/auth.js';

class Sidebar {
  constructor(config) {
    this.config = {
      namespace: '',
      themeColor: '#667eea',
      title: '',
      subTitle: '',
      icon: '',
      minWidth: 200,
      maxWidth: 480,
      defaultWidth: 260,
      items: []
    };
    Object.assign(this.config, config);

    this.sidebarEl = null;
    this.mainContentEl = null;
    this.resizeHandleEl = null;
    this.isResizing = false;
    // key:父菜单ID  value:标准化节点数组
    this.formatCache = new Map();

    this.init();
  }

  init() {
    this.injectCSS();
    this.createContainer();
    this.setupTheme();
    this.renderMenuGroup(0, this.sidebarEl.querySelector('.sidebar-nav'));
    this.setupResize();
  }

  injectCSS() {
    const linkExist = document.querySelector('link[href="/static/_common/admin/sidebar.css"]');
    if (linkExist) return;
    const link = document.createElement('link');
    link.rel = 'stylesheet';
    link.href = '/static/_common/admin/sidebar.css';
    document.head.appendChild(link);
  }

  createContainer() {
    this.sidebarEl = document.createElement('aside');
    this.sidebarEl.id = 'admin-sidebar';
    this.sidebarEl.className = 'admin-sidebar';
    document.body.prepend(this.sidebarEl);

    // 业务方已写 .admin-main 则直接复用，否则创建并搬入所有内容
    this.mainContentEl = document.querySelector('.admin-main');
    if (!this.mainContentEl) {
      this.mainContentEl = document.createElement('main');
      this.mainContentEl.id = 'admin-main';
      this.mainContentEl.className = 'admin-main';
      const children = [...document.body.children].filter(c => c !== this.sidebarEl);
      document.body.appendChild(this.mainContentEl);
      children.forEach(c => this.mainContentEl.appendChild(c));
    }

    this.sidebarEl.innerHTML = `
      <div class="sidebar-header">${this.renderHeader()}</div>
      <nav class="sidebar-nav" data-parent-id="0"></nav>
      <div class="sidebar-resize-handle" id="sidebar-resize-handle"></div>
    `;
    this.resizeHandleEl = this.sidebarEl.querySelector('#sidebar-resize-handle');
  }

  setupTheme() {
    document.documentElement.style.setProperty('--sidebar-theme', this.config.themeColor);
    document.documentElement.style.setProperty('--sidebar-width', `${this.config.defaultWidth}px`);
  }

  getCacheKey(key) {
    return `sidebar:${this.config.namespace}:${key}`;
  }
  getCache(key) {
    try {
      const str = localStorage.getItem(this.getCacheKey(key));
      return str ? JSON.parse(str) : null;
    } catch { return null; }
  }
  setCache(key, data) {
    try { localStorage.setItem(this.getCacheKey(key), JSON.stringify(data)); } catch { }
  }
  removeCache(key) {
    try { localStorage.removeItem(this.getCacheKey(key)); } catch { }
  }

  // ===================== 核心1：格式化（无限递归，每层保留原始子配置） =====================
  async formatMenuNodes(rawList) {
    const result = [];
    for (const raw of rawList) {
      if (raw.type !== 'dynamic') {
        // 静态菜单：保存原始子items
        const node = this.toStandardNode(raw, raw.items || []);
        if (Array.isArray(raw.items) && raw.items.length) {
          node.childNodes = await this.formatMenuNodes(raw.items);
        }
        result.push(node);
        continue;
      }

      // 动态菜单
      const { cacheKey, api, params = {}, transform } = raw;
      let apiData = this.getCache(cacheKey);
      if (!apiData) {
        try {
          const { baseUrl, action } = this.splitApiPath(api);
          const res = await Auth.fetchApi(baseUrl, action, params);
          apiData = res.data ?? [];
          if (typeof transform === 'function') apiData = transform(apiData);
          this.setCache(cacheKey, apiData);
        } catch (err) {
          console.error(`动态菜单[${cacheKey}]加载失败`, err);
          apiData = [];
        }
      }

      // 动态转换出来的每一条，携带自身原始items
      for (const item of apiData) {
        const node = this.toStandardNode(item, item.items || []);
        if (Array.isArray(item.items) && item.items.length) {
          node.childNodes = await this.formatMenuNodes(item.items);
        }
        result.push(node);
      }
    }
    return result;
  }

  /**
   * 构建标准节点，关键：存入 childRaw 原始子配置数组
   * @param rawItem 单层原始item
   * @param childRawItems 当前item的原始items数组
   */
  toStandardNode(rawItem, childRawItems) {
    return {
      id: rawItem.id,
      label: rawItem.label,
      icon: rawItem.icon ?? '',
      href: rawItem.href ?? '',
      childRaw: childRawItems, // 原始未格式化items，用于下一层渲染格式化
      childNodes: [],         // 格式化完成后的标准子节点
      hasChild: !!(childRawItems && childRawItems.length)
    };
  }

  splitApiPath(apiStr) {
    const arr = apiStr.split('/').filter(Boolean);
    if (arr.length < 2) return { baseUrl: apiStr, action: '' };
    const action = arr.pop();
    return { baseUrl: '/' + arr.join('/'), action };
  }

  // ===================== 核心2：渲染（无限层级通用，只依赖childRaw） =====================
  async renderMenuGroup(parentId, container) {
    let rawSource = [];
    if (parentId === 0) {
      // 根层级直接取全局配置原始items
      rawSource = this.config.items;
    } else {
      // 非根层级：从缓存找到父节点，读取【原始子配置】childRaw
      const rootNodes = this.formatCache.get(0) || [];
      const parentNode = this.findNodeById(rootNodes, parentId);
      if (!parentNode) return;
      rawSource = parentNode.childRaw;
    }

    const stdList = await this.formatMenuNodes(rawSource);
    this.formatCache.set(parentId, stdList);

    let html = '';
    const indent = parentId === 0 ? '12px' : '28px';
    stdList.forEach(node => html += this.renderSingleItem(node, parentId));

    container.innerHTML = `<ul class="sidebar-item-group" style="padding-left:${indent}">${html}</ul>`;
    this.bindClickEvent(container);
    this.markActiveRoute(container);
  }

  renderSingleItem(node, parentId) {
    const iconDom = node.icon ? this.renderIcon(node.icon) : '';
    const arrowDom = node.hasChild ? '<span class="sidebar-item-arrow">▶</span>' : '';
    const activeCls = this.matchCurrentUrl(node.href) ? ' active' : '';
    return `
      <li class="sidebar-item-wrapper" data-parent-id="${parentId}" data-node-id="${node.id}">
        <div class="sidebar-item ${activeCls}" data-has-child="${node.hasChild}" data-node-id="${node.id}">
          ${iconDom}
          <span class="sidebar-item-label">${node.label}</span>
          ${arrowDom}
        </div>
        <div class="sidebar-child-nav" data-bind-parent-id="${node.id}"></div>
      </li>
    `;
  }

  renderIcon(icon) {
    if (/^https?:\/\//.test(icon)) {
      return `<img src="${icon}" class="sidebar-header-icon" alt="icon">`;
    }
    return `<span class="sidebar-header-icon">${icon}</span>`;
  }

  bindClickEvent(wrapDom) {
    const itemEls = wrapDom.querySelectorAll('.sidebar-item');
    itemEls.forEach(el => {
      el.onclick = async e => {
        e.stopPropagation();
        const nodeId = el.dataset.nodeId;
        console.log('点击节点ID：', nodeId);

        const hasChild = el.dataset.hasChild === 'true';
        if (!hasChild) {
          const targetNode = this.findNodeInAllTree(nodeId);
          console.log('找到菜单节点：', targetNode);
          if (!targetNode?.href) {
            console.log('无跳转地址');
            return;
          }
          // 当前页面和菜单地址一样，直接退出不刷新
          const tempA = document.createElement('a');
          tempA.href = targetNode.href;
          if (tempA.pathname === location.pathname && tempA.search === location.search) {
            return;
          }
          console.log('跳转地址：', targetNode.href);
          window.location.assign(targetNode.href);
          return;
        }

        const wrapper = el.closest('.sidebar-item-wrapper');
        const childBox = wrapper.querySelector(`.sidebar-child-nav[data-bind-parent-id="${nodeId}"]`);
        const isOpened = childBox.innerHTML.trim() !== '';
        if (isOpened) {
          childBox.innerHTML = '';
          el.classList.remove('expanded');
        } else {
          await this.renderMenuGroup(nodeId, childBox);
          el.classList.add('expanded');
        }
      };
    });
  }

  markActiveRoute(wrapDom) {
    wrapDom.querySelectorAll('.sidebar-item').forEach(item => {
      const nodeId = item.dataset.nodeId;
      const parentWrapper = item.closest('.sidebar-item-wrapper');
      const parentNodes = this.formatCache.get(parentWrapper.dataset.parentId) || [];
      const node = this.findNodeById(parentNodes, nodeId);
      if (node && this.matchCurrentUrl(node.href)) item.classList.add('active');
    });
  }

  matchCurrentUrl(href) {
    if (!href) return false;
    const tempA = document.createElement('a');
    tempA.href = href;
    return tempA.pathname === location.pathname && tempA.search === location.search;
  }

  findNodeInAllTree(targetId, treeNodes = null) {
    const rootTree = treeNodes ?? (this.formatCache.get(0) || []);
    for (const node of rootTree) {
      if (node.id === targetId) return node;
      if (node.hasChild) {
        const found = this.findNodeInAllTree(targetId, node.childNodes);
        if (found) return found;
      }
    }
    return null;
  }

  // 递归查找节点（无限层级通用）
  findNodeById(nodeList, targetId) {
    for (const node of nodeList) {
      if (node.id === targetId) return node;
      if (node.hasChild) {
        const childResult = this.findNodeById(node.childNodes, targetId);
        if (childResult) return childResult;
      }
    }
    return null;
  }

  renderHeader() {
    const iconDom = this.config.icon ? this.renderIcon(this.config.icon) : '';
    return `
      ${iconDom}
      <div class="sidebar-title-group">
        <h1 class="sidebar-title">${this.config.title}</h1>
        ${this.config.subTitle ? `<span class="sidebar-subtitle">${this.config.subTitle}</span>` : ''}
      </div>
    `;
  }

  setupResize() {
    if (!this.resizeHandleEl) return;
    this.resizeHandleEl.addEventListener('mousedown', e => {
      this.isResizing = true;
      document.addEventListener('mousemove', this.onMouseMove);
      document.addEventListener('mouseup', this.onMouseUp);
      document.body.style.cursor = 'col-resize';
      document.body.style.userSelect = 'none';
      e.preventDefault();
    });
  }
  onMouseMove = e => {
    if (!this.isResizing) return;
    const w = Math.max(this.config.minWidth, Math.min(this.config.maxWidth, e.clientX));
    document.documentElement.style.setProperty('--sidebar-width', `${w}px`);
  };
  onMouseUp = () => {
    this.isResizing = false;
    document.removeEventListener('mousemove', this.onMouseMove);
    document.removeEventListener('mouseup', this.onMouseUp);
    document.body.style.cursor = '';
    document.body.style.userSelect = '';
  };

  async refresh(cacheKey) {
    if (cacheKey) this.removeCache(cacheKey);
    this.formatCache.clear();
    await this.renderMenuGroup(0, this.sidebarEl.querySelector('.sidebar-nav'));
  }

  async clearAllCache() {
    const keys = Object.keys(localStorage).filter(k => k.startsWith(`sidebar:${this.config.namespace}:`));
    keys.forEach(k => localStorage.removeItem(k));
    this.formatCache.clear();
    await this.renderMenuGroup(0, this.sidebarEl.querySelector('.sidebar-nav'));
  }
}

export default Sidebar;