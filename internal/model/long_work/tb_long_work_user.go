package long_work

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 工作系统用户
type TbLongWorkUser struct {
	Uid        int64     `json:"uid" db:"pk"` // 用户uid，关联主系统用户表
	RealName   string    `json:"real_name"`   // 真实姓名
	IdCard     string    `json:"id_card"`     // 身份证号
	BankCard   string    `json:"bank_card"`   // 银行卡号
	TokenUid   int64     `json:"token_uid"`   // 提交飞书用的token对应的uid
	InviterUid int64     `json:"inviter_uid"` // 邀请人uid，0=无邀请人
	Status     int       `json:"status"`      // 用户状态: 0正常 1封禁
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type tbLongWorkUserModel struct{}

var TbLongWorkUserModel = &tbLongWorkUserModel{}

func init() {
	_ = TbLongWorkUserModel.CreateTable()
}

func (m *tbLongWorkUserModel) TableName() string {
	return "tb_long_work_user"
}

// 建表
func (m *tbLongWorkUserModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_long_work_user (
		uid INTEGER PRIMARY KEY,
		real_name TEXT NOT NULL DEFAULT '',
		id_card TEXT NOT NULL DEFAULT '',
		bank_card TEXT NOT NULL DEFAULT '',
		token_uid INTEGER NOT NULL DEFAULT 0,
		inviter_uid INTEGER NOT NULL DEFAULT 0,
		status INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbLongWorkUser{})
}

// 新增
func (m *tbLongWorkUserModel) Create(user *TbLongWorkUser) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), user)
}

// 按uid查询
func (m *tbLongWorkUserModel) GetByUid(uid int64) (*TbLongWorkUser, error) {
	var user TbLongWorkUser
	user.Uid = uid
	err := sqlite.DB.GetByPkId(m.TableName(), &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// 更新
func (m *tbLongWorkUserModel) Update(user *TbLongWorkUser) error {
	user.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), user)
}

// 封禁用户
func (m *tbLongWorkUserModel) Ban(uid int64) error {
	user, err := m.GetByUid(uid)
	if err != nil {
		return err
	}
	user.Status = UserStatusBanned
	return m.Update(user)
}

// 解封用户
func (m *tbLongWorkUserModel) Unban(uid int64) error {
	user, err := m.GetByUid(uid)
	if err != nil {
		return err
	}
	user.Status = UserStatusNormal
	return m.Update(user)
}

// 查询所有正常用户
func (m *tbLongWorkUserModel) ListNormal() ([]*TbLongWorkUser, error) {
	var users []*TbLongWorkUser
	err := sqlite.DB.Find(m.TableName(), &users, "status = ? ORDER BY uid DESC", UserStatusNormal)
	return users, err
}
