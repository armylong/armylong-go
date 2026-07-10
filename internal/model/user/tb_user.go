package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	StatusNormal   = 1 // 正常
	StatusDisabled = 0 // 禁用
)

// 用户
type TbUser struct {
	Uid       int64     `json:"uid" db:"pk"` // 主键ID
	Name      string    `json:"name"`        // 用户名
	Phone     string    `json:"phone"`       // 手机号
	Password  string    `json:"password"`    // 密码
	Email     string    `json:"email"`       // 邮箱
	Status    int       `json:"status"`      // 状态: 1-正常 0-禁用
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 清空密码（返回前端前调用）
func (u *TbUser) ClearPassword() {
	u.Password = ""
}

type tbUserModel struct{}

var TbUserModel = &tbUserModel{}

func init() {
	_ = TbUserModel.CreateTable()
}

func (m *tbUserModel) TableName() string {
	return "tb_user"
}

// 建表
func (m *tbUserModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_user (
		uid INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		phone TEXT NOT NULL UNIQUE,
		password TEXT,
		email TEXT,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbUser{})
}

// 新增
func (m *tbUserModel) Create(ctx context.Context, user *TbUser) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), user)
}

// 按用户ID查
func (m *tbUserModel) GetByUid(ctx context.Context, uid int64) (*TbUser, error) {
	var user TbUser
	user.Uid = uid
	err := sqlite.DB.GetByPkId(m.TableName(), &user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &user, nil
}

// 按uids批量查询
func (m *tbUserModel) GetByUids(ctx context.Context, uids []int64) ([]*TbUser, error) {
	if len(uids) == 0 {
		return nil, nil
	}
	args := make([]any, len(uids))
	placeholders := make([]string, len(uids))
	for i, uid := range uids {
		args[i] = uid
		placeholders[i] = "?"
	}
	var users []*TbUser
	err := sqlite.DB.Find(m.TableName(), &users, fmt.Sprintf("uid IN (%s)", strings.Join(placeholders, ",")), args...)
	return users, err
}

// 按邮箱查
func (m *tbUserModel) GetByEmail(ctx context.Context, email string) (*TbUser, error) {
	var user TbUser
	err := sqlite.DB.FindOne(m.TableName(), &user, "email = ?", email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &user, nil
}

// 按手机号查
func (m *tbUserModel) GetByPhone(ctx context.Context, phone string) (*TbUser, error) {
	var user TbUser
	err := sqlite.DB.FindOne(m.TableName(), &user, "phone = ?", phone)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil // 不存在
		}
		return nil, err
	}
	return &user, nil
}

// 分页列表
func (m *tbUserModel) List(ctx context.Context, limit, offset int) ([]*TbUser, error) {
	var users []*TbUser
	err := sqlite.DB.Find(m.TableName(), &users, "1=1 ORDER BY uid DESC LIMIT ? OFFSET ?", limit, offset)
	return users, err
}

// 更新
func (m *tbUserModel) Update(ctx context.Context, user *TbUser) error {
	return sqlite.DB.UpdateByPkId(m.TableName(), user)
}

// 删除
func (m *tbUserModel) Delete(ctx context.Context, id int64) error {
	user := &TbUser{Uid: id}
	return sqlite.DB.DeleteByPkId(m.TableName(), user)
}

// 总数
func (m *tbUserModel) Count(ctx context.Context) (int64, error) {
	return sqlite.DB.CountAll(m.TableName())
}

// 搜索用户（按昵称或手机号模糊搜索）
func (m *tbUserModel) Search(ctx context.Context, keyword string, limit int) ([]*TbUser, error) {
	var users []*TbUser
	pattern := "%" + keyword + "%"
	err := sqlite.DB.Find(m.TableName(), &users,
		"(name LIKE ? OR phone LIKE ?) AND status = 1 ORDER BY uid DESC LIMIT ?",
		pattern, pattern, limit,
	)
	return users, err
}
