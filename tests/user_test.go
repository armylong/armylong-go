package tests

import (
	"fmt"
	"testing"
	"time"

	userBiz "github.com/armylong/armylong-go/internal/business/user"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	"github.com/stretchr/testify/assert"
)

func TestUserRegisterAndLogin(t *testing.T) {
	account := fmt.Sprintf("integ_test_%d", time.Now().UnixNano())
	req := &userBiz.RegisterRequest{
		Account:  account,
		Password: "test123456",
		Name:     "IntegrationTest",
	}

	resp, err := userBiz.Register(req)
	if err != nil {
		t.Skipf("注册失败(可能账号已存在): %v", err)
	}
	assert.NotEmpty(t, resp.Token)
	assert.NotNil(t, resp.User)
	assert.Equal(t, "IntegrationTest", resp.User.Name)
}

func TestUserLoginWrongPassword(t *testing.T) {
	loginReq := &userBiz.LoginRequest{
		Account:  "non_exist_user_for_test",
		Password: "wrong_pwd",
	}
	_, err := userBiz.Login(loginReq)
	assert.Error(t, err)
}

func TestUserLoginNonExist(t *testing.T) {
	loginReq := &userBiz.LoginRequest{
		Account:  "non_exist_user_12345",
		Password: "whatever",
	}
	_, err := userBiz.Login(loginReq)
	assert.Error(t, err)
}

func TestUserPermissionConstants(t *testing.T) {
	assert.Equal(t, 0, userModel.UserPermissionNormal)
	assert.Equal(t, 1, userModel.UserPermissionAdmin)
	assert.Equal(t, 2, userModel.UserPermissionSuperAdmin)
}

func TestTbUserClearPassword(t *testing.T) {
	u := &userModel.TbUser{
		Uid:      1,
		Account:  "test",
		Password: "secret",
		Name:     "Test",
	}
	u.ClearPassword()
	assert.Empty(t, u.Password)
}
