package user

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	UserPermissionNormal     = 0
	UserPermissionAdmin      = 1
	UserPermissionSuperAdmin = 2
)

type TbAdminUser struct {
	ID         int64     `json:"id" db:"pk"`
	Uid        int64     `json:"uid"`
	Permission int       `json:"permission"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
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
		permission INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbAdminUser{})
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

func (m *tbAdminUserModel) GetUserPermission(uid int64) int {
	admin, err := m.GetByUid(uid)
	if err != nil || admin == nil {
		return UserPermissionNormal
	}
	return admin.Permission
}

func (m *tbAdminUserModel) SetPermission(uid int64, permission int) error {
	existing, _ := m.GetByUid(uid)
	if existing != nil {
		existing.Permission = permission
		return sqlite.DB.UpdateByPkId(m.TableName(), existing)
	}
	admin := &TbAdminUser{
		Uid:        uid,
		Permission: permission,
	}
	_, err := m.Create(admin)
	return err
}

func (m *tbAdminUserModel) SetAdmin(uid int64, isAdmin bool) error {
	permission := UserPermissionNormal
	if isAdmin {
		permission = UserPermissionAdmin
	}
	return m.SetPermission(uid, permission)
}

func (m *tbAdminUserModel) CountAdmins() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "permission >= ?", UserPermissionAdmin)
}

func (m *tbAdminUserModel) CountSuperAdmins() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "permission = ?", UserPermissionSuperAdmin)
}

func (m *tbAdminUserModel) ListAdminUids() ([]int64, error) {
	var admins []*TbAdminUser
	err := sqlite.DB.Find(m.TableName(), &admins, "permission >= ?", UserPermissionAdmin)
	if err != nil {
		return nil, err
	}
	uids := make([]int64, len(admins))
	for i, admin := range admins {
		uids[i] = admin.Uid
	}
	return uids, nil
}

func (m *tbAdminUserModel) ListAll() ([]*TbAdminUser, error) {
	var admins []*TbAdminUser
	err := sqlite.DB.Find(m.TableName(), &admins, "permission >= ?", UserPermissionAdmin)
	if err != nil {
		return nil, err
	}
	return admins, nil
}
