package long_chat

import (
	"context"

	longChatBiz "github.com/armylong/armylong-go/internal/business/long_chat"
	"github.com/armylong/armylong-go/internal/middlewares"
	longChatCs "github.com/armylong/armylong-go/internal/cs/long_chat"
)

// FriendController 好友管理
type FriendController struct{}

// 添加好友
func (c *FriendController) ActionAddFriend(ctx context.Context, req *longChatCs.AddFriendRequest) (*longChatCs.AddFriendResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if err := longChatBiz.FriendBusiness.AddFriend(uid, req.FriendUid); err != nil {
		return nil, err
	}
	return &longChatCs.AddFriendResponse{}, nil
}

// 同意好友
func (c *FriendController) ActionAcceptFriend(ctx context.Context, req *longChatCs.AcceptFriendRequest) (*longChatCs.AcceptFriendResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if err := longChatBiz.FriendBusiness.AcceptFriend(uid, req.FriendUid); err != nil {
		return nil, err
	}
	return &longChatCs.AcceptFriendResponse{}, nil
}

// 拒绝好友
func (c *FriendController) ActionRejectFriend(ctx context.Context, req *longChatCs.RejectFriendRequest) (*longChatCs.RejectFriendResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if err := longChatBiz.FriendBusiness.RejectFriend(uid, req.FriendUid); err != nil {
		return nil, err
	}
	return &longChatCs.RejectFriendResponse{}, nil
}

// 删除好友
func (c *FriendController) ActionDeleteFriend(ctx context.Context, req *longChatCs.DeleteFriendRequest) (*longChatCs.DeleteFriendResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	if err := longChatBiz.FriendBusiness.DeleteFriend(uid, req.FriendUid); err != nil {
		return nil, err
	}
	return &longChatCs.DeleteFriendResponse{}, nil
}

// 好友列表
func (c *FriendController) ActionListFriends(ctx context.Context, req *longChatCs.ListFriendsRequest) (*longChatCs.ListFriendsResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	list, err := longChatBiz.FriendBusiness.ListFriends(uid)
	if err != nil {
		return nil, err
	}
	return &longChatCs.ListFriendsResponse{List: list}, nil
}

// 待确认好友请求
func (c *FriendController) ActionListPendingRequests(ctx context.Context, req *longChatCs.ListPendingRequestsRequest) (*longChatCs.ListPendingRequestsResponse, error) {
	uid := middlewares.GetLoginUIDFromContext(ctx)
	list, err := longChatBiz.FriendBusiness.ListPendingRequests(uid)
	if err != nil {
		return nil, err
	}
	return &longChatCs.ListPendingRequestsResponse{List: list}, nil
}
