package feishu

import "encoding/json"

// 飞书多维表格通用代理-请求
// 前端通过action指定操作类型，path_params/query/body传参
// business层根据action分发到对应的飞书SDK方法
type BitableProxyRequest struct {
	Action     string            `json:"action" form:"action"`           // 操作类型: listTables/listFields/listRecords/createRecord等
	PathParams map[string]string `json:"path_params" form:"path_params"` // 路径参数: app_token, table_id, record_id
	Query      map[string]string `json:"query" form:"query"`             // 查询参数: page_size, page_token, filter等
	Body       json.RawMessage   `json:"body" form:"body"`               // 请求体(新增/更新时用)
}

// 飞书多维表格通用代理-响应（原始JSON透传）
type BitableProxyResponse = json.RawMessage
