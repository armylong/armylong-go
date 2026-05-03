// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 用户状态常量
const (
	UserStatusNormal = 1 // 正常
	UserStatusBanned = 2 // 已封禁
)

// 司机状态常量
const (
	DriverStatusNormal = 1 // 正常
	DriverStatusBanned = 2 // 已封禁
)

// TbPpzUser 拼拼坐用户扩展表结构
// 说明：
//   - 该表存储拼拼坐相关的用户扩展信息
//   - car_count > 0 表示该用户是司机（有审核通过的车辆）
//   - car_count = 0 表示该用户是普通用户（没有审核通过的车辆）
//   - status: 用户状态，1正常，2封禁
//   - driver_status: 司机封禁状态，1正常，2封禁
type TbPpzUser struct {
	Id           int64     `json:"id" db:"pk"`            // 主键ID
	Uid          int64     `json:"uid"`                   // 用户ID（唯一）
	CarCount     int       `json:"car_count"`             // 车辆数量（>0=司机，=0=普通用户）
	Status       int       `json:"status"`                // 用户状态: 1-正常 2-已封禁
	DriverStatus int       `json:"driver_status"`         // 司机封禁状态: 1-正常 2-已封禁
	BanReason    string    `json:"ban_reason,omitempty"`  // 封禁原因（可选）
	BannedAt     time.Time `json:"banned_at,omitempty"`   // 封禁时间
	UnbannedAt   time.Time `json:"unbanned_at,omitempty"` // 解封时间
	CreatedAt    time.Time `json:"created_at"`            // 创建时间
	UpdatedAt    time.Time `json:"updated_at"`            // 更新时间
}

type tbPpzUserModel struct{}

var TbPpzUserModel = &tbPpzUserModel{}

func init() {
	_ = TbPpzUserModel.CreateTable()
}

func (m *tbPpzUserModel) TableName() string {
	return "tb_ppz_user"
}

// CreateTable 创建拼拼坐用户扩展表
func (m *tbPpzUserModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL UNIQUE,
		car_count INTEGER DEFAULT 0,
		status INTEGER DEFAULT 1,
		driver_status INTEGER DEFAULT 1,
		ban_reason TEXT DEFAULT '',
		banned_at DATETIME,
		unbanned_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbPpzUser{})
}

func (m *tbPpzUserModel) Create(user *TbPpzUser) (int64, error) {
	if user.Status == 0 {
		user.Status = UserStatusNormal
	}
	if user.DriverStatus == 0 {
		user.DriverStatus = DriverStatusNormal
	}
	if user.CarCount < 0 {
		user.CarCount = 0
	}
	return sqlite.DB.Insert(m.TableName(), user)
}

// GetByUid 根据用户ID查询拼拼坐用户扩展记录
func (m *tbPpzUserModel) GetByUid(uid int64) (*TbPpzUser, error) {
	var user TbPpzUser
	err := sqlite.DB.FindOne(m.TableName(), &user, "uid = ?", uid)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetOrCreateByUid 获取或创建拼拼坐用户扩展记录
func (m *tbPpzUserModel) GetOrCreateByUid(uid int64) (*TbPpzUser, error) {
	user, err := m.GetByUid(uid)
	if err == nil && user != nil {
		return user, nil
	}

	user = &TbPpzUser{
		Uid:          uid,
		CarCount:     0,
		Status:       UserStatusNormal,
		DriverStatus: DriverStatusNormal,
	}
	_, err = m.Create(user)
	if err != nil {
		return nil, err
	}
	return m.GetByUid(uid)
}

// Update 更新拼拼坐用户扩展信息
func (m *tbPpzUserModel) Update(user *TbPpzUser) error {
	return sqlite.DB.UpdateByPkId(m.TableName(), user)
}

// IsUserBanned 检查用户是否被封禁
func (m *tbPpzUserModel) IsUserBanned(uid int64) (bool, error) {
	user, err := m.GetByUid(uid)
	if err != nil {
		return false, nil
	}
	return user.Status == UserStatusBanned, nil
}

// IsDriverBanned 检查司机是否被封禁
func (m *tbPpzUserModel) IsDriverBanned(uid int64) (bool, error) {
	user, err := m.GetByUid(uid)
	if err != nil {
		return false, nil
	}
	return user.DriverStatus == DriverStatusBanned, nil
}

// IsDriver 检查用户是否是司机（有审核通过的车辆）
func (m *tbPpzUserModel) IsDriver(uid int64) (bool, error) {
	user, err := m.GetByUid(uid)
	if err != nil {
		return false, nil
	}
	return user.CarCount > 0, nil
}

// IncrCarCount 增加车辆数量
func (m *tbPpzUserModel) IncrCarCount(uid int64, delta int) error {
	user, err := m.GetOrCreateByUid(uid)
	if err != nil {
		return err
	}

	user.CarCount += delta
	if user.CarCount < 0 {
		user.CarCount = 0
	}
	return m.Update(user)
}

// DecrCarCount 减少车辆数量
func (m *tbPpzUserModel) DecrCarCount(uid int64, delta int) error {
	return m.IncrCarCount(uid, -delta)
}

// BanUser 封禁用户
func (m *tbPpzUserModel) BanUser(uid int64, reason string) error {
	user, err := m.GetOrCreateByUid(uid)
	if err != nil {
		return err
	}

	user.Status = UserStatusBanned
	user.BanReason = reason
	user.BannedAt = time.Now()
	return m.Update(user)
}

// UnbanUser 解封用户
func (m *tbPpzUserModel) UnbanUser(uid int64) error {
	user, err := m.GetByUid(uid)
	if err != nil {
		return err
	}

	user.Status = UserStatusNormal
	user.UnbannedAt = time.Now()
	return m.Update(user)
}

// BanDriver 封禁司机
func (m *tbPpzUserModel) BanDriver(uid int64, reason string) error {
	user, err := m.GetOrCreateByUid(uid)
	if err != nil {
		return err
	}

	user.DriverStatus = DriverStatusBanned
	user.BanReason = reason
	user.BannedAt = time.Now()
	return m.Update(user)
}

// UnbanDriver 解封司机
func (m *tbPpzUserModel) UnbanDriver(uid int64) error {
	user, err := m.GetByUid(uid)
	if err != nil {
		return err
	}

	user.DriverStatus = DriverStatusNormal
	user.UnbannedAt = time.Now()
	return m.Update(user)
}

// CountUsers 统计拼拼坐用户扩展记录总数
func (m *tbPpzUserModel) CountUsers() (int64, error) {
	return sqlite.DB.CountAll(m.TableName())
}

// CountBannedUsers 统计封禁用户数
func (m *tbPpzUserModel) CountBannedUsers() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "status = 2")
}

// CountDrivers 统计司机数（car_count > 0）
func (m *tbPpzUserModel) CountDrivers() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "car_count > 0")
}

// List 分页查询拼拼坐用户扩展列表
func (m *tbPpzUserModel) List(limit, offset int) ([]*TbPpzUser, error) {
	var users []*TbPpzUser
	err := sqlite.DB.Find(m.TableName(), &users, "1=1 ORDER BY updated_at DESC LIMIT ? OFFSET ?", limit, offset)
	return users, err
}

// ListByStatus 按用户状态分页查询拼拼坐用户扩展列表
func (m *tbPpzUserModel) ListByStatus(status int, limit, offset int) ([]*TbPpzUser, error) {
	var users []*TbPpzUser
	var err error

	if status == 0 {
		err = sqlite.DB.Find(m.TableName(), &users, "1=1 ORDER BY updated_at DESC LIMIT ? OFFSET ?", limit, offset)
	} else {
		err = sqlite.DB.Find(m.TableName(), &users, "status = ? ORDER BY updated_at DESC LIMIT ? OFFSET ?", status, limit, offset)
	}
	return users, err
}
