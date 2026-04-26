// Package long_doc 提供长文档相关的请求/响应结构定义
package long_doc

// ==================== 通用响应结构 ====================

type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ==================== 文档列表相关结构 ====================

type DocListRequest struct{}

type DocTreeNode struct {
	DocId        int64          `json:"doc_id"`
	ParentDocId  int64          `json:"parent_doc_id"`
	DocName      string         `json:"doc_name"`
	SortOrder    int            `json:"sort_order"`
	Children     []*DocTreeNode `json:"children,omitempty"`
}

type DocListResponse struct {
	Documents []*DocTreeNode `json:"documents"`
}

// ==================== 文档创建相关结构 ====================

type CreateDocRequest struct {
	DocName      string `json:"doc_name" form:"doc_name"`
	ParentDocId  int64  `json:"parent_doc_id" form:"parent_doc_id"`
}

type CreateDocResponse struct {
	DocId       int64  `json:"doc_id"`
	DocName     string `json:"doc_name"`
	ParentDocId int64  `json:"parent_doc_id"`
}

// ==================== 文档删除相关结构 ====================

type DeleteDocRequest struct {
	DocId int64 `json:"doc_id" form:"doc_id"`
}

// ==================== 文档获取相关结构 ====================

type GetDocRequest struct {
	DocId int64 `json:"doc_id" form:"doc_id"`
}

type GetDocResponse struct {
	DocId       int64  `json:"doc_id"`
	ParentDocId int64  `json:"parent_doc_id"`
	DocName     string `json:"doc_name"`
	DocValue    string `json:"doc_value"`
}

// ==================== 文档保存相关结构 ====================

type SaveDocRequest struct {
	DocId    int64  `json:"doc_id" form:"doc_id"`
	DocValue string `json:"doc_value" form:"doc_value"`
}

// ==================== 文档重命名相关结构 ====================

type RenameDocRequest struct {
	DocId   int64  `json:"doc_id" form:"doc_id"`
	DocName string `json:"doc_name" form:"doc_name"`
}

// ==================== 文档移动相关结构 ====================

type MoveDocRequest struct {
	DocId        int64 `json:"doc_id" form:"doc_id"`
	ParentDocId  int64 `json:"parent_doc_id" form:"parent_doc_id"`
	TargetDocId  int64 `json:"target_doc_id" form:"target_doc_id"`
	Position     int   `json:"position" form:"position"`
}
