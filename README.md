# backstage-template

客户端和服务端合在一起的工作副本。前端来自 [react-backstage-template](https://github.com/mzjianlu/react-backstage-template)，后端来自 [go-backstage-template](https://github.com/mzjianlu/go-backstage-template)，目录约定对照 `data-analysis-backend`。前后端规范和代码都以上游模板为准。本仓库不是新的模板源头，后续模板从这两个上游仓库拉取。

```text
backstage-template/
├── client/    React 管理后台
└── server/    Go 后台 API
```

默认能力：初始化创始人、登录与刷新令牌、用户、角色、菜单、RBAC、分片上传。业务页从控制台、用户列表、角色列表和设置开始扩展。

## 本地运行

需要 Node.js 24、pnpm、Go 1.27+、PostgreSQL 和 Redis。

### 只跑前端

在 `client/` 执行：

```sh
npx pnpm install
npx pnpm dev:mock
```

打开 [本地 Mock](http://127.0.0.1:5174)，用管理员 `13800000001` 或只读用户 `13800000002` 登录，密码填任意非空模拟值。

### 前后端联调

1. 按 [server/USER_GUIDE.md](server/USER_GUIDE.md) 填写 `server/etc/config.yml`。
2. 在 `server/` 执行 `go run .`，接口地址 `http://localhost:8080`。
3. 确认 `client/.env` 里 `VITE_BASE_URL=http://127.0.0.1:8080`。
4. 在 `client/` 执行 `npx pnpm dev`，打开 [http://localhost:5173](http://localhost:5173)。

首次启动没有创始人时，前端会进入初始化页。创建创始人后用该手机号登录，初始密码是 `123456`。

## 同步上游模板

在主仓库根目录从 GitHub 上的前后端模板远程更新，再按文件合并。对照和合入都以这两个模板的 `main` 为准，不以本仓库当前内容定义模板。底层结构跟模板，业务层和配置合并，文档跟模板。不要删除目录后重新下载，也不要用 zip 覆盖。完整步骤见 [AGENTS.md](AGENTS.md) 第 3 节。

```bash
git fetch react-template
git fetch go-template
```

## 文档

| 范围 | 文档 |
|------|------|
| 仓库约定、模板同步命令 | [AGENTS.md](AGENTS.md) |
| 前端 | [client/README.md](client/README.md)、[client/AGENTS.md](client/AGENTS.md) |
| 后端 | [server/README.md](server/README.md)、[server/AGENTS.md](server/AGENTS.md) |
