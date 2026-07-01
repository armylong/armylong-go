package long_work

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 工作系统用户设备
type TbLongWorkUserMachine struct {
	Uid       int64     `json:"uid"`        // 用户uid
	Platform  string    `json:"platform"`   // 平台: darwin / linux
	MachineId string    `json:"machine_id"` // 设备唯一标识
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
		PRIMARY KEY (uid, platform, machine_id)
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

// 插入或更新，有则更新无则创建（联合主键uid+platform+machine_id）
func (m *tbLongWorkUserMachineModel) Upsert(machine *TbLongWorkUserMachine) error {
	var existing TbLongWorkUserMachine
	err := sqlite.DB.FindOne(m.TableName(), &existing, "uid = ? AND platform = ? AND machine_id = ?", machine.Uid, machine.Platform, machine.MachineId)
	if err == nil {
		// 已存在，更新
		return sqlite.DB.UpdateByWhere(m.TableName(), machine, nil, "uid = ? AND platform = ? AND machine_id = ?", []any{machine.Uid, machine.Platform, machine.MachineId})
	}
	// 不存在，插入
	_, err = sqlite.DB.Insert(m.TableName(), machine)
	return err
}

// 按uid查询所有设备
func (m *tbLongWorkUserMachineModel) ListByUid(uid int64) ([]*TbLongWorkUserMachine, error) {
	var machines []*TbLongWorkUserMachine
	err := sqlite.DB.Find(m.TableName(), &machines, "uid = ?", uid)
	return machines, err
}

// 按设备查询
func (m *tbLongWorkUserMachineModel) GetByMachine(platform, machineId string) ([]*TbLongWorkUserMachine, error) {
	var machines []*TbLongWorkUserMachine
	err := sqlite.DB.Find(m.TableName(), &machines, "platform = ? and machine_id = ?", platform, machineId)
	return machines, err
}
