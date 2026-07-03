package longcli

import (
	"context"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// LongCli用户设备
type TbLongCliUserMachine struct {
	Uid       int64     `json:"uid"`        // 用户uid
	Os        string    `json:"os"`         // 操作系统: darwin / linux
	MachineId string    `json:"machine_id"` // 设备唯一标识
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type tbLongCliUserMachineModel struct{}

var TbLongCliUserMachineModel = &tbLongCliUserMachineModel{}

func init() {
	_ = TbLongCliUserMachineModel.CreateTable()
}

func (m *tbLongCliUserMachineModel) TableName() string {
	return "tb_long_cli_user_machine"
}

// 建表
func (m *tbLongCliUserMachineModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_cli_user_machine (
		uid INTEGER NOT NULL,
		os TEXT NOT NULL DEFAULT '',
		machine_id TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (uid, os, machine_id)
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongCliUserMachine{})
}

// 新增
func (m *tbLongCliUserMachineModel) Create(ctx context.Context, machine *TbLongCliUserMachine) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), machine)
}

// 插入或更新，有则更新无则创建（联合主键uid+os+machine_id）
func (m *tbLongCliUserMachineModel) Upsert(ctx context.Context, machine *TbLongCliUserMachine) error {
	var existing TbLongCliUserMachine
	err := sqlite.DB.FindOne(m.TableName(), &existing, "uid = ? AND os = ? AND machine_id = ?", machine.Uid, machine.Os, machine.MachineId)
	if err == nil {
		// 已存在，更新
		return sqlite.DB.UpdateByWhere(m.TableName(), machine, nil, "uid = ? AND os = ? AND machine_id = ?", []any{machine.Uid, machine.Os, machine.MachineId})
	}
	// 不存在，插入
	_, err = sqlite.DB.Insert(m.TableName(), machine)
	return err
}

// 按uid查询所有设备
func (m *tbLongCliUserMachineModel) ListByUid(ctx context.Context, uid int64) ([]*TbLongCliUserMachine, error) {
	var machines []*TbLongCliUserMachine
	err := sqlite.DB.Find(m.TableName(), &machines, "uid = ?", uid)
	return machines, err
}

// 按设备查询
func (m *tbLongCliUserMachineModel) GetByOsMachine(ctx context.Context, os, machineId string) ([]*TbLongCliUserMachine, error) {
	var machines []*TbLongCliUserMachine
	err := sqlite.DB.Find(m.TableName(), &machines, "os = ? and machine_id = ?", os, machineId)
	return machines, err
}
