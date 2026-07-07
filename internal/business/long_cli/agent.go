package long_cli

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"sync"
	"time"

	wsconfig "github.com/armylong/armylong-go/internal/common/config/ws_config"
	libWs "github.com/armylong/go-library/service/websocket"
	"github.com/denisbrodbeck/machineid"
	"github.com/gorilla/websocket"
)

// 退出码约定
const (
	AgentExitCodeNormal    = 0  // 正常退出 没显式调，进程自然退出时就是 0
	AgentExitCodeUpdate    = 42 // 需要更新 handleUpdate() 里调了
	AgentExitCodeRestart   = 43 // 需要重启 预留的——比如以后 Agent 检测到配置变了，不需要更新二进制，只需要重启进程就能生效的场景。
	AgentExitCodeUninstall = 99 // 卸载
)

// 重连参数
const (
	reconnectBaseDelay = 4 * time.Second  // 指数退避起始延迟
	reconnectMaxDelay  = 30 * time.Second // 指数退避上限
	writeTimeout       = 10 * time.Second // 写超时
	heartbeatInterval  = 30 * time.Second // 心跳间隔
)

// wsMessage WS消息结构
type wsMessage struct {
	From string          `json:"from"` // 发送者
	To   string          `json:"to"`   // 接收者
	Type string          `json:"type"` // 消息类型
	Data json.RawMessage `json:"data"` // 消息数据
}

// messageHandler 消息处理函数
type messageHandler func(data json.RawMessage)

// Agent 龙的CLI Agent客户端
type Agent struct {
	server     string
	token      string
	os         string
	machine_id string
	arch       string
	version    string
	conn       *websocket.Conn
	mu         sync.Mutex
	handlers   map[string]messageHandler
	shell      *Shell

	// 当前消息的回复目标（from字段），用于响应时回传
	replyTo string

	// 重连状态
	reconnectAttempts int
}

// NewAgent 创建Agent实例
func NewAgent(server, token string) *Agent {
	machineId, err := machineid.ID()
	if err != nil {
		fmt.Printf("[%s] [agent] 获取机器ID失败请重启计算机后重试: %v\n", time.Now().Format(time.DateTime), err)
		return nil
	}
	return &Agent{
		server:     server,
		token:      token,
		os:         runtime.GOOS,
		machine_id: machineId,
		arch:       runtime.GOARCH,
		version:    calcSelfMD5(),
	}
}

// calcSelfMD5 计算自身二进制文件的MD5，用于版本对比
func calcSelfMD5() string {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Printf("[%s] [agent] 获取自身路径失败: %v\n", time.Now().Format(time.DateTime), err)
		return ""
	}

	data, err := os.ReadFile(exePath)
	// 为读取自身二进制失败日志添加时间戳格式化
	if err != nil {
		fmt.Printf("[%s] [agent] 读取自身二进制失败: %v\n", time.Now().Format(time.DateTime), err)
		return ""
	}

	hash := md5.Sum(data)
	return hex.EncodeToString(hash[:])
}

// RegisterHandler 注册消息处理函数
func (a *Agent) RegisterHandler(msgType string, handler messageHandler) {
	if a.handlers == nil {
		a.handlers = make(map[string]messageHandler)
	}
	a.handlers[msgType] = handler
}

// Run 启动Agent，包含自动重连
func (a *Agent) Run() {
	// 注册消息处理函数
	a.RegisterHandler(wsconfig.WsTypeLongCliCommand, a.handleCommand)
	a.RegisterHandler(wsconfig.WsTypeLongCliShellInput, a.handleShellInput)
	a.RegisterHandler(wsconfig.WsTypeLongCliShellResize, a.handleResize)
	a.RegisterHandler(wsconfig.WsTypeLongCliUpdate, a.handleUpdate)
	a.RegisterHandler(wsconfig.WsTypeLongCliUninstall, a.handleUninstall)

	for {
		exitCode, err := a.connectAndServe()
		if err != nil {
			if exitCode == AgentExitCodeUninstall {
				fmt.Printf("[%s] [agent] 连接失败: %s\n", time.Now().Format(time.DateTime), err.Error())
				os.Exit(exitCode)
			}
			fmt.Printf("[%s] [agent] 连接断开: %v\n", time.Now().Format(time.DateTime), err)
		}

		// 指数退避重连
		delay := a.reconnectDelay()
		fmt.Printf("[%s] [agent] %v 后重连...\n", time.Now().Format(time.DateTime), delay)
		time.Sleep(delay)
		a.reconnectAttempts++
	}
}

// connectAndServe 连接并服务，返回断开原因
func (a *Agent) connectAndServe() (int, error) {
	url := fmt.Sprintf("ws://%s/ws/long_cli_agent?token=%s&os=%s&machine_id=%s&arch=%s&version=%s",
		a.server, a.token, a.os, a.machine_id, a.arch, a.version)

	fmt.Printf("[%s] [agent] 连接 %s (os=%s machine_id=%s, arch=%s version=%s)\n", time.Now().Format(time.DateTime), a.server, a.os, a.machine_id, a.arch, a.version)

	conn, resp, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		if resp != nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			exitCode := AgentExitCodeNormal
			if resp.StatusCode == http.StatusUnauthorized {
				exitCode = AgentExitCodeUninstall
			}
			return exitCode, fmt.Errorf("%s", string(body))
		}
		return AgentExitCodeNormal, fmt.Errorf("连接失败: %w", err)
	}

	a.mu.Lock()
	a.conn = conn
	a.mu.Unlock()

	// 连接成功，重置重连计数
	a.reconnectAttempts = 0
	fmt.Printf("[%s] [agent] 已连接，等待命令...\n", time.Now().Format(time.DateTime))

	// 启动心跳
	done := make(chan struct{})
	go a.startHeartbeat(done)

	defer func() {
		// 停止心跳
		close(done)
		// 关闭shell
		if a.shell != nil {
			a.shell.Close()
			a.shell = nil
		}
		a.mu.Lock()
		a.conn.Close()
		a.conn = nil
		a.mu.Unlock()
	}()

	// 消息读取循环
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			return AgentExitCodeNormal, err
		}

		var msg wsMessage
		if json.Unmarshal(msgBytes, &msg) != nil {
			continue
		}

		// 记录回复目标，响应时通过 replyTo 回传
		a.replyTo = msg.From

		// 路由到对应的处理函数
		if handler, ok := a.handlers[msg.Type]; ok {
			handler(msg.Data)
		} else {
			fmt.Printf("[%s] [agent] 未知消息类型: %s\n", time.Now().Format(time.DateTime), msg.Type)
		}
	}
}

// reconnectDelay 计算指数退避延迟：1s, 2s, 4s, 8s, 16s, 30s, 30s...
func (a *Agent) reconnectDelay() time.Duration {
	delay := reconnectBaseDelay
	for i := 0; i < a.reconnectAttempts; i++ {
		delay *= 2
		if delay >= reconnectMaxDelay {
			delay = reconnectMaxDelay
			break
		}
	}
	return delay
}

// startHeartbeat 定时发送心跳，防止服务端读超时断开
func (a *Agent) startHeartbeat(done <-chan struct{}) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			a.sendTo(wsconfig.MsgRoleServer, libWs.WsTypePing, nil)
			// fmt.Printf("[%s] [agent] 发送心跳\n", time.Now().Format(time.DateTime))
		}
	}
}

// handleUpdate 处理更新通知
func (a *Agent) handleUpdate(_ json.RawMessage) {
	fmt.Printf("[%s] [agent] 收到更新通知，退出码42\n", time.Now().Format(time.DateTime))
	a.mu.Lock()
	if a.conn != nil {
		a.conn.Close()
	}
	a.mu.Unlock()
	os.Exit(AgentExitCodeUpdate)
}

// handleUninstall 处理卸载通知
func (a *Agent) handleUninstall(_ json.RawMessage) {
	fmt.Printf("[%s] [agent] 收到卸载通知，退出码99\n", time.Now().Format(time.DateTime))
	a.mu.Lock()
	if a.conn != nil {
		a.conn.Close()
	}
	a.mu.Unlock()
	os.Exit(AgentExitCodeUninstall)
}

// startShell 启动持久shell
func (a *Agent) startShell() {
	if a.shell != nil {
		a.shell.Close()
	}

	shell, err := NewShell(
		func(content string) {
			a.sendShellOutput(content)
		},
		func() {
			fmt.Printf("[%s] [agent] shell已退出，正在重启...\n", time.Now().Format(time.DateTime))
			a.startShell()
		},
	)
	if err != nil {
		fmt.Printf("[%s] [agent] 启动shell失败: %v\n", time.Now().Format(time.DateTime), err)
		return
	}
	a.shell = shell
	fmt.Printf("[%s] [agent] shell已启动\n", time.Now().Format(time.DateTime))
}

// send 发送WS消息（线程安全），发送到 replyTo 指定的目标
func (a *Agent) send(msgType string, data json.RawMessage) {
	a.sendTo(a.replyTo, msgType, data)
}

// sendTo 发送WS消息到指定目标（线程安全）
func (a *Agent) sendTo(to string, msgType string, data json.RawMessage) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.conn == nil {
		return
	}

	msg := wsMessage{
		From: wsconfig.MsgRoleAgent,
		To:   to,
		Type: msgType,
		Data: data,
	}
	msgBytes, _ := json.Marshal(msg)

	a.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	a.conn.WriteMessage(websocket.TextMessage, msgBytes)
}

// sendOutput 发送实时输出（一次性命令模式，带msg_id）
func (a *Agent) sendOutput(msgID string, content string) {
	data, _ := json.Marshal(map[string]string{
		"msg_id":  msgID,
		"content": content,
	})
	a.send(wsconfig.WsTypeLongCliCommandResult, data)
}

// sendShellOutput 发送实时输出（终端模式，base64编码的原始字节）
func (a *Agent) sendShellOutput(content string) {
	data, _ := json.Marshal(map[string]string{
		"content": content,
	})
	a.send(wsconfig.WsTypeLongCliShellOutput, data)
}

// sendResult 发送执行结果
func (a *Agent) sendResult(msgID string, exitCode int, output string) {
	data, _ := json.Marshal(map[string]any{
		"msg_id":    msgID,
		"exit_code": exitCode,
		"output":    output,
	})
	a.send(wsconfig.WsTypeLongCliCommandResult, data)
}

// RunAgent 启动Agent的入口函数
func RunAgent(server, token string) {
	if token == "" {
		fmt.Printf("[%s] [agent] 缺少token参数，用法: long-cli agent --server localhost --token xxx\n", time.Now().Format(time.DateTime))
		os.Exit(1)
	}

	agent := NewAgent(server, token)
	agent.Run()
}
