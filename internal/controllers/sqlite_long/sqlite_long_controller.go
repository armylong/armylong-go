package sqlite_long

import (
	"context"

	sqliteLongBiz "github.com/armylong/armylong-go/internal/business/sqlite_long"
	sqliteLongCs "github.com/armylong/armylong-go/internal/cs/sqlite_long"
)

type SqliteLongController struct{}

func (c *SqliteLongController) ActionOverview(ctx context.Context, req *sqliteLongCs.OverviewRequest) (*sqliteLongCs.OverviewResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.Overview(ctx, req)
}

func (c *SqliteLongController) ActionTableList(ctx context.Context, req *sqliteLongCs.TableListRequest) (*sqliteLongCs.TableListResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.TableList(ctx, req)
}

func (c *SqliteLongController) ActionTableData(ctx context.Context, req *sqliteLongCs.TableDataRequest) (*sqliteLongCs.TableDataResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.TableData(ctx, req)
}

func (c *SqliteLongController) ActionTableSchema(ctx context.Context, req *sqliteLongCs.TableSchemaRequest) (*sqliteLongCs.TableSchemaResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.TableSchema(ctx, req)
}

func (c *SqliteLongController) ActionClearTable(ctx context.Context, req *sqliteLongCs.ClearTableRequest) (*sqliteLongCs.ClearTableResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.ClearTable(ctx, req)
}

func (c *SqliteLongController) ActionDeleteRow(ctx context.Context, req *sqliteLongCs.DeleteRowRequest) (*sqliteLongCs.DeleteRowResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.DeleteRow(ctx, req)
}

func (c *SqliteLongController) ActionExecuteSql(ctx context.Context, req *sqliteLongCs.ExecuteSqlRequest) (*sqliteLongCs.ExecuteSqlResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.ExecuteSql(ctx, req)
}

func (c *SqliteLongController) ActionUpdateRow(ctx context.Context, req *sqliteLongCs.UpdateRowRequest) (*sqliteLongCs.UpdateRowResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.UpdateRow(ctx, req)
}

func (c *SqliteLongController) ActionDeleteRows(ctx context.Context, req *sqliteLongCs.DeleteRowsRequest) (*sqliteLongCs.DeleteRowsResponse, error) {
	return sqliteLongBiz.SqliteLongBusiness.DeleteRows(ctx, req)
}
