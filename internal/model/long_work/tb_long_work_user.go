package long_work

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 收款配置
type PayConfig struct {
	BankCard string `json:"bank_card,omitempty"` // 银行卡号
	Alipay   string `json:"alipay,omitempty"`    // 支付宝账号
	Wechat   string `json:"wechat,omitempty"`    // 微信账号
}

func (p *PayConfig) Value() (driver.Value, error) {
	if p == nil {
		return nil, nil
	}
	return json.Marshal(p)
}

func (p *PayConfig) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into PayConfig", value)
	}
	return json.Unmarshal(bytes, p)
}

// 工作系统用户
type TbLongWorkUser struct {
	Uid        int64      `json:"uid" db:"pk"` // 用户uid，关联主系统用户表
	RealName   string     `json:"real_name"`   // 真实姓名
	IdCard     string     `json:"id_card"`     // 身份证号
	PayConfig  *PayConfig `json:"pay_config"`  // 收款配置
	TokenUid   int64      `json:"token_uid"`   // 提交飞书用的token对应的uid
	InviterUid int64      `json:"inviter_uid"` // 邀请人uid，0=无邀请人
	Status     int        `json:"status"`      // 用户状态: 1正常 2封禁
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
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
		pay_config TEXT,
		token_uid INTEGER NOT NULL DEFAULT 0,
		inviter_uid INTEGER NOT NULL DEFAULT 0,
		status INTEGER NOT NULL DEFAULT 1,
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
func (m *tbLongWorkUserModel) Create(ctx context.Context, user *TbLongWorkUser) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), user)
}

// 按uid查询
func (m *tbLongWorkUserModel) GetByUid(ctx context.Context, uid int64) (*TbLongWorkUser, error) {
	var user TbLongWorkUser
	user.Uid = uid
	err := sqlite.DB.GetByPkId(m.TableName(), &user)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 用户不存在，不是错误
		}
		return nil, err
	}
	return &user, nil
}

// 按uids查询
func (m *tbLongWorkUserModel) GetByUids(ctx context.Context, uids []int64) ([]*TbLongWorkUser, error) {
	if len(uids) == 0 {
		return nil, nil
	}

	pkIds := make([]any, len(uids))
	for i, id := range uids {
		pkIds[i] = id
	}

	var users []*TbLongWorkUser
	if err := sqlite.DB.GetByPkIds(m.TableName(), &users, pkIds); err != nil {
		return nil, err
	}
	return users, nil
}

// 更新
func (m *tbLongWorkUserModel) Update(ctx context.Context, user *TbLongWorkUser) error {
	user.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), user)
}

// 插入或更新，有则更新无则创建
func (m *tbLongWorkUserModel) Upsert(ctx context.Context, user *TbLongWorkUser) error {
	return sqlite.DB.Upsert(m.TableName(), user, "uid")
}

// 封禁用户
func (m *tbLongWorkUserModel) Ban(ctx context.Context, uid int64) error {
	return sqlite.DB.UpdateByWhere(m.TableName(), &TbLongWorkUser{Uid: uid, Status: UserStatusBanned}, []string{"status"}, "uid = ?", []any{uid})
}

// 解封用户
func (m *tbLongWorkUserModel) Unban(ctx context.Context, uid int64) error {
	return sqlite.DB.UpdateByWhere(m.TableName(), &TbLongWorkUser{Uid: uid, Status: UserStatusNormal}, []string{"status"}, "uid = ?", []any{uid})
}

// 查询用户是否被封禁
func (m *tbLongWorkUserModel) IsBanned(ctx context.Context, uid int64) (bool, error) {
	var user TbLongWorkUser
	user.Uid = uid
	err := sqlite.DB.GetByPkId(m.TableName(), &user)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil // 用户不存在，不是错误
		}
		return false, err
	}
	return user.Status == UserStatusBanned, nil
}

// 查询所有正常用户
func (m *tbLongWorkUserModel) ListNormal(ctx context.Context) ([]*TbLongWorkUser, error) {
	var users []*TbLongWorkUser
	err := sqlite.DB.Find(m.TableName(), &users, "status = ? ORDER BY uid DESC", UserStatusNormal)
	return users, err
}

// 分页查询用户，默认按主键倒排
func (m *tbLongWorkUserModel) FindPage(ctx context.Context, offset, limit int, where string, args []any, orderBy string) ([]*TbLongWorkUser, int64, error) {
	if orderBy == "" {
		pk, _ := sqlite.DB.GetPrimaryKey(reflect.ValueOf(TbLongWorkUser{}))
		orderBy = pk + " DESC"
	}
	var users []*TbLongWorkUser
	total, err := sqlite.DB.FindPage(m.TableName(), &users, offset, limit, where, args, orderBy)
	return users, total, err
}
