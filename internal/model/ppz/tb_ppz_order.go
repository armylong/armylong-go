package ppz

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/armylong/go-library/service/sqlite"
)

const (
	OrderStatusCancelled   = 0 // 已取消
	OrderStatusMatching    = 1 // 匹配中
	OrderStatusAccepted    = 2 // 已接单
	OrderStatusConfirmed   = 3 // 已确认
	OrderStatusMatchFailed = 4 // 匹配失败
)

const (
	TimeTypeDepart = 1 // 按时出发
	TimeTypeArrive = 2 // 按时到达
)

type OrderGaodeData struct {
	FormattedAddress string  `json:"formatted_address"`
	Lng              float64 `json:"lng"`
	Lat              float64 `json:"lat"`
	Province         string  `json:"province"`
	City             string  `json:"city"`
	District         string  `json:"district"`
	Township         string  `json:"township"`
	Adcode           string  `json:"adcode"`
	AoiName          string  `json:"aoi_name"`
}

func (d OrderGaodeData) Value() (driver.Value, error) {
	return json.Marshal(d)
}

func (d *OrderGaodeData) Scan(value interface{}) error {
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
		return fmt.Errorf("cannot scan %T into OrderGaodeData", value)
	}
	return json.Unmarshal(bytes, d)
}

type TbPpzOrder struct {
	OrderId        int64           `json:"order_id" db:"pk"`
	Uid            int64           `json:"uid"`
	TripId         int64           `json:"trip_id"`
	StartRemark    string          `json:"start_remark"`
	StartGaodeData *OrderGaodeData `json:"start_gaode_data"`
	DestRemark     string          `json:"dest_remark"`
	DestGaodeData  *OrderGaodeData `json:"dest_gaode_data"`
	DepartDate     string          `json:"depart_date"`
	DepartTime     string          `json:"depart_time"`
	TimeType       int             `json:"time_type"`
	TimeFlex       int             `json:"time_flex"`
	PassengerCount int             `json:"passenger_count"`
	IsCharter      int             `json:"is_charter"`
	OrderStatus    int             `json:"order_status"`
	CancelReason   string          `json:"cancel_reason"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type tbPpzOrderModel struct{}

var TbPpzOrderModel = &tbPpzOrderModel{}

func init() {
	_ = TbPpzOrderModel.CreateTable()
}

func (m *tbPpzOrderModel) TableName() string {
	return "tb_ppz_order"
}

func (m *tbPpzOrderModel) CreateTable() error {
	sql := `
	CREATE TABLE IF NOT EXISTS tb_ppz_order (
		order_id INTEGER PRIMARY KEY AUTOINCREMENT,
		uid INTEGER NOT NULL,
		trip_id INTEGER DEFAULT 0,
		start_remark TEXT DEFAULT '',
		start_gaode_data TEXT,
		dest_remark TEXT DEFAULT '',
		dest_gaode_data TEXT,
		depart_date TEXT DEFAULT '',
		depart_time TEXT DEFAULT '',
		time_type INTEGER DEFAULT 1,
		time_flex INTEGER DEFAULT 0,
		passenger_count INTEGER DEFAULT 1,
		is_charter INTEGER DEFAULT 0,
		order_status INTEGER DEFAULT 1,
		cancel_reason TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)
	`
	_, err := sqlite.DB.DB().Exec(sql)
	if err != nil {
		return err
	}
	return sqlite.DB.AutoMigrate(m.TableName(), &TbPpzOrder{})
}

func (m *tbPpzOrderModel) Create(order *TbPpzOrder) (int64, error) {
	if order.OrderStatus == 0 {
		order.OrderStatus = OrderStatusMatching
	}
	if order.PassengerCount == 0 {
		order.PassengerCount = 1
	}
	if order.TimeType == 0 {
		order.TimeType = TimeTypeDepart
	}
	return sqlite.DB.Insert(m.TableName(), order)
}

func (m *tbPpzOrderModel) GetById(orderId int64) (*TbPpzOrder, error) {
	var order TbPpzOrder
	order.OrderId = orderId
	err := sqlite.DB.GetByPkId(m.TableName(), &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (m *tbPpzOrderModel) Update(order *TbPpzOrder) error {
	order.UpdatedAt = time.Now()
	return sqlite.DB.UpdateByPkId(m.TableName(), order)
}

func (m *tbPpzOrderModel) Cancel(orderId int64, reason string) error {
	order, err := m.GetById(orderId)
	if err != nil {
		return err
	}
	order.OrderStatus = OrderStatusCancelled
	order.CancelReason = reason
	return m.Update(order)
}

func (m *tbPpzOrderModel) Accept(orderId int64, tripId int64) error {
	order, err := m.GetById(orderId)
	if err != nil {
		return err
	}
	order.OrderStatus = OrderStatusAccepted
	order.TripId = tripId
	return m.Update(order)
}

func (m *tbPpzOrderModel) Confirm(orderId int64) error {
	order, err := m.GetById(orderId)
	if err != nil {
		return err
	}
	order.OrderStatus = OrderStatusConfirmed
	return m.Update(order)
}

func (m *tbPpzOrderModel) MatchFailed(orderId int64) error {
	order, err := m.GetById(orderId)
	if err != nil {
		return err
	}
	order.OrderStatus = OrderStatusMatchFailed
	return m.Update(order)
}

func (m *tbPpzOrderModel) ListByUid(uid int64) ([]*TbPpzOrder, error) {
	var orders []*TbPpzOrder
	err := sqlite.DB.Find(m.TableName(), &orders, "uid = ? AND order_status > 0 ORDER BY created_at DESC", uid)
	return orders, err
}

func (m *tbPpzOrderModel) ListByTripId(tripId int64) ([]*TbPpzOrder, error) {
	var orders []*TbPpzOrder
	err := sqlite.DB.Find(m.TableName(), &orders, "trip_id = ? AND order_status > 0 ORDER BY created_at ASC", tripId)
	return orders, err
}

func (m *tbPpzOrderModel) ListByTripIdAndUid(tripId, uid int64) ([]*TbPpzOrder, error) {
	var orders []*TbPpzOrder
	err := sqlite.DB.Find(m.TableName(), &orders, "trip_id = ? AND uid = ? AND order_status > 0 ORDER BY created_at ASC", tripId, uid)
	return orders, err
}

func (m *tbPpzOrderModel) ListMatching(limit, offset int) ([]*TbPpzOrder, error) {
	var orders []*TbPpzOrder
	err := sqlite.DB.Find(m.TableName(), &orders, "order_status = ? ORDER BY depart_date ASC, depart_time ASC LIMIT ? OFFSET ?", OrderStatusMatching, limit, offset)
	return orders, err
}

func (m *tbPpzOrderModel) CountMatching() (int64, error) {
	return sqlite.DB.Count(m.TableName(), "order_status = ?", OrderStatusMatching)
}

func (m *tbPpzOrderModel) GetActiveByUid(uid int64) (*TbPpzOrder, error) {
	var order TbPpzOrder
	err := sqlite.DB.FindOne(m.TableName(), &order, "uid = ? AND order_status IN (?, ?, ?) ORDER BY created_at DESC LIMIT 1", uid, OrderStatusMatching, OrderStatusAccepted, OrderStatusConfirmed)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (m *tbPpzOrderModel) ListRecentByUid(uid int64, limit int) ([]*TbPpzOrder, error) {
	var orders []*TbPpzOrder
	err := sqlite.DB.Find(m.TableName(), &orders, "uid = ? AND order_status > 0 ORDER BY created_at DESC LIMIT ?", uid, limit)
	return orders, err
}
