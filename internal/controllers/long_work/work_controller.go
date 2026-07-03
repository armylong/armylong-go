package longwork

import (
	"fmt"

	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	"github.com/armylong/armylong-go/internal/middlewares"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	"github.com/gin-gonic/gin"
)

type WorkController struct{}

func (c *WorkController) ActionWorkUser(ctx *gin.Context) (*longWorkModel.TbLongWorkUser, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.UserBusiness.GetWorkUser(uid)
}

// 检查封禁状态-请求
type CheckBanStatusRequest struct {
	Os        string `json:"os"`         // 操作系统（CLI设备信息）
	MachineId string `json:"machine_id"` // 设备ID（CLI设备信息）
}

// 检查封禁状态-响应
type CheckBanStatusResponse struct {
	Banned  bool   `json:"banned"`  // 是否被封禁
	Reason  string `json:"reason"`  // 封禁原因
	Os      string `json:"os"`      // 操作系统
	Machine string `json:"machine"` // 设备ID
}

// ActionCheckBanStatus 检查用户+设备封禁状态
func (c *WorkController) ActionCheckBanStatus(ctx *gin.Context, req *CheckBanStatusRequest) (*CheckBanStatusResponse, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}

	banned, err := longWorkBiz.UserBusiness.IsBanned(uid, req.Os, req.MachineId)
	if err != nil {
		return nil, err
	}

	resp := &CheckBanStatusResponse{
		Banned:  banned,
		Os:      req.Os,
		Machine: req.MachineId,
	}
	if banned {
		resp.Reason = "用户或设备已被封禁，请联系管理员"
	}
	return resp, nil
}

func (c *WorkController) ActionWorkList(ctx *gin.Context) ([]*longWorkModel.TbLongWork, error) {
	return longWorkBiz.WorkBusiness.GetWorkList(ctx)
}
