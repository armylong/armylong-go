// Package long_doc 提供长文档相关的控制器
// 处理HTTP请求，调用业务层逻辑，返回响应数据
// 路由路径: /long_doc/*
// 需要登录认证
package long_doc

import (
	"context"

	longDocBiz "github.com/armylong/armylong-go/internal/business/long_doc"
	auth "github.com/armylong/armylong-go/internal/common/auth"
	longDocCs "github.com/armylong/armylong-go/internal/cs/long_doc"
)

// LongDocController 长文档控制器
type LongDocController struct{}

// ActionList 获取文档列表
// 路由: POST /long_doc/list
// 返回用户的所有文档树形结构
func (c *LongDocController) ActionList(ctx context.Context, req *longDocCs.DocListRequest) (*longDocCs.DocListResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.GetDocList(uid)
}

// ActionCreate 创建新文档
// 路由: POST /long_doc/create
// 参数: doc_name-文档名称, parent_doc_id-父文档ID（可选，0表示根目录）
func (c *LongDocController) ActionCreate(ctx context.Context, req *longDocCs.CreateDocRequest) (*longDocCs.CreateDocResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.CreateDoc(uid, req)
}

// ActionDelete 删除文档
// 路由: POST /long_doc/delete
// 参数: doc_id-文档ID
func (c *LongDocController) ActionDelete(ctx context.Context, req *longDocCs.DeleteDocRequest) (*longDocCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.DeleteDoc(uid, req)
}

// ActionGet 获取文档详情
// 路由: POST /long_doc/get
// 参数: doc_id-文档ID
func (c *LongDocController) ActionGet(ctx context.Context, req *longDocCs.GetDocRequest) (*longDocCs.GetDocResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.GetDoc(uid, req)
}

// ActionSave 保存文档内容
// 路由: POST /long_doc/save
// 参数: doc_id-文档ID, doc_value-文档内容
func (c *LongDocController) ActionSave(ctx context.Context, req *longDocCs.SaveDocRequest) (*longDocCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.SaveDoc(uid, req)
}

// ActionRename 重命名文档
// 路由: POST /long_doc/rename
// 参数: doc_id-文档ID, doc_name-新名称
func (c *LongDocController) ActionRename(ctx context.Context, req *longDocCs.RenameDocRequest) (*longDocCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.RenameDoc(uid, req)
}

// ActionMove 移动文档（拖拽排序）
// 路由: POST /long_doc/move
// 参数: doc_id-文档ID, parent_doc_id-新的父文档ID, position-位置索引
func (c *LongDocController) ActionMove(ctx context.Context, req *longDocCs.MoveDocRequest) (*longDocCs.CommonResponse, error) {
	uid := auth.LoginUid(ctx)
	if uid == 0 {
		return nil, nil
	}
	return longDocBiz.LongDocBusiness.MoveDoc(uid, req)
}
