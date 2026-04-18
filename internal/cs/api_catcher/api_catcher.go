package api_catcher

type BaseRequest struct {
	Limit  int `json:"limit" form:"limit"`
	Offset int `json:"offset" form:"offset"`
}

type GetRequest struct {
	ID int64 `json:"id" form:"id"`
}

type UploadRequest struct {
	FilterList []string               `json:"filter_list"`
	ApiData    map[string]interface{} `json:"api_data"`
}

type UploadResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ID      int64  `json:"id,omitempty"`
}

type ApiCatcherRecord struct {
	ID        int64  `json:"id"`
	Data      string `json:"data"`
	CreatedAt int64  `json:"created_at"`
}

type ListResponse struct {
	List  []*ApiCatcherRecord `json:"list"`
	Total int                 `json:"total"`
}

type DeleteRequest struct {
	ID int64 `json:"id" form:"id"`
}

type DownloadRequest struct {
	ID    int64  `json:"id" form:"id"`
	Limit int    `json:"limit" form:"limit"`
	Date  string `json:"date" form:"date"`
}

type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
