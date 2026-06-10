package long_chat

import chatModel "github.com/armylong/armylong-go/internal/model/long_chat"

// ==================== 添加好友 ====================

// 添加好友-请求
type AddFriendRequest struct {
	FriendUid int64 `json:"friend_uid" form:"friend_uid"` // 对方uid
}

// 添加好友-响应
type AddFriendResponse struct{}

// ==================== 同意好友 ====================

// 同意好友-请求
type AcceptFriendRequest struct {
	FriendUid int64 `json:"friend_uid" form:"friend_uid"` // 对方uid
}

// 同意好友-响应
type AcceptFriendResponse struct{}

// ==================== 拒绝好友 ====================

// 拒绝好友-请求
type RejectFriendRequest struct {
	FriendUid int64 `json:"friend_uid" form:"friend_uid"` // 对方uid
}

// 拒绝好友-响应
type RejectFriendResponse struct{}

// ==================== 删除好友 ====================

// 删除好友-请求
type DeleteFriendRequest struct {
	FriendUid int64 `json:"friend_uid" form:"friend_uid"` // 对方uid
}

// 删除好友-响应
type DeleteFriendResponse struct{}

// ==================== 好友列表 ====================

// 好友列表-请求
type ListFriendsRequest struct{}

// 好友列表-响应
type ListFriendsResponse struct {
	List []*chatModel.TbLongChatFriend `json:"list"`
}

// ==================== 待确认好友请求 ====================

// 待确认好友请求-请求
type ListPendingRequestsRequest struct{}

// 待确认好友请求-响应
type ListPendingRequestsResponse struct {
	List []*chatModel.TbLongChatFriend `json:"list"`
}
