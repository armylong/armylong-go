package user

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	SuperAdminAccount = "armylong"
)

const (
	UserPermissionNormal     = 0
	UserPermissionSuperAdmin = 1
	UserPermissionAdmin      = 2
)

type TbAdminUser struct {
	ID        int64     `json:"id" db:"pk"`
	Uid       int64     `json:"uid"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type tbAdminUserModel struct{}

var TbAdminUserModel = &tbAdminUserModel{}

func init() {
	_ = TbAdminUserModel.CreateTable()
}

func (m *tbAdminUserModel) TableName() string {
	return "tb_admin_user"
}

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

func (m *tbAdminUserModel) Create(admin *TbAdminUser) (int64, error) {
	return sqlite.DB.Insert(m.TableName(), admin)
}

func (m *tbAdminUserModel) GetByUid(uid int64) (*TbAdminUser, error) {
	var admin TbAdminUser
	err := sqlite.DB.FindOne(m.TableName(), &admin, "uid = ?", uid)
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (m *tbAdminUserModel) IsAdmin(uid int64) bool {
	admin, err := m.GetByUid(uid)
	if err != nil || admin == nil {
		return false
	}
	return admin.Status == 1
}

func (m *tbAdminUserModel) SetAdmin(uid int64, isAdmin bool) error {
	existing, _ := m.GetByUid(uid)
	status := 0
	if isAdmin {
		status = 1
	}
	if existing != nil {
		existing.Status = status
		return sqlite.DB.UpdateByPkId(m.TableName(), existing)
	}
	admin := &TbAdminUser{
		Uid:    uid,
		Status: status,
	}
	_, err := m.Create(admin)
	return err
}

func (m *tbAdminUserModel) CountAdmins() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "status = 1")
}

func (m *tbAdminUserModel) ListAdminUids() ([]int64, error) {
	var admins []*TbAdminUser
	err := sqlite.DB.Find(m.TableName(), &admins, "status = 1")
	if err != nil {
		return nil, err
	}
	uids := make([]int64, len(admins))
	for i, admin := range admins {
		uids[i] = admin.Uid
	}
	return uids, nil
}

func (m *tbAdminUserModel) IsSuperAdmin(uid int64) bool {
	user, err := TbUserModel.GetByUid(uid)
	if err != nil || user == nil {
		return false
	}
	return user.Account == SuperAdminAccount
}

func (m *tbAdminUserModel) GetUserPermission(uid int64) int {
	if m.IsSuperAdmin(uid) {
		return UserPermissionSuperAdmin
	}
	if m.IsAdmin(uid) {
		return UserPermissionAdmin
	}
	return UserPermissionNormal
}
