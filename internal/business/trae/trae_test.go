package business

import (
	"context"
	"testing"
)

func TestTraeSessionIdBusiness_GetTraeSessionIdsByChatSessionId(t *testing.T) {
	b := TraeSessionIdBusiness
	req := &TraeChatSessionIdRequest{
		ChatSessionId: "6a27ed0e3882798f1b1c4d3e",
		TimeFilter:    "2026-06-24",
	}
	ids, err := b.GetTraeSessionIdsByChatSessionId(context.Background(), req)
	if err != nil {
		t.Skipf("跳过：%v", err)
	}
	if len(ids) == 0 {
		t.Fatal("期望至少返回一条 session_id")
	}
	for _, id := range ids {
		t.Logf("session_id: %s", id)
	}
}

func TestTraeSessionIdBusiness_GetBySessionId(t *testing.T) {
	b := TraeSessionIdBusiness
	// 先通过 chatSessionId 获取一个 session_id，再用它查详情
	ids, err := b.GetTraeSessionIdsByChatSessionId(context.Background(), &TraeChatSessionIdRequest{
		ChatSessionId: "6a27ed0e3882798f1b1c4d3e",
		TimeFilter:    "2026-06-24",
	})
	if err != nil {
		t.Skipf("跳过：%v", err)
	}
	if len(ids) == 0 {
		t.Skip("没有可用的 session_id")
	}

	// 用获取到的 session_id 查详情
	items, err := b.GetTraeSessionId(context.Background(), &TraeSessionIdRequest{
		SessionId: ids[0],
	})
	if err != nil {
		t.Fatalf("GetTraeSessionId by sessionId 失败: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("期望返回 1 条，实际 %d 条", len(items))
	}
	item := items[0]
	t.Logf("session_id: %s", item.SessionId)
	t.Logf("raw_input: %s", item.RawInput)
	t.Logf("timestamp: %s", item.Timestamp)
	t.Logf("user_id: %s", item.UserId)
	t.Logf("trace_id: %s", item.TraceId)
	t.Logf("chat_session_id: %s", item.ChatSessionId)
	t.Logf("user_message_id: %s", item.UserMessageId)
	t.Logf("ai_message_id: %s", item.AiMessageId)

	// 验证字段不为空
	if item.UserId == "" {
		t.Error("userId 不应为空")
	}
	if item.TraceId == "" {
		t.Error("traceId 不应为空")
	}
	if item.ChatSessionId == "" {
		t.Error("chatSessionId 不应为空")
	}
	if item.UserMessageId == "" {
		t.Error("userMessageId 不应为空")
	}
	if item.AiMessageId == "" {
		t.Error("aiMessageId 不应为空")
	}
	if item.SessionId != ids[0] {
		t.Errorf("sessionId 期望 %s, 实际 %s", ids[0], item.SessionId)
	}
}

func TestTraeSessionIdBusiness_GetByUserQuestion(t *testing.T) {
	b := TraeSessionIdBusiness
	req := &TraeSessionIdRequest{
		UserQuestion: "`/Users/zhangzelong/code/armylong-go/internal/business/trae/trae_session_id.go` 时间参数是怎么用的啊",
	}
	items, err := b.GetTraeSessionId(context.Background(), req)
	if err != nil {
		t.Skipf("跳过：%v", err)
	}
	for _, item := range items {
		t.Logf("session_id: %s", item.SessionId)
		t.Logf("user_id: %s", item.UserId)
		t.Logf("match_score: %.4f", item.MatchScore)
		if item.UserId != "1277006727872747" {
			t.Errorf("userId 期望 1277006727872747, 实际 %s", item.UserId)
		}
	}
	// 验证排序：匹配度降序，同分时时间降序
	for i := 1; i < len(items); i++ {
		if items[i].MatchScore > items[i-1].MatchScore {
			t.Errorf("结果未按匹配度降序排列: items[%d].MatchScore=%.4f > items[%d].MatchScore=%.4f",
				i, items[i].MatchScore, i-1, items[i-1].MatchScore)
		}
		if items[i].MatchScore == items[i-1].MatchScore && items[i].Timestamp > items[i-1].Timestamp {
			t.Errorf("同匹配度时未按时间降序排列: items[%d].Timestamp=%s > items[%d].Timestamp=%s",
				i, items[i].Timestamp, i-1, items[i-1].Timestamp)
		}
	}
}

func TestTraeSessionIdBusiness_MultiLine(t *testing.T) {
	b := TraeSessionIdBusiness
	req := &TraeSessionIdRequest{
		UserQuestion: "测试\n一下\n你不用回复",
		TimeFilter:   "2026-06-24",
	}
	items, err := b.GetTraeSessionId(context.Background(), req)
	if err != nil {
		t.Skipf("跳过：%v", err)
	}
	for _, item := range items {
		t.Logf("session_id: %s", item.SessionId)
		t.Logf("match_score: %.4f", item.MatchScore)
	}
}

func TestTraeSessionIdBusiness_NoParams(t *testing.T) {
	b := TraeSessionIdBusiness
	_, err := b.GetTraeSessionId(context.Background(), &TraeSessionIdRequest{})
	if err == nil {
		t.Error("期望返回 error，但返回了 nil")
	}
	t.Logf("无参数错误信息: %v", err)
}

func TestTraeSessionIdBusiness_InvalidSessionId(t *testing.T) {
	b := TraeSessionIdBusiness
	_, err := b.GetTraeSessionId(context.Background(), &TraeSessionIdRequest{
		SessionId: "invalid_session_id",
	})
	if err == nil {
		t.Error("期望返回 error，但返回了 nil")
	}
	t.Logf("无效 session_id 错误信息: %v", err)
}

func TestTraeSessionIdBusiness_ParseSessionIdString(t *testing.T) {
	b := TraeSessionIdBusiness
	ctx := context.Background()
	tests := []struct {
		name      string
		sessionId string
		wantErr   bool
	}{
		{
			name:      "合法 session_id",
			sessionId: ".1277006727872747:8d94493fc19b76d3aa608a750c3b5526_6a27ed0e3882798f1b1c4d3e.6a3bcd5d4d29cf7835f82296.6a3bcd5d87846c5253a6faff:Trae CN.T(2026/6/24 20:28:13)",
			wantErr:   false,
		},
		{
			name:      "缺少前缀点",
			sessionId: "1277006727872747:8d94493fc19b76d3aa608a750c3b5526_6a27ed0e3882798f1b1c4d3e.6a3bcd5d4d29cf7835f82296.6a3bcd5d87846c5253a6faff:Trae CN.T(2026/6/24 20:28:13)",
			wantErr:   true,
		},
		{
			name:      "空字符串",
			sessionId: "",
			wantErr:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts, err := b.parseSessionIdString(ctx, tt.sessionId)
			if tt.wantErr {
				if err == nil {
					t.Error("期望返回 error，但返回了 nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("不期望 error: %v", err)
			}
			if parts.UserId != "1277006727872747" {
				t.Errorf("userId 期望 1277006727872747, 实际 %s", parts.UserId)
			}
			if parts.TraceId != "8d94493fc19b76d3aa608a750c3b5526" {
				t.Errorf("traceId 期望 8d94493fc19b76d3aa608a750c3b5526, 实际 %s", parts.TraceId)
			}
			if parts.ChatSessionId != "6a27ed0e3882798f1b1c4d3e" {
				t.Errorf("chatSessionId 期望 6a27ed0e3882798f1b1c4d3e, 实际 %s", parts.ChatSessionId)
			}
			if parts.UserMessageId != "6a3bcd5d4d29cf7835f82296" {
				t.Errorf("userMessageId 期望 6a3bcd5d4d29cf7835f82296, 实际 %s", parts.UserMessageId)
			}
			if parts.AiMessageId != "6a3bcd5d87846c5253a6faff" {
				t.Errorf("aiMessageId 期望 6a3bcd5d87846c5253a6faff, 实际 %s", parts.AiMessageId)
			}
			if parts.Timestamp != "2026-06-24T20:28:13" {
				t.Errorf("timestamp 期望 2026-06-24T20:28:13, 实际 %s", parts.Timestamp)
			}
		})
	}
}

func TestTraeSessionIdBusiness_FuzzyMatch(t *testing.T) {
	b := TraeSessionIdBusiness
	ctx := context.Background()
	tests := []struct {
		question string
		target   string
		want     bool
	}{
		{"你好", "你好世界", true},
		{"你好", "再见", false},
		// Trae 会在换行符前后加空格
		{"测试\n一下", "测试 \n 一下", true},
		{"测试\n一下\n你不用回复", "测试 \n 一下 \n 你不用回复", true},
	}
	for _, tt := range tests {
		got := b.fuzzyMatch(ctx, tt.question, tt.target)
		if got != tt.want {
			t.Errorf("fuzzyMatch(%q, %q) = %v, want %v", tt.question, tt.target, got, tt.want)
		}
	}
}

func TestTraeSessionIdBusiness_CalcMatchScore(t *testing.T) {
	b := TraeSessionIdBusiness
	ctx := context.Background()
	tests := []struct {
		question string
		target   string
		want     float64
	}{
		// 精确匹配
		{"你好", "你好", 1.0},
		// normalize 后精确匹配
		{"测试\n一下", "测试 \n 一下", 1.0},
		// 包含匹配：question 2字 / target 4字 = 0.5
		{"你好", "你好世界", 0.5},
		// 包含匹配：question 6字 / target 8字 = 0.75
		{"你好世界再见", "你好世界再见哈哈", 0.75},
	}
	for _, tt := range tests {
		got := b.calcMatchScore(ctx, tt.question, tt.target)
		if got != tt.want {
			t.Errorf("calcMatchScore(%q, %q) = %.4f, want %.4f", tt.question, tt.target, got, tt.want)
		}
	}
}

func TestTraeSessionIdBusiness_DecodeLogEscapes(t *testing.T) {
	b := TraeSessionIdBusiness
	ctx := context.Background()
	tests := []struct {
		input string
		want  string
	}{
		{`hello\nworld`, "hello\nworld"},
		{`hello\tworld`, "hello\tworld"},
		{`say \"hi\"`, `say "hi"`},
	}
	for _, tt := range tests {
		got := b.decodeLogEscapes(ctx, tt.input)
		if got != tt.want {
			t.Errorf("decodeLogEscapes(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestTraeSessionIdBusiness_ConstructSessionId(t *testing.T) {
	b := TraeSessionIdBusiness
	ctx := context.Background()
	got := b.constructSessionId(
		ctx,
		"1277006727872747",
		"8d94493fc19b76d3aa608a750c3b5526",
		"6a27ed0e3882798f1b1c4d3e",
		"6a3bcd5d4d29cf7835f82296",
		"6a3bcd5d87846c5253a6faff",
		"2026-06-24T20:28:13",
	)
	want := ".1277006727872747:8d94493fc19b76d3aa608a750c3b5526_6a27ed0e3882798f1b1c4d3e.6a3bcd5d4d29cf7835f82296.6a3bcd5d87846c5253a6faff:Trae CN.T(2026/6/24 20:28:13)"
	if got != want {
		t.Errorf("constructSessionId() = %q, want %q", got, want)
	}
}
