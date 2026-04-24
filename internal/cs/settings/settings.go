// Package settings 提供设置相关的请求/响应结构定义
// 包括用户桌面布局设置、Dock栏设置等
package settings

import (
	userModel "github.com/armylong/armylong-go/internal/model/user"
)

// ==================== 已弃用的接口结构 ====================

// UpdateSettingsRequest 更新用户设置请求（已弃用）
// 已弃用: 请使用 SetDesktopAppRequest 和 SetDockAppRequest 替代
//
// 设计说明:
//   - 原设计使用一个大的 JSON 结构存储所有桌面和 Dock 栏设置
//   - 这种方式不够灵活，无法单独更新某个应用的位置
//   - 新设计使用 tb_user_app 表，每条记录代表一个用户的一个应用
//   - 新设计支持单独查询、更新、删除每个应用的位置和状态
//
// 弃用原因:
//  1. 数据结构不灵活，难以扩展
//  2. 每次更新都需要重写整个 JSON
//  3. 难以单独查询某个应用的状态
//  4. 与新的 tb_user_app 表结构不兼容
type UpdateSettingsRequest struct {
	Uid      int64                    `json:"uid" form:"uid"`
	Settings *userModel.TbUserSetting `json:"settings" form:"settings"`
}

// ==================== 通用响应结构 ====================

// CommonResponse 通用响应结构
// 用于所有设置相关接口的响应
type CommonResponse struct {
	Success bool   `json:"success"` // 是否成功
	Message string `json:"message"` // 响应消息
}

// ==================== 新接口结构 ====================

// SetDesktopAppRequest 设置桌面应用请求
// 用于将应用放置到桌面或更新桌面应用的位置
//
// 字段说明:
//   - Uid: 用户ID
//   - AppId: 应用ID (对应 tb_app.app_id)
//   - X: 桌面横坐标百分比 (0-100)
//   - Y: 桌面纵坐标百分比 (0-100)
//
// 使用场景:
//  1. 用户将应用从 Dock 栏拖到桌面
//  2. 用户在桌面上拖动应用改变位置
//  3. 用户首次登录时初始化默认布局
//
// 业务逻辑:
//   - 检查用户是否有该应用的权限
//   - 更新或创建 tb_user_app 记录
//   - 设置 ext->position = "desktop"
//   - 设置 ext->x 和 ext->y
type SetDesktopAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`       // 用户ID
	AppId int64 `json:"app_id" form:"app_id"` // 应用ID
	X     int   `json:"x" form:"x"`           // 横坐标百分比
	Y     int   `json:"y" form:"y"`           // 纵坐标百分比
}

// SetDockAppRequest 设置 Dock 栏应用请求
// 用于将应用放置到 Dock 栏或更新 Dock 栏应用的位置
//
// 字段说明:
//   - Uid: 用户ID
//   - AppId: 应用ID (对应 tb_app.app_id)
//   - DockIndex: 在 Dock 栏中的位置索引 (从 0 开始)
//
// 使用场景:
//  1. 用户将应用从桌面拖到 Dock 栏
//  2. 用户在 Dock 栏上拖动应用改变顺序
//  3. 用户首次登录时初始化默认布局
//
// 业务逻辑:
//   - 检查用户是否有该应用的权限
//   - 更新或创建 tb_user_app 记录
//   - 设置 ext->position = "dock"
//   - 设置 ext->dock_index
//   - 注意: 拖动改变顺序时，需要调整其他应用的 dock_index
type SetDockAppRequest struct {
	Uid       int64 `json:"uid" form:"uid"`               // 用户ID
	AppId     int64 `json:"app_id" form:"app_id"`         // 应用ID
	DockIndex int   `json:"dock_index" form:"dock_index"` // Dock栏位置索引
}

// RemoveAppRequest 移除应用请求
// 用于将应用从桌面或 Dock 栏移除（软删除）
//
// 字段说明:
//   - Uid: 用户ID
//   - AppId: 应用ID
//
// 业务逻辑:
//   - 将 tb_user_app 记录的 status 更新为 2 (未安装)
//   - 不是物理删除，保留历史记录
type RemoveAppRequest struct {
	Uid   int64 `json:"uid" form:"uid"`       // 用户ID
	AppId int64 `json:"app_id" form:"app_id"` // 应用ID
}
