package tests

import (
	"testing"

	apiCatcherCs "github.com/armylong/armylong-go/internal/cs/api_catcher"
	indexCs "github.com/armylong/armylong-go/internal/cs/index"
	sessionDataCs "github.com/armylong/armylong-go/internal/cs/session_data"
	settingsCs "github.com/armylong/armylong-go/internal/cs/settings"
	userCs "github.com/armylong/armylong-go/internal/cs/user"
	yangfenCs "github.com/armylong/armylong-go/internal/cs/yangfen"
	"github.com/stretchr/testify/assert"
)

func TestApiCatcherUploadRequest(t *testing.T) {
	req := &apiCatcherCs.UploadRequest{
		FilterList: []string{"a", "b"},
		ApiData:    map[string]interface{}{"url": "/test"},
	}
	assert.Len(t, req.FilterList, 2)
}

func TestApiCatcherListResponse(t *testing.T) {
	resp := &apiCatcherCs.ListResponse{
		List:  []*apiCatcherCs.ApiCatcherRecord{},
		Total: 0,
	}
	assert.Empty(t, resp.List)
}

func TestIndexDesktopAppInfo(t *testing.T) {
	info := &indexCs.DesktopAppInfo{
		AppId:   1,
		AppName: "Test",
		X:       3,
		Y:       5,
	}
	assert.Equal(t, int64(1), info.AppId)
}

func TestIndexDockAppInfo(t *testing.T) {
	info := &indexCs.DockAppInfo{
		AppId:     2,
		AppName:   "Dock",
		DockIndex: 0,
	}
	assert.Equal(t, 0, info.DockIndex)
}

func TestSessionDataRequest(t *testing.T) {
	req := &sessionDataCs.SessionDataRequest{
		Keys: []string{"user", "ppz_user"},
	}
	assert.Len(t, req.Keys, 2)
}

func TestSettingsSetDesktopAppRequest(t *testing.T) {
	req := &settingsCs.SetDesktopAppRequest{
		Uid:   1,
		AppId: 10,
		X:     5,
		Y:     3,
	}
	assert.Equal(t, 5, req.X)
}

func TestSettingsSetDockAppRequest(t *testing.T) {
	req := &settingsCs.SetDockAppRequest{
		Uid:       1,
		AppId:     10,
		DockIndex: 2,
	}
	assert.Equal(t, 2, req.DockIndex)
}

func TestUserGetUserInfoRequest(t *testing.T) {
	req := &userCs.GetUserInfoRequest{}
	assert.NotNil(t, req)
}

func TestUserUpdateUserInfoRequest(t *testing.T) {
	req := &userCs.UpdateUserInfoRequest{
		Name:  "NewName",
		Email: "test@example.com",
	}
	assert.Equal(t, "NewName", req.Name)
}

func TestYangfenConsumeRequest(t *testing.T) {
	req := &yangfenCs.ConsumeRequest{
		Amount: 50,
	}
	assert.Equal(t, 50, req.Amount)
}

func TestYangfenTransactionRecord(t *testing.T) {
	record := yangfenCs.TransactionRecord{
		Id:          "tx_001",
		Type:        "recharge",
		Amount:      100,
		Balance:     100,
		Description: "充值",
	}
	assert.Equal(t, "tx_001", record.Id)
	assert.Equal(t, 100, record.Amount)
}
