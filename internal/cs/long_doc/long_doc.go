package long_doc

type DocListRequest struct{}

type DocTreeNode struct {
	DocId       int64          `json:"doc_id"`
	ParentDocId int64          `json:"parent_doc_id"`
	DocName     string         `json:"doc_name"`
	SortOrder   int            `json:"sort_order"`
	Children    []*DocTreeNode `json:"children,omitempty"`
}

type DocListResponse struct {
	Documents []*DocTreeNode `json:"documents"`
}

type CreateDocRequest struct {
	DocName     string `json:"doc_name" form:"doc_name"`
	ParentDocId int64  `json:"parent_doc_id" form:"parent_doc_id"`
}

type CreateDocResponse struct {
	DocId       int64  `json:"doc_id"`
	DocName     string `json:"doc_name"`
	ParentDocId int64  `json:"parent_doc_id"`
}

type DeleteDocRequest struct {
	DocId int64 `json:"doc_id" form:"doc_id"`
}

type GetDocRequest struct {
	DocId int64 `json:"doc_id" form:"doc_id"`
}

type GetDocResponse struct {
	DocId       int64  `json:"doc_id"`
	ParentDocId int64  `json:"parent_doc_id"`
	DocName     string `json:"doc_name"`
	DocValue    string `json:"doc_value"`
}

type SaveDocRequest struct {
	DocId    int64  `json:"doc_id" form:"doc_id"`
	DocValue string `json:"doc_value" form:"doc_value"`
}

type RenameDocRequest struct {
	DocId   int64  `json:"doc_id" form:"doc_id"`
	DocName string `json:"doc_name" form:"doc_name"`
}

type MoveDocRequest struct {
	DocId     int64 `json:"doc_id" form:"doc_id"`
	ParentDocId int64 `json:"parent_doc_id" form:"parent_doc_id"`
	Position  int   `json:"position" form:"position"`
}
