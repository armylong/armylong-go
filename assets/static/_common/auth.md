# auth.js — 认证与鉴权工具

基于 JWT 的认证鉴权模块，提供 token 管理、权限校验、带认证的请求封装等能力。

## 引入

```javascript
import { Auth, PERMISSION, PERMISSION_NAMES, PERMISSION_LABELS, PERMISSION_ACCESS_MSG, RESPONSE_CODE } from '/static/_common/auth.js';
```

## API

### Token 管理

| 方法 | 说明 |
|---|---|
| `Auth.getToken()` | 获取当前 token（从 localStorage） |
| `Auth.setToken(token)` | 设置 token，传 falsy 值则清除 |
| `Auth.clearToken()` | 清除 token |
| `Auth.isAuthenticated()` | 是否已登录 |
| `Auth.decodeToken()` | 解析 JWT payload，返回对象或 null |

### 权限校验

| 方法 | 说明 |
|---|---|
| `Auth.getUserPermission()` | 获取当前用户权限等级 |
| `Auth.isAdmin()` | 是否管理员及以上 |
| `Auth.isSuperAdmin()` | 是否超级管理员 |
| `Auth.requirePermission(level)` | 校验权限，不足则提示并回退页面 |

### 请求封装

| 方法 | 说明 |
|---|---|
| `Auth.fetchWithAuth(url, options)` | 带 Authorization header 的 fetch |
| `Auth.fetchApi(baseUrl, action, params, options)` | 调用后端 API，自动处理 401 重试和错误码 |

### 用户信息

| 方法 | 说明 |
|---|---|
| `Auth.getUser()` | 从 SessionData 获取用户信息 |
| `Auth.getUserInfo()` | 通过 API 获取当前用户信息 |

### 回调注册

| 方法 | 说明 |
|---|---|
| `Auth.setOnUnauthorized(handler)` | 注册 401 未授权回调，由登录组件调用 |

## 权限等级

| 常量 | 值 | 说明 |
|---|---|---|
| `PERMISSION.NORMAL` | 0 | 普通用户 |
| `PERMISSION.ADMIN` | 1 | 管理员 |
| `PERMISSION.SUPER_ADMIN` | 2 | 超级管理员 |

## 使用示例

### 基本鉴权

```javascript
import { Auth, PERMISSION } from '/static/_common/auth.js';

// 检查登录状态
if (!Auth.isAuthenticated()) {
    // 跳转登录
}

// 权限校验
Auth.requirePermission(PERMISSION.ADMIN);

// 判断权限
if (Auth.isSuperAdmin()) {
    // 超管专属逻辑
}
```

### 调用后端 API

```javascript
// 自动带 token，401 自动弹登录重试
const result = await Auth.fetchApi('/ppz', 'listOrders', { page: 1 });
console.log(result.data);
```

### 注册登录回调

```javascript
// 登录组件中注册，401 时自动弹出登录弹窗
Auth.setOnUnauthorized((resolve, reject) => {
    showLoginModal(resolve, reject);
});
```

## 401 自动重试机制

`fetchApi` 收到 401 响应时的处理流程：

1. 清除 token 和 SessionData 缓存
2. 调用 `onUnauthorized` 回调弹出登录弹窗
3. 等待登录成功后自动重试原请求
4. 重试仍 401 则抛出错误

多个并发请求同时 401 时，只弹一次登录弹窗（通过 `_loginPromise` 去重）。

## Token 存储

- 存储位置：`localStorage`，key 为 `auth_token`
- Token 格式：JWT（`header.payload.signature`）
- `decodeToken()` 仅解析 payload，不验证签名（验证由服务端完成）
