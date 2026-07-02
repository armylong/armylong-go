package user

import (
	"errors"
	"time"

	longStoreBiz "github.com/armylong/armylong-go/internal/business/long_store"
	"github.com/armylong/armylong-go/internal/middlewares"
	"github.com/armylong/armylong-go/internal/model/user"
	libraryUtils "github.com/armylong/go-library/utils"
	"golang.org/x/crypto/bcrypt"
)

// 注册
func Register(req *RegisterRequest) (*LoginResponse, error) {
	if req.Phone == "" || req.Password == "" {
		return nil, errors.New("手机号和密码不能为空")
	}

	if !libraryUtils.IsPhoneNumberValid(req.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	existingUser, _ := user.TbUserModel.GetByPhone(req.Phone)
	if existingUser != nil {
		return nil, errors.New("手机号已存在")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	u := &user.TbUser{
		Phone:    req.Phone,
		Password: string(hashedPassword),
		Name:     req.Phone,
		Status:   1,
	}

	_, err = user.TbUserModel.Create(u)
	if err != nil {
		return nil, errors.New("创建用户失败: " + err.Error())
	}

	createdUser, _ := user.TbUserModel.GetByPhone(req.Phone)

	// 初始化桌面应用
	_ = longStoreBiz.LongStoreBusiness.InitUserDesktopApps(createdUser.Uid)

	permission := user.TbAdminUserModel.GetUserPermission(createdUser.Uid)
	token, expireAt, err := middlewares.GenerateToken(createdUser.Uid, createdUser.Name, "pc", permission, 7*24*time.Hour)
	if err != nil {
		return nil, errors.New("生成Token失败")
	}

	tokenRecord := &user.TbUserToken{
		Uid:        createdUser.Uid,
		Token:      token,
		DeviceType: "pc",
		ExpireAt:   expireAt,
	}
	user.TbUserTokenModel.Create(tokenRecord)

	middlewares.SetCache(token, &middlewares.LoginUserInfo{
		TbUser:         createdUser,
		UserPermission: permission,
	})

	return &LoginResponse{
		Token: token,
		User:  createdUser,
	}, nil
}
