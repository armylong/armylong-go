package longcliwork

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	longcliConfig "github.com/armylong/armylong-go/internal/common/config/long_cli"
	"github.com/armylong/go-library/service/httpx"
)

// apiResponse longgin 统一响应格式
type apiResponse struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// RequestAPI 发送 JSON POST 请求到服务器，自动携带 agent token 认证
// server: 服务器地址（如 192.168.1.14）
// path: 接口路径（如 /long_work/submitTask）
// body: 请求体（会被 JSON 序列化）
// 返回 longgin 响应中的 data 字段
func RequestAPI(server, path string, body interface{}) (json.RawMessage, error) {
	// 读取本地 agent token
	token, err := os.ReadFile(longcliConfig.TokenPath)
	if err != nil {
		return nil, fmt.Errorf("读取 token 失败: %w", err)
	}

	// 序列化请求体
	var bodyBytes []byte
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败: %w", err)
		}
	}

	// 发送请求
	url := fmt.Sprintf("http://%s%s", server, path)
	resp, err := httpx.PostWithHeader(url, bodyBytes, map[string]string{
		"Content-Type":  "application/json;charset=UTF-8",
		"Authorization": string(token),
	})
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}

	// 解析响应
	var result apiResponse
	if err := json.Unmarshal(resp.Data, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.Code != 0 {
		return nil, fmt.Errorf("%s", result.Message)
	}

	return result.Data, nil
}

// readToken 读取本地 agent token（公共方法，供 upload_file.go 等复用）
func readToken() (string, error) {
	token, err := os.ReadFile(longcliConfig.TokenPath)
	if err != nil {
		return "", fmt.Errorf("读取 token 失败: %w", err)
	}
	return string(token), nil
}

const (
	SystemHomeName  = "works"    // 系统总目录名
	TaskHomeName    = "tasks"    // 任务目录名
	VersionFileName = ".version" // 版本文件名
)

// 获取工作目录路径
func GetWorkHomePath(workHome string) string {
	// 系统总目录 绝对路径
	systemHomePathAbs := filepath.Join(os.Getenv("HOME"), SystemHomeName)
	// 工作目录路径
	return filepath.Join(systemHomePathAbs, workHome)
}

// 获取任务目录路径
func GetTaskHomePath(workHome string, taskId int64) string {
	// 系统总目录 绝对路径
	workHomePath := GetWorkHomePath(workHome)
	// 任务空间名
	taskSpaceName := fmt.Sprintf("task_%s_%d", time.Now().Format("20060102"), taskId)
	// 任务目录路径 绝对路径
	return filepath.Join(workHomePath, TaskHomeName, taskSpaceName)
}
