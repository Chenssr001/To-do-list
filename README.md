# 待办清单

一个前后端分离的个人待办应用。用户可以注册、登录，并在登录后创建、修改、完成和删除自己的待办事项。

## 功能

- 用户注册、登录、退出和登录状态检查
- 基于 Cookie 的会话认证
- 待办事项的新增、查询、修改和删除
- 不同用户之间的待办数据隔离
- 前端开发环境通过 Vite 代理访问后端，无需额外配置 CORS

## 技术栈

### 前端

- React 19
- Vite 8
- 原生 CSS

### 后端

- Go 1.27
- Gin
- SQLite（`modernc.org/sqlite`）
- bcrypt 密码哈希

## 项目结构

```text
.
├─ backend/
│  ├─ main.go
│  └─ internal/
│     ├─ app/             # 应用装配与路由挂载
│     ├─ auth/            # 用户、会话与认证接口
│     ├─ memo/            # 待办模型、业务、存储与接口
│     ├─ infra/           # 数据库和通用 HTTP 工具
│     └─ config/          # 环境变量配置
├─ frontend/
│  ├─ index.html
│  ├─ style/              # 全局基础样式和页面布局
│  └─ src/
│     ├─ app/             # 前端应用入口组件
│     ├─ components/ui/   # 共享 UI 组件和样式
│     ├─ features/        # auth、todos 等功能模块
│     └─ lib/             # HTTP 请求客户端
├─ package.json
└─ vite.config.js
```

前端按功能组织。认证和待办组件、接口调用及专属 CSS 都放在各自的 `features` 目录中；共享组件样式放在 `components/ui/styles`。

## 环境要求

- Go 1.27 或兼容版本
- Node.js 和 npm，Node.js 版本需满足 Vite 8 的要求

## 本地运行

先安装前端依赖：

```powershell
npm install
```

### 启动后端

```powershell
Set-Location backend
go run .
```

后端默认监听：

```text
http://127.0.0.1:8080
```

SQLite 数据库默认创建在启动目录下的 `todo.db`。因此从 `backend` 目录启动时，文件位置是：

```text
backend/todo.db
```

### 启动前端

回到项目根目录并启动 Vite：

```powershell
Set-Location ..
npm run dev
```

浏览器访问：

```text
http://localhost:5173
```

开发服务器会把 `/api` 请求代理到 `http://127.0.0.1:8080`。如果修改了后端监听端口，需要同步修改 `vite.config.js` 中的代理目标。

## 环境变量

后端通过环境变量读取配置，未设置或设置为空时使用默认值。

| 变量 | 默认值 | 说明 |
|---|---|---|
| `TODO_DB_PATH` | `todo.db` | SQLite 数据库文件路径 |
| `TODO_ADDR` | `127.0.0.1:8080` | 后端监听地址 |
| `TODO_SESSION_TTL` | `168h` | 登录会话有效期，使用 Go duration 格式 |

PowerShell 示例：

```powershell
$env:TODO_ADDR = "127.0.0.1:8080"
$env:TODO_DB_PATH = "todo.db"
$env:TODO_SESSION_TTL = "24h"
go run .
```

默认监听地址只允许本机访问。`TODO_SESSION_TTL` 可以写成 `30m`、`24h`、`168h` 或 `7m30s` 等格式。

## API

所有接口都以 `/api` 为前缀。需要登录的接口使用登录时设置的 `todo_sid` HttpOnly Cookie。

### 认证

| 方法 | 路径 | 登录 | 说明 |
|---|---|---|---|
| `POST` | `/api/auth/register` | 否 | 注册新用户 |
| `POST` | `/api/auth/login` | 否 | 登录并设置会话 Cookie |
| `POST` | `/api/auth/logout` | 否 | 注销当前会话，重复调用也安全 |
| `GET` | `/api/auth/me` | 是 | 获取当前用户 |

注册和登录请求体：

```json
{
  "username": "alice",
  "password": "12345678"
}
```

密码至少需要 8 位。成功响应中的用户数据只包含 `id` 和 `username`，不会返回密码或密码哈希。

### 待办

| 方法 | 路径 | 登录 | 说明 |
|---|---|---|---|
| `GET` | `/api/memos` | 是 | 获取当前用户的全部待办 |
| `POST` | `/api/memos` | 是 | 新增待办 |
| `PUT` | `/api/memos/:id` | 是 | 整体替换待办内容 |
| `DELETE` | `/api/memos/:id` | 是 | 删除待办 |

新增请求体：

```json
{
  "title": "买菜"
}
```

修改请求体：

```json
{
  "title": "买菜",
  "done": true
}
```

待办响应：

```json
{
  "id": 1,
  "title": "买菜",
  "done": false
}
```

错误响应统一使用：

```json
{
  "error": "错误说明"
}
```

## 数据与认证

- 后端启动时自动创建 `users`、`sessions` 和 `memos` 表以及必要索引。
- 密码使用 bcrypt 哈希后保存，数据库不保存明文密码。
- 登录成功后生成随机会话票号，并通过 `todo_sid` Cookie 交给浏览器。
- 所有待办查询和修改都带当前用户编号条件，不能操作其他用户的待办。
- 待办不存在或不属于当前用户时，统一返回 `404`，不泄露其他用户的数据是否存在。

## 验证

后端测试与静态检查：

```powershell
Set-Location backend
go test ./...
go vet ./...
```

前端生产构建检查：

```powershell
npx vite build
```
