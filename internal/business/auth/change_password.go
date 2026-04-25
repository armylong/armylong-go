package auth

import (
	"errors"

	"github.com/armylong/armylong-go/internal/common/auth"
	"github.com/armylong/armylong-go/internal/model/user"
	"golang.org/x/crypto/bcrypt"
)

// ChangePassword 用户修改密码
// 需要验证旧密码，然后更新为新密码
func ChangePassword(uid int64, req *ChangePasswordRequest) error {
	// 参数校验
	if req.OldPassword == "" {
		return errors.New("旧密码不能为空")
	}
	if req.NewPassword == "" {
		return errors.New("新密码不能为空")
	}
	if req.ConfirmPassword == "" {
		return errors.New("确认密码不能为空")
	}
	if req.NewPassword != req.ConfirmPassword {
		return errors.New("两次输入的新密码不一致")
	}
	if len(req.NewPassword) < 6 {
		return errors.New("新密码长度至少为6位")
	}

	// 查询用户
	u, err := user.TbUserModel.GetByUid(uid)
	if err != nil || u == nil {
		return errors.New("用户不存在")
	}

	// 验证旧密码
	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.OldPassword))
	if err != nil {
		return errors.New("旧密码错误")
	}

	// 新密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	// 更新密码
	u.Password = string(hashedPassword)
	err = user.TbUserModel.Update(u)
	if err != nil {
		return errors.New("更新密码失败")
	}

	// 修改密码成功后，踢掉所有设备的登录（安全考虑）
	// 删除该用户所有设备的Token
	user.TbUserTokenModel.DeleteByUid(u.Uid)

	// 清除内存缓存中的用户信息
	auth.ClearCacheByUid(u.Uid)

	return nil
}
