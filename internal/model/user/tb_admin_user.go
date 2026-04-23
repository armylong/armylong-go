// Package user 提供用户相关的数据模型和数据库操作
// 包括用户表、用户Token表、管理员用户表等
package user

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// TbAdminUser 管理员用户表结构
// 用于标记哪些用户是管理员
// 设计思路: 单独建表而不是在用户表加字段，是为了：
//  1. 保持用户表的简洁
//  2. 方便后续扩展管理员的其他属性（如权限等级、权限范围等）
//  3. 查询普通用户时不需要额外过滤条件
type TbAdminUser struct {
	// ID 主键ID
	ID        int64     `json:"id" db:"pk"`
	// Uid 用户ID，关联 tb_user 表的 uid
	Uid       int64     `json:"uid"`
	// Status 管理员状态: 1-是管理员 0-不是管理员
	// 说明: 使用状态字段而不是直接删除记录，可以保留历史记录
	Status    int       `json:"status"`
	// CreatedAt 创建时间
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt 更新时间
	UpdatedAt time.Time `json:"updated_at"`
}

// tbAdminUserModel 管理员用户模型操作结构
// 封装了对 tb_admin_user 表的所有数据库操作
type tbAdminUserModel struct{}

// TbAdminUserModel 管理员用户模型单例
// 使用单例模式避免重复创建实例
var TbAdminUserModel = &tbAdminUserModel{}

// init 初始化函数，自动创建表
// 程序启动时会自动执行，确保表存在
func init() {
	_ = TbAdminUserModel.CreateTable()
}

// TableName 获取表名
func (m *tbAdminUserModel) TableName() string {
	return "tb_admin_user"
}

// CreateTable 创建管理员用户表
// 表结构说明:
//   - id: 主键，自增
//   - uid: 用户ID，唯一约束，一个用户只能有一条管理员记录
//   - status: 管理员状态，默认0
//   - created_at/updated_at: 时间戳
func (m *tbAdminUserModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_admin_user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL UNIQUE,
		status INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

// Create 创建管理员用户记录
// 参数:
//   - admin: 管理员用户信息
// 返回:
//   - int64: 新记录的ID
//   - error: 错误信息
func (m *tbAdminUserModel) Create(admin *TbAdminUser) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), admin)
}

// GetByUid 根据用户ID查询管理员记录
// 参数:
//   - uid: 用户ID
// 返回:
//   - *TbAdminUser: 管理员记录，如果不存在或查询失败返回nil
//   - error: 错误信息
func (m *tbAdminUserModel) GetByUid(uid int64) (*TbAdminUser, error) {
	var admin TbAdminUser
	err := sqlite.DB.FindOne(m.TableName(), &admin, "uid = ?", uid)
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

// IsAdmin 判断用户是否是管理员
// 参数:
//   - uid: 用户ID
// 返回:
//   - bool: true-是管理员 false-不是管理员或查询失败
// 说明: 这是一个便捷方法，内部会判断记录是否存在且status=1
func (m *tbAdminUserModel) IsAdmin(uid int64) bool {
	admin, err := m.GetByUid(uid)
	if err != nil || admin == nil {
		return false
	}
	return admin.Status == 1
}

// SetAdmin 设置或取消用户的管理员权限
// 参数:
//   - uid: 用户ID
//   - isAdmin: true-设置为管理员 false-取消管理员
// 返回:
//   - error: 错误信息
// 说明:
//   - 如果用户已有管理员记录，则更新status
//   - 如果用户没有管理员记录，则插入新记录
//   - 这样设计可以保留历史记录（通过status字段）
func (m *tbAdminUserModel) SetAdmin(uid int64, isAdmin bool) error {
	// 先查询是否已有记录
	existing, _ := m.GetByUid(uid)

	// 转换状态值
	status := 0
	if isAdmin {
		status = 1
	}

	// 如果已有记录，更新状态
	if existing != nil {
		existing.Status = status
		return sqlite.DB.UpdateByPkId(m.TableName(), existing)
	}

	// 如果没有记录，创建新记录
	admin := &TbAdminUser{
		Uid:    uid,
		Status: status,
	}
	_, err := m.Create(admin)
	return err
}

// CountAdmins 统计管理员数量
// 返回:
//   - int64: 管理员总数（status=1的记录数）
//   - error: 错误信息
func (m *tbAdminUserModel) CountAdmins() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "status = 1")
}

// ListAdminUids 获取所有管理员的用户ID列表
// 返回:
//   - []int64: 管理员UID列表
//   - error: 错误信息
// 说明: 用于批量判断用户是否是管理员，减少数据库查询次数
func (m *tbAdminUserModel) ListAdminUids() ([]int64, error) {
	// 查询所有status=1的管理员记录
	var admins []*TbAdminUser
	err := sqlite.DB.Find(m.TableName(), &admins, "status = 1")
	if err != nil {
		return nil, err
	}

	// 提取UID列表
	uids := make([]int64, len(admins))
	for i, admin := range admins {
		uids[i] = admin.Uid
	}
	return uids, nil
}
