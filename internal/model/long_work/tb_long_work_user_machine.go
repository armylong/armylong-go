package long_work

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 工作系统用户设备
type TbLongWorkUserMachine struct {
	Uid       int64     `json:"uid" db:"pk"` // 用户uid
	Platform  string    `json:"platform"`    // 平台: darwin / linux
	MachineId string    `json:"machine_id"`  // 设备唯一标识
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type tbLongWorkUserMachineModel struct{}

var TbLongWorkUserMachineModel = &tbLongWorkUserMachineModel{}

func init() {
	_ = TbLongWorkUserMachineModel.CreateTable()
}

func (m *tbLongWorkUserMachineModel) TableName() string {
	return "tb_long_work_user_machine"
}

// 建表
func (m *tbLongWorkUserMachineModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work_user_machine (
		uid INTEGER NOT NULL,
		platform TEXT NOT NULL DEFAULT '',
		machine_id TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (uid, machine_id)
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWorkUserMachine{})
}

// 新增
func (m *tbLongWorkUserMachineModel) Create(machine *TbLongWorkUserMachine) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), machine)
}

// 按uid查询所有设备
func (m *tbLongWorkUserMachineModel) ListByUid(uid int64) ([]*TbLongWorkUserMachine, error) {
	var machines []*TbLongWorkUserMachine
	err := sqlite.DB.Find(m.TableName(), &machines, "uid = ?", uid)
	return machines, err
}

// 按设备id查询
func (m *tbLongWorkUserMachineModel) GetByMachineId(machineId string) ([]*TbLongWorkUserMachine, error) {
	var machines []*TbLongWorkUserMachine
	err := sqlite.DB.Find(m.TableName(), &machines, "machine_id = ?", machineId)
	return machines, err
}
