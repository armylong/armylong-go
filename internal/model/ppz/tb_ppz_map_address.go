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
	MapTypeStart  = 1 // 出发地
	MapTypeDest   = 2 // 目的地

	AddressStatusDeleted = 0 // 已删除
	AddressStatusNormal  = 1 // 正常
)

type GaodeMapAddressData struct {
	Name         string                 `json:"name"`
	Address      string                 `json:"address"`
	Province     string                 `json:"province"`
	City         string                 `json:"city"`
	District     string                 `json:"district"`
	Township     string                 `json:"township"`
	Street       string                 `json:"street"`
	StreetNumber string                 `json:"street_number"`
	Location     *GaodeMapLocation      `json:"location"`
	Adcode       string                 `json:"adcode"`
	Citycode     string                 `json:"citycode"`
}

type GaodeMapLocation struct {
	Lng float64 `json:"lng"`
	Lat float64 `json:"lat"`
}

func (d GaodeMapAddressData) Value() (driver.Value, error) {
	return json.Marshal(d)
}

func (d *GaodeMapAddressData) Scan(value interface{}) error {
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
		return fmt.Errorf("cannot scan %T into GaodeMapAddressData", value)
	}
	return json.Unmarshal(bytes, d)
}

type TbPpzMapAddress struct {
	AddressId int64                `json:"address_id" db:"pk"` // 地址ID（主键）
	Uid       int64                `json:"uid"`                  // 用户ID
	MapType   int                  `json:"map_type"`             // 地图类型：1-出发地，2-目的地
	Remark    string               `json:"remark"`               // 备注
	GaodeData *GaodeMapAddressData `json:"gaode_data"`           // 高德地图数据（JSON格式）
	Sort      int64                `json:"sort"`                 // 排序（越大越靠前）
	Status    int                  `json:"status"`               // 状态：0-删除，1-正常
	CreatedAt time.Time            `json:"created_at"`           // 创建时间
	UpdatedAt time.Time            `json:"updated_at"`           // 更新时间
}

type tbPpzMapAddressModel struct{}

var TbPpzMapAddressModel = &tbPpzMapAddressModel{}

func init() {
	_ = TbPpzMapAddressModel.CreateTable()
}

func (m *tbPpzMapAddressModel) TableName() string {
	return "tb_ppz_map_address"
}

func (m *tbPpzMapAddressModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_map_address (
		address_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		map_type INTEGER NOT NULL DEFAULT 1,
		remark TEXT DEFAULT '',
		gaode_data TEXT,
		sort INTEGER DEFAULT 0,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

func (m *tbPpzMapAddressModel) Create(address *TbPpzMapAddress) (int64, error) {
	if address.Status == 0 {
		address.Status = AddressStatusNormal
	}
	if address.Sort == 0 {
		maxSort, _ := m.GetMaxSort(address.Uid, address.MapType)
		address.Sort = maxSort + 1
	}
	return sqlite.DB.Insert(m.TableName(), address)
}

func (m *tbPpzMapAddressModel) GetById(addressId int64) (*TbPpzMapAddress, error) {
	var address TbPpzMapAddress
	address.AddressId = addressId
	err := sqlite.DB.GetByPkId(m.TableName(), &address)
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (m *tbPpzMapAddressModel) GetByUidAndId(uid, addressId int64) (*TbPpzMapAddress, error) {
	var address TbPpzMapAddress
	err := sqlite.DB.FindOne(m.TableName(), &address, "uid = ? AND address_id = ? AND status = ?", uid, addressId, AddressStatusNormal)
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (m *tbPpzMapAddressModel) ListByUidAndType(uid int64, mapType int) ([]*TbPpzMapAddress, error) {
	var addresses []*TbPpzMapAddress
	err := sqlite.DB.Find(m.TableName(), &addresses, "uid = ? AND map_type = ? AND status = ? ORDER BY sort DESC, created_at DESC", uid, mapType, AddressStatusNormal)
	return addresses, err
}

func (m *tbPpzMapAddressModel) GetMaxSort(uid int64, mapType int) (int64, error) {
	type result struct {
		MaxSort int64 `db:"max_sort"`
	}
	var r result
	err := sqlite.DB.FindOne(m.TableName(), &r, "uid = ? AND map_type = ? AND status = ? ORDER BY sort DESC LIMIT 1", uid, mapType, AddressStatusNormal)
	if err != nil {
		return 0, err
	}
	return r.MaxSort, nil
}

func (m *tbPpzMapAddressModel) Update(address *TbPpzMapAddress) error {
	address.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), address)
}

func (m *tbPpzMapAddressModel) Delete(uid, addressId int64) error {
	address, err := m.GetByUidAndId(uid, addressId)
	if err != nil {
		return err
	}
	address.Status = AddressStatusDeleted
	return m.Update(address)
}

func (m *tbPpzMapAddressModel) UpdateSort(uid, addressId int64, newSort int64) error {
	address, err := m.GetByUidAndId(uid, addressId)
	if err != nil {
		return err
	}
	address.Sort = newSort
	return m.Update(address)
}
