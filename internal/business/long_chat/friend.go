package long_chat

import (
	"errors"
	"fmt"

	chatModel "github.com/armylong/armylong-go/internal/model/long_chat"
)

type friendBusiness struct{}

var FriendBusiness = &friendBusiness{}

// AddFriend 添加好友
// 创建两条记录：(发起方uid, 对方uid, accepted) + (对方uid, 发起方uid, pending)
// 发起方直接通过，被添加方待确认
func (b *friendBusiness) AddFriend(uid, friendUid int64) error {
	if uid == friendUid {
		return errors.New("不能添加自己为好友")
	}

	existing, err := chatModel.TbLongChatFriendModel.GetByUidAndFriendUid(uid, friendUid)
	if err == nil && existing != nil {
		switch existing.Status {
		case chatModel.FriendStatusAccepted:
			return errors.New("已经是好友了")
		case chatModel.FriendStatusPending:
			return errors.New("已发送过好友请求，请等待对方确认")
		case chatModel.FriendStatusRejected:
			return errors.New("对方已拒绝您的好友请求")
		}
	}

	reverseExisting, err := chatModel.TbLongChatFriendModel.GetByUidAndFriendUid(friendUid, uid)
	if err == nil && reverseExisting != nil {
		if reverseExisting.Status == chatModel.FriendStatusPending {
			return b.AcceptFriend(friendUid, uid)
		}
	}

	initiatorRecord := &chatModel.TbLongChatFriend{
		Uid:       uid,
		FriendUid: friendUid,
		Status:    chatModel.FriendStatusAccepted,
	}
	if err := chatModel.TbLongChatFriendModel.Create(initiatorRecord); err != nil {
		return fmt.Errorf("创建好友记录失败: %w", err)
	}

	targetRecord := &chatModel.TbLongChatFriend{
		Uid:       friendUid,
		FriendUid: uid,
		Status:    chatModel.FriendStatusPending,
	}
	if err := chatModel.TbLongChatFriendModel.Create(targetRecord); err != nil {
		return fmt.Errorf("创建好友请求失败: %w", err)
	}

	return nil
}

// AcceptFriend 通过好友请求
func (b *friendBusiness) AcceptFriend(uid, friendUid int64) error {
	record, err := chatModel.TbLongChatFriendModel.GetByUidAndFriendUid(uid, friendUid)
	if err != nil || record == nil {
		return errors.New("好友请求不存在")
	}

	if record.Status != chatModel.FriendStatusPending {
		return errors.New("好友请求状态异常")
	}

	return chatModel.TbLongChatFriendModel.Accept(uid, friendUid)
}

// RejectFriend 拒绝好友请求
func (b *friendBusiness) RejectFriend(uid, friendUid int64) error {
	record, err := chatModel.TbLongChatFriendModel.GetByUidAndFriendUid(uid, friendUid)
	if err != nil || record == nil {
		return errors.New("好友请求不存在")
	}

	if record.Status != chatModel.FriendStatusPending {
		return errors.New("好友请求状态异常")
	}

	return chatModel.TbLongChatFriendModel.Reject(uid, friendUid)
}

// DeleteFriend 删除好友，双向删除
func (b *friendBusiness) DeleteFriend(uid, friendUid int64) error {
	_ = chatModel.TbLongChatFriendModel.Delete(uid, friendUid)
	_ = chatModel.TbLongChatFriendModel.Delete(friendUid, uid)
	return nil
}

// ListFriends 查询已通过的好友列表
func (b *friendBusiness) ListFriends(uid int64) ([]*chatModel.TbLongChatFriend, error) {
	return chatModel.TbLongChatFriendModel.ListFriends(uid)
}

// ListPendingRequests 查询待确认的好友请求
func (b *friendBusiness) ListPendingRequests(uid int64) ([]*chatModel.TbLongChatFriend, error) {
	return chatModel.TbLongChatFriendModel.ListPending(uid)
}

// IsFriend 判断两人是否为好友
func (b *friendBusiness) IsFriend(uid, friendUid int64) (bool, error) {
	return chatModel.TbLongChatFriendModel.IsFriend(uid, friendUid)
}
