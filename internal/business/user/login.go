package user

import (
	"context"
	"errors"
	"time"

	aliyunBiz "github.com/armylong/armylong-go/internal/business/aliyun"
	"github.com/armylong/armylong-go/internal/middlewares"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	libraryUtils "github.com/armylong/go-library/utils"
	"golang.org/x/crypto/bcrypt"
)

func LoginRegister(ctx context.Context, req *LoginRegisterRequest) (*LoginResponse, error) {
	if req.Phone == "" || req.Code == "" {
		return nil, errors.New("手机号和验证码不能为空")
	}

	if !libraryUtils.IsPhoneNumberValid(req.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	deviceType := req.DeviceType
	if deviceType == "" {
		deviceType = "pc"
	}

	u, err := userModel.TbUserModel.GetByPhone(req.Phone)
	if err != nil || u == nil {
		return nil, errors.New("手机号不存在")
	}

	if u.Status != userModel.StatusNormal {
		return nil, errors.New("账号已被禁用")
	}

	verifyYn, err := aliyunBiz.SmsCodeBusiness.CheckSmsVerifyCode(ctx, &aliyunBiz.CheckSmsVerifyCodeRequest{
		PhoneNumber: req.Phone,
		VerifyCode:  req.Code,
	})
	if err != nil {
		return nil, err
	}
	if !verifyYn {
		return nil, errors.New("验证码错误")
	}

	permission := userModel.TbAdminUserModel.GetUserPermission(u.Uid)
	token, expireAt, err := middlewares.GenerateToken(u.Uid, u.Name, deviceType, permission, 7*24*time.Hour)
	if err != nil {
		return nil, errors.New("生成Token失败")
	}

	// 同设备踢掉旧Token
	userModel.TbUserTokenModel.DeleteByUidAndDeviceType(u.Uid, deviceType)

	tokenRecord := &userModel.TbUserToken{
		Uid:        u.Uid,
		Token:      token,
		DeviceType: deviceType,
		ExpireAt:   expireAt,
	}
	userModel.TbUserTokenModel.Create(tokenRecord)

	middlewares.SetCache(token, &middlewares.LoginUserInfo{
		TbUser:         u,
		UserPermission: permission,
	})

	return &LoginResponse{
		Token: token,
		User:  u,
	}, nil

}

// 登录
func Login(req *LoginRequest) (*LoginResponse, error) {
	if req.Phone == "" || req.Password == "" {
		return nil, errors.New("手机号和密码不能为空")
	}

	if !libraryUtils.IsPhoneNumberValid(req.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	deviceType := req.DeviceType
	if deviceType == "" {
		deviceType = "pc"
	}

	u, err := userModel.TbUserModel.GetByPhone(req.Phone)
	if err != nil || u == nil {
		return nil, errors.New("手机号不存在")
	}

	if u.Status != userModel.StatusNormal {
		return nil, errors.New("账号已被禁用")
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("密码错误")
	}

	permission := userModel.TbAdminUserModel.GetUserPermission(u.Uid)
	token, expireAt, err := middlewares.GenerateToken(u.Uid, u.Name, deviceType, permission, 7*24*time.Hour)
	if err != nil {
		return nil, errors.New("生成Token失败")
	}

	// 同设备踢掉旧Token
	userModel.TbUserTokenModel.DeleteByUidAndDeviceType(u.Uid, deviceType)

	tokenRecord := &userModel.TbUserToken{
		Uid:        u.Uid,
		Token:      token,
		DeviceType: deviceType,
		ExpireAt:   expireAt,
	}
	userModel.TbUserTokenModel.Create(tokenRecord)

	middlewares.SetCache(token, &middlewares.LoginUserInfo{
		TbUser:         u,
		UserPermission: permission,
	})

	return &LoginResponse{
		Token: token,
		User:  u,
	}, nil
}

// 登出
func Logout(token string) error {
	if token != "" {
		middlewares.DeleteCache(token)
		userModel.TbUserTokenModel.DeleteByToken(token)
	}
	return nil
}
