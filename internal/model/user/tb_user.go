package user

import (
	"time"

	"github.com/armylong/armylong-go/internal/model/sqlite"
)

type TbUser struct {
	ID        int64     `json:"id" db:"pk"` // 主键ID
	Name      string    `json:"name"`       // 用户名
	Email     string    `json:"email"`      // 邮箱
	Phone     string    `json:"phone"`      // 手机号
	Status    int       `json:"status"`     // 状态: 1-正常 0-禁用
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

type tbUserModel struct{}

var TbUserModel = &tbUserModel{}

func init() {
	_ = TbUserModel.CreateTable()
}

func (m *tbUserModel) TableName() string {
	return "tb_user"
}

func (m *tbUserModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT,
		phone TEXT,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

func (m *tbUserModel) Create(user *TbUser) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), user)
}

func (m *tbUserModel) GetByID(id int64) (*TbUser, error) {
	var user TbUser
	user.ID = id
	err := sqlite.DB.GetByPkId(m.TableName(), &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *tbUserModel) GetByEmail(email string) (*TbUser, error) {
	var user TbUser
	err := sqlite.DB.FindOne(m.TableName(), &user, "email = ?", email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (m *tbUserModel) List(limit, offset int) ([]*TbUser, error) {
	var users []*TbUser
	err := sqlite.DB.Find(m.TableName(), &users, "1=1 ORDER BY id DESC LIMIT ? OFFSET ?", limit, offset)
	return users, err
}

func (m *tbUserModel) Update(user *TbUser) error {
	return sqlite.DB.UpdateByPkId(m.TableName(), user)
}

func (m *tbUserModel) Delete(id int64) error {
	user := &TbUser{ID: id}
	return sqlite.DB.DeleteByPkId(m.TableName(), user)
}

func (m *tbUserModel) Count() (int64, error) {
	return sqlite.DB.CountAll(m.TableName())
}
