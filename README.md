# TaskHub · Webhook 投递与故障回放平台

TaskHub 以商城向仓库同步已付款订单为例，演示 Webhook 异步投递、失败重试和手动重放。设计中的核心场景是仓库已生成待发货单但响应超时。TaskHub 使用相同事件 ID 重试，仓库按事件 ID 去重。

目前已完成 Gin 服务和 MySQL 连接检查。投递、重试与回放功能按 [项目设计](DESIGN.md) 分阶段开发。

在 GoLand 中打开项目根目录，并选择 Go 1.26 SDK。

## 本地运行

在 PowerShell 中执行：

```powershell
go mod download
go run .
```

默认监听 `127.0.0.1:8080`。可通过 `TASKHUB_ADDR` 设置监听地址。

## 接入 MySQL

启动本机 MySQL，并在已授权的 MySQL 会话中创建开发库：

```sql
CREATE DATABASE IF NOT EXISTS taskhub CHARACTER SET utf8mb4;
```

在 PowerShell 中设置连接串。把示例中的用户名和密码换成拥有 `taskhub` 库权限的账号。也可在 GoLand 的 Run/Debug Configuration 中设置同名环境变量。

```powershell
$env:TASKHUB_MYSQL_DSN = 'taskhub:YOUR_PASSWORD@tcp(127.0.0.1:3306)/taskhub?parseTime=true'
go run .
```

- `GET /healthz` 检查 HTTP 服务。
- `GET /readyz` 检查 MySQL 连接。连接串未配置或 MySQL 不可用时返回 HTTP 503。
