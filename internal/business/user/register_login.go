package user

import (
	"context"
	"errors"
	"time"

	aliyunBiz "github.com/armylong/armylong-go/internal/business/aliyun"
	longStoreBiz "github.com/armylong/armylong-go/internal/business/long_store"
	"github.com/armylong/armylong-go/internal/middlewares"
	userModel "github.com/armylong/armylong-go/internal/model/user"
	libraryUtils "github.com/armylong/go-library/utils"
)

func LoginRegister(ctx context.Context, req *LoginRegisterRequest) (*LoginResponse, error) {
	if req.Phone == "" || req.Code == "" {
		return nil, errors.New("手机号和验证码不能为空")
	}

	if !libraryUtils.IsPhoneNumberValid(req.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	if !req.SkipVerifyCode {
		deviceType := req.DeviceType
		if deviceType == "" {
			deviceType = "pc"
		}
	}

	err := verifyCode(ctx, req)
	if err != nil {
		return nil, err
	}

	u, err := userModel.TbUserModel.GetByPhone(ctx, req.Phone)
	if err != nil {
		return nil, errors.New("系统异常请稍后重试: " + err.Error())
	}

	req.SkipVerifyCode = true
	if u == nil {
		return register(ctx, req)
	} else {
		return login(ctx, req)
	}

}

// 注册
func register(ctx context.Context, req *LoginRegisterRequest) (*LoginResponse, error) {
	if req.Phone == "" {
		return nil, errors.New("手机号不能为空")
	}

	if !libraryUtils.IsPhoneNumberValid(req.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	existingUser, _ := userModel.TbUserModel.GetByPhone(ctx, req.Phone)
	if existingUser != nil {
		return nil, errors.New("手机号已存在")
	}

	if !req.SkipVerifyCode {
		err := verifyCode(ctx, req)
		if err != nil {
			return nil, err
		}
	}

	u := &userModel.TbUser{
		Phone:  req.Phone,
		Name:   req.Phone,
		Status: userModel.StatusNormal,
	}

	_, err := userModel.TbUserModel.Create(ctx, u)
	if err != nil {
		return nil, errors.New("创建用户失败: " + err.Error())
	}

	createdUser, _ := userModel.TbUserModel.GetByPhone(ctx, req.Phone)

	// 初始化桌面应用
	_ = longStoreBiz.LongStoreBusiness.InitUserDesktopApps(createdUser.Uid)

	permission := userModel.TbAdminUserModel.GetUserPermission(createdUser.Uid)
	token, expireAt, err := middlewares.GenerateToken(createdUser.Uid, createdUser.Name, "pc", permission, 7*24*time.Hour)
	if err != nil {
		return nil, errors.New("生成Token失败")
	}

	tokenRecord := &userModel.TbUserToken{
		Uid:        createdUser.Uid,
		Token:      token,
		DeviceType: "pc",
		ExpireAt:   expireAt,
	}
	userModel.TbUserTokenModel.Create(tokenRecord)

	middlewares.SetCache(token, &middlewares.LoginUserInfo{
		TbUser:         createdUser,
		UserPermission: permission,
	})

	return &LoginResponse{
		Token: token,
		User:  createdUser,
	}, nil
}

// 登录
func login(ctx context.Context, req *LoginRegisterRequest) (*LoginResponse, error) {
	if req.Phone == "" {
		return nil, errors.New("手机号不能为空")
	}

	if !libraryUtils.IsPhoneNumberValid(req.Phone) {
		return nil, errors.New("手机号格式不正确")
	}

	if !req.SkipVerifyCode {
		err := verifyCode(ctx, req)
		if err != nil {
			return nil, err
		}
	}

	deviceType := req.DeviceType
	if deviceType == "" {
		deviceType = "pc"
	}

	u, err := userModel.TbUserModel.GetByPhone(ctx, req.Phone)
	if err != nil || u == nil {
		return nil, errors.New("手机号不存在")
	}

	if u.Status != userModel.StatusNormal {
		return nil, errors.New("账号已被禁用")
	}

	permission := userModel.TbAdminUserModel.GetUserPermission(u.Uid)
	token, expireAt, err := middlewares.GenerateToken(u.Uid, u.Name, deviceType, permission, middlewares.ExpireDuration)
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

func verifyCode(ctx context.Context, req *LoginRegisterRequest) error {
	verifyYn, err := aliyunBiz.SmsCodeBusiness.CheckSmsVerifyCode(ctx, &aliyunBiz.CheckSmsVerifyCodeRequest{
		PhoneNumber: req.Phone,
		VerifyCode:  req.Code,
	})
	if err != nil {
		return errors.New("验证码校验失败")
	}
	if !verifyYn {
		return errors.New("验证码错误")
	}
	return nil
}
