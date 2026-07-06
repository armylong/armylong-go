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

func TestWorkBusiness_SaveWork(t *testing.T) {
	work := &longWorkModel.TbLongWork{
		Name: "测试工作1",
	}
	err := AdminBusiness.SaveWork(ctx, work)
	if err != nil {
		t.Errorf("SaveWork failed: %v", err)
	}
}

func TestBaseBusiness_GetUserAccess(t *testing.T) {
	// 测试用例
	access, err := BaseBusiness.GetUserAccess(ctx, 1, 1)
	if err != nil {
		t.Errorf("GetUserAccess failed: %v", err)
	}
	if access.Configured != 0 {
		t.Errorf("GetUserAccess failed: %v", access)
	}
}
