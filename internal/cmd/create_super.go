package cmd

import (
	"fmt"

	userBusiness "github.com/armylong/armylong-go/internal/business/user"
	"github.com/armylong/armylong-go/internal/model/user"

	userBiz "github.com/armylong/armylong-go/internal/business/user"
	"github.com/urfave/cli/v2"
)

// 创建超级管理员
func CreateSuperHandler(c *cli.Context) error {

	ctx := c.Context

	phone := c.Args().Get(0)
	password := c.Args().Get(1)
	if phone == "" || password == "" {
		return fmt.Errorf("用法: create-super <手机号> <密码>")
	}

	// 创建用户或更新密码
	superUser, _ := user.TbUserModel.GetByPhone(ctx, phone)
	if superUser == nil {
		registerResp, err := userBiz.LoginRegister(ctx, &userBiz.LoginRegisterRequest{
			Phone:          phone,
			SkipVerifyCode: true,
		})
		if err != nil {
			return fmt.Errorf("注册用户失败: %v", err)
		}
		superUser = registerResp.User
	} else {
		err := userBiz.UserBusiness.UpdatePassword(ctx, &userBusiness.UpdatePasswordRequest{
			Uid:         superUser.Uid,
			NewPassword: password,
		}, true)
		if err != nil {
			return fmt.Errorf("更新密码失败: %v", err)
		}
	}

	// 设置为超级管理员
	permission := user.TbAdminUserModel.GetUserPermission(superUser.Uid)
	if permission == user.UserPermissionSuperAdmin {
		return fmt.Errorf("用户 %s 已是超级管理员", phone)
	} else {
		err := user.TbAdminUserModel.SetPermission(superUser.Uid, user.UserPermissionSuperAdmin)
		if err != nil {
			return fmt.Errorf("设置权限失败: %v", err)
		}
	}

	// 将其他超级管理员降级为普通用户(只允许有一个超级管理员)
	// 检查是否有其他超级管理员
	supers, _ := user.TbAdminUserModel.ListSuperAdmins()
	for _, super := range supers {
		if super.Uid != superUser.Uid {
			err := user.TbAdminUserModel.SetPermission(super.Uid, user.UserPermissionNormal)
			if err != nil {
				return fmt.Errorf("降级其他超级管理员 uid:%d 失败: %v", super.Uid, err)
			}
		}
	}

	fmt.Printf("超级管理员创建成功: %s(%d)\n", superUser.Name, superUser.Uid)
	return nil
}
