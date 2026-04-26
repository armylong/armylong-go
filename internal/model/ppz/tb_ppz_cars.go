// Package ppz 提供拼拼车相关的数据模型
package ppz

import (
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

// 审核状态常量
const (
	ReviewStatusPending  = 1 // 审核中
	ReviewStatusApproved = 2 // 审核通过
	ReviewStatusRejected = 3 // 审核拒绝
)

// 车辆状态常量
const (
	CarStatusNormal  = 1 // 正常
	CarStatusDeleted = 0 // 删除
)

// TbPpzCars 车辆表结构
type TbPpzCars struct {
	CarId        int64     `json:"car_id" db:"pk"` // 主键ID
	Uid          int64     `json:"uid"`            // 用户ID
	CarModel     string    `json:"car_model"`      // 车辆型号
	LicensePhoto string    `json:"license_photo"`  // 行驶证照片
	DriverPhoto  string    `json:"driver_photo"`   // 驾驶证照片
	Seats        int       `json:"seats"`          // 乘客座位数
	CarPhoto     string    `json:"car_photo"`      // 车辆生活照
	Description  string    `json:"description"`    // 车辆简介
	Status       int       `json:"status"`         // 车辆状态: 1正常, 0删除
	CreatedAt    time.Time `json:"created_at"`     // 创建时间
	UpdatedAt    time.Time `json:"updated_at"`     // 更新时间
}

type tbPpzCarsModel struct{}

var TbPpzCarsModel = &tbPpzCarsModel{}

func init() {
	_ = TbPpzCarsModel.CreateTable()
}

func (m *tbPpzCarsModel) TableName() string {
	return "tb_ppz_cars"
}

// CreateTable 创建车辆表
func (m *tbPpzCarsModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_cars (
		car_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		car_model TEXT NOT NULL,
		license_photo TEXT NOT NULL,
		driver_photo TEXT NOT NULL,
		seats INTEGER NOT NULL DEFAULT 5,
		car_photo TEXT NOT NULL,
		description TEXT NOT NULL,
		status INTEGER DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	return err
}

// Create 新增车辆
func (m *tbPpzCarsModel) Create(car *TbPpzCars) (int64, error) {
	car.Status = CarStatusNormal
	return sqlite.DB.Insert(m.TableName(), car)
}

// GetById 根据ID查询车辆
func (m *tbPpzCarsModel) GetById(carId int64) (*TbPpzCars, error) {
	var car TbPpzCars
	car.CarId = carId
	err := sqlite.DB.GetByPkId(m.TableName(), &car)
	if err != nil {
		return nil, err
	}
	return &car, nil
}

// GetByUidAndId 根据用户ID和车辆ID查询（用于权限校验）
func (m *tbPpzCarsModel) GetByUidAndId(uid, carId int64) (*TbPpzCars, error) {
	var car TbPpzCars
	err := sqlite.DB.FindOne(m.TableName(), &car, "uid = ? AND car_id = ?", uid, carId)
	if err != nil {
		return nil, err
	}
	return &car, nil
}

// ListByUid 查询用户的车辆列表
// status: 可选筛选条件，0表示查询所有
func (m *tbPpzCarsModel) ListByUid(uid int64, status int) ([]*TbPpzCars, error) {
	var cars []*TbPpzCars
	var err error

	if status == 0 {
		err = sqlite.DB.Find(m.TableName(), &cars, "uid = ? ORDER BY created_at DESC", uid)
	} else {
		err = sqlite.DB.Find(m.TableName(), &cars, "uid = ? AND status = ? ORDER BY created_at DESC", uid, status)
	}

	return cars, err
}

// Delete 删除车辆
func (m *tbPpzCarsModel) Delete(carId int64) error {
	car := &TbPpzCars{CarId: carId}
	return sqlite.DB.DeleteByPkId(m.TableName(), car)
}

// Update 更新车辆信息
func (m *tbPpzCarsModel) Update(car *TbPpzCars) error {
	return sqlite.DB.UpdateByPkId(m.TableName(), car)
}

// HasApprovedCar 检查用户是否有审核通过的车辆
func (m *tbPpzCarsModel) HasApprovedCar(uid int64) (bool, error) {
	// 注意：审核状态现在存储在审核表中，此方法需要从审核表查询
	// 暂时返回false，后续在业务逻辑中实现
	return false, nil
}

// CountCars 统计车辆总数
func (m *tbPpzCarsModel) CountCars() (int64, error) {
	return sqlite.DB.CountAll(m.TableName())
}

// CountApprovedCars 统计审核通过的车辆数
func (m *tbPpzCarsModel) CountApprovedCars() (int64, error) {
	// 注意：审核状态现在存储在审核表中，此方法需要从审核表查询
	// 暂时返回0，后续在业务逻辑中实现
	return 0, nil
}

// CountByUid 统计某个用户的车辆数
func (m *tbPpzCarsModel) CountByUid(uid int64) (int64, error) {
	var cars []*TbPpzCars
	err := sqlite.DB.Find(m.TableName(), &cars, "uid = ?", uid)
	if err != nil {
		return 0, err
	}
	return int64(len(cars)), nil
}

// RejectAllCarsByUid 将用户的所有车辆置为驳回状态
func (m *tbPpzCarsModel) RejectAllCarsByUid(uid int64) error {
	// 注意：审核状态现在存储在审核表中，此方法需要从审核表更新
	// 暂时返回nil，后续在业务逻辑中实现
	return nil
}

// ListAllByUid 获取用户的所有车辆（不限制状态）
func (m *tbPpzCarsModel) ListAllByUid(uid int64) ([]*TbPpzCars, error) {
	var cars []*TbPpzCars
	err := sqlite.DB.Find(m.TableName(), &cars, "uid = ? ORDER BY created_at DESC", uid)
	return cars, err
}

// GetAllDistinctUids 获取所有有车辆的用户UID（去重）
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

// GetDistinctUidsByStatus 根据状态筛选获取用户UID
// status: 1-正常（用户扩展表记录status=1或无记录）, 2-已封禁（用户扩展表记录status=2）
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

// CountDistinctUids 统计有车辆的用户数（潜在司机数）
func (m *tbPpzCarsModel) CountDistinctUids() (int64, error) {
	uids, err := m.GetAllDistinctUids()
	if err != nil {
		return 0, err
	}
	return int64(len(uids)), nil
}
