package feishu

// 远程数据表信息
// 对应飞书API返回的单个数据表
type RemoteTableItem struct {
	TableId  string `json:"table_id"`
	Name     string `json:"name"`
	Revision int    `json:"revision"`
}

// 列出数据表-请求
type ListRemoteTablesRequest struct {
	AppToken string `json:"app_token" form:"app_token"`
	PageSize int    `json:"page_size" form:"page_size"`
	PageToken string `json:"page_token" form:"page_token"`
}

// 列出数据表-响应
type ListRemoteTablesResponse struct {
	Items     []RemoteTableItem `json:"items"`
	Total     int               `json:"total"`
	HasMore   bool              `json:"has_more"`
	PageToken string            `json:"page_token"`
}
