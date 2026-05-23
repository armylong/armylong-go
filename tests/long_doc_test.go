package tests

import (
	"testing"

	longDocCs "github.com/armylong/armylong-go/internal/cs/long_doc"
	"github.com/stretchr/testify/assert"
)

func TestDocTreeNodeStructure(t *testing.T) {
	child := &longDocCs.DocTreeNode{
		DocId:       2,
		ParentDocId: 1,
		DocName:     "Child Doc",
		SortOrder:   1,
	}
	root := &longDocCs.DocTreeNode{
		DocId:       1,
		ParentDocId: 0,
		DocName:     "Root Doc",
		SortOrder:   0,
		Children:    []*longDocCs.DocTreeNode{child},
	}

	assert.Equal(t, int64(1), root.DocId)
	assert.Len(t, root.Children, 1)
	assert.Equal(t, "Child Doc", root.Children[0].DocName)
}

func TestCreateDocRequest(t *testing.T) {
	req := &longDocCs.CreateDocRequest{
		DocName:     "Test Doc",
		ParentDocId: 0,
	}
	assert.Equal(t, "Test Doc", req.DocName)
	assert.Equal(t, int64(0), req.ParentDocId)
}

func TestGetDocRequest(t *testing.T) {
	req := &longDocCs.GetDocRequest{DocId: 42}
	assert.Equal(t, int64(42), req.DocId)
}

func TestDeleteDocRequest(t *testing.T) {
	req := &longDocCs.DeleteDocRequest{DocId: 99}
	assert.Equal(t, int64(99), req.DocId)
}
