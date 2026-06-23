package github

import "testing"

func TestGetCurrentUserLogin(t *testing.T) {
	// 测试获取当前认证用户的登录名
	login, err := GithubTools.GetCurrentUserLogin(1)
	if err != nil {
		t.Errorf("获取用户登录名失败: %v", err)
	}
	t.Logf("当前认证用户的登录名: %s", login)
}

func TestCreateRepo(t *testing.T) {
	// 测试创建仓库
	repo, err := GithubTools.CreateRepo(1, "test-repo", "测试仓库", false)
	if err != nil {
		t.Errorf("创建仓库失败: %v", err)
	}
	t.Logf("创建的仓库: %s", *repo.URL)
}

func TestDeleteRepo(t *testing.T) {
	// 测试删除仓库
	err := GithubTools.DeleteRepo(1, "test-repo")
	if err != nil {
		t.Errorf("删除仓库失败: %v", err)
	}
	t.Logf("删除仓库成功")
}

func TestGetRepoDetail(t *testing.T) {
	// 测试获取仓库详情
	repo, err := GithubTools.GetRepoDetail(1, "test-repo2")
	if err != nil {
		t.Errorf("获取仓库详情失败: %v", err)
	}
	if repo == nil {
		t.Logf("仓库不存在")
	} else {
		t.Logf("仓库详情: %v", repo)
	}
}
