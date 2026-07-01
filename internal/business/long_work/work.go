package long_work

import (
	"context"

	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作管理
type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 获取工作列表
func (w *workBusiness) GetWorkList(ctx context.Context) ([]*longWorkModel.TbLongWork, error) {
	return longWorkModel.TbLongWorkModel.List()
}

// 新建工作
func (w *workBusiness) CreateWork(ctx context.Context, work *longWorkModel.TbLongWork) error {
	_, err := longWorkModel.TbLongWorkModel.Create(work)
	return err
}
