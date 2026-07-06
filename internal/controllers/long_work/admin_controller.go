package longwork

import (
	"fmt"

	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	longWorkCS "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"

	"github.com/gin-gonic/gin"
)

type AdminController struct{}

// -------------------------------------------------------------------- 用户管理

// ActionUserList 查询用户列表
func (c *AdminController) ActionUserList(ctx *gin.Context, req *longWorkCS.UserListRequest) (*longWorkCS.UserListResponse, error) {
	users, total, err := longWorkBiz.AdminBusiness.GetWorkUserDetailList(ctx, req.Page, req.Limit)
	if err != nil {
		return nil, err
	}
	return &longWorkCS.UserListResponse{
		List:  users,
		Total: total,
	}, nil
}

// ActionBanUser 封禁/解封用户
func (c *AdminController) ActionBanUser(ctx *gin.Context, req *longWorkCS.BanUserRequest) error {
	if req.Uid <= 0 {
		return fmt.Errorf("用户id不能为空")
	}
	switch req.Ban {
	case longWorkModel.UserStatusNormal:
		return longWorkBiz.AdminBusiness.Unban(ctx, req.Uid)
	case longWorkModel.UserStatusBanned:
		return longWorkBiz.AdminBusiness.Ban(ctx, req.Uid)
	default:
		return fmt.Errorf("封禁状态错误")
	}
}

// -------------------------------------------------------------------- 工作管理

// ActionWorkList 查询工作列表
func (c *AdminController) ActionWorkList(ctx *gin.Context, req *longWorkCS.AdminWorkListRequest) (*longWorkCS.AdminWorkListResponse, error) {
	works, total, err := longWorkBiz.AdminBusiness.GetWorkListByPage(ctx, req.Page, req.Limit)
	if err != nil {
		return nil, err
	}
	return &longWorkCS.AdminWorkListResponse{
		List:  works,
		Total: total,
	}, nil
}

// ActionSaveWork 新建/更新工作
func (c *AdminController) ActionSaveWork(ctx *gin.Context, req *longWorkCS.SaveWorkRequest) error {
	return longWorkBiz.AdminBusiness.SaveWork(ctx, &req.Work)
}
