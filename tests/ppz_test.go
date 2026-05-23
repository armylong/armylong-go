package tests

import (
	"testing"

	ppzCs "github.com/armylong/armylong-go/internal/cs/ppz"
	ppzModel "github.com/armylong/armylong-go/internal/model/ppz"
	"github.com/stretchr/testify/assert"
)

func TestPpzOrderStatusConstants(t *testing.T) {
	assert.Equal(t, 0, ppzModel.OrderStatusCancelled)
	assert.Equal(t, 1, ppzModel.OrderStatusMatching)
	assert.Equal(t, 2, ppzModel.OrderStatusAccepted)
	assert.Equal(t, 3, ppzModel.OrderStatusConfirmed)
	assert.Equal(t, 4, ppzModel.OrderStatusMatchFailed)
}

func TestPpzUserStatusConstants(t *testing.T) {
	assert.Equal(t, 1, ppzModel.UserStatusNormal)
	assert.Equal(t, 2, ppzModel.UserStatusBanned)
	assert.Equal(t, 1, ppzModel.DriverStatusNormal)
	assert.Equal(t, 2, ppzModel.DriverStatusBanned)
}

func TestPpzCarStatusConstants(t *testing.T) {
	assert.Equal(t, 0, ppzModel.CarStatusDeleted)
	assert.Equal(t, 1, ppzModel.CarStatusNormal)
}

func TestPpzAuditStatusConstants(t *testing.T) {
	assert.Equal(t, 0, ppzModel.AuditStatusDeleted)
	assert.Equal(t, 1, ppzModel.AuditStatusPending)
	assert.Equal(t, 2, ppzModel.AuditStatusApproved)
	assert.Equal(t, 3, ppzModel.AuditStatusRejected)
}

func TestCheckDriverResponse(t *testing.T) {
	resp := &ppzCs.CheckDriverResponse{IsCertified: true}
	assert.True(t, resp.IsCertified)
}

func TestCreateOrderRequest(t *testing.T) {
	req := &ppzCs.CreateOrderRequest{
		StartGaodeData: "{}",
		DestGaodeData:  "{}",
		DepartTime:     "2026-01-01 10:00",
		TimeType:       1,
		PassengerCount: 2,
	}
	assert.Equal(t, "2026-01-01 10:00", req.DepartTime)
}

func TestCancelOrderRequest(t *testing.T) {
	req := &ppzCs.CancelOrderRequest{OrderId: 123}
	assert.Equal(t, int64(123), req.OrderId)
}

func TestBusinessAreaListRequest(t *testing.T) {
	req := &ppzCs.BusinessAreaListRequest{
		Page:     1,
		PageSize: 10,
		Status:   1,
		Keyword:  "test",
	}
	assert.Equal(t, 1, req.Page)
	assert.Equal(t, "test", req.Keyword)
}
