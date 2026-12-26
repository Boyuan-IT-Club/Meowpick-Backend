# 后端开发与发布

## 选择性合并

默认分支是 `dev`。从最新 `origin/main` 建立独立功能分支，先向 `dev` 提 PR，验收通过后从同一功能分支向 `main` 提 PR。测试环境可以保留未上线的功能。禁止整条 dev 合入 main、把 dev 合回功能分支或创建发布分支。版本使用 Git 标签记录。

```sh
git fetch origin dev main
git switch -c feat/example --no-track origin/main
# 完成开发、检查并提交
git push -u origin HEAD
gh pr create --base dev
```

- 合入 dev 选择 **Create a merge commit**，保留功能提交。不要 squash、rebase 或提前删除源分支。
- 遇到冲突或 GitHub 要求更新测试分支时，不要在功能分支上点 Update branch。另从最新 dev 建立 `integration/example`，合入功能分支并在此处理冲突，通过 PR 合入 dev。这个临时分支只能用于测试。
- 测试通过后回到原始功能分支，执行 `gh pr create --base main`，写明验收提交、测试环境、操作和结果。若 main 已前进，先将最新 main 合入功能分支，重新走 dev 集成和测试。追加修改也必须重新测试。
- main 检查会核对同仓分支、最新 main、功能提交在最近成功的 dev 运行中的可达性、是否包含 dev 集成合并提交，以及 PR 合并文件树。CI 不能代替人工验收，尤其要单独验证去掉其他实验功能后的行为。合并 main 时也选择 **Create a merge commit**，保留历史。

## 开发环境部署与验收

1. 合入 `dev` 后，Development 构建镜像并推送 `boyuanclub/meowpick-backend:dev-<完整提交号>`。
2. `meowpick` 团队成员核对提交 SHA，在 `development` 环境批准部署。取消过期任务，避免旧版本覆盖新版本。
3. 在服务器的 `DEPLOY_PATH` 下用 Dockge 维护 `compose.yaml`，并准备部署用户可读的非空 `config.yaml`。服务名为 `backend`，镜像写为 `boyuanclub/meowpick-backend@${IMAGE_DIGEST:?Missing approved digest}`。后端经 `dev-net` 连接 `dev-mongo:27017` 和 `dev-redis:6379`，宿主机监听 `127.0.0.1:11451`，健康检查访问 `/openapi.json`。
4. 审批后，CI 在服务器用 Python 3 生成临时环境文件，通过 Docker Compose 拉取并更新 `backend`。健康检查和镜像 ID 校验通过后才写入 `.env` 的 `IMAGE_DIGEST`，保留其他变量。首次成功时自动创建 `.env`。更新失败时尝试按原有摘要恢复，首次部署无旧版本可回滚。CI 不上传或覆盖 `compose.yaml` 和 `config.yaml`。
5. 部署成功后，人工验证受影响的接口或部署行为，记录验收结果、提交 SHA 和镜像摘要。

## 正式发布

1. main PR 仍要求 Go、Docker、许可证、来源和负责人检查。Eagle233Fake 发起的 PR 无需其他人批准，其他人的 PR 由 Eagle233Fake 批准最新提交。合入 main 不自动发布。
2. 等待 main 推送的 Go 和 Docker CI、许可证检查通过。在 Actions → Publish verified main image 选择 main，填写新版本（例如 `v1.2.3`）及完整的 main 提交 SHA。不要预先创建标签。仅最新 main 可构建。
3. candidate 构建 main 并推送唯一候选标签。在运行摘要中核对 main SHA、版本和镜像摘要。由验收人在隔离环境按摘要拉取候选镜像并验证受影响接口，记录结果。候选镜像未通过验收时拒绝 production 审批。不要用 dev 镜像代替候选镜像。
4. 审批后重新检查 main、CI 和版本占用情况，按原摘要创建 Docker 版本标签，校验一致后创建同一 main SHA 的 GitHub Release。如 main 已变或任一标签已存在则停止，核对后人工处理，禁止覆盖。集群管理员按 Release 中的摘要手动升级或回滚。发布不会自动修改 Kubernetes。

## 环境

development 仅允许 dev，production 仅允许 main，保留团队审批。开发部署凭据只放在 development 环境。构建流程使用 Docker Hub 访问令牌，无需 Kubernetes 凭据。
