package tests

import (
	"testing"

	sqliteLongCs "github.com/armylong/armylong-go/internal/cs/sqlite_long"
	"github.com/stretchr/testify/assert"
)

func TestTableInfo(t *testing.T) {
	info := sqliteLongCs.TableInfo{
		Name:        "tb_user",
		RowCount:    100,
		ColumnCount: 8,
	}
	assert.Equal(t, "tb_user", info.Name)
	assert.Equal(t, int64(100), info.RowCount)
	assert.Equal(t, 8, info.ColumnCount)
}

func TestTableListRequest(t *testing.T) {
	req := &sqliteLongCs.TableListRequest{
		Page:     1,
		PageSize: 10,
	}
	assert.Equal(t, 1, req.Page)
	assert.Equal(t, 10, req.PageSize)
}

func TestExecuteSqlRequest(t *testing.T) {
	req := &sqliteLongCs.ExecuteSqlRequest{
		Sql:       "SELECT COUNT(*) FROM tb_user",
		TableName: "tb_user",
	}
	assert.Equal(t, "SELECT COUNT(*) FROM tb_user", req.Sql)
}

func TestColumnInfo(t *testing.T) {
	col := sqliteLongCs.ColumnInfo{
		CID:        0,
		Name:       "uid",
		Type:       "INTEGER",
		NotNull:    1,
		PrimaryKey: 1,
	}
	assert.Equal(t, "uid", col.Name)
	assert.Equal(t, 1, col.PrimaryKey)
}

func TestDeleteRowsRequest(t *testing.T) {
	req := &sqliteLongCs.DeleteRowsRequest{
		TableName:  "tb_user",
		RowIDs:     []int64{1, 2, 3},
		PrimaryKey: "uid",
	}
	assert.Len(t, req.RowIDs, 3)
}
