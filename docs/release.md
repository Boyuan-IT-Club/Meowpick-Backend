# 后端发布

## 分支与 PR 目标

| 改动 | 从哪里创建分支 | PR 目标 |
| --- | --- | --- |
| 功能、修复、依赖更新、文档 | 最新的 `origin/dev` | `dev` |
| CI 工作流、Dockerfile、部署和发布脚本 | 最新的 `origin/dev` | `dev` |
| 正式发布 | 用发布脚本从已验收的 `dev` 提交创建 `release/vX.Y.Z` | `main` |

不要直接推送到 `dev` 或 `main`，也不要从工作分支或 `dev` 直接向 `main` 提 PR。日常 PR 必须通过 CI 并解决讨论，作者可自行合并。使用 GitHub CLI 时显式指定目标分支。

```sh
git fetch origin dev
git switch -c fix/example origin/dev
# 完成修改、验证并提交后
git push -u origin HEAD
gh pr create --base dev
```

## 开发环境部署与验收

1. 合入 `dev` 后，Development 构建镜像并推送 `boyuanclub/meowpick-backend:dev-<完整提交号>`。
2. `meowpick` 团队成员核对提交 SHA，在 `development` 环境批准部署。取消过期任务，避免旧版本覆盖新版本。
3. 在服务器的 `DEPLOY_PATH` 下用 Dockge 维护 `compose.yaml`，并准备部署用户可读的非空 `config.yaml`。服务名为 `backend`，镜像写为 `boyuanclub/meowpick-backend@${IMAGE_DIGEST:?Missing approved digest}`。后端经 `dev-net` 连接 `dev-mongo:27017` 和 `dev-redis:6379`，宿主机监听 `127.0.0.1:11451`，健康检查访问 `/openapi.json`。
4. 审批后，CI 在服务器用 Python 3 生成临时环境文件，通过 Docker Compose 拉取并更新 `backend`。健康检查和镜像 ID 校验通过后才写入 `.env` 的 `IMAGE_DIGEST`，保留其他变量。首次成功时自动创建 `.env`。更新失败时尝试按原有摘要恢复，首次部署无旧版本可回滚。CI 不上传或覆盖 `compose.yaml` 和 `config.yaml`。
5. 部署成功后，人工验证受影响的接口或部署行为，记录验收结果、提交 SHA 和镜像摘要。

## 正式发布

`main` 仍要求发布 PR 和 CI。Eagle233Fake 发起的 PR 无需他人批准，其他作者的 PR 须由 Eagle233Fake 批准最新提交。推送新提交或撤销批准后需重新审核。合并后由 `meowpick` 团队审批发布。

验收通过后，在已登录 gh 的本地仓库执行（替换示例版本和提交）：

```sh
bash scripts/create-release.sh v1.2.0 a1b2c3d
```

脚本从 dev 历史中查找该提交成功部署的记录（最长保留 90 天），创建 release/v1.2.0 和指向 main 的 PR。审核人对照部署记录、镜像摘要和实测结果确认验收。禁止追加提交。若合并结果改变文件树，先在 dev 解决冲突并重新验收。main 使用 squash 合并。若分支已建但 PR 创建失败，请用原分支补建 PR，保留脚本生成的镜像信息。

本仓库的 `release/vX.Y.Z` PR 合入 `main` 后，`closed` 事件触发发布任务，由 `meowpick` 团队成员在 `production` 环境批准后执行。未合并就关闭的 PR 和合入 `dev` 的 PR 不会发布。Release 只复制镜像清单并校验摘要，生成 GitHub Release。集群管理员按发布说明手动升级，回滚时使用上一个已验证的版本和摘要。GitHub Release 表示可部署，不代表已上线。若发布中断且版本标签已存在，先核对摘要，禁止覆盖版本。

## 维护

`development` 仅允许 `dev` 部署。将 `SSH_HOST`、`SSH_USERNAME`、`SSH_PRIVATE_KEY`、`SSH_HOST_KEY` 和 `DEPLOY_PATH` 全部存放在该环境的 Secrets 中。使用专用部署密钥，主机公钥包含类型和 Base64 内容，部署目录填写绝对路径。

`production` 仅允许 `main` 发布镜像。两个环境的部署审批人均为 `meowpick` 团队，部署审批独立于 PR 审核。镜像仓库使用 `DOCKER_HUB_ACCESS_TOKEN`，工作流无需 Kubernetes 凭据。
