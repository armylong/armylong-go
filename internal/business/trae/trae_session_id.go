package business

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

type traeSessionIdBusiness struct{}

var TraeSessionIdBusiness = &traeSessionIdBusiness{}

type TraeSessionIdRequest struct {
	SessionId    string `json:"session_id,omitempty"`    // 完整的 session_id，有则按 session_id 查询
	UserQuestion string `json:"user_question,omitempty"` // 用户提问内容，支持 \n \t 转义，无 session_id 时按提问查询
	TimeFilter   string `json:"time_filter,omitempty"`   // 日期过滤，格式 YYYY-MM-DD，为空则默认当天
}

type TraeSessionIdItem struct {
	RawInput      string  `json:"raw_input"`       // 匹配到的提问原文
	Timestamp     string  `json:"timestamp"`       // 时间戳，格式 2006-01-02T15:04:05
	TraceId       string  `json:"trace_id"`        // 请求追踪 ID，每次提问唯一
	ChatSessionId string  `json:"chat_session_id"` // 会话 ID，同一会话内相同
	UserMessageId string  `json:"user_message_id"` // 用户消息 ID
	AiMessageId   string  `json:"ai_message_id"`   // AI 回复消息 ID
	UserId        string  `json:"user_id"`         // 用户 ID，从 storage.json 获取
	SessionId     string  `json:"session_id"`      // 完整的 session_id，格式 .{userId}:{traceId}_{chatSessionId}.{userMessageId}.{aiMessageId}:Trae CN.T({timestamp})
	MatchScore    float64 `json:"match_score"`     // 匹配度分数，1.0=精确匹配，越小越模糊
}

// 中间结果：从日志行提取的原始数据
type logMatchResult struct {
	TraceId       string  // 请求追踪 ID
	ChatSessionId string  // 会话 ID
	TaskId        string  // 任务 ID
	UserMessageId string  // 用户消息 ID
	Timestamp     string  // 日志时间戳
	UserId        string  // 日志中的设备 ID（unique_user_id），不用于 session_id 拼接
	RawInput      string  // 匹配到的提问原文
	LogPath       string  // 日志文件路径
	MatchScore    float64 // 匹配度分数
}

// 预编译正则
var (
	reTraceId      = regexp.MustCompile(`trace_id="(\w+)"`)
	reSessionId    = regexp.MustCompile(`session_id=(\w+)`)
	reTaskId       = regexp.MustCompile(`task_id=(\w+)`)
	reMessageId    = regexp.MustCompile(`message_id=(\w+)`)
	reRawInput     = regexp.MustCompile(`"raw_input":"(.*?)","input"`)
	reInput        = regexp.MustCompile(`"input":"(.*?)","doc_type"`)
	reTimestamp    = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})`)
	reUniqueUserId = regexp.MustCompile(`"unique_user_id":"(\w+)"`)
	reAiMessage    = regexp.MustCompile(`\[ChatService\] create message, chat_session_id: (\w+), message_id: (\w+) trace_id="(\w+)"`)
)

// 根据系统获取 Trae 数据目录
func (b *traeSessionIdBusiness) getTraeDataDir(ctx context.Context) string {
	switch runtime.GOOS {
	case "darwin":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "Trae CN")
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), "Trae CN")
	case "linux":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".config", "Trae CN")
	default:
		return ""
	}
}

// 从 storage.json 获取用户 ID（真正的 userId，不是设备 ID）
func (b *traeSessionIdBusiness) getUserId(ctx context.Context, dataDir string) string {
	storagePath := filepath.Join(dataDir, "User", "globalStorage", "storage.json")
	data, err := os.ReadFile(storagePath)
	if err != nil {
		return ""
	}
	var storage map[string]interface{}
	if err := json.Unmarshal(data, &storage); err != nil {
		return ""
	}
	// userId 在 iCubeAuthInfo://icube.cloudide 的 JSON 字符串中
	value, ok := storage["iCubeAuthInfo://icube.cloudide"]
	if !ok {
		return ""
	}
	strValue, ok := value.(string)
	if !ok {
		return ""
	}
	var authData map[string]interface{}
	if err := json.Unmarshal([]byte(strValue), &authData); err != nil {
		return ""
	}
	userId, _ := authData["userId"].(string)
	return userId
}

// 找到所有日志目录，按修改时间倒序
func (b *traeSessionIdBusiness) findLogDirs(ctx context.Context, dataDir string, timeFilter string) []string {
	logsBase := filepath.Join(dataDir, "logs")
	entries, err := os.ReadDir(logsBase)
	if err != nil {
		return nil
	}
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if !strings.Contains(entry.Name(), "T") {
			continue
		}
		dirs = append(dirs, filepath.Join(logsBase, entry.Name()))
	}
	// 按修改时间倒序
	sort.Slice(dirs, func(i, j int) bool {
		fi, _ := os.Stat(dirs[i])
		fj, _ := os.Stat(dirs[j])
		return fi.ModTime().After(fj.ModTime())
	})
	// 日期过滤
	if timeFilter != "" {
		prefix := strings.ReplaceAll(timeFilter, "-", "")
		var filtered []string
		for _, d := range dirs {
			if strings.HasPrefix(filepath.Base(d), prefix) {
				filtered = append(filtered, d)
			}
		}
		if len(filtered) > 0 {
			return filtered
		}
	}
	return dirs
}

// 在日志目录下找 ai-agent 日志文件
func (b *traeSessionIdBusiness) findAiAgentLogs(ctx context.Context, logDir string) []string {
	modularDir := filepath.Join(logDir, "Modular")
	entries, err := os.ReadDir(modularDir)
	if err != nil {
		return nil
	}
	var logs []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "ai-agent_") && strings.HasSuffix(name, "_stdout.log") {
			logs = append(logs, filepath.Join(modularDir, name))
		}
	}
	return logs
}

// 模糊匹配：将连续空白压缩为单个空格后再比较
// 解决 Trae 存储时在换行符前后加空格导致精确匹配失败的问题
func (b *traeSessionIdBusiness) fuzzyMatch(ctx context.Context, question, target string) bool {
	wsRe := regexp.MustCompile(`\s+`)
	qNormalized := strings.TrimSpace(wsRe.ReplaceAllString(question, " "))
	tNormalized := strings.TrimSpace(wsRe.ReplaceAllString(target, " "))
	return strings.Contains(tNormalized, qNormalized)
}

// 计算匹配分数：question长度 / target长度，越接近1分越高
// 精确匹配（normalize后相等）额外加分
func (b *traeSessionIdBusiness) calcMatchScore(ctx context.Context, question, target string) float64 {
	wsRe := regexp.MustCompile(`\s+`)
	qNormalized := strings.TrimSpace(wsRe.ReplaceAllString(question, " "))
	tNormalized := strings.TrimSpace(wsRe.ReplaceAllString(target, " "))

	// 精确匹配：normalize后完全相等，给最高分
	if qNormalized == tNormalized {
		return 1.0
	}

	// 包含匹配：按 question长度 / target长度 算比例
	qLen := len([]rune(qNormalized))
	tLen := len([]rune(tNormalized))
	if tLen == 0 {
		return 0
	}
	return float64(qLen) / float64(tLen)
}

// 解码日志中的转义字符（\n \t \"）
func (b *traeSessionIdBusiness) decodeLogEscapes(ctx context.Context, s string) string {
	s = strings.ReplaceAll(s, `\n`, "\n")
	s = strings.ReplaceAll(s, `\t`, "\t")
	s = strings.ReplaceAll(s, `\"`, `"`)
	return s
}

// 在日志行中匹配提问，提取关键 ID
func (b *traeSessionIdBusiness) parseLogForQuestion(ctx context.Context, questionOriginal, questionDecoded, logPath string) []logMatchResult {
	var results []logMatchResult

	// 行级扫描：用第一行非空内容做初步筛选
	firstLine := strings.TrimSpace(strings.SplitN(questionDecoded, "\n", 2)[0])
	scanKeyword := firstLine
	if len(scanKeyword) > 30 {
		scanKeyword = scanKeyword[:30]
	}
	if scanKeyword == "" {
		if len(questionOriginal) > 30 {
			scanKeyword = questionOriginal[:30]
		} else {
			scanKeyword = questionOriginal
		}
	}
	if scanKeyword == "" {
		return nil
	}

	f, err := os.Open(logPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// 增大缓冲区，日志行可能很长
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// 快速跳过不相关的行
		if !strings.Contains(line, scanKeyword) {
			continue
		}
		if !strings.Contains(line, "create_agent_task") {
			continue
		}
		if !strings.Contains(line, `"raw_input"`) && !strings.Contains(line, `"input"`) {
			continue
		}

		// 提取各个 ID
		traceM := reTraceId.FindStringSubmatch(line)
		sessionM := reSessionId.FindStringSubmatch(line)
		if len(traceM) < 2 || len(sessionM) < 2 {
			continue
		}

		traceId := traceM[1]
		chatSessionId := sessionM[1]
		taskId := ""
		if m := reTaskId.FindStringSubmatch(line); len(m) >= 2 {
			taskId = m[1]
		}
		userMessageId := ""
		if m := reMessageId.FindStringSubmatch(line); len(m) >= 2 {
			userMessageId = m[1]
		}

		// 提取 raw_input 并做二次验证
		rawInputM := reRawInput.FindStringSubmatch(line)
		rawInput := ""
		if len(rawInputM) >= 2 {
			rawInput = rawInputM[1]
		}
		rawDecoded := b.decodeLogEscapes(ctx, rawInput)

		// 验证提问内容是否完整匹配
		// Trae 存储时会在换行符前后加空格，所以需要 normalize 空白后再比较
		var matchScore float64
		if b.fuzzyMatch(ctx, questionDecoded, rawDecoded) {
			matchScore = b.calcMatchScore(ctx, questionDecoded, rawDecoded)
		} else {
			// 再试 input 字段
			inputM := reInput.FindStringSubmatch(line)
			if len(inputM) >= 2 {
				inputDecoded := b.decodeLogEscapes(ctx, inputM[1])
				if b.fuzzyMatch(ctx, questionDecoded, inputDecoded) {
					matchScore = b.calcMatchScore(ctx, questionDecoded, inputDecoded)
				} else {
					continue
				}
			} else {
				continue
			}
		}

		// 提取时间戳
		timestamp := ""
		if m := reTimestamp.FindStringSubmatch(line); len(m) >= 2 {
			timestamp = m[1]
		}

		// 提取 userId（unique_user_id 字段，设备 ID，不用于 session_id 拼接）
		uniqueUserId := ""
		if m := reUniqueUserId.FindStringSubmatch(line); len(m) >= 2 {
			uniqueUserId = m[1]
		}

		results = append(results, logMatchResult{
			TraceId:       traceId,
			ChatSessionId: chatSessionId,
			TaskId:        taskId,
			UserMessageId: userMessageId,
			Timestamp:     timestamp,
			UserId:        uniqueUserId,
			RawInput:      rawDecoded,
			LogPath:       logPath,
			MatchScore:    matchScore,
		})
	}

	return results
}

// 在日志中查找 ai_message_id
func (b *traeSessionIdBusiness) findAiMessageId(ctx context.Context, logPath, chatSessionId, traceId string) (aiMessageId string, timestamp string) {
	f, err := os.Open(logPath)
	if err != nil {
		return "", ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if !strings.Contains(line, chatSessionId) {
			continue
		}
		m := reAiMessage.FindStringSubmatch(line)
		if len(m) >= 4 {
			sid := m[1]
			mid := m[2]
			tid := m[3]
			if sid == chatSessionId && tid == traceId {
				ts := ""
				if tsM := reTimestamp.FindStringSubmatch(line); len(tsM) >= 2 {
					ts = tsM[1]
				}
				return mid, ts
			}
		}
	}
	return "", ""
}

// 拼接完整 session_id
func (b *traeSessionIdBusiness) constructSessionId(ctx context.Context, userId, traceId, chatSessionId, userMsgId, aiMsgId, timestampStr string) string {
	dateStr := ""
	if timestampStr != "" {
		t, err := time.Parse("2006-01-02T15:04:05", timestampStr)
		if err == nil {
			dateStr = fmt.Sprintf("%d/%d/%d %02d:%02d:%02d",
				t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second())
		} else {
			dateStr = timestampStr
		}
	}
	return fmt.Sprintf(".%s:%s_%s.%s.%s:Trae CN.T(%s)",
		userId, traceId, chatSessionId, userMsgId, aiMsgId, dateStr)
}

// 解析后的 session_id 各字段
type sessionIdParts struct {
	UserId        string // 用户 ID
	TraceId       string // 请求追踪 ID
	ChatSessionId string // 会话 ID
	UserMessageId string // 用户消息 ID
	AiMessageId   string // AI 回复消息 ID
	Timestamp     string // 时间戳，格式 2006-01-02T15:04:05
}

// 解析 session_id 字符串，提取各字段
// 格式: .{userId}:{traceId}_{chatSessionId}.{userMessageId}.{aiMessageId}:Trae CN.T({timestamp})
var reParseSessionId = regexp.MustCompile(
	`^\.(\w+):(\w+)_(\w+)\.(\w+)\.(\w+):Trae CN\.T\((\d{4}/\d{1,2}/\d{1,2} \d{2}:\d{2}:\d{2})\)$`)

func (b *traeSessionIdBusiness) parseSessionIdString(ctx context.Context, sessionId string) (*sessionIdParts, error) {
	m := reParseSessionId.FindStringSubmatch(sessionId)
	if len(m) < 7 {
		return nil, fmt.Errorf("session_id 格式不合法: %s", sessionId)
	}

	// timestamp 格式转换: 2026/6/24 20:28:13 → 2026-06-24T20:28:13
	t, err := time.Parse("2006/1/2 15:04:05", m[6])
	if err != nil {
		return nil, fmt.Errorf("session_id 时间戳格式不合法: %s", m[6])
	}
	timestamp := t.Format("2006-01-02T15:04:05")

	return &sessionIdParts{
		UserId:        m[1],
		TraceId:       m[2],
		ChatSessionId: m[3],
		UserMessageId: m[4],
		AiMessageId:   m[5],
		Timestamp:     timestamp,
	}, nil
}

// 按 traceId 在日志中查找 raw_input（从 [wiki debug] 行提取）
func (b *traeSessionIdBusiness) findRawInput(ctx context.Context, logPath, traceId string) string {
	f, err := os.Open(logPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// 快速跳过不相关的行
		if !strings.Contains(line, traceId) {
			continue
		}
		if !strings.Contains(line, "raw_input") {
			continue
		}

		// 确认是 [wiki debug] 行且包含目标 traceId
		if !strings.Contains(line, "create_agent_task") {
			continue
		}

		// 验证 traceId 一致
		traceM := reTraceId.FindStringSubmatch(line)
		if len(traceM) < 2 || traceM[1] != traceId {
			continue
		}

		// 提取 raw_input
		rawInputM := reRawInput.FindStringSubmatch(line)
		if len(rawInputM) >= 2 {
			return b.decodeLogEscapes(ctx, rawInputM[1])
		}

		// 尝试 input 字段
		inputM := reInput.FindStringSubmatch(line)
		if len(inputM) >= 2 {
			return b.decodeLogEscapes(ctx, inputM[1])
		}
	}

	return ""
}

// 校验 create_agent_task 行中的各 ID 与 session_id 解析结果一致
func (b *traeSessionIdBusiness) validateCreateAgentTask(ctx context.Context, logPath string, parts *sessionIdParts) error {
	f, err := os.Open(logPath)
	if err != nil {
		return fmt.Errorf("无法打开日志文件: %s", logPath)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// 快速跳过不相关的行
		if !strings.Contains(line, parts.ChatSessionId) {
			continue
		}
		if !strings.Contains(line, "create_agent_task") {
			continue
		}
		// 跳过 [wiki debug] 行，只看 [create_agent_task] 行
		if strings.Contains(line, "render_context.variables") {
			continue
		}

		// 提取 traceId
		traceM := reTraceId.FindStringSubmatch(line)
		if len(traceM) < 2 || traceM[1] != parts.TraceId {
			continue
		}

		// 提取 chatSessionId
		sessionM := reSessionId.FindStringSubmatch(line)
		if len(sessionM) < 2 {
			continue
		}
		// session_id 可能出现多次，只要有一个匹配即可
		sessionMatched := false
		for _, m := range sessionM[1:] {
			if m == parts.ChatSessionId {
				sessionMatched = true
				break
			}
		}
		// reSessionId 只返回第一个匹配，需要手动检查整行
		if !sessionMatched {
			// 用 strings.Count 检查是否有多个 session_id
			if !strings.Contains(line, "session_id="+parts.ChatSessionId) {
				continue
			}
		}

		// 提取 userMessageId 并校验
		msgM := reMessageId.FindStringSubmatch(line)
		if len(msgM) >= 2 && msgM[1] != parts.UserMessageId {
			return fmt.Errorf("session_id 中的 userMessageId(%s) 与日志中的 message_id(%s) 不匹配",
				parts.UserMessageId, msgM[1])
		}

		// 校验 aiMessageId
		aiMsgId, _ := b.findAiMessageId(ctx, logPath, parts.ChatSessionId, parts.TraceId)
		if aiMsgId != "" && aiMsgId != parts.AiMessageId {
			return fmt.Errorf("session_id 中的 aiMessageId(%s) 与日志中的 ai_message_id(%s) 不匹配",
				parts.AiMessageId, aiMsgId)
		}

		// 校验通过
		return nil
	}

	return fmt.Errorf("未在日志中找到 trace_id=%s 且 session_id=%s 的 create_agent_task 记录",
		parts.TraceId, parts.ChatSessionId)
}

// 主搜索函数，返回结构化数组
// 有 SessionId → 按 session_id 查询详情（校验 + 补 raw_input）
// 无 SessionId 但有 UserQuestion → 按提问内容搜索
// 都没有 → 返回 error
func (b *traeSessionIdBusiness) GetTraeSessionId(ctx context.Context, req *TraeSessionIdRequest) ([]TraeSessionIdItem, error) {

	// 参数校验
	if req.SessionId == "" && req.UserQuestion == "" {
		return nil, errors.New("session_id 和 user_question 至少提供一个")
	}

	// 按 session_id 查询
	if req.SessionId != "" {
		return b.getBySessionId(ctx, req)
	}

	// 按提问内容查询
	return b.getByUserQuestion(ctx, req)
}

// 按 session_id 查询详情：解析 → 校验 → 补 raw_input
func (b *traeSessionIdBusiness) getBySessionId(ctx context.Context, req *TraeSessionIdRequest) ([]TraeSessionIdItem, error) {
	// 解析 session_id 字符串
	parts, err := b.parseSessionIdString(ctx, req.SessionId)
	if err != nil {
		return nil, err
	}

	// 获取数据目录
	dataDir := b.getTraeDataDir(ctx)
	if dataDir == "" {
		return nil, errors.New("不支持的操作系统，无法定位 Trae 数据目录")
	}
	if info, err := os.Stat(dataDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("Trae 数据目录不存在: %s", dataDir)
	}

	// 校验 userId
	userId := b.getUserId(ctx, dataDir)
	if userId == "" {
		return nil, errors.New("无法从 storage.json 获取 userId")
	}
	if userId != parts.UserId {
		return nil, fmt.Errorf("session_id 中的 userId(%s) 与当前用户(%s) 不匹配", parts.UserId, userId)
	}

	// 用 timestamp 中的日期作为 TimeFilter，缩小搜索范围
	timeFilter := req.TimeFilter
	if timeFilter == "" {
		timeFilter = strings.SplitN(parts.Timestamp, "T", 2)[0]
	}

	// 找日志目录
	logDirs := b.findLogDirs(ctx, dataDir, timeFilter)
	if len(logDirs) == 0 {
		return nil, fmt.Errorf("未找到日志目录（日期过滤: %s）", timeFilter)
	}

	// 在日志中查找并校验
	var validatedLogPath string
	for _, logDir := range logDirs {
		aiLogs := b.findAiAgentLogs(ctx, logDir)
		for _, logPath := range aiLogs {
			validateErr := b.validateCreateAgentTask(ctx, logPath, parts)
			if validateErr == nil {
				validatedLogPath = logPath
				break
			}
		}
		if validatedLogPath != "" {
			break
		}
	}

	if validatedLogPath == "" {
		return nil, fmt.Errorf("session_id 校验失败：未在日志中找到匹配的记录（trace_id=%s, chat_session_id=%s）",
			parts.TraceId, parts.ChatSessionId)
	}

	// 补 raw_input
	rawInput := b.findRawInput(ctx, validatedLogPath, parts.TraceId)

	return []TraeSessionIdItem{
		{
			RawInput:      rawInput,
			Timestamp:     parts.Timestamp,
			TraceId:       parts.TraceId,
			ChatSessionId: parts.ChatSessionId,
			UserMessageId: parts.UserMessageId,
			AiMessageId:   parts.AiMessageId,
			UserId:        parts.UserId,
			SessionId:     req.SessionId,
			MatchScore:    1.0,
		},
	}, nil
}

// 按提问内容查询
func (b *traeSessionIdBusiness) getByUserQuestion(ctx context.Context, req *TraeSessionIdRequest) ([]TraeSessionIdItem, error) {
	if req.TimeFilter == "" {
		req.TimeFilter = time.Now().Format("2006-01-02")
	}

	questionOriginal := req.UserQuestion
	questionDecoded := strings.ReplaceAll(questionOriginal, `\n`, "\n")
	questionDecoded = strings.ReplaceAll(questionDecoded, `\t`, "\t")

	// 获取数据目录
	dataDir := b.getTraeDataDir(ctx)
	if dataDir == "" {
		return nil, errors.New("不支持的操作系统，无法定位 Trae 数据目录")
	}
	if info, err := os.Stat(dataDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("Trae 数据目录不存在: %s", dataDir)
	}

	// 从 storage.json 获取真正的 userId
	userId := b.getUserId(ctx, dataDir)
	if userId == "" {
		return nil, errors.New("无法从 storage.json 获取 userId")
	}

	// 找日志目录
	logDirs := b.findLogDirs(ctx, dataDir, req.TimeFilter)
	if len(logDirs) == 0 {
		return nil, fmt.Errorf("未找到日志目录（日期过滤: %s）", req.TimeFilter)
	}

	// 遍历日志目录，搜索匹配
	var allResults []logMatchResult
	for _, logDir := range logDirs {
		aiLogs := b.findAiAgentLogs(ctx, logDir)
		for _, logPath := range aiLogs {
			fileResults := b.parseLogForQuestion(ctx, questionOriginal, questionDecoded, logPath)
			allResults = append(allResults, fileResults...)
		}
	}

	if len(allResults) == 0 {
		return nil, errors.New("未找到匹配的提问记录")
	}

	// 按 (chatSessionId, traceId) 去重
	seen := make(map[string]bool)
	var uniqueResults []logMatchResult
	for _, r := range allResults {
		key := r.ChatSessionId + ":" + r.TraceId
		if seen[key] {
			continue
		}
		seen[key] = true
		uniqueResults = append(uniqueResults, r)
	}

	// 组装结构化结果，只保留完整的
	var output []TraeSessionIdItem
	var incompleteCount int
	var missingUserMsgCount int
	for _, result := range uniqueResults {
		// userMessageId 缺失，跳过
		if result.UserMessageId == "" {
			missingUserMsgCount++
			continue
		}

		// 查找 ai_message_id
		aiMsgId, aiTimestamp := b.findAiMessageId(ctx, result.LogPath, result.ChatSessionId, result.TraceId)

		// aiMessageId 缺失，跳过
		if aiMsgId == "" {
			incompleteCount++
			continue
		}

		timestamp := aiTimestamp
		if timestamp == "" {
			timestamp = result.Timestamp
		}

		sessionId := b.constructSessionId(
			ctx, userId, result.TraceId, result.ChatSessionId,
			result.UserMessageId, aiMsgId, timestamp,
		)

		output = append(output, TraeSessionIdItem{
			RawInput:      result.RawInput,
			Timestamp:     timestamp,
			TraceId:       result.TraceId,
			ChatSessionId: result.ChatSessionId,
			UserMessageId: result.UserMessageId,
			AiMessageId:   aiMsgId,
			UserId:        userId,
			SessionId:     sessionId,
			MatchScore:    result.MatchScore,
		})
	}

	// 全部不完整，返回具体错误
	if len(output) == 0 {
		if missingUserMsgCount > 0 && incompleteCount == 0 {
			return nil, fmt.Errorf("找到 %d 条匹配但均缺少 user_message_id", missingUserMsgCount)
		}
		if incompleteCount > 0 && missingUserMsgCount == 0 {
			return nil, fmt.Errorf("找到 %d 条匹配但均缺少 ai_message_id", incompleteCount)
		}
		return nil, fmt.Errorf("找到 %d 条匹配但均不完整（缺少 user_message_id: %d, 缺少 ai_message_id: %d）",
			missingUserMsgCount+incompleteCount, missingUserMsgCount, incompleteCount)
	}

	// 排序：先按匹配度降序，匹配度一样则按时间降序
	sort.SliceStable(output, func(i, j int) bool {
		if output[i].MatchScore != output[j].MatchScore {
			return output[i].MatchScore > output[j].MatchScore
		}
		return output[i].Timestamp > output[j].Timestamp
	})

	return output, nil
}

type TraeChatSessionIdRequest struct {
	ChatSessionId string `json:"chat_session_id"`       // 会话 ID
	TimeFilter    string `json:"time_filter,omitempty"` // 日期过滤，格式 YYYY-MM-DD，为空则默认当天
}

// 按 chatSessionId 在日志中搜索，提取关键 ID
func (b *traeSessionIdBusiness) parseLogForChatSessionId(ctx context.Context, chatSessionId, logPath string) []logMatchResult {
	var results []logMatchResult

	f, err := os.Open(logPath)
	if err != nil {
		return nil
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 1024*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()

		// 快速跳过不相关的行
		if !strings.Contains(line, chatSessionId) {
			continue
		}
		if !strings.Contains(line, "create_agent_task") {
			continue
		}
		// 跳过 [wiki debug] 行，只看 [create_agent_task] 行
		if strings.Contains(line, "render_context.variables") {
			continue
		}

		// 提取各个 ID
		traceM := reTraceId.FindStringSubmatch(line)
		sessionM := reSessionId.FindStringSubmatch(line)
		if len(traceM) < 2 || len(sessionM) < 2 {
			continue
		}

		// 确认 session_id 就是目标 chatSessionId
		if !strings.Contains(line, "session_id="+chatSessionId) {
			continue
		}

		traceId := traceM[1]
		userMessageId := ""
		if m := reMessageId.FindStringSubmatch(line); len(m) >= 2 {
			userMessageId = m[1]
		}

		// 提取时间戳
		timestamp := ""
		if m := reTimestamp.FindStringSubmatch(line); len(m) >= 2 {
			timestamp = m[1]
		}

		results = append(results, logMatchResult{
			TraceId:       traceId,
			ChatSessionId: chatSessionId,
			UserMessageId: userMessageId,
			Timestamp:     timestamp,
			LogPath:       logPath,
			MatchScore:    1.0,
		})
	}

	return results
}

// 获取会话里的所有 session_id 列表(按时间降序)
// 轻量版，只返回 session_id 字符串数组，业务方需要详情可调 GetTraeSessionId
func (b *traeSessionIdBusiness) GetTraeSessionIdsByChatSessionId(ctx context.Context, req *TraeChatSessionIdRequest) ([]string, error) {

	if req.TimeFilter == "" {
		req.TimeFilter = time.Now().Format("2006-01-02")
	}

	// 获取数据目录
	dataDir := b.getTraeDataDir(ctx)
	if dataDir == "" {
		return nil, errors.New("不支持的操作系统，无法定位 Trae 数据目录")
	}
	if info, err := os.Stat(dataDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("Trae 数据目录不存在: %s", dataDir)
	}

	// 从 storage.json 获取真正的 userId
	userId := b.getUserId(ctx, dataDir)
	if userId == "" {
		return nil, errors.New("无法从 storage.json 获取 userId")
	}

	// 找日志目录
	logDirs := b.findLogDirs(ctx, dataDir, req.TimeFilter)
	if len(logDirs) == 0 {
		return nil, fmt.Errorf("未找到日志目录（日期过滤: %s）", req.TimeFilter)
	}

	// 遍历日志目录，按 chatSessionId 搜索
	var allResults []logMatchResult
	for _, logDir := range logDirs {
		aiLogs := b.findAiAgentLogs(ctx, logDir)
		for _, logPath := range aiLogs {
			fileResults := b.parseLogForChatSessionId(ctx, req.ChatSessionId, logPath)
			allResults = append(allResults, fileResults...)
		}
	}

	if len(allResults) == 0 {
		return nil, fmt.Errorf("未找到 chat_session_id 为 %s 的记录", req.ChatSessionId)
	}

	// 按 (chatSessionId, traceId) 去重
	seen := make(map[string]bool)
	var uniqueResults []logMatchResult
	for _, r := range allResults {
		key := r.ChatSessionId + ":" + r.TraceId
		if seen[key] {
			continue
		}
		seen[key] = true
		uniqueResults = append(uniqueResults, r)
	}

	// 拼接 session_id，只保留完整的
	type sessionIdWithTime struct {
		sessionId string
		timestamp string
	}
	var output []sessionIdWithTime
	var incompleteCount int
	var missingUserMsgCount int
	for _, result := range uniqueResults {
		// userMessageId 缺失，跳过
		if result.UserMessageId == "" {
			missingUserMsgCount++
			continue
		}

		// 查找 ai_message_id
		aiMsgId, aiTimestamp := b.findAiMessageId(ctx, result.LogPath, result.ChatSessionId, result.TraceId)

		// aiMessageId 缺失，跳过
		if aiMsgId == "" {
			incompleteCount++
			continue
		}

		timestamp := aiTimestamp
		if timestamp == "" {
			timestamp = result.Timestamp
		}

		sessionId := b.constructSessionId(
			ctx, userId, result.TraceId, result.ChatSessionId,
			result.UserMessageId, aiMsgId, timestamp,
		)

		output = append(output, sessionIdWithTime{sessionId, timestamp})
	}

	// 全部不完整，返回具体错误
	if len(output) == 0 {
		if missingUserMsgCount > 0 && incompleteCount == 0 {
			return nil, fmt.Errorf("找到 %d 条匹配但均缺少 user_message_id", missingUserMsgCount)
		}
		if incompleteCount > 0 && missingUserMsgCount == 0 {
			return nil, fmt.Errorf("找到 %d 条匹配但均缺少 ai_message_id", incompleteCount)
		}
		return nil, fmt.Errorf("找到 %d 条匹配但均不完整（缺少 user_message_id: %d, 缺少 ai_message_id: %d）",
			missingUserMsgCount+incompleteCount, missingUserMsgCount, incompleteCount)
	}

	// 排序：按时间降序
	sort.SliceStable(output, func(i, j int) bool {
		return output[i].timestamp > output[j].timestamp
	})

	// 提取 session_id 字符串
	var ids []string
	for _, item := range output {
		ids = append(ids, item.sessionId)
	}

	return ids, nil
}
