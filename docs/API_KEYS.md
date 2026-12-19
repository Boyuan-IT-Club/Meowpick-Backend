# 提案审核 API Key

仅供现有管理员使用。微信登录方式保持不变。每个程序单独签发一把密钥，绑定 userId，修改昵称不影响授权。

## 部署

在所有后端实例通过 Secret 注入相同的 MEOWPICK_API_JWT_SECRET。用 `openssl rand -hex 32` 独立生成，禁止复用微信 JWT 密钥。未设置时换取令牌返回 404。设置后启动会在 apikeys 集合建立 keyHash 唯一索引和 userId、createdAt 复合索引。无效配置或索引初始化失败会阻止启用实例启动。更换签名密钥后需重新换取 JWT。

## 管理员 CLI

在受信任的运维环境中设置 MEOWPICK_MONGO_URI 和 MEOWPICK_MONGO_DB。CLI 直接访问 MongoDB，需读取 user、读写 apikeys 和创建索引的权限。不要把数据库凭据提供给调用方。

```sh
go build -o meowpick ./cmd/meowpick
./meowpick apikey create --username "$USERNAME" --user-id "$USER_ID" \
  --name AutoReview --scopes proposal:read,proposal:review --ttl 720h
./meowpick apikey list
./meowpick apikey update "$KEY_ID" --scopes proposal:read
./meowpick apikey revoke "$KEY_ID"
```

用户名精确匹配。建议同时指定用户 ID 防止同名误发。省略 ttl 时长期有效。create 仅输出一次明文 apiKey，请私下安全交付，勿保存在日志中。数据库保存 SHA-256 摘要。list 中的 id 是密钥 ID，lastUsedAt 记录最近一次换取 JWT 的时间。update 覆盖全部范围，revoke 永久吊销。

## 客户端

通过 HTTPS 向 `POST /api/auth/token` 提交 JSON，不带 Authorization。

```json
{"apiKey":"<个人密钥>"}
```

```json
{"code":0,"data":{"userId":"<用户 ID>","accessToken":"<JWT>","expiresIn":1800}}
```

随后使用 `Authorization: Bearer <JWT>`。JWT 最长有效 30 分钟，到期后重新换取。每个实例每分钟最多接受 30 次换取请求，建议复用 JWT。401 表示凭证无效、过期或账号失去资格，403 表示权限不足，429 请稍后重试，503 表示存储暂不可用。业务接口还需检查响应体 code，不能仅依据 HTTP 200 判定成功。

| 权限 | 允许的操作 |
| --- | --- |
| proposal:read | GET /api/proposal 下的 list、pending、suggest、field-suggestions 和 /:proposalId，以及 /api/changelog/proposal 下的 grouped、timeline |
| proposal:review | POST /api/proposal/:proposalId 下的 update、approve、reject、revoke |
| proposal:delete | POST /api/proposal/:proposalId/delete |

其他接口默认禁止。每次授权检查当前管理员身份、密钥状态和范围，同时保留业务校验。降权、吊销和取消管理员身份对下一次请求生效，新增权限需重新换取 JWT。服务日志记录用户 ID、密钥 ID、路由、提案 ID 和 HTTP 状态。
