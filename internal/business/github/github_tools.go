package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	libraryGithub "github.com/armylong/go-library/service/github"
	"github.com/google/go-github/v69/github"
)

type githubTools struct{}

var GithubTools = &githubTools{}

// 获取当前认证用户的登录名
func (t *githubTools) GetCurrentUserLogin(uid int64) (string, error) {
	client := libraryGithub.GetGithubClientByUid(uid)
	if client == nil {
		return "", fmt.Errorf("未授权GitHub")
	}
	user, _, err := client.Users.Get(context.Background(), "")
	if err != nil {
		return "", fmt.Errorf("获取用户信息失败: %w", err)
	}
	if user.Login == nil {
		return "", fmt.Errorf("用户登录名为空")
	}
	return *user.Login, nil
}

// 新建GitHub仓库
func (t *githubTools) CreateRepo(uid int64, name, description string, isPrivate bool) (*github.Repository, error) {
	client := libraryGithub.GetGithubClientByUid(uid)
	if client == nil {
		return nil, fmt.Errorf("未授权GitHub")
	}
	repo, _, err := client.Repositories.Create(context.Background(), "", &github.Repository{
		Name:        &name,
		Description: &description,
		Private:     &isPrivate,
		AutoInit:    github.Ptr(true),
	})
	if err != nil {
		return nil, fmt.Errorf("创建仓库失败: %w", err)
	}
	return repo, nil
}

// 删除GitHub仓库
func (t *githubTools) DeleteRepo(uid int64, repo string) error {
	owner, err := t.GetCurrentUserLogin(uid)
	if err != nil {
		return err
	}

	client := libraryGithub.GetGithubClientByUid(uid)
	if client == nil {
		return fmt.Errorf("未授权GitHub")
	}
	_, err = client.Repositories.Delete(context.Background(), owner, repo)
	if err != nil {
		return fmt.Errorf("删除仓库失败: %w", err)
	}
	return nil
}

// 获取github仓库详情
func (t *githubTools) GetRepoDetail(uid int64, repo string) (*github.Repository, error) {
	owner, err := t.GetCurrentUserLogin(uid)
	if err != nil {
		return nil, err
	}

	client := libraryGithub.GetGithubClientByUid(uid)
	if client == nil {
		return nil, fmt.Errorf("未授权GitHub")
	}
	repoDetail, _, err := client.Repositories.Get(context.Background(), owner, repo)
	if err != nil {
		var gerr *github.ErrorResponse
		if errors.As(err, &gerr) && gerr.Response.StatusCode == http.StatusNotFound {
			// 仓库不存在
			return nil, nil
		}
		return nil, fmt.Errorf("获取仓库详情失败: %w", err)
	}
	return repoDetail, nil
}
