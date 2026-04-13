package user

import (
	"time"

	"github.com/armylong/armylong-go/internal/model/sqlite"
)

type TbUser struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
	_, err := sqlite.DB.Exec(sql)
	return err
}

func (m *tbUserModel) Create(user *TbUser) (int64, error) {
	sql := `INSERT INTO tb_user (name, email, phone, status) VALUES (?, ?, ?, ?)`
	result, err := sqlite.DB.Exec(sql, user.Name, user.Email, user.Phone, user.Status)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *tbUserModel) GetByID(id int64) (*TbUser, error) {
	sql := `SELECT id, name, email, phone, status, created_at, updated_at FROM tb_user WHERE id = ?`
	user := &TbUser{}
	err := sqlite.DB.QueryRow(sql, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Phone, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (m *tbUserModel) GetByEmail(email string) (*TbUser, error) {
	sql := `SELECT id, name, email, phone, status, created_at, updated_at FROM tb_user WHERE email = ?`
	user := &TbUser{}
	err := sqlite.DB.QueryRow(sql, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Phone, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (m *tbUserModel) List(limit, offset int) ([]*TbUser, error) {
	sql := `SELECT id, name, email, phone, status, created_at, updated_at FROM tb_user ORDER BY id DESC LIMIT ? OFFSET ?`
	rows, err := sqlite.DB.Query(sql, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*TbUser
	for rows.Next() {
		user := &TbUser{}
		err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.Phone, &user.Status, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (m *tbUserModel) Update(user *TbUser) error {
	sql := `UPDATE tb_user SET name = ?, email = ?, phone = ?, status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := sqlite.DB.Exec(sql, user.Name, user.Email, user.Phone, user.Status, user.ID)
	return err
}

func (m *tbUserModel) Delete(id int64) error {
	sql := `DELETE FROM tb_user WHERE id = ?`
	_, err := sqlite.DB.Exec(sql, id)
	return err
}

func (m *tbUserModel) Count() (int64, error) {
	sql := `SELECT COUNT(*) FROM tb_user`
	var count int64
	err := sqlite.DB.QueryRow(sql).Scan(&count)
	return count, err
}
