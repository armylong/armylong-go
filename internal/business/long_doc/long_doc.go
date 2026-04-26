// Package long_doc 提供长文档相关的业务逻辑
// 实现文档的增删改查、树形结构管理、拖拽排序等功能
package long_doc

import (
	"errors"

	longDocCs "github.com/armylong/armylong-go/internal/cs/long_doc"
	longDocModel "github.com/armylong/armylong-go/internal/model/long_doc"
)

type longDocBusiness struct{}

var LongDocBusiness = &longDocBusiness{}

// buildDocTree 将扁平的文档列表转换为树形结构
func buildDocTree(docs []*longDocModel.TbLongDoc, parentDocId int64) []*longDocCs.DocTreeNode {
	var nodes []*longDocCs.DocTreeNode
	
	for _, doc := range docs {
		if doc.ParentDocId == parentDocId {
			node := &longDocCs.DocTreeNode{
				DocId:       doc.DocId,
				ParentDocId: doc.ParentDocId,
				DocName:     doc.DocName,
				SortOrder:   doc.SortOrder,
			}
			node.Children = buildDocTree(docs, doc.DocId)
			nodes = append(nodes, node)
		}
	}
	
	return nodes
}

// isDescendant 检查 descendantId 是否是 ancestorId 的后代
func isDescendant(uid, ancestorId, descendantId int64) bool {
	if ancestorId == 0 {
		return false
	}
	childDocs, _ := longDocModel.TbLongDocModel.ListByParentId(uid, ancestorId)
	for _, child := range childDocs {
		if child.DocId == descendantId {
			return true
		}
		if isDescendant(uid, child.DocId, descendantId) {
			return true
		}
	}
	return false
}

// GetDocList 获取用户的文档树形列表
func (b *longDocBusiness) GetDocList(uid int64) (*longDocCs.DocListResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}

	docs, err := longDocModel.TbLongDocModel.ListByUid(uid)
	if err != nil {
		return &longDocCs.DocListResponse{Documents: []*longDocCs.DocTreeNode{}}, nil
	}

	tree := buildDocTree(docs, 0)

	return &longDocCs.DocListResponse{Documents: tree}, nil
}

// CreateDoc 创建新文档
func (b *longDocBusiness) CreateDoc(uid int64, req *longDocCs.CreateDocRequest) (*longDocCs.CreateDocResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.DocName == "" {
		return nil, errors.New("文档名称不能为空")
	}

	if req.ParentDocId > 0 {
		parentDoc, err := longDocModel.TbLongDocModel.GetByIdAndUid(req.ParentDocId, uid)
		if err != nil || parentDoc == nil {
			return nil, errors.New("父文档不存在")
		}
	}

	doc := &longDocModel.TbLongDoc{
		Uid:         uid,
		ParentDocId: req.ParentDocId,
		DocName:     req.DocName,
		DocValue:    "",
	}

	docId, err := longDocModel.TbLongDocModel.Create(doc)
	if err != nil {
		return nil, errors.New("创建文档失败")
	}

	return &longDocCs.CreateDocResponse{
		DocId:       docId,
		DocName:     req.DocName,
		ParentDocId: req.ParentDocId,
	}, nil
}

// DeleteDoc 删除文档（包括所有子文档）
func (b *longDocBusiness) DeleteDoc(uid int64, req *longDocCs.DeleteDocRequest) (*longDocCs.CommonResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.DocId <= 0 {
		return nil, errors.New("文档ID不能为空")
	}

	doc, err := longDocModel.TbLongDocModel.GetByIdAndUid(req.DocId, uid)
	if err != nil || doc == nil {
		return nil, errors.New("文档不存在")
	}

	err = longDocModel.TbLongDocModel.Delete(req.DocId, uid)
	if err != nil {
		return nil, errors.New("删除文档失败")
	}

	return &longDocCs.CommonResponse{Success: true, Message: "删除成功"}, nil
}

// GetDoc 获取文档详情
func (b *longDocBusiness) GetDoc(uid int64, req *longDocCs.GetDocRequest) (*longDocCs.GetDocResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.DocId <= 0 {
		return nil, errors.New("文档ID不能为空")
	}

	doc, err := longDocModel.TbLongDocModel.GetByIdAndUid(req.DocId, uid)
	if err != nil || doc == nil {
		return nil, errors.New("文档不存在")
	}

	return &longDocCs.GetDocResponse{
		DocId:       doc.DocId,
		ParentDocId: doc.ParentDocId,
		DocName:     doc.DocName,
		DocValue:    doc.DocValue,
	}, nil
}

// SaveDoc 保存文档内容
func (b *longDocBusiness) SaveDoc(uid int64, req *longDocCs.SaveDocRequest) (*longDocCs.CommonResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.DocId <= 0 {
		return nil, errors.New("文档ID不能为空")
	}

	doc, err := longDocModel.TbLongDocModel.GetByIdAndUid(req.DocId, uid)
	if err != nil || doc == nil {
		return nil, errors.New("文档不存在")
	}

	err = longDocModel.TbLongDocModel.UpdateDocValue(req.DocId, uid, req.DocValue)
	if err != nil {
		return nil, errors.New("保存文档失败")
	}

	return &longDocCs.CommonResponse{Success: true, Message: "保存成功"}, nil
}

// RenameDoc 重命名文档
func (b *longDocBusiness) RenameDoc(uid int64, req *longDocCs.RenameDocRequest) (*longDocCs.CommonResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.DocId <= 0 {
		return nil, errors.New("文档ID不能为空")
	}
	if req.DocName == "" {
		return nil, errors.New("文档名称不能为空")
	}

	doc, err := longDocModel.TbLongDocModel.GetByIdAndUid(req.DocId, uid)
	if err != nil || doc == nil {
		return nil, errors.New("文档不存在")
	}

	doc.DocName = req.DocName
	err = longDocModel.TbLongDocModel.Update(doc)
	if err != nil {
		return nil, errors.New("重命名失败")
	}

	return &longDocCs.CommonResponse{Success: true, Message: "重命名成功"}, nil
}

// MoveDoc 移动文档（拖拽排序）
func (b *longDocBusiness) MoveDoc(uid int64, req *longDocCs.MoveDocRequest) (*longDocCs.CommonResponse, error) {
	if uid <= 0 {
		return nil, errors.New("用户ID不能为空")
	}
	if req.DocId <= 0 {
		return nil, errors.New("文档ID不能为空")
	}

	doc, err := longDocModel.TbLongDocModel.GetByIdAndUid(req.DocId, uid)
	if err != nil || doc == nil {
		return nil, errors.New("文档不存在")
	}

	if isDescendant(uid, req.DocId, req.ParentDocId) {
		return nil, errors.New("不能将文档移动到其子文档下")
	}

	siblings, err := longDocModel.TbLongDocModel.ListByParentId(uid, req.ParentDocId)
	if err != nil {
		return nil, errors.New("获取同级文档失败")
	}

	var newSortOrder int
	if req.Position < 0 {
		req.Position = 0
	}
	if req.Position >= len(siblings) {
		maxOrder, _ := longDocModel.TbLongDocModel.GetMaxSortOrder(uid, req.ParentDocId)
		newSortOrder = maxOrder + 1
	} else {
		for i, sibling := range siblings {
			if sibling.DocId == req.DocId {
				continue
			}
			if i == req.Position {
				newSortOrder = sibling.SortOrder
				break
			}
		}
	}

	err = longDocModel.TbLongDocModel.UpdateParentAndSort(req.DocId, uid, req.ParentDocId, newSortOrder)
	if err != nil {
		return nil, errors.New("移动文档失败")
	}

	return &longDocCs.CommonResponse{Success: true, Message: "移动成功"}, nil
}
