package ppz

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	AddressStatusDeleted = 0
	AddressStatusNormal  = 1
)

type TbPpzMapAddress struct {
	AddressId int64           `json:"address_id" db:"pk"`
	Uid       int64           `json:"uid"`
	Remark    string          `json:"remark"`
	GaodeData json.RawMessage `json:"gaode_data"`
	Sort      int64           `json:"sort"`
	Status    int             `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (a TbPpzMapAddress) Value() (driver.Value, error) {
	return json.Marshal(a)
}

func (a *TbPpzMapAddress) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal TbPpzMapAddress value: %v", value)
	}
	return json.Unmarshal(bytes, a)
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
	m.migrateDropMapType()

	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_map_address (
		address_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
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
	return sqlite.DB.AutoMigrate(m.TableName(), &TbPpzMapAddress{})
}

func (m *tbPpzMapAddressModel) migrateDropMapType() {
	db := sqlite.DB.DB()

	var colName string
	err := db.QueryRow("SELECT name FROM pragma_table_info('tb_ppz_map_address') WHERE name = 'map_type'").Scan(&colName)
	if err != nil {
		return
	}

	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback()

	_, _ = tx.Exec(`CREATE TABLE tb_ppz_map_address_new (
		address_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		remark TEXT DEFAULT '',
		gaode_data TEXT,
		sort INTEGER DEFAULT 0,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	_, _ = tx.Exec(`INSERT INTO tb_ppz_map_address_new (address_id, uid, remark, gaode_data, sort, status, created_at, updated_at)
		SELECT address_id, uid, remark, gaode_data, sort, status, created_at, updated_at FROM tb_ppz_map_address`)
	_, _ = tx.Exec(`DROP TABLE tb_ppz_map_address`)
	_, _ = tx.Exec(`ALTER TABLE tb_ppz_map_address_new RENAME TO tb_ppz_map_address`)

	_ = tx.Commit()
}

func (m *tbPpzMapAddressModel) Create(address *TbPpzMapAddress) (int64, error) {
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

func (m *tbPpzMapAddressModel) ListByUid(uid int64) ([]*TbPpzMapAddress, error) {
	var addresses []*TbPpzMapAddress
	err := sqlite.DB.Find(m.TableName(), &addresses, "uid = ? AND status = ? ORDER BY sort DESC, created_at DESC", uid, AddressStatusNormal)
	return addresses, err
}

func (m *tbPpzMapAddressModel) GetMaxSort(uid int64) (int64, error) {
	var maxSort int64
	err := sqlite.DB.DB().QueryRow("SELECT COALESCE(MAX(sort), 0) FROM "+m.TableName()+" WHERE uid = ? AND status = ?", uid, AddressStatusNormal).Scan(&maxSort)
	return maxSort, err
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
