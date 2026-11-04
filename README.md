# TaskHub

TaskHub 的 Go 后端，使用 Gin 和 MySQL。在 GoLand 中打开项目根目录，并选择 Go 1.26 SDK。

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
