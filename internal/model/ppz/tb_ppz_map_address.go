package ppz

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	MapTypeStart = 1
	MapTypeDest  = 2

	AddressStatusDeleted = 0
	AddressStatusNormal  = 1
)

type TbPpzMapAddress struct {
	AddressId int64           `json:"address_id" db:"pk"`
	Uid       int64           `json:"uid"`
	MapType   int             `json:"map_type"`
	Remark    string          `json:"remark"`
	GaodeData json.RawMessage `json:"gaode_data"`
	Sort      int64           `json:"sort"`
	Status    int             `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (d TbPpzMapAddress) Value() (driver.Value, error) {
	return json.Marshal(d)
}

func (d *TbPpzMapAddress) Scan(value interface{}) error {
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
		return fmt.Errorf("cannot scan %T into TbPpzMapAddress", value)
	}
	return json.Unmarshal(bytes, d)
}

type tbPpzMapAddressModel struct {
	migrateOnce sync.Once
}

var TbPpzMapAddressModel = &tbPpzMapAddressModel{}

func init() {
	_ = TbPpzMapAddressModel.CreateTable()
}

func (m *tbPpzMapAddressModel) ensureMigrated() {
	m.migrateOnce.Do(func() {
		_ = m.CreateTable()
	})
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
	if err != nil {
		return err
	}

	m.tryMigrateColumns()
	return nil
}

func (m *tbPpzMapAddressModel) tryMigrateColumns() {
	_ = sqlite.DB.DB().Exec(`ALTER TABLE tb_ppz_map_address ADD COLUMN map_type INTEGER NOT NULL DEFAULT 1`)
	_ = sqlite.DB.DB().Exec(`ALTER TABLE tb_ppz_map_address ADD COLUMN sort INTEGER DEFAULT 0`)
	_ = sqlite.DB.DB().Exec(`ALTER TABLE tb_ppz_map_address ADD COLUMN status INTEGER DEFAULT 1`)
}

func (m *tbPpzMapAddressModel) Create(address *TbPpzMapAddress) (int64, error) {
	m.ensureMigrated()
	if address.Status == 0 {
		address.Status = AddressStatusNormal
	}
	if address.Sort == 0 {
		maxSort, _ := m.GetMaxSort(address.Uid)
		address.Sort = maxSort + 1
	}
	return sqlite.DB.Insert(m.TableName(), address)
}

func (m *tbPpzMapAddressModel) GetById(addressId int64) (*TbPpzMapAddress, error) {
	m.ensureMigrated()
	var address TbPpzMapAddress
	address.AddressId = addressId
	err := sqlite.DB.GetByPkId(m.TableName(), &address)
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (m *tbPpzMapAddressModel) GetByUidAndId(uid, addressId int64) (*TbPpzMapAddress, error) {
	m.ensureMigrated()
	var address TbPpzMapAddress
	err := sqlite.DB.FindOne(m.TableName(), &address, "uid = ? AND address_id = ? AND status = ?", uid, addressId, AddressStatusNormal)
	if err != nil {
		return nil, err
	}
	return &address, nil
}

func (m *tbPpzMapAddressModel) ListByUid(uid int64) ([]*TbPpzMapAddress, error) {
	m.ensureMigrated()
	var addresses []*TbPpzMapAddress
	err := sqlite.DB.Find(m.TableName(), &addresses, "uid = ? AND status = ? ORDER BY sort DESC, created_at DESC", uid, AddressStatusNormal)
	return addresses, err
}

func (m *tbPpzMapAddressModel) ListByUidAndType(uid int64, mapType int) ([]*TbPpzMapAddress, error) {
	m.ensureMigrated()
	var addresses []*TbPpzMapAddress
	err := sqlite.DB.Find(m.TableName(), &addresses, "uid = ? AND map_type = ? AND status = ? ORDER BY sort DESC, created_at DESC", uid, mapType, AddressStatusNormal)
	return addresses, err
}

func (m *tbPpzMapAddressModel) GetMaxSort(uid int64) (int64, error) {
	m.ensureMigrated()
	type result struct {
		MaxSort int64 `db:"max_sort"`
	}
	var r result
	err := sqlite.DB.FindOne(m.TableName(), &r, "uid = ? AND status = ? ORDER BY sort DESC LIMIT 1", uid, AddressStatusNormal)
	if err != nil {
		return 0, err
	}
	return r.MaxSort, nil
}

func (m *tbPpzMapAddressModel) Update(address *TbPpzMapAddress) error {
	m.ensureMigrated()
	address.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), address)
}

func (m *tbPpzMapAddressModel) Delete(uid, addressId int64) error {
	m.ensureMigrated()
	address, err := m.GetByUidAndId(uid, addressId)
	if err != nil {
		return err
	}
	address.Status = AddressStatusDeleted
	return m.Update(address)
}

func (m *tbPpzMapAddressModel) UpdateSort(uid, addressId int64, newSort int64) error {
	m.ensureMigrated()
	address, err := m.GetByUidAndId(uid, addressId)
	if err != nil {
		return err
	}
	address.Sort = newSort
	return m.Update(address)
}
