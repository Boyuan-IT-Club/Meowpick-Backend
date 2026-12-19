# 后端发布

## 分支与 PR 目标

| 改动 | 从哪里创建分支 | PR 目标 |
| --- | --- | --- |
| 功能、修复、依赖更新、文档 | 最新的 `origin/dev` | `dev` |
| CI 工作流、Dockerfile、部署和发布脚本 | 最新的 `origin/dev` | `dev` |
| 正式发布 | 用发布脚本从已验收的 `dev` 提交创建 `release/vX.Y.Z` | `main` |

不要直接推送到 `dev` 或 `main`，也不要从工作分支或 `dev` 直接向 `main` 提 PR。日常 PR 须通过检查和独立审核。使用 GitHub CLI 时显式指定目标分支。

```sh
git fetch origin dev
git switch -c fix/example origin/dev
# 完成修改、验证并提交后
git push -u origin HEAD
gh pr create --base dev
```

## 开发环境部署与验收

1. 合入 `dev` 后，Development 构建镜像并推送 `boyuanclub/meowpick-backend:dev-<完整提交号>`。
2. 审批人核对提交 SHA，在 `development` 环境批准部署。取消过期任务，避免旧版本覆盖新版本。
3. 审批通过后，[Development](../.github/workflows/dev-deploy.yml) 在 GitHub Runner 上按构建摘要从 Docker Hub 导出 OCI 镜像，经 SSH 管道传给京东云的 `docker load`。直传失败或超过 75 秒时，服务器仅按同一获批摘要执行 `docker pull`，不使用可变标签选取镜像。服务器使用 Docker 的 containerd 镜像存储，需保留完整索引摘要。
4. [部署脚本](../scripts/deploy-dev.sh) 校验本地标签和摘要，Compose 覆盖文件固定摘要并禁止拉取。只更新后端容器，运行镜像与构建摘要一致后才记录部署凭据。
5. 部署成功后，人工验证受影响的接口或部署行为，记录验收结果、提交 SHA 和镜像摘要。

## 正式发布

验收通过后，在已登录 gh 的本地仓库执行（替换示例版本和提交）：

```sh
bash scripts/create-release.sh v1.2.0 a1b2c3d
```

脚本从 dev 历史中查找该提交成功部署的记录（最长保留 90 天），创建 release/v1.2.0 和指向 main 的 PR。审核人对照部署记录、镜像摘要和实测结果确认验收。禁止追加提交。若合并结果改变文件树，先在 dev 解决冲突并重新验收。main 使用 squash 合并。若分支已建但 PR 创建失败，请用原分支补建 PR，保留脚本生成的镜像信息。

**当前限制**  [release.yml](../.github/workflows/release.yml) 的发布任务要求 PR 已合并且事件为 `closed`。当前工作流没有显式订阅 `closed`，[GitHub 默认只触发打开、更新和重新打开 PR 的事件](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#pull_request)。合并后请检查发布任务是否成功，并核实 Docker Hub 版本标签和 GitHub Release，缺少任一项时暂停升级。

按发布设计，Release 只复制镜像清单并校验摘要，生成 GitHub Release。集群管理员按发布说明手动升级，回滚时使用上一个已验证的版本和摘要。GitHub Release 表示可部署，不代表已上线。若发布中断且版本标签已存在，先核对摘要，禁止覆盖版本。

## 维护

development 环境限定 dev，设置 DEV_SSH_HOST_KEY 为服务器公钥（类型和 base64）。SSH_HOST、SSH_USERNAME、SSH_PRIVATE_KEY 由管理员从可信来源迁入环境后撤销旧仓库凭据。采用专用部署密钥。镜像仓库需要 DOCKER_HUB_ACCESS_TOKEN。无需 Kubernetes 凭据。
