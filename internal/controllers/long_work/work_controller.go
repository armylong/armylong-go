package longwork

import (
	"fmt"

	longWorkBiz "github.com/armylong/armylong-go/internal/business/long_work"
	longWorkCS "github.com/armylong/armylong-go/internal/cs/long_work"
	longWorkCs "github.com/armylong/armylong-go/internal/cs/long_work"
	"github.com/armylong/armylong-go/internal/middlewares"
	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
	"github.com/armylong/go-library/service/longgin"

	"github.com/gin-gonic/gin"
)

type WorkController struct{}

// ActionWorkUser 获取工人信息
func (c *WorkController) ActionWorkUser(ctx *gin.Context) (*longWorkModel.TbLongWorkUser, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.UserBusiness.GetWorkUser(ctx, uid)
}

// ActionCheckBanStatus 检查工人+设备封禁状态
func (c *WorkController) ActionCheckBanStatus(ctx *gin.Context, req *longWorkCS.CheckBanStatusRequest) (*longWorkCS.CheckBanStatusResponse, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}

	banned, err := longWorkBiz.UserBusiness.IsBanned(ctx, uid, req.Os, req.MachineId)
	if err != nil {
		return nil, err
	}

	resp := &longWorkCS.CheckBanStatusResponse{
		Banned:  banned,
		Os:      req.Os,
		Machine: req.MachineId,
	}
	if banned {
		resp.Reason = "用户或设备已被封禁，请联系管理员"
	}
	return resp, nil
}

// ActionWorkList 获取工作列表
func (c *WorkController) ActionWorkList(ctx *gin.Context) (*longWorkCS.WorkListResponse, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.WorkBusiness.GetWorkList(ctx, uid)
}

// ActionWorkDetail 获取工作详情
func (c *WorkController) ActionWorkDetail(ctx *gin.Context, req *longWorkCS.WorkDetailRequest) (*longWorkCs.WorkDetailResponse, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.WorkBusiness.GetWorkDetail(ctx, uid, req.WorkID)
}

// ActionGetUserAccess 获取工人配置状态
func (c *WorkController) ActionGetUserAccess(ctx *gin.Context, req *longWorkCS.GetUserAccessRequest) (ret longWorkCs.GetUserAccessResponse, err error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return ret, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.BaseBusiness.GetUserAccess(ctx, uid, req.WorkId)
}

// 获取工作详情 (agent专用)
func (c *WorkController) ActionGetWork(ctx *gin.Context, req *longWorkCS.WorkDetailRequest) (*longWorkModel.TbLongWork, error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}

	return longWorkModel.TbLongWorkModel.GetByWorkId(ctx, req.WorkID)
}

// ############################################ 任务 ############################################
func (c *WorkController) ActionGetWorkTasks(ctx *gin.Context, req *longWorkCS.GetWorkTasksRequest) (ret longWorkCs.GetWorkTasksResponse, err error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return ret, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.TaskBusiness.GetWorkTasks(ctx, uid, req.WorkId)
}

// ActionCreateTask 创建任务
func (c *WorkController) ActionCreateTask(ctx *gin.Context, req *longWorkCS.CreateTaskRequest) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		ctx.JSON(500, longgin.Error("用户id不能为空"))
		ctx.Abort()
		return
	}
	msg, err := longWorkBiz.TaskBusiness.CreateTask(ctx, uid, req.WorkId, ctx.Request.Host)
	if err != nil {
		ctx.JSON(500, longgin.Error(err.Error()))
		ctx.Abort()
		return
	}
	ctx.JSON(200, longgin.Success(nil, msg))
	ctx.Abort()
	return
}

// ActionDeleteTask 删除任务
func (c *WorkController) ActionDeleteTask(ctx *gin.Context, req *longWorkCS.DeleteTaskRequest) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		ctx.JSON(500, longgin.Error("用户id不能为空"))
		ctx.Abort()
		return
	}

	msg, err := longWorkBiz.TaskBusiness.DeleteTask(ctx, uid, req.WorkId, req.TaskId, req.LocalDelete, ctx.Request.Host)
	if err != nil {
		ctx.JSON(500, longgin.Error(err.Error()))
		ctx.Abort()
		return
	}
	ctx.JSON(200, longgin.Success(nil, msg))
	ctx.Abort()
	return
}

// ActionPreSubmitTask 通知上传任务(agent专用)
func (c *WorkController) ActionPreSubmitTask(ctx *gin.Context, req *longWorkCS.TaskRequest) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		ctx.JSON(500, longgin.Error("用户id不能为空"))
		ctx.Abort()
		return
	}

	msg, err := longWorkBiz.TaskBusiness.PreSubmitTask(ctx, uid, req.WorkId, req.TaskId, ctx.Request.Host)
	if err != nil {
		ctx.JSON(500, longgin.Error(err.Error()))
		ctx.Abort()
		return
	}
	ctx.JSON(200, longgin.Success(nil, msg))
	ctx.Abort()
	return
}

// ActionSubmitTask 提交任务
func (c *WorkController) ActionSubmitTask(ctx *gin.Context, req *longWorkModel.TbLongWorkTask) (err error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return fmt.Errorf("用户id不能为空")
	}
	req.Uid = uid
	return longWorkBiz.TaskBusiness.SubmitTask(ctx, req)
}

// ActionGetTaskDetail 获取任务详情
func (c *WorkController) ActionGetTaskDetail(ctx *gin.Context, req *longWorkCS.TaskRequest) (ret *longWorkModel.TbLongWorkTask, err error) {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return nil, fmt.Errorf("用户id不能为空")
	}
	return longWorkBiz.TaskBusiness.GetTaskDetail(ctx, uid, req.TaskId)
}

// 更新任务本地路径 (agent专用)
func (c *WorkController) ActionUpdateTaskLocalPath(ctx *gin.Context, req *longWorkCS.UpdateTaskLocalPathRequest) error {
	uid := middlewares.GetLoginUID(ctx)
	if uid <= 0 {
		return fmt.Errorf("用户id不能为空")
	}

	err := longWorkModel.TbLongWorkTaskModel.UpdateByPkId(ctx, &longWorkModel.TbLongWorkTask{
		TaskId:    req.TaskId,
		LocalPath: req.LocalPath,
	}, "local_path")
	if err != nil {
		return fmt.Errorf("更新任务本地路径失败: %w", err)
	}

	return nil
}

// ############################################ 任务 ############################################
