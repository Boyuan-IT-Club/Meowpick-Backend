# 后端发布

日常 PR 指向 dev，必须通过检查和独立审核。合并后 Development 构建并推送 dev-完整提交号，审批人核对 SHA 后在 development 批准部署。审批旧任务会部署旧版本，请取消过期任务。开发机通过 Compose override 固定 digest。等待容器启动成功后仍需人工验收接口。

验收通过后，在已登录 gh 的本地仓库执行（替换示例版本和提交）：

```sh
bash scripts/create-release.sh v1.2.0 a1b2c3d
```

脚本从 dev 历史中查找该提交成功部署的记录（最长保留 90 天），创建 release/v1.2.0 和指向 main 的 PR。审核人对照部署记录、镜像摘要和实测结果确认验收。禁止追加提交。若合并结果改变文件树，先在 dev 解决冲突并重新验收。main 使用 squash 合并。若分支已建但 PR 创建失败，请用原分支补建 PR，保留脚本生成的镜像信息。

合并后 Release 只复制镜像清单并校验摘要，生成 GitHub Release。集群管理员按发布说明手动升级，回滚时使用上一个已验证的版本和摘要。GitHub Release 表示可部署，不代表已上线。若发布中断且版本标签已存在，先核对摘要，禁止覆盖版本。

## 维护

development 环境限定 dev，设置 DEV_SSH_HOST_KEY 为服务器公钥（类型和 base64）。SSH_HOST、SSH_USERNAME、SSH_PRIVATE_KEY 由管理员从可信来源迁入环境后撤销旧仓库凭据。采用专用部署密钥。镜像仓库需要 DOCKER_HUB_ACCESS_TOKEN。无需 Kubernetes 凭据。
