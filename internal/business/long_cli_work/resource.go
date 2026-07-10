package longcliwork

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	longworkConfig "github.com/armylong/armylong-go/internal/common/config/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

type resourceBusiness struct {
}

var ResourceBusiness = &resourceBusiness{}

// WorkHandler 工作处理器接口
type WorkHandler interface {
	CreateTask(ctx context.Context, taskId int64, server string) error
	DeleteTask(ctx context.Context, taskId int64, server string) error
	GetTaskData(ctx context.Context, workHome string, taskId int64, workId int64, tableToken, server string) (ret json.RawMessage, err error)
	GetHashFiles(taskHome string) ([]string, error) // 返回任务里参与hash计算的文件列表, 如果返回空列表, 则任务目录下所有文件都会参与hash计算
}

// 工作处理器注册表
var workHandlers = map[string]WorkHandler{}

// RegisterWorkHandler 注册工作处理器
func RegisterWorkHandler(workHome string, handler WorkHandler) {
	workHandlers[workHome] = handler
}

// 提交任务
// go run ./long-cli long-work submit-task --workHome=solo-coder2 --workId=1 --taskId=38 --tableToken=IaBvbWMNbaUHqrsI0lucHQ4XnGn --server=192.168.1.14 --dataHash=694f51d0b7297cef283c8fb3fa2fc3d3
func (b *resourceBusiness) SubmitTask(ctx context.Context, workHome string, taskId, workId int64, tableToken, dataHash, server string) (err error) {
	// 任务对应的本地资源目录
	taskHome := GetTaskHomePath(workHome, taskId)
	if taskHome == "" {
		return fmt.Errorf("任务目录不能为空")
	}

	// 目录不存在返回错误
	if _, err = os.Stat(taskHome); os.IsNotExist(err) {
		return fmt.Errorf("任务目录不存在 %s", taskHome)
	}

	handler, ok := workHandlers[workHome]
	if !ok {
		return errors.New("未识别的工作")
	}

	task, err := b.getTaskDetail(ctx, taskId, server)
	if err != nil {
		return fmt.Errorf("获取任务详情失败: %w", err)
	}

	if task == nil {
		return fmt.Errorf("任务不存在")
	}

	// 校验 dataHash：如果一致则无需重新上传
	localHash := dataHash
	hashFiles, _ := handler.GetHashFiles(taskHome)
	localHash, err = b.calcFilesMD5(taskHome, hashFiles)
	if err != nil {
		return fmt.Errorf("计算目录哈希失败: %w", err)
	}
	fmt.Printf("任务数据哈希 远程: %s\n", dataHash)
	fmt.Printf("任务数据哈希 本地: %s\n", localHash)
	if dataHash != "" && localHash == dataHash {
		fmt.Println("任务数据未变化，无需重新提交")
		return nil
	}

	taskList, err := handler.GetTaskData(ctx, workHome, taskId, workId, tableToken, server)
	if err != nil {
		return fmt.Errorf("获取任务数据失败: %w", err)
	}
	if taskList == nil {
		return fmt.Errorf("任务数据为空")
	}

	// 提交到服务器
	submitBody := map[string]interface{}{
		"task_id":   taskId,
		"work_id":   workId,
		"data_hash": localHash,
	}
	fmt.Printf("提交任务数据到服务器 %v\n", submitBody)

	submitBody["data"] = taskList

	_, err = RequestAPI(server, "/long_work/submitTask", submitBody)
	if err != nil {
		return fmt.Errorf("提交任务数据失败: %w", err)
	}

	fmt.Println("提交成功")
	return nil
}

// 新建任务目录
func (b *resourceBusiness) CreateTask(ctx context.Context, taskId int64, server string) error {

	task, err := b.getTaskDetail(ctx, taskId, server)
	if err != nil {
		return fmt.Errorf("获取任务详情失败: %w", err)
	}

	if task == nil {
		return fmt.Errorf("任务不存在")
	}

	work, err := b.getWorkDetail(ctx, task.WorkId, server)
	if err != nil {
		return fmt.Errorf("获取工作详情失败: %w", err)
	}

	if work == nil {
		return fmt.Errorf("工作不存在")
	}

	// 工作对应的本地资源目录
	fmt.Printf("工作目录 %s\n", work.Home)

	// 任务对应的本地资源目录
	localPath := GetTaskHomePath(work.Home, taskId)
	if localPath == "" {
		return fmt.Errorf("任务目录不能为空")
	}

	// 确保任务目录存在
	if err := os.MkdirAll(localPath, 0755); err != nil {
		return fmt.Errorf("创建任务目录失败 %s: %w", localPath, err)
	}

	// 更新远程的任务本地路径
	if err := b.updateTaskLocalPath(ctx, taskId, localPath, server); err != nil {
		return fmt.Errorf("更新任务本地路径失败: %w", err)
	}

	handler, ok := workHandlers[work.Home]
	if !ok {
		return nil
	}
	return handler.CreateTask(ctx, taskId, server)
}

// 删除任务目录
func (b *resourceBusiness) DeleteTask(ctx context.Context, taskId int64, server string) error {
	task, err := b.getTaskDetail(ctx, taskId, server)
	if err != nil {
		return fmt.Errorf("获取任务详情失败: %w", err)
	}

	if task == nil {
		return fmt.Errorf("任务不存在")
	}

	work, err := b.getWorkDetail(ctx, task.WorkId, server)
	if err != nil {
		return fmt.Errorf("获取工作详情失败: %w", err)
	}

	if work == nil {
		return fmt.Errorf("工作不存在")
	}

	// 工作对应的本地资源目录
	fmt.Printf("工作目录 %s\n", work.Home)

	// 任务对应的本地资源目录
	taskHome := GetTaskHomePath(work.Home, taskId)
	if taskHome == "" {
		return fmt.Errorf("任务目录不能为空")
	}

	// 删除任务目录
	if err := os.RemoveAll(taskHome); err != nil {
		return fmt.Errorf("删除任务目录失败 %s: %w", taskHome, err)
	}

	handler, ok := workHandlers[work.Home]
	if !ok {
		return nil
	}
	return handler.DeleteTask(ctx, taskId, server)
}

// 从远程同步工作资源(主要是工作流)，有则更新无则创建，不删除本地用户文件
func (b *resourceBusiness) PullWorkResource(ctx context.Context, workHome string) error {
	if workHome == "" {
		return fmt.Errorf("workHome is empty")
	}

	// 工作对应的本地资源目录
	targetDir := GetWorkHomePath(workHome)

	// 工作对应的远程资源目录
	baseURL := fmt.Sprintf("%s/%s", longworkConfig.LongWorkCDNBaseURL, workHome)

	// 版本检查：远程 .version 与本地对比，相同则跳过
	if !b.needUpdate(baseURL, targetDir) {
		return nil
	}

	// 递归下载远程目录到本地
	return b.downloadDir(baseURL, targetDir)
}

// 获取工作详情
func (b *resourceBusiness) getWorkDetail(ctx context.Context, workId int64, server string) (workDetail *longWorkModel.TbLongWork, err error) {
	respData, err := RequestAPI(server, "/long_work/getWork", map[string]interface{}{
		"work_id": workId,
	})
	if err != nil {
		return nil, fmt.Errorf("获取工作详情失败: %w", err)
	}

	workDetail = &longWorkModel.TbLongWork{}
	if err := json.Unmarshal(respData, workDetail); err != nil {
		return nil, fmt.Errorf("解析工作详情失败: %w", err)
	}
	return workDetail, nil
}

// 获取任务详情
func (b *resourceBusiness) getTaskDetail(ctx context.Context, taskId int64, server string) (task *longWorkModel.TbLongWorkTask, err error) {
	respData, err := RequestAPI(server, "/long_work/getTaskDetail", map[string]interface{}{
		"task_id": taskId,
	})
	if err != nil {
		return nil, fmt.Errorf("获取任务详情失败: %w", err)
	}

	task = &longWorkModel.TbLongWorkTask{}
	if err := json.Unmarshal(respData, task); err != nil {
		return nil, fmt.Errorf("解析任务详情失败: %w", err)
	}

	return task, nil
}

// 更新任务本地路径
func (b *resourceBusiness) updateTaskLocalPath(ctx context.Context, taskId int64, localPath string, server string) error {
	_, err := RequestAPI(server, "/long_work/updateTaskLocalPath", map[string]interface{}{
		"task_id":    taskId,
		"local_path": localPath,
	})
	if err != nil {
		return fmt.Errorf("更新任务本地路径失败: %w", err)
	}

	return nil
}

// needUpdate 检查远程 .version 与本地是否不同，不同或不存在则需更新
func (b *resourceBusiness) needUpdate(baseURL, targetDir string) bool {
	remoteVersion, err := b.fetchText(baseURL + "/" + VersionFileName)
	if err != nil {
		// 远程没有 .version 文件，直接下载
		return true
	}

	localVersion, err := os.ReadFile(filepath.Join(targetDir, VersionFileName))
	if err != nil {
		// 本地没有 .version 文件，直接下载
		return true
	}

	return strings.TrimSpace(remoteVersion) != strings.TrimSpace(string(localVersion))
}

// downloadDir 递归下载远程目录到本地
func (b *resourceBusiness) downloadDir(baseURL, targetDir string) error {
	entries, err := b.listDir(baseURL)
	if err != nil {
		return fmt.Errorf("读取目录列表失败 %s: %w", baseURL, err)
	}

	// 确保本地目录存在
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("创建本地目录失败 %s: %w", targetDir, err)
	}

	for _, entry := range entries {
		// 跳过上级目录链接
		if entry == "../" {
			continue
		}

		// entry 是 URL 编码的，URL 用原值，本地文件名用 decode 后的
		entryURL := baseURL + "/" + entry
		decoded, err := url.PathUnescape(strings.TrimSuffix(entry, "/"))
		if err != nil {
			return fmt.Errorf("文件名解码失败 %s: %w", entry, err)
		}
		entryPath := filepath.Join(targetDir, decoded)

		if strings.HasSuffix(entry, "/") {
			// 子目录，递归下载
			if err := b.downloadDir(entryURL, entryPath); err != nil {
				return err
			}
		} else {
			// 文件，直接下载（覆盖）
			if err := b.downloadFile(entryURL, entryPath); err != nil {
				return fmt.Errorf("下载文件失败 %s: %w", entryURL, err)
			}
		}
	}

	return nil
}

// calcFilesMD5 计算文件的 MD5 哈希
// files 为相对路径列表，为空则遍历 taskHome 下所有文件
func (b *resourceBusiness) calcFilesMD5(taskHome string, files []string) (string, error) {
	h := md5.New()

	if len(files) == 0 {
		// 默认遍历全部文件
		var allFiles []string
		err := filepath.Walk(taskHome, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			allFiles = append(allFiles, path)
			return nil
		})
		if err != nil {
			return "", err
		}
		files = allFiles
	}

	sort.Strings(files)

	for _, path := range files {
		absPath := path
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(taskHome, path)
		}
		rel, _ := filepath.Rel(taskHome, absPath)
		h.Write([]byte(rel))
		f, err := os.Open(absPath)
		if err != nil {
			return "", err
		}
		io.Copy(h, f)
		f.Close()
	}

	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// http 客户端，设了超时
var httpClient = &http.Client{Timeout: 5 * time.Minute}

// listDir 解析 http.FileServer 返回的目录列表 HTML，提取文件和子目录名
func (b *resourceBusiness) listDir(baseURL string) ([]string, error) {
	// 确保以 / 结尾，http.FileServer 靠这个区分目录
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}

	resp, err := httpClient.Get(baseURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// http.FileServer 目录列表格式：<a href="filename">filename</a>
	// 子目录的 href 以 / 结尾
	hrefRe := regexp.MustCompile(`<a href="([^"]+)">`)
	matches := hrefRe.FindAllStringSubmatch(string(body), -1)

	var entries []string
	for _, m := range matches {
		href := m[1]
		// 跳过根目录和上级目录链接
		if href == "/" || strings.HasPrefix(href, "?") {
			continue
		}
		entries = append(entries, href)
	}

	if len(entries) == 0 {
		return nil, fmt.Errorf("目录为空或无法解析")
	}

	return entries, nil
}

// downloadFile 下载单个文件到本地路径
func (b *resourceBusiness) downloadFile(url, destPath string) error {
	resp, err := httpClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	// 确保父目录存在
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	return err
}

// fetchText 下载远程文本文件内容
func (b *resourceBusiness) fetchText(url string) (string, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
