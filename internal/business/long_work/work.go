package long_work

import (
	"context"
	"fmt"

	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作管理
type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 获取工作列表
func (w *workBusiness) GetWorkList(ctx context.Context) ([]*longWorkModel.TbLongWork, error) {
	return longWorkModel.TbLongWorkModel.List(ctx)
}

// 新建/更新工作
func (w *workBusiness) SaveWork(ctx context.Context, work *longWorkModel.TbLongWork) (err error) {
	if work == nil {
		return fmt.Errorf("工作不能为空")
	}
	// 校验工作名称是否为空
	if work.Name == "" {
		return fmt.Errorf("工作名称不能为空")
	}
	if work.WorkId <= 0 {
		_, err = longWorkModel.TbLongWorkModel.Create(ctx, work)
	} else {
		err = longWorkModel.TbLongWorkModel.Update(ctx, work)
	}

	return err
}

// 分页获取工作列表
func (w *workBusiness) GetWorkListByPage(ctx context.Context, page, limit int) ([]*longWorkModel.TbLongWork, int64, error) {
	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 10
	}
	limit = min(limit, 100)
	return longWorkModel.TbLongWorkModel.FindPage(ctx, offset, limit, "", nil, "")
}
