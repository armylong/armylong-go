package tests

import (
	"testing"

	longStoreCs "github.com/armylong/armylong-go/internal/cs/long_store"
	"github.com/stretchr/testify/assert"
)

func TestAppListItemStructure(t *testing.T) {
	item := &longStoreCs.AppListItem{
		AppId:       1,
		AppName:     "TestApp",
		Desc:        "A test app",
		Icon:        "test.svg",
		Url:         "/test",
		Type:        1,
		Permission:  0,
		IsInstalled: true,
	}
	assert.Equal(t, "TestApp", item.AppName)
	assert.True(t, item.IsInstalled)
}

func TestInstallAppRequest(t *testing.T) {
	req := &longStoreCs.InstallAppRequest{
		Uid:   1,
		AppId: 100,
	}
	assert.Equal(t, int64(1), req.Uid)
	assert.Equal(t, int64(100), req.AppId)
}

func TestStaticPathItem(t *testing.T) {
	item := &longStoreCs.StaticPathItem{
		Name:       "测试",
		Path:       "test",
		Desc:       "测试路径",
		Type:       1,
		Permission: 0,
	}
	assert.Equal(t, "测试", item.Name)
}

func TestAddAppRequest(t *testing.T) {
	req := &longStoreCs.AddAppRequest{
		Uid:        1,
		AppName:    "NewApp",
		Desc:       "New app desc",
		Icon:       "new.svg",
		Url:        "/new",
		Type:       2,
		Permission: 1,
	}
	assert.Equal(t, "NewApp", req.AppName)
	assert.Equal(t, 2, req.Type)
}
