package api_catcher

import (
	"database/sql"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

type TbApiCatcher struct {
	ID        int64     `json:"id" db:"pk"`
	Data      string    `json:"data"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type tbApiCatcherModel struct{}

var TbApiCatcherModel = &tbApiCatcherModel{}

func init() {
	_ = TbApiCatcherModel.CreateTable()
}

func (m *tbApiCatcherModel) TableName() string {
	return "tb_api_catcher"
}

func (m *tbApiCatcherModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_api_catcher (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		data TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbApiCatcher{})
}

func (m *tbApiCatcherModel) Create(data *TbApiCatcher) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), data)
}

func (m *tbApiCatcherModel) GetById(id int64) (*TbApiCatcher, error) {
	var row TbApiCatcher
	row.ID = id
	err := sqlite.DB.GetByPkId(m.TableName(), &row)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (m *tbApiCatcherModel) List(limit, offset int) ([]*TbApiCatcher, error) {
	var list []*TbApiCatcher
	err := sqlite.DB.Find(m.TableName(), &list, "1=1 ORDER BY id DESC LIMIT ? OFFSET ?", limit, offset)
	return list, err
}

func (m *tbApiCatcherModel) Count() (int64, error) {
	return sqlite.DB.CountAll(m.TableName())
}

func (m *tbApiCatcherModel) Delete(id int64) error {
	data := &TbApiCatcher{ID: id}
	return sqlite.DB.DeleteByPkId(m.TableName(), data)
}

func (m *tbApiCatcherModel) Download(id int64, limit int, date string) ([]*TbApiCatcher, error) {
	var list []*TbApiCatcher

	if limit <= 0 {
		limit = 50
	}
	if limit > 50 {
		limit = 50
	}

	var err error
	if id > 0 {
		err = sqlite.DB.Find(m.TableName(), &list, "id > ? AND date(created_at) = ? ORDER BY id DESC LIMIT ?", id, date, limit)
	} else {
		err = sqlite.DB.Find(m.TableName(), &list, "date(created_at) = ? ORDER BY id DESC LIMIT ?", date, limit)
	}
	return list, err
}

func (m *tbApiCatcherModel) GetDB() *sql.DB {
	return sqlite.DB.DB()
}
