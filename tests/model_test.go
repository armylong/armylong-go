package tests

import (
	"testing"

	desktopModel "github.com/armylong/armylong-go/internal/model/desktop"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	yangfenModel "github.com/armylong/armylong-go/internal/model/yangfen"
	"github.com/stretchr/testify/assert"
)

func TestDesktopAppTypeConstants(t *testing.T) {
	assert.Equal(t, 1, desktopModel.AppTypeApplication)
	assert.Equal(t, 2, desktopModel.AppTypeGame)
}

func TestDesktopUserAppStatusConstants(t *testing.T) {
	assert.Equal(t, 1, desktopModel.UserAppStatusInstalled)
	assert.Equal(t, 2, desktopModel.UserAppStatusUninstalled)
}

func TestDesktopPositionConstants(t *testing.T) {
	assert.Equal(t, "desktop", desktopModel.UserAppPositionDesktop)
	assert.Equal(t, "dock", desktopModel.UserAppPositionDock)
}

func TestDesktopGridConstants(t *testing.T) {
	assert.Equal(t, 6, desktopModel.DesktopCols)
	assert.Equal(t, 2, desktopModel.DesktopStartX)
	assert.Equal(t, 2, desktopModel.DesktopStartY)
}

func TestUserAppExtValue(t *testing.T) {
	ext := desktopModel.UserAppExt{
		Position:  "desktop",
		X:         3,
		Y:         5,
		DockIndex: 0,
	}
	val, err := ext.Value()
	assert.NoError(t, err)
	assert.NotNil(t, val)
}

func TestYangfenTxTypeConstants(t *testing.T) {
	assert.Equal(t, "recharge", yangfenModel.TxTypeRecharge)
	assert.Equal(t, "consume", yangfenModel.TxTypeConsume)
	assert.Equal(t, "transfer_out", yangfenModel.TxTypeTransferOut)
	assert.Equal(t, "transfer_in", yangfenModel.TxTypeTransferIn)
	assert.Equal(t, "refund", yangfenModel.TxTypeRefund)
}

func TestUserPermConstants(t *testing.T) {
	assert.Equal(t, 0, userModel.UserPermissionNormal)
	assert.Equal(t, 1, userModel.UserPermissionAdmin)
	assert.Equal(t, 2, userModel.UserPermissionSuperAdmin)
}
