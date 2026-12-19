# Meowpick Backend

![花狮选课猫 Logo](https://raw.githubusercontent.com/Boyuan-IT-Club/Meowpick-Frontend/main/src/images/logo.png)

花狮选课猫是面向微信小程序的课程评价平台。本仓库提供后端 API，覆盖微信登录、用户资料、课程与教师搜索、评论、点赞、课程新增提案、管理员审批和操作日志。

## 技术栈

- Go 1.26.0
- Gin
- MongoDB（审批和撤回依赖事务，必须使用副本集或分片集群）
- Redis（缓存；MongoDB 是业务数据和基础映射的真源）
- Google Wire
- Swagger / OpenAPI 3.1
- Docker

## 主要能力

- 微信小程序登录和 JWT Bearer 鉴权；
- 用户昵称、头像、贡献值和管理员权限管理；
- 按课程名称、教师、院系、分类和校区查询课程；
- 课程评论、标签、点赞和个人评论历史；
- 搜索历史与课程、教师、院系、分类建议；
- 用户提交课程新增提案，管理员修改最终课程后通过、拒绝或撤回审批；
- 提案贡献值、贡献者展示和管理员操作日志；
- 院系、课程分类和校区映射持久化到 MongoDB，并使用 Redis 加速双向查询。

## 目录结构

```text
.
├── api/
│   ├── handler/          # HTTP 参数绑定和响应
│   └── router/           # 路由注册
├── application/
│   ├── assembler/        # 数据模型与 DTO 转换
│   ├── dto/              # API 请求和响应结构
│   └── service/          # 业务逻辑
├── docs/                 # 编译进服务的 OpenAPI 文档与设计说明
├── infra/
│   ├── cache/            # Redis 缓存
│   ├── config/           # 配置加载
│   ├── model/            # MongoDB 模型
│   ├── repo/             # 数据访问
│   └── util/             # 通用工具与运行时映射
├── provider/             # Wire 依赖注入
└── types/                # 常量、错误码和固定业务映射
```

## 本地运行

### 环境要求

- Go 1.26.0 或更新版本（以 `go.mod` 为准）；
- MongoDB 副本集或分片集群，不能使用 standalone；
- Redis；
- 生产登录所需的微信小程序 AppID 和 AppSecret。

只在宿主机运行后端时，可以用 Docker 快速启动本地依赖：

```bash
docker run -d --name meowpick-mongo \
  -p 27017:27017 \
  mongo:7.0.23-jammy \
  mongod --replSet rs0 --bind_ip_all
```

使用下面的命令观察启动日志；出现 `Waiting for connections` 后按 `Ctrl-C` 退出日志跟踪：

```bash
docker logs -f meowpick-mongo
```

然后初始化副本集并启动 Redis：

```bash
docker exec meowpick-mongo mongosh --quiet --eval \
  'rs.initiate({_id:"rs0",members:[{_id:0,host:"localhost:27017"}]})'

docker run -d --name meowpick-redis \
  -p 6379:6379 \
  redis:7-alpine
```

上述副本集地址适用于宿主机上的 `go run .`。如果后端也运行在容器中，需要让 MongoDB、Redis 和后端加入同一 Docker 网络，并使用容器可解析的主机名配置和初始化副本集。

### 配置

配置文件默认读取 `etc/config.yaml`，也可以通过 `CONFIG_PATH` 指定其他路径。仓库有意忽略整个 `etc/` 目录，因此全新 clone 后需要先创建目录，并把下面的示例保存为 `etc/config.yaml`；不要提交真实密钥。

```bash
mkdir -p etc
```

```yaml
Name: meowpick-backend
ListenOn: 0.0.0.0:8080
Mode: dev
State: local
Log:
  Level: info

Auth:
  SecretKey: "replace-with-a-long-random-secret"
  PublicKey: "replace-with-a-public-key-or-compatible-placeholder"
  AccessExpire: 86400

Mongo:
  URL: "mongodb://127.0.0.1:27017/?replicaSet=rs0&directConnection=true"
  DB: "meowpick"

Cache:
  - Host: "127.0.0.1:6379"
    Type: node

Redis:
  Host: "127.0.0.1:6379"
  Type: node

WeApp:
  AppID: "your-weapp-appid"
  AppSecret: "your-weapp-appsecret"

DebugLogin:
  Enabled: true
  VerifyCode: "replace-with-a-local-debug-code"
  OpenID: "debug-openid-001"

AdminGrantKey: "replace-with-a-separate-admin-verification-code"
```

调试登录由 `DebugLogin.Enabled: true` 显式启用，不受 `State` 环境限制；启用时必须配置非空的 `VerifyCode` 和 `OpenID`。非本地环境也可通过 Apifox 使用配置的 `VerifyCode` 登录对应调试账号。调试账号首次创建时是普通用户，后端不会在登录时修改其管理员状态；需要测试管理员功能时，通过 `/api/auth/grant_admin` 和 `AdminGrantKey` 显式切换。

`Cache` 是各 MongoDB Repository 使用的文档缓存配置；`Redis` 是点赞和基础映射等显式缓存使用的连接配置。当前两者都必须提供，通常指向同一个 Redis 实例。

应用启动会幂等创建运行时所需索引，但不会为全新空数据库自动写入校区、院系和分类。纯本地可以从空映射启动服务并验证登录等接口；完整测试课程提案链路前，需要准备包含校区等基础映射的开发数据库。

### 启动服务

```bash
go mod download
CONFIG_PATH=etc/config.yaml go run .
```

当前 `main.go` 固定监听 `8080` 端口；配置中的 `ListenOn` 尚不能改变实际监听地址：

- Swagger UI：<http://localhost:8080/swagger/index.html>
- OpenAPI JSON：<http://localhost:8080/openapi.json>

调试登录示例（适用于已启用 DebugLogin 的各环境）：

```bash
curl -X POST http://localhost:8080/api/auth/sign_in \
  -H 'Content-Type: application/json' \
  -d '{"authId":"local","authType":"wechat","verifyCode":"replace-with-a-local-debug-code"}'
```

命中启用的调试登录配置时，登录本身不会调用微信接口；但服务启动仍要求配置非空的 WeApp AppID/AppSecret，昵称更新和评论发布也始终调用真实微信内容审核。占位凭据只适合测试不涉及内容审核的本地流程，不能验证昵称或评论审核。其他请求把响应中的 `accessToken` 放入 `Authorization: Bearer <token>` 请求头。

## 开发与验证

```bash
# 格式化修改过的 Go 文件
gofmt -w path/to/changed.go

# 单元测试和静态检查
go test -count=1 ./...
go vet ./...
go build ./...

# 依赖注入关系变化时重新生成 Wire 代码
make wire

# 完成改动前重新生成 OpenAPI 文档
make swagger

# 每次提交前检查 LICENSE 和已跟踪文件的许可证头
make license-check
```

修改 Wire 依赖关系后必须运行 `make wire`。完成改动前运行 `make swagger`；接口、Handler 注释或 DTO 有变化时，提交更新后的 `docs/docs.go`。该文件编译进服务，由 `/openapi.json` 和 Swagger UI 提供接口文档。服务启动和代码推送都不会自动重新生成它。

每次提交前运行 `make license-check`；CI 也会检查 `LICENSE` 和已跟踪文件的许可证头。`make license` 会写入或补齐许可证头，只在新增文件缺少文件头等需要修复的情况下运行，之后再运行 `make license-check`。不要把 `make license` 当作每次提交必跑的检查命令。

### CI 与发布

**日常 PR 一律提交到 `dev`**，包括业务代码、文档、CI 工作流和部署脚本。请从最新的 `origin/dev` 创建工作分支，提交 PR 时显式选择 `dev`。只有从已验收提交创建的 `release/vX.Y.Z` 分支可以向 `main` 提交发布 PR。具体步骤见[后端发布指南](docs/release.md)。

[Go and Docker CI](.github/workflows/go-ci.yml) 在 PR 及推送到 `dev`、`main` 时运行测试、静态检查和构建验证。[License headers](.github/workflows/license-check.yml) 单独检查许可证。

合入 `dev` 后，[Development](.github/workflows/dev-deploy.yml) 构建镜像并推送到 Docker Hub，经审批后部署到京东云测试环境。[Release](.github/workflows/release.yml) 校验发布 PR。发布 PR 合入 `main` 后自动为已验收镜像添加版本标签并创建 GitHub Release。管理员应核对版本标签和摘要后再手动升级 Kubernetes。

首次执行生成命令前安装对应 CLI：

```bash
go install github.com/google/wire/cmd/wire@v0.7.0
go install github.com/swaggo/swag/v2/cmd/swag@v2.0.0-rc5
```

## Docker

Dockerfile 的构建阶段使用 Go 1.27.1 Alpine，运行阶段使用 Alpine；本地开发的最低 Go 版本仍由 `go.mod` 决定。

```bash
docker build -t meowpick-backend .

docker run --rm \
  -p 8080:8080 \
  -e CONFIG_PATH=/app/etc/config.yaml \
  -v "$PWD/etc/config.yaml:/app/etc/config.yaml:ro" \
  meowpick-backend
```

配置中的 MongoDB 和 Redis 地址必须能从容器内部访问；容器内的 `127.0.0.1` 指向容器本身。

## API 模块

所有业务路由均以 `/api` 开头：

| 模块 | 路径前缀 | 说明 |
| --- | --- | --- |
| 认证 | `/api/auth` | 登录、管理员状态和权限切换 |
| 用户 | `/api/user` | 用户资料与贡献者昵称权限 |
| 课程 | `/api/course` | 课程详情及院系、分类、校区查询 |
| 教师 | `/api/teacher` | 教师创建与建议 |
| 评论 | `/api/comment` | 发布、课程评论列表和个人历史 |
| 点赞 | `/api/like` | 评论或提案点赞切换 |
| 搜索 | `/api/search` | 课程搜索、建议、历史和统计 |
| 提案 | `/api/proposal` | 创建、查询、修改、审批、拒绝和撤回；`/history` 为“我的提案” |
| 变更日志 | `/api/changelog` | 管理操作列表和提案时间线 |

请求参数、权限与响应结构可查阅运行时 Swagger UI 或 `/openapi.json`；接口实际行为以当前后端实现为准。

## License

[Apache License 2.0](LICENSE)

[提案审核 API Key 使用与管理](docs/API_KEYS.md)
