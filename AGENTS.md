在本仓库改代码前先看这里。回复使用简体中文。

## 1. 仓库关系

最外层 `backstage-template` 是主仓库。`client` 和 `server` 是主仓库里的前端、后端目录，提交和推送都只发生在主仓库。

| 位置 | 角色 | 模块 |
|------|------|------|
| 仓库根目录 | 主仓库 `backstage-template` | — |
| `server/` | 后端 | Go 模块 `server` |
| `client/` | 前端 | npm 包名 `client` |

上游模板是两个 GitHub 远程。本仓库的 `client/`、`server/` 只是它们的副本，里面没有自己的 `.git`。同步时直接 `git fetch` 这两个远程，不使用本机其他目录。

前端规范、后端规范和对应代码都以上游模板为准。本仓库是把两个模板放在一起的工作副本，不是新的模板源头。后续模板或新项目从 `react-backstage-template`、`go-backstage-template` 拉取，不要按本仓库整仓复制，也不要把本仓库改过的文档约定当成上游模板规范。

| 本仓库目录 | 远程名 | 远程地址 | 分支 |
|------|------|------|------|
| `client/` | `react-template` | `https://github.com/mzjianlu/react-backstage-template.git` | `main` |
| `server/` | `go-template` | `https://github.com/mzjianlu/go-backstage-template.git` | `main` |

```text
backstage-template/          ← 主仓库，唯一提交和推送的仓库
├── .git
├── AGENTS.md
├── server/
└── client/
```

## 2. 先读哪些文档

先确认当前任务落在主仓库还是 `server` / `client`，再读对应说明。文档和代码不一致时，以代码和最新规范为准，并指出差异。

| 范围 | 先读 |
|------|------|
| 主仓库约定、Git 边界 | 本文件 |
| 后端 | `server/AGENTS.md`，以及其中指向的 `docs/standards` |
| 前端 | `client/AGENTS.md`，界面改动再读 `client/DESIGN.md` |

进入 `server` 或 `client` 改代码时，同时遵守该目录自己的 `AGENTS.md`。那些文档跟对应上游模板走。文档里的「仓库根目录」若指命令执行位置，以后端或前端目录为准；Git 操作一律在主仓库根目录执行。

## 3. Git 规则

命令都在主仓库根目录执行。

| 要做的事 | 远程 |
|------|------|
| 提交、推送本仓库 | `origin`：`https://github.com/mzjianlu/backstage-template.git` |
| 拉取前端模板 | `react-template`：`https://github.com/mzjianlu/react-backstage-template.git` |
| 拉取后端模板 | `go-template`：`https://github.com/mzjianlu/go-backstage-template.git` |

- 只在主仓库提交和推送。不要提交或推送，除非用户明确要求。
- `client/`、`server/` 不是独立仓库。不要在这两个目录里执行 `git pull`、`git push`，也不要给它们再建 `.git`。在子目录执行 Git 会走到主仓库。
- 同步模板只从 GitHub 远程 `fetch`。不要从本机其他模板目录复制或 `pull`。
- `react-template`、`go-template` 只拉取。不要对这两个远程执行 `git push` 或 `git subtree push`。
- 同步前先看主仓库工作区是否干净。有未提交改动时先停下来问用户。
- 用户要求提交时，说明用简要中文，写为什么改。配置文件按用户要求纳入提交。

### 同步两个模板

命令都在主仓库根目录执行，对象是 GitHub 远程。同步分两步：先更新下拉仓库，再按文件合并。不要删除 `client/`、`server/` 后重新下载，不要用 zip、`git archive` 或整目录覆盖。不要在文档里记录上次合入的模板提交号。

1. 看主仓库工作区是否干净：

```bash
git status
```

有未提交改动就停止，先问用户。

2. 首次加上两个只拉不推的远程。远程已经存在时跳过这组命令：

```bash
git remote add react-template https://github.com/mzjianlu/react-backstage-template.git
git remote add go-template https://github.com/mzjianlu/go-backstage-template.git
git remote set-url --push react-template DISABLED
git remote set-url --push go-template DISABLED
```

3. 更新下拉仓库。这两条只更新远程跟踪分支，不会改 `client/`、`server/`：

```bash
git fetch react-template
git fetch go-template
```

4. 对照当前目录和远程 `main`：

```bash
git log -5 --oneline react-template/main
git log -5 --oneline go-template/main
git diff --stat HEAD:client react-template/main
git diff --stat HEAD:server go-template/main
```

`git diff` 有差异时退出码是 `1`，这不表示命令失败。对照时忽略 `node_modules`、`dist`、`logs`、`resources`。对照和合入都以远程模板 `main` 为准，不要拿本仓库当前文档去定义模板该长什么样。对照前只改代码和配置里必须落地的名字，否则会把命名差异当成业务差异。文档保持模板原文，包括「仓库根目录」和模板项目名：

| 上游名字 | 本仓库名字 |
|------|------|
| npm 包名 `react-backstage-template` | `client` |
| Go 模块 `github.com/mzjianlu/go-backstage-template`，import 同前缀 | 模块 `server`，import `server/...` |
| 服务名、库名、示例密钥、编译产物名里的 `go-backstage-template` | 服务名、库名、示例密钥用 `backstage-template`，编译产物名用 `server` |
| 后端文档里的模块路径 `github.com/mzjianlu/go-backstage-template` | `server` |

5. 用户明确要求合入时，按文件合并远程 `main`。合入只改工作区，不自动提交。

三路合并的三份内容：

| 角色 | 内容 |
|------|------|
| base | 当前目录所对应的模板提交，代码和配置里必须落地的名字已改成本仓库名字 |
| ours | 当前 `client/` 或 `server/` 工作区文件 |
| theirs | 远程 `main` 对应文件，代码和配置里必须落地的名字已改成本仓库名字 |

base 当场从远程历史里找：把本地文件里的本仓库名字临时改回上游名字，再和远程各提交对照，取内容最接近的那个提交。不要把这个提交号写进文档。

取出模板文件用 `git show`。代码和配置先改必须落地的名字，文档保持模板原文；后端文档里的模块路径改成 `server`，以便和 `go.mod` 一致。然后和本地文件合并。不要解压整个目录：

```bash
git show <client-base>:package.json
git show react-template/main:package.json
git show <server-base>:internal/logic/user/createUserLogic.go
git show go-template/main:internal/logic/user/createUserLogic.go
```

按文件处理：

| 情况 | 做法 |
|------|------|
| ours 与改名后的 theirs 相同 | 不动 |
| ours 与改名后的 base 相同，模板有更新 | 采用改名后的 theirs |
| 模板没改，本地改过 | 保留 ours |
| 底层结构两边都改了 | 采用改名后的 theirs，再核对本仓库名字 |
| 业务层或配置两边都改了 | `git merge-file` 三路合并，冲突停下来问用户 |
| 模板新增文件 | 按改名后的 theirs 加入 |
| 模板删除文件，本地相对 base 没改 | 删除本地文件 |
| 模板删除文件，本地改过 | 停下来问用户 |
| 只存在于本地的业务或配置文件 | 保留 |

底层结构跟模板，业务层和配置合并：

| 范围 | 客户端 | 服务端 |
|------|------|------|
| 底层结构，跟模板 | 构建与依赖、`src/theme/`、`src/utils/`、`src/hooks/`、`src/stores/`、`src/layouts/`、通用基础组件 | `go.mod`、`go.sum`、`main.go`、`internal/config/`、`internal/svc/` 里除 `instruct/` 以外的文件、`internal/middleware/`、`internal/common/`、`schema/`、`internal/model/`、`.gitignore` |
| 业务层，合并 | `src/pages/`、`src/services/`、`src/types/`、`mock/`、`src/router/menus.ts`、`src/router/routes.tsx`，以及本仓库改过的业务组件 | `internal/handler/`、`internal/logic/`、`internal/dao/`、`internal/dto/`、`internal/mapper/`、`internal/types/`、`internal/utils/`、`internal/svc/instruct/` |
| 配置，合并 | `package.json` 的包名、`.env` | `etc/config.yml`、`etc/casbin/` |
| 文档，跟模板 | `README.md`、`AGENTS.md`、`DESIGN.md` | `README.md`、`AGENTS.md`、`CONTRIBUTING.md`、`USER_GUIDE.md`、`docs/` |

业务或配置需要三路合并时，先把改名后的 base、theirs 写成临时文件，再合并进工作区文件：

```bash
git merge-file client/src/pages/system/user/index.tsx base.tsx theirs.tsx
git merge-file server/internal/logic/user/createUserLogic.go base.go theirs.go
```

`git merge-file` 的三个参数依次是 ours、base、theirs。有冲突时退出码不是 `0`，停下来问用户。

合入后必须仍是本仓库名字：

| 合入后必须仍是 | 位置 |
|------|------|
| npm 包名 `client` | `client/package.json` |
| Go 模块 `server`，import 为 `server/...` | `server/go.mod` 和 Go 源码 |
| 服务名、库名 `backstage-template` | `server/etc/config.yml` |
| JWT 密钥保持本地值 | `server/etc/config.yml` |
| 编译产物忽略名 `/server` | `server/.gitignore` |

上游仍使用 `react-backstage-template`、`github.com/mzjianlu/go-backstage-template`。合入后如果这些名字被还原到代码或配置里，改回上表。文档里的模板项目名和「仓库根目录」保持模板原文，不要改写成只适用于本仓库的说法。

6. 合入后做最小检查：

在 `server/` 执行：

```bash
go build ./...
go vet ./...
```

```bash
npx pnpm --dir client lint
npx pnpm --dir client build
```

主仓库自己的更新与模板无关。只有用户明确要求时，才在主仓库根目录执行：

```bash
git pull
git push
```

## 4. 怎么改

- 先读相关规范和邻近实现，再动手。
- 只改任务相关的文件，不做无关重构。
- 不要撤回用户或其他 Agent 已经改过、且与本次任务无关的内容。
- 后端改 `server/`，前端改 `client/`。
- 改代码前先读对应目录的 `AGENTS.md`。后端不要手改 `server/internal/model`。
- 接口、数据库、权限、页面流程或配置解析有行为变化时，用能核对的方式验证。
- 改完后说明还没验证的部分。
- 用户没有明确说明时，不要添加 mock 数据。演示账号按前端约定保留。

## 5. 限制

不确定的破坏性操作先问用户。

- 不要启动 Go 服务，也不要为了验证去启动长期运行的前端或后端进程，除非用户明确要求。
- 不要直接改数据库。
- 不要把 `client/`、`server/` 的改动推回两个模板仓库。
- 不要把本仓库当作后续模板的来源。后续模板从两个上游模板仓库拉取。
- 同步模板时不要删除 `client/`、`server/` 后重新下载，不要用 zip、`git archive` 或整目录覆盖。
- 不要在 `client/`、`server/` 目录里执行 `git pull` 或 `git push`。
- 不要提交或推送主仓库，除非用户明确要求。
- 不要在回复、日志或文档里写出完整口令、令牌、密钥或连接串。
- 不要使用可能等待交互输入的命令。
- 不要执行用户没有明确要求的破坏性 Git 操作。
