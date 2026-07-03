package long_work

import (
	"fmt"

	longCliModel "github.com/armylong/armylong-go/internal/model/long_cli"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作系统用户管理
type userBusiness struct{}

var UserBusiness = &userBusiness{}

// 获取工作系统用户
func (b *userBusiness) GetWorkUser(uid int64) (*longWorkModel.TbLongWorkUser, error) {
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	workUserMap, err := b.GetWorkUsers([]int64{uid})
	if err != nil {
		return nil, err
	}
	return workUserMap[uid], nil
}

// 批量查询用户信息
func (b *userBusiness) GetWorkUsers(uids []int64) (map[int64]*longWorkModel.TbLongWorkUser, error) {
	if len(uids) == 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	users, err := longWorkModel.TbLongWorkUserModel.GetByUids(uids)
	if err != nil {
		return nil, err
	}
	userMap := make(map[int64]*longWorkModel.TbLongWorkUser)
	for _, user := range users {
		userMap[user.Uid] = user
	}
	return userMap, nil
}

// 注册设备和用户总入口
func (b *userBusiness) RegisterMachine(uid int64, os string, machineId string) error {

	if uid <= 0 {
		return fmt.Errorf("用户id不能为空")
	}
	if os == "" {
		return fmt.Errorf("操作系统不能为空")
	}
	if machineId == "" {
		return fmt.Errorf("设备id不能为空")
	}

	// 查询uid或设备有没有被封禁
	banned, err := b.IsBanned(uid, os, machineId)
	if err != nil {
		return err
	}

	if banned {
		return fmt.Errorf("用户已被封禁, 请联系管理员")
	}

	// 创建或更新用户
	workUser, err := longWorkModel.TbLongWorkUserModel.GetByUid(uid)
	if err != nil {
		return err
	}
	if workUser == nil {
		workUser = &longWorkModel.TbLongWorkUser{
			Uid:    uid,
			Status: longWorkModel.UserStatusNormal,
		}
	}
	if err := longWorkModel.TbLongWorkUserModel.Upsert(workUser); err != nil {
		return fmt.Errorf("保存用户失败: %w", err)
	}

	// 注册设备
	if err := longCliModel.TbLongCliUserMachineModel.Upsert(&longCliModel.TbLongCliUserMachine{
		Uid:       uid,
		Os:        os,
		MachineId: machineId,
	}); err != nil {
		return err
	}

	return nil
}

// 更新工作系统用户
func (b *userBusiness) UpdateWorkUser(user *longWorkModel.TbLongWorkUser) error {
	if user.Uid <= 0 {
		return fmt.Errorf("用户id不能为空")
	}
	workUser, err := longWorkModel.TbLongWorkUserModel.GetByUid(user.Uid)
	if err != nil {
		return err
	}
	if workUser == nil {
		return fmt.Errorf("用户不存在")
	}
	if workUser.Status == longWorkModel.UserStatusBanned {
		return fmt.Errorf("用户已被封禁, 请联系管理员")
	}

	user.Status = workUser.Status
	if err := longWorkModel.TbLongWorkUserModel.Update(user); err != nil {
		return fmt.Errorf("保存用户失败: %w", err)
	}
	return nil
}

// 封禁用户
func (b *userBusiness) Ban(uid int64) error {
	return longWorkModel.TbLongWorkUserModel.Ban(uid)
}

// 解封用户
func (b *userBusiness) Unban(uid int64) error {
	return longWorkModel.TbLongWorkUserModel.Unban(uid)
}

// 查询用户是否被封禁
func (b *userBusiness) IsBanned(uid int64, os string, machineId string) (banned bool, err error) {

	if uid <= 0 {
		return banned, fmt.Errorf("用户id不能为空")
	}

	// 查询当前用户是否被封禁(避免封禁用户用新设备登录)
	banned, err = longWorkModel.TbLongWorkUserModel.IsBanned(uid)
	if err != nil {
		return banned, err
	}

	// 查询当前设备是否被封禁(其实就是查设备对应的所有uid有没有被封禁的<当前设备可能被好几个uid使用>)
	machines, err := longCliModel.TbLongCliUserMachineModel.GetByOsMachine(os, machineId)
	if err != nil {
		return banned, err
	}
	uids := make([]int64, 0, len(machines))
	for _, machine := range machines {
		uids = append(uids, machine.Uid)
	}
	users, err := longWorkModel.TbLongWorkUserModel.GetByUids(uids)
	if err != nil {
		return banned, err
	}
	for _, user := range users {
		if user.Status == longWorkModel.UserStatusBanned {
			banned = true
			break
		}
	}

	return banned, nil
}
