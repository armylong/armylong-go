package long_cli

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

// Shell 持久交互式shell，使用 pty 驱动用户默认shell
type Shell struct {
	cmd      *exec.Cmd
	ptmx     *os.File // pty 主端，用于读写
	mu       sync.Mutex
	onOutput func(content string) // 输出回调（base64编码的原始字节）
	onExit   func()               // shell退出回调
}

// getDefaultShell 获取用户默认shell，兜底 /bin/bash
func getDefaultShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/bash"
}

// NewShell 创建并启动持久shell
func NewShell(onOutput func(string), onExit func()) (*Shell, error) {
	s := &Shell{
		onOutput: onOutput,
		onExit:   onExit,
	}
	if err := s.start(); err != nil {
		return nil, err
	}
	return s, nil
}

// start 通过 pty 启动用户默认shell的交互模式
func (s *Shell) start() error {
	shell := getDefaultShell()
	s.cmd = exec.Command(shell, "-i")

	// 设置终端环境变量，vim等程序依赖TERM确定终端能力
	s.cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	// 用 pty 启动，shell 会认为自己连着真正的终端
	ptmx, err := pty.Start(s.cmd)
	if err != nil {
		return fmt.Errorf("启动pty失败: %w", err)
	}
	s.ptmx = ptmx

	// 设置初始窗口大小
	pty.Setsize(ptmx, &pty.Winsize{
		Cols: 80,
		Rows: 24,
	})

	// 读取 pty 原始输出，以base64编码回调
	go s.readOutput()

	return nil
}

// readOutput 持续读取pty输出，base64编码后回调
func (s *Shell) readOutput() {
	buf := make([]byte, 4096)
	for {
		n, err := s.ptmx.Read(buf)
		if n > 0 && s.onOutput != nil {
			// base64编码原始字节，保证WS传输安全
			s.onOutput(base64.StdEncoding.EncodeToString(buf[:n]))
		}
		if err != nil {
			// pty关闭或shell退出
			break
		}
	}

	if s.onExit != nil {
		s.onExit()
	}
}

// WriteInput 往 pty 写入原始按键输入（不追加换行）
func (s *Shell) WriteInput(input string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ptmx == nil {
		return fmt.Errorf("shell未启动")
	}

	_, err := io.WriteString(s.ptmx, input)
	return err
}

// Resize 调整pty窗口大小，前端resize时调用
func (s *Shell) Resize(cols, rows uint16) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ptmx == nil {
		return fmt.Errorf("shell未启动")
	}

	return pty.Setsize(s.ptmx, &pty.Winsize{
		Cols: cols,
		Rows: rows,
	})
}

// Close 关闭 shell 进程
func (s *Shell) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ptmx != nil {
		s.ptmx.Close()
		s.ptmx = nil
	}
	if s.cmd != nil && s.cmd.Process != nil {
		s.cmd.Process.Kill()
		s.cmd.Wait()
		s.cmd = nil
	}
}
