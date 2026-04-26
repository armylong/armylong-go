// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 用户封禁状态常量
const (
	UserStatusNormal  = 1 // 正常
	UserStatusBanned  = 2 // 已封禁
)

// TbPpzUser 拼拼坐用户扩展表结构
// 说明：
//   - 该表存储拼拼坐相关的用户扩展信息
//   - approved_car_count > 0 表示该用户是司机（有审核通过的车辆）
//   - approved_car_count = 0 表示该用户是普通用户（没有审核通过的车辆）
type TbPpzUser struct {
	Id               int64     `json:"id" db:"pk"`                 // 主键ID
	Uid              int64     `json:"uid"`                         // 用户ID（唯一）
	ApprovedCarCount int       `json:"approved_car_count"`          // 审核通过的车辆数量（>0=司机，=0=普通用户）
	Status           int       `json:"status"`                      // 状态: 1-正常 2-已封禁
	BanReason        string    `json:"ban_reason,omitempty"`        // 封禁原因（可选）
	BannedAt         time.Time `json:"banned_at,omitempty"`         // 封禁时间
	UnbannedAt       time.Time `json:"unbanned_at,omitempty"`       // 解封时间
	CreatedAt        time.Time `json:"created_at"`                  // 创建时间
	UpdatedAt        time.Time `json:"updated_at"`                  // 更新时间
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
		approved_car_count INTEGER DEFAULT 0,
		status INTEGER DEFAULT 1,
		ban_reason TEXT DEFAULT '',
		banned_at DATETIME,
		unbanned_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

// Create 创建拼拼坐用户扩展记录
func (m *tbPpzUserModel) Create(user *TbPpzUser) (int64, error) {
	if user.Status == 0 {
		user.Status = UserStatusNormal
	}
	if user.ApprovedCarCount < 0 {
		user.ApprovedCarCount = 0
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
		Uid:              uid,
		ApprovedCarCount: 0,
		Status:           UserStatusNormal,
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

// IsBanned 检查用户是否被封禁
func (m *tbPpzUserModel) IsBanned(uid int64) (bool, error) {
	user, err := m.GetByUid(uid)
	if err != nil {
		return false, nil
	}
	return user.Status == UserStatusBanned, nil
}

// IsDriver 检查用户是否是司机（有审核通过的车辆）
func (m *tbPpzUserModel) IsDriver(uid int64) (bool, error) {
	user, err := m.GetByUid(uid)
	if err != nil {
		return false, nil
	}
	return user.ApprovedCarCount > 0, nil
}

// IncrApprovedCarCount 增加审核通过的车辆数量
func (m *tbPpzUserModel) IncrApprovedCarCount(uid int64, delta int) error {
	user, err := m.GetOrCreateByUid(uid)
	if err != nil {
		return err
	}
	
	user.ApprovedCarCount += delta
	if user.ApprovedCarCount < 0 {
		user.ApprovedCarCount = 0
	}
	return m.Update(user)
}

// DecrApprovedCarCount 减少审核通过的车辆数量
func (m *tbPpzUserModel) DecrApprovedCarCount(uid int64, delta int) error {
	return m.IncrApprovedCarCount(uid, -delta)
}

// Ban 封禁用户
func (m *tbPpzUserModel) Ban(uid int64, reason string) error {
	user, err := m.GetOrCreateByUid(uid)
	if err != nil {
		return err
	}
	
	user.Status = UserStatusBanned
	user.BanReason = reason
	user.BannedAt = time.Now()
	return m.Update(user)
}

// Unban 解封用户
func (m *tbPpzUserModel) Unban(uid int64) error {
	user, err := m.GetByUid(uid)
	if err != nil {
		return err
	}
	
	user.Status = UserStatusNormal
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

// CountDrivers 统计司机数（approved_car_count > 0）
func (m *tbPpzUserModel) CountDrivers() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "approved_car_count > 0")
}

// List 分页查询拼拼坐用户扩展列表
func (m *tbPpzUserModel) List(limit, offset int) ([]*TbPpzUser, error) {
	var users []*TbPpzUser
	err := sqlite.DB.Find(m.TableName(), &users, "1=1 ORDER BY updated_at DESC LIMIT ? OFFSET ?", limit, offset)
	return users, err
}

// ListByStatus 按状态分页查询拼拼坐用户扩展列表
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
