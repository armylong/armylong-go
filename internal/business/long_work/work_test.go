package long_work

import (
	"context"
	"testing"

	longWorkModel "github.com/armylong/armylong-go/internal/model/long_work"
)

var ctx = context.Background()

func TestWorkBusiness_GetWorkList(t *testing.T) {
	// 测试用例
}

func TestWorkBusiness_CreateWork(t *testing.T) {
	work := &longWorkModel.TbLongWork{
		Name: "测试工作1",
	}
	err := WorkBusiness.CreateWork(ctx, work)
	if err != nil {
		t.Errorf("CreateWork failed: %v", err)
	}
}
