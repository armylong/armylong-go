package long_work

import (
	"context"

	lwModel "github.com/armylong/armylong-go/internal/model/long_work"
)

// 工作管理
type workBusiness struct{}

var WorkBusiness = &workBusiness{}

// 获取工作列表
func (w *workBusiness) GetWorkList(ctx context.Context) ([]*lwModel.TbLongWork, error) {
	return lwModel.TbLongWorkModel.List()
}
