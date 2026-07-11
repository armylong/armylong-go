import { Auth } from '/static/_common/auth.js';
import { longCliClient, CLI_STATUS, CLI_MSG_TYPE } from '/static/_common/long-cli/client.js';

// 龙的CLI - 终端UI组件
// 使用 xterm.js 实现真实终端体验
// WS通信通过 longCliClient（SharedWorker共享连接）

class LongCli {
    constructor() {
        this._container = null;
        this._term = null;
        this._fitAddon = null;
        this._status = CLI_STATUS.OFFLINE;
        this._agentInfo = null;
        this._agentServer = null;
        this._resizeObserver = null;
        // 绑定回调，方便取消订阅
        this._onStatusChange = this._onStatusChange.bind(this);
        this._onShellOutput = this._onShellOutput.bind(this);
    }

    // ========== 生命周期 ==========

    // 初始化：渲染UI到容器，连接SharedWorker，订阅消息
    init(container) {
        this._container = container;
        this._renderUI();
        this._initTerminal();

        // 连接SharedWorker并建立WS
        longCliClient.connect();

        // 获取服务器配置（server、cdn、bootstrap）
        this._loadAgentServer();

        // 订阅状态变更
        longCliClient.onStatusChange(this._onStatusChange);

        // 订阅shell输出
        longCliClient.on(CLI_MSG_TYPE.SHELL_OUTPUT, this._onShellOutput);

        // 订阅一次性命令结果
    }

    // 销毁：取消订阅，清理DOM（不断开WS，WS由SharedWorker管理）
    destroy() {
        // 取消订阅
        longCliClient.offStatusChange(this._onStatusChange);
        longCliClient.off(CLI_MSG_TYPE.SHELL_OUTPUT, this._onShellOutput);

        if (this._term) {
            this._term.dispose();
            this._term = null;
        }
        if (this._resizeObserver) {
            this._resizeObserver.disconnect();
            this._resizeObserver = null;
        }
        if (this._container) {
            this._container.innerHTML = '';
            this._container = null;
        }
    }

    // ========== xterm.js ==========

    _initTerminal() {
        const termContainer = this._container.querySelector('#cliTerminal');
        if (!termContainer) return;

        // 创建 xterm.js 终端实例
        this._term = new Terminal({
            cursorBlink: true,
            fontSize: 14,
            fontFamily: "'Menlo', 'Monaco', 'Courier New', monospace",
            theme: {
                background: '#1e1e2e',
                foreground: '#d4d4d4',
                cursor: '#d4d4d4',
                selectionBackground: '#3d3d5c',
                black: '#1e1e2e',
                red: '#f38ba8',
                green: '#a6e3a1',
                yellow: '#f9e2af',
                blue: '#89b4fa',
                magenta: '#cba6f7',
                cyan: '#94e2d5',
                white: '#d4d4d4',
                brightBlack: '#585b70',
                brightRed: '#f38ba8',
                brightGreen: '#a6e3a1',
                brightYellow: '#f9e2af',
                brightBlue: '#89b4fa',
                brightMagenta: '#cba6f7',
                brightCyan: '#94e2d5',
                brightWhite: '#e0e0e0'
            },
            allowProposedApi: true
        });

        // 加载 fit 插件（自适应容器大小）
        this._fitAddon = new FitAddon.FitAddon();
        this._term.loadAddon(this._fitAddon);

        // 打开终端
        this._term.open(termContainer);

        // 自适应大小
        this._fitAddon.fit();

        // 监听窗口大小变化
        this._resizeObserver = new ResizeObserver(() => {
            if (this._fitAddon) {
                this._fitAddon.fit();
                // 同步pty窗口大小
                if (this._term && this._status === CLI_STATUS.ONLINE) {
                    longCliClient.sendShellResize(this._term.cols, this._term.rows);
                }
            }
        });
        this._resizeObserver.observe(termContainer);

        // 监听终端输入（按键），通过client发送给Agent
        this._term.onData((data) => {
            longCliClient.sendShellInput(data);
        });
    }

    // ========== 消息回调 ==========

    _onStatusChange(status, agentInfo) {
        this._status = status;
        this._agentInfo = agentInfo;
        this._updateStatusBar();

        // Agent上线时发空输入，发resize信号触发shell重绘prompt，让prompt显示出来
        if (status === CLI_STATUS.ONLINE) {
            if (!this._shellInited) {
                this._shellInited = true;
                longCliClient.sendShellInput('');
            } else {
                longCliClient.sendShellResize(this._term.cols, this._term.rows);
            }
        }
    }

    _onShellOutput(data) {
        if (!data || !this._term) return;
        const content = data.content || '';
        if (!content) return;

        // base64解码原始字节，写入xterm.js
        try {
            const binary = atob(content);
            const bytes = new Uint8Array(binary.length);
            for (let i = 0; i < binary.length; i++) {
                bytes[i] = binary.charCodeAt(i);
            }
            const decoder = new TextDecoder();
            const text = decoder.decode(bytes);
            this._term.write(text);
        } catch (e) {
            // 解码失败时直接写入原文
            this._term.write(content);
        }
    }


    // ========== UI渲染 ==========

    _renderUI() {
        this._container.innerHTML =
            '<div class="cli-panel">' +
                '<div class="cli-status-bar">' +
                    '<span class="cli-status-dot" id="cliStatusDot"></span>' +
                    '<span class="cli-status-text" id="cliStatusText">离线</span>' +
                    '<button class="cli-uninstall-btn" id="cliUninstallBtn" style="display:none">卸载</button>' +
                    '<span class="cli-agent-info" id="cliAgentInfo"></span>' +
                '</div>' +
                '<div class="cli-install-bar" id="cliInstallBar">' +
                    '<button class="cli-copy-btn" id="cliCopyBtn">复制</button>' +
                    '<label class="cli-autostart-label">' +
                        '<input type="checkbox" id="cliAutostartCheck" checked>' +
                        '<span>自启动</span>' +
                    '</label>' +
                    '<code class="cli-install-cmd" id="cliInstallCmd"></code>' +
                '</div>' +
                '<div class="cli-terminal" id="cliTerminal"></div>' +
            '</div>';

        this._setupInstallBar();
        this._setupUninstallBtn();
        this._updateStatusBar();
    }

    // 设置安装命令栏事件
    _setupInstallBar() {
        const checkbox = this._container.querySelector('#cliAutostartCheck');
        const copyBtn = this._container.querySelector('#cliCopyBtn');

        checkbox.addEventListener('change', () => this._updateInstallCmd());

        copyBtn.addEventListener('click', () => {
            const cmd = this._buildInstallCmd(false);
            const onCopied = () => {
                copyBtn.textContent = '已复制';
                copyBtn.classList.add('copied');
                setTimeout(() => {
                    copyBtn.textContent = '复制';
                    copyBtn.classList.remove('copied');
                }, 2000);
            };
            if (navigator.clipboard && navigator.clipboard.writeText) {
                navigator.clipboard.writeText(cmd).then(onCopied);
            } else {
                const ta = document.createElement('textarea');
                ta.value = cmd;
                ta.style.position = 'fixed';
                ta.style.opacity = '0';
                document.body.appendChild(ta);
                ta.select();
                document.execCommand('copy');
                document.body.removeChild(ta);
                onCopied();
            }
        });
    }

    // 设置卸载按钮事件
    _setupUninstallBtn() {
        const btn = this._container.querySelector('#cliUninstallBtn');
        if (!btn) return;
        btn.addEventListener('click', () => {
            if (!confirm('\n确认卸载 long-cli \n这将停止并删除本地程序和全部配置。')) return;
            longCliClient.sendUninstall();
            btn.textContent = '卸载中...';
            btn.disabled = true;
        });
    }

    // 获取服务器配置（带sessionStorage缓存）
    async _loadAgentServer() {
        let cached = sessionStorage.getItem('agentServer');
        if (cached) {
            this._agentServer = JSON.parse(cached);
            return;
        }
        try {
            const result = await Auth.fetchApi('/long_cli', 'getAgentServer', {});
            this._agentServer = result.data;
            sessionStorage.setItem('agentServer', JSON.stringify(result.data));
            // 如果当前是离线状态，更新安装命令
            if (this._status === CLI_STATUS.OFFLINE) {
                this._updateInstallCmd();
            }
        } catch (e) {}
    }

    // 构建安装命令，masked=true 显示***，masked=false 用真实token（用于复制）
    _buildInstallCmd(masked = true) {
        const token = Auth.getToken() || '';
        const displayToken = masked ? '***' : token;
        const checkbox = this._container.querySelector('#cliAutostartCheck');
        const autostart = checkbox ? checkbox.checked : true;
        const autostartArg = autostart ? ' --autostart' : '';
        // 从接口获取的配置，未拿到时用 fallback
        const server = this._agentServer?.server || location.host;
        const cdn = this._agentServer?.cdn || `${location.origin}/static/long-cli/_index/assets/shell`;
        const bootstrap = this._agentServer?.bootstrap || `${cdn}/long-cli-bootstrap.sh`;
        return `curl -fsSL ${bootstrap} | bash -s -- --server=${server} --cdn=${cdn}${autostartArg} --token=${displayToken}`;
    }

    // 更新安装命令显示
    _updateInstallCmd() {
        const cmdEl = this._container.querySelector('#cliInstallCmd');
        if (cmdEl) {
            cmdEl.textContent = this._buildInstallCmd(true);
        }
    }

    _updateStatusBar() {
        if (!this._container) return;

        const dot = this._container.querySelector('#cliStatusDot');
        const text = this._container.querySelector('#cliStatusText');
        const info = this._container.querySelector('#cliAgentInfo');
        const installBar = this._container.querySelector('#cliInstallBar');
        const uninstallBtn = this._container.querySelector('#cliUninstallBtn');

        if (!dot) return;

        dot.className = 'cli-status-dot ' + this._status;

        switch (this._status) {
            case CLI_STATUS.ONLINE:
                text.textContent = '在线';
                info.textContent = (this._agentInfo?.os || '') + '/' + (this._agentInfo?.arch || '') + '  v' + (this._agentInfo?.version || '');
                if (installBar) installBar.style.display = 'none';
                if (uninstallBtn) {
                    uninstallBtn.style.display = '';
                    uninstallBtn.textContent = '卸载';
                    uninstallBtn.disabled = false;
                }
                break;
            case CLI_STATUS.OFFLINE:
                text.textContent = '离线 · 在系统终端中执行以下命令连接SHELL (允许查找本地网络中的设备)';
                info.textContent = '';
                if (installBar) {
                    installBar.style.display = 'flex';
                    this._updateInstallCmd();
                }
                if (uninstallBtn) uninstallBtn.style.display = 'none';
                break;
            case CLI_STATUS.UPDATING:
                text.textContent = '更新中';
                info.textContent = '';
                if (installBar) installBar.style.display = 'none';
                if (uninstallBtn) uninstallBtn.style.display = 'none';
                break;
        }
    }
}

// 全局单例
export const longCli = new LongCli();
