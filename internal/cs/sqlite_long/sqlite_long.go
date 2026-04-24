package sqlite_long

type OverviewRequest struct {
}

type OverviewResponse struct {
	DatabasePath string      `json:"database_path"`
	DatabaseSize int64       `json:"database_size"`
	TableCount   int         `json:"table_count"`
	Tables       []TableInfo `json:"tables"`
}

type TableInfo struct {
	Name        string `json:"name"`
	RowCount    int64  `json:"row_count"`
	ColumnCount int    `json:"column_count"`
}

type TableListRequest struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"page_size" form:"page_size"`
}

type TableListResponse struct {
	Tables   []TableInfo `json:"tables"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type TableDataResponse struct {
	TableName string           `json:"table_name"`
	Columns   []string         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	Total     int64            `json:"total"`
	Page      int              `json:"page"`
	PageSize  int              `json:"page_size"`
}

type TableSchemaRequest struct {
	TableName string `json:"table_name" form:"table_name"`
}

type TableSchemaResponse struct {
	TableName string       `json:"table_name"`
	Columns   []ColumnInfo `json:"columns"`
}

type ColumnInfo struct {
	CID        int    `json:"cid"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	NotNull    int    `json:"not_null"`
	DefaultVal any    `json:"default_val"`
	PrimaryKey int    `json:"primary_key"`
}

type ClearTableRequest struct {
	TableName string `json:"table_name" form:"table_name"`
}

type ClearTableResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type DeleteRowRequest struct {
	TableName  string `json:"table_name" form:"table_name"`
	RowID      int64  `json:"row_id" form:"row_id"`
	PrimaryKey string `json:"primary_key" form:"primary_key"`
}

type DeleteRowResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type ExecuteSqlRequest struct {
	Sql       string `json:"sql" form:"sql"`
	TableName string `json:"table_name" form:"table_name"`
}

type ExecuteSqlResponse struct {
	Success  bool             `json:"success"`
	Message  string           `json:"message"`
	IsQuery  bool             `json:"is_query"`
	Columns  []string         `json:"columns,omitempty"`
	Rows     []map[string]any `json:"rows,omitempty"`
	Total    int64            `json:"total,omitempty"`
	Affected int64            `json:"affected,omitempty"`
}

type UpdateRowRequest struct {
	TableName  string         `json:"table_name" form:"table_name"`
	RowID      int64          `json:"row_id" form:"row_id"`
	PrimaryKey string         `json:"primary_key" form:"primary_key"`
	Updates    map[string]any `json:"updates" form:"updates"`
}

type UpdateRowResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type DeleteRowsRequest struct {
	TableName  string  `json:"table_name" form:"table_name"`
	RowIDs     []int64 `json:"row_ids" form:"row_ids"`
	PrimaryKey string  `json:"primary_key" form:"primary_key"`
}

type DeleteRowsResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Deleted int64  `json:"deleted"`
}

type TableDataRequest struct {
	TableName string            `json:"table_name" form:"table_name"`
	Page      int               `json:"page" form:"page"`
	PageSize  int               `json:"page_size" form:"page_size"`
	OrderBy   string            `json:"order_by" form:"order_by"`
	OrderDir  string            `json:"order_dir" form:"order_dir"`
	Filters   map[string]string `json:"filters" form:"filters"`
}
