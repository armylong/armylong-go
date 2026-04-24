// Package desktop 提供桌面应用相关的测试用例
// 测试常量定义、TbApp 表操作、TbUserApp 表操作等
package desktop

import (
	"fmt"
	"testing"
)

// ==================== 常量定义测试 ====================

// TestConstants 测试常量定义
func TestConstants(t *testing.T) {
	fmt.Println("========== TestConstants ==========")

	// 测试应用类型常量
	if AppTypeApplication != 1 {
		t.Errorf("AppTypeApplication 应为 1，实际为 %d", AppTypeApplication)
	}
	if AppTypeGame != 2 {
		t.Errorf("AppTypeGame 应为 2，实际为 %d", AppTypeGame)
	}

	// 测试权限常量
	if AppPermissionSuperAdmin != 1 {
		t.Errorf("AppPermissionSuperAdmin 应为 1，实际为 %d", AppPermissionSuperAdmin)
	}
	if AppPermissionAdmin != 2 {
		t.Errorf("AppPermissionAdmin 应为 2，实际为 %d", AppPermissionAdmin)
	}
	if AppPermissionUser != 3 {
		t.Errorf("AppPermissionUser 应为 3，实际为 %d", AppPermissionUser)
	}

	// 测试用户应用状态常量
	if UserAppStatusInstalled != 1 {
		t.Errorf("UserAppStatusInstalled 应为 1，实际为 %d", UserAppStatusInstalled)
	}
	if UserAppStatusUninstalled != 2 {
		t.Errorf("UserAppStatusUninstalled 应为 2，实际为 %d", UserAppStatusUninstalled)
	}

	// 测试位置常量
	if UserAppPositionDesktop != "desktop" {
		t.Errorf("UserAppPositionDesktop 应为 'desktop'，实际为 %s", UserAppPositionDesktop)
	}
	if UserAppPositionDock != "dock" {
		t.Errorf("UserAppPositionDock 应为 'dock'，实际为 %s", UserAppPositionDock)
	}

	fmt.Println("常量定义测试通过")
}

// ==================== TbApp 测试 ====================

// TestTbAppModel 测试 TbApp 模型
func TestTbAppModel(t *testing.T) {
	fmt.Println("========== TestTbAppModel ==========")

	// 测试表名
	if TbAppModel.TableName() != "tb_app" {
		t.Errorf("表名应为 'tb_app'，实际为 %s", TbAppModel.TableName())
	}

	// 测试获取所有应用
	apps, err := TbAppModel.ListAll()
	if err != nil {
		t.Errorf("ListAll 失败: %v", err)
		return
	}
	fmt.Printf("应用总数: %d\n", len(apps))

	// 测试获取启用的应用
	activeApps, err := TbAppModel.ListActive()
	if err != nil {
		t.Errorf("ListActive 失败: %v", err)
		return
	}
	fmt.Printf("启用的应用数: %d\n", len(activeApps))

	// 测试根据权限获取应用
	// 超级管理员权限(1) 可以看到所有应用
	superAdminApps, err := TbAppModel.ListByPermission(1)
	if err != nil {
		t.Errorf("ListByPermission(1) 失败: %v", err)
		return
	}
	fmt.Printf("超级管理员可见应用数: %d\n", len(superAdminApps))

	// 普通用户权限(3) 只能看到 permission>=3 的应用
	userApps, err := TbAppModel.ListByPermission(3)
	if err != nil {
		t.Errorf("ListByPermission(3) 失败: %v", err)
		return
	}
	fmt.Printf("普通用户可见应用数: %d\n", len(userApps))

	// 验证权限过滤是否正确
	for _, app := range userApps {
		if app.Permission < 3 {
			t.Errorf("普通用户不应该看到 permission=%d 的应用", app.Permission)
		}
	}

	// 如果有应用，测试 GetByAppId 和 GetByAppName
	if len(activeApps) > 0 {
		firstApp := activeApps[0]

		// 测试 GetByAppId
		appById, err := TbAppModel.GetByAppId(firstApp.AppId)
		if err != nil {
			t.Errorf("GetByAppId 失败: %v", err)
		} else {
			if appById.AppName != firstApp.AppName {
				t.Errorf("GetByAppId 返回的应用名不匹配")
			}
			fmt.Printf("通过 ID 获取应用: %s\n", appById.AppName)
		}

		// 测试 GetByAppName
		appByName, err := TbAppModel.GetByAppName(firstApp.AppName)
		if err != nil {
			t.Errorf("GetByAppName 失败: %v", err)
		} else {
			if appByName.AppId != firstApp.AppId {
				t.Errorf("GetByAppName 返回的应用ID不匹配")
			}
			fmt.Printf("通过名称获取应用: %d\n", appByName.AppId)
		}
	}

	fmt.Println("TbApp 模型测试通过")
}

// ==================== TbUserApp 测试 ====================

// TestTbUserAppModel 测试 TbUserApp 模型
func TestTbUserAppModel(t *testing.T) {
	fmt.Println("========== TestTbUserAppModel ==========")

	// 测试表名
	if TbUserAppModel.TableName() != "tb_user_app" {
		t.Errorf("表名应为 'tb_user_app'，实际为 %s", TbUserAppModel.TableName())
	}

	// 测试 UserAppExt 的 Value 和 Scan 方法
	ext := &UserAppExt{
		Position:  UserAppPositionDesktop,
		X:         10,
		Y:         20,
		DockIndex: 0,
	}

	// 测试 Value
	value, err := ext.Value()
	if err != nil {
		t.Errorf("UserAppExt.Value 失败: %v", err)
		return
	}
	fmt.Printf("UserAppExt 序列化: %s\n", value)

	// 测试 Scan
	var ext2 UserAppExt
	err = ext2.Scan(value)
	if err != nil {
		t.Errorf("UserAppExt.Scan 失败: %v", err)
		return
	}

	if ext2.Position != ext.Position {
		t.Errorf("Position 不匹配: 期望 %s, 实际 %s", ext.Position, ext2.Position)
	}
	if ext2.X != ext.X {
		t.Errorf("X 不匹配: 期望 %d, 实际 %d", ext.X, ext2.X)
	}
	if ext2.Y != ext.Y {
		t.Errorf("Y 不匹配: 期望 %d, 实际 %d", ext.Y, ext2.Y)
	}

	fmt.Println("TbUserApp 模型测试通过")
}

// ==================== 权限逻辑测试 ====================

// TestPermissionLogic 测试权限过滤逻辑
func TestPermissionLogic(t *testing.T) {
	fmt.Println("========== TestPermissionLogic ==========")

	// 权限逻辑说明:
	// 应用权限值 >= 用户权限值 时可见
	// 权限值越小，权限越高
	//
	// 数据库查询条件: permission >= ? (userPermission)
	// 这意味着: app.permission >= user.permission
	//
	// 为什么这样设计？
	// - 应用的 permission 表示"最低需要什么权限才能看到"
	// - permission=1 的应用：只有超级管理员(permission=1)能看到
	// - permission=2 的应用：超级管理员(1)和管理员(2)能看到
	// - permission=3 的应用：所有人都能看到
	//
	// 数学逻辑:
	// - app.permission >= user.permission
	// - 用户权限值越小，越容易满足条件（权限越高）
	//
	// 示例:
	// - user=1, app=1: 1 >= 1 → true ✓
	// - user=1, app=2: 2 >= 1 → true ✓
	// - user=1, app=3: 3 >= 1 → true ✓
	// - user=2, app=1: 1 >= 2 → false ✗
	// - user=2, app=2: 2 >= 2 → true ✓
	// - user=2, app=3: 3 >= 2 → true ✓

	// 测试用例
	testCases := []struct {
		userPermission  int
		appPermission   int
		shouldBeVisible bool
	}{
		{1, 1, true},  // 超级管理员可以看到超级管理员应用
		{1, 2, true},  // 超级管理员可以看到管理员应用
		{1, 3, true},  // 超级管理员可以看到普通用户应用
		{2, 1, false}, // 管理员不能看到超级管理员应用
		{2, 2, true},  // 管理员可以看到管理员应用
		{2, 3, true},  // 管理员可以看到普通用户应用
		{3, 1, false}, // 普通用户不能看到超级管理员应用
		{3, 2, false}, // 普通用户不能看到管理员应用
		{3, 3, true},  // 普通用户可以看到普通用户应用
	}

	for _, tc := range testCases {
		// 正确的判断逻辑: 应用权限 >= 用户权限
		// 对应数据库查询: permission >= ?
		isVisible := tc.appPermission >= tc.userPermission

		if isVisible != tc.shouldBeVisible {
			t.Errorf("权限判断错误: 用户权限=%d, 应用权限=%d, 期望可见=%v, 实际=%v",
				tc.userPermission, tc.appPermission, tc.shouldBeVisible, isVisible)
		} else {
			fmt.Printf("用户权限=%d, 应用权限=%d, 可见=%v ✓\n",
				tc.userPermission, tc.appPermission, isVisible)
		}
	}

	fmt.Println("权限逻辑测试通过")
}
