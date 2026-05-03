// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	CarStatusDeleted = 0 // 已删除
	CarStatusNormal  = 1 // 正常
)

type TbPpzCars struct {
	CarId              int64     `json:"car_id" db:"pk"` // 车辆ID（主键）
	Uid                int64     `json:"uid"`            // 用户ID
	CarModel           string    `json:"car_model"`      // 车辆型号
	CarLicensePhoto    string    `json:"car_license_photo"`  // 行驶证照片
	DriverLicensePhoto string    `json:"driver_license_photo"` // 驾驶证照片
	LicensePlate       string    `json:"license_plate"`  // 车牌号
	CarColor           string    `json:"car_color"`      // 车辆颜色
	Seats              int       `json:"seats"`          // 乘客座位数
	CarPhoto           string    `json:"car_photo"`      // 车辆照片
	Description        string    `json:"description"`    // 车辆简介
	Status             int       `json:"status"`         // 状态: 1-正常 0-删除
	CreatedAt          time.Time `json:"created_at"`     // 创建时间
	UpdatedAt          time.Time `json:"updated_at"`     // 更新时间
}

type tbPpzCarsModel struct{}

var TbPpzCarsModel = &tbPpzCarsModel{}

func init() {
	_ = TbPpzCarsModel.CreateTable()
}

func (m *tbPpzCarsModel) TableName() string {
	return "tb_ppz_cars"
}

func (m *tbPpzCarsModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_cars (
		car_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		car_model TEXT NOT NULL,
		car_license_photo TEXT NOT NULL,
		driver_license_photo TEXT NOT NULL,
		license_plate TEXT NOT NULL,
		car_color TEXT NOT NULL,
		seats INTEGER NOT NULL DEFAULT 5,
		car_photo TEXT NOT NULL,
		description TEXT NOT NULL,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbPpzCars{})
}

func (m *tbPpzCarsModel) Create(car *TbPpzCars) (int64, error) {
	if car.Status == 0 {
		car.Status = CarStatusNormal
	}
	return sqlite.DB.Insert(m.TableName(), car)
}

func (m *tbPpzCarsModel) GetById(carId int64) (*TbPpzCars, error) {
	var car TbPpzCars
	car.CarId = carId
	err := sqlite.DB.GetByPkId(m.TableName(), &car)
	if err != nil {
		return nil, err
	}
	return &car, nil
}

func (m *tbPpzCarsModel) GetByUidAndId(uid, carId int64) (*TbPpzCars, error) {
	var car TbPpzCars
	err := sqlite.DB.FindOne(m.TableName(), &car, "uid = ? AND car_id = ?", uid, carId)
	if err != nil {
		return nil, err
	}
	return &car, nil
}

func (m *tbPpzCarsModel) ListByUid(uid int64, status int) ([]*TbPpzCars, error) {
	var cars []*TbPpzCars
	var err error

	if status == 0 {
		err = sqlite.DB.Find(m.TableName(), &cars, "uid = ? AND status = 1 ORDER BY created_at DESC", uid)
	} else {
		err = sqlite.DB.Find(m.TableName(), &cars, "uid = ? AND status = ? ORDER BY created_at DESC", uid, status)
	}

	return cars, err
}

func (m *tbPpzCarsModel) Delete(carId int64) error {
	car := &TbPpzCars{CarId: carId}
	return sqlite.DB.DeleteByPkId(m.TableName(), car)
}

func (m *tbPpzCarsModel) Update(car *TbPpzCars) error {
	return sqlite.DB.UpdateByPkId(m.TableName(), car)
}

func (m *tbPpzCarsModel) CountCars() (int64, error) {
	return sqlite.DB.CountAll(m.TableName())
}

func (m *tbPpzCarsModel) CountByUid(uid int64) (int64, error) {
	var cars []*TbPpzCars
	err := sqlite.DB.Find(m.TableName(), &cars, "uid = ? AND status = 1", uid)
	if err != nil {
		return 0, err
	}
	return int64(len(cars)), nil
}

func (m *tbPpzCarsModel) ListAllByUid(uid int64) ([]*TbPpzCars, error) {
	var cars []*TbPpzCars
	err := sqlite.DB.Find(m.TableName(), &cars, "uid = ? AND status = 1 ORDER BY created_at DESC", uid)
	return cars, err
}

func (m *tbPpzCarsModel) GetAllDistinctUids() ([]int64, error) {
	var cars []*TbPpzCars
	err := sqlite.DB.Find(m.TableName(), &cars, "1=1")
	if err != nil {
		return nil, err
	}

	uidMap := make(map[int64]bool)
	for _, car := range cars {
		uidMap[car.Uid] = true
	}

	uids := make([]int64, 0, len(uidMap))
	for uid := range uidMap {
		uids = append(uids, uid)
	}

	return uids, nil
}

func (m *tbPpzCarsModel) GetDistinctUidsByStatus(status int) ([]int64, error) {
	allUids, err := m.GetAllDistinctUids()
	if err != nil {
		return nil, err
	}

	if status == 0 {
		return allUids, nil
	}

	var filteredUids []int64
	for _, uid := range allUids {
		isDriverBanned, _ := TbPpzUserModel.IsDriverBanned(uid)
		if status == 2 && isDriverBanned {
			filteredUids = append(filteredUids, uid)
		} else if status == 1 && !isDriverBanned {
			filteredUids = append(filteredUids, uid)
		}
	}

	return filteredUids, nil
}

func (m *tbPpzCarsModel) CountDistinctUids() (int64, error) {
	uids, err := m.GetAllDistinctUids()
	if err != nil {
		return 0, err
	}
	return int64(len(uids)), nil
}
