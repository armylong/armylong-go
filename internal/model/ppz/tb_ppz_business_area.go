// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	BusinessAreaStatusDeleted = 0 // 已删除
	BusinessAreaStatusActive  = 1 // 正常
	BusinessAreaStatusDisabled = 2 // 停用
)

type BusinessAreaFence struct {
	RemarkName string           `json:"remark_name"` // 备注名称
	Fences     [][][][]float64  `json:"fences"`      // 围栏数据，多层嵌套结构
}

func (f BusinessAreaFence) Value() (driver.Value, error) {
	return json.Marshal(f)
}

func (f *BusinessAreaFence) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into BusinessAreaFence", value)
	}
	return json.Unmarshal(bytes, f)
}

type TbPpzBusinessArea struct {
	AreaId    int64               `json:"area_id" db:"pk"`   // 区域ID（主键）
	AreaName  string              `json:"area_name"`           // 区域名称
	AreaFence *BusinessAreaFence  `json:"area_fence"`          // 区域围栏数据（JSON格式）
	Status    int                 `json:"status"`              // 状态: 0-删除 1-正常 2-停用
	CreatedAt time.Time           `json:"created_at"`          // 创建时间
	UpdatedAt time.Time           `json:"updated_at"`          // 更新时间
}

type tbPpzBusinessAreaModel struct{}

var TbPpzBusinessAreaModel = &tbPpzBusinessAreaModel{}

func init() {
	_ = TbPpzBusinessAreaModel.CreateTable()
}

func (m *tbPpzBusinessAreaModel) TableName() string {
	return "tb_ppz_business_area"
}

func (m *tbPpzBusinessAreaModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_business_area (
		area_id INTEGER PRIMARY KEY AUTOINCREMENT,
		area_name TEXT NOT NULL,
		area_fence TEXT,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

func (m *tbPpzBusinessAreaModel) Create(area *TbPpzBusinessArea) (int64, error) {
	if area.Status == 0 {
		area.Status = BusinessAreaStatusActive
	}
	return sqlite.DB.Insert(m.TableName(), area)
}

func (m *tbPpzBusinessAreaModel) GetById(areaId int64) (*TbPpzBusinessArea, error) {
	var area TbPpzBusinessArea
	area.AreaId = areaId
	err := sqlite.DB.GetByPkId(m.TableName(), &area)
	if err != nil {
		return nil, err
	}
	return &area, nil
}

func (m *tbPpzBusinessAreaModel) List(status int, keyword string) ([]*TbPpzBusinessArea, error) {
	var areas []*TbPpzBusinessArea
	var err error

	if status == 0 && keyword == "" {
		err = sqlite.DB.Find(m.TableName(), &areas, "status != 0 ORDER BY area_id DESC")
	} else if status == 0 && keyword != "" {
		err = sqlite.DB.Find(m.TableName(), &areas, "status != 0 AND area_name LIKE ? ORDER BY area_id DESC", "%"+keyword+"%")
	} else if status != 0 && keyword == "" {
		err = sqlite.DB.Find(m.TableName(), &areas, "status = ? ORDER BY area_id DESC", status)
	} else {
		err = sqlite.DB.Find(m.TableName(), &areas, "status = ? AND area_name LIKE ? ORDER BY area_id DESC", status, "%"+keyword+"%")
	}

	return areas, err
}

func (m *tbPpzBusinessAreaModel) Count(status int, keyword string) (int64, error) {
	areas, err := m.List(status, keyword)
	if err != nil {
		return 0, err
	}
	return int64(len(areas)), nil
}

func (m *tbPpzBusinessAreaModel) Update(area *TbPpzBusinessArea) error {
	area.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), area)
}

func (m *tbPpzBusinessAreaModel) Delete(areaId int64) error {
	area, err := m.GetById(areaId)
	if err != nil {
		return err
	}
	area.Status = BusinessAreaStatusDeleted
	return m.Update(area)
}

func (m *tbPpzBusinessAreaModel) UpdateStatus(areaId int64, status int) error {
	area, err := m.GetById(areaId)
	if err != nil {
		return err
	}
	area.Status = status
	return m.Update(area)
}
