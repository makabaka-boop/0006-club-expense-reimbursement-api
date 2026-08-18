# 社团活动经费报销审批后端服务（评测打包说明）

面向高校社团成员、指导老师与财务审核员的社团活动经费报销纯后端 API 服务，覆盖报销单起草、预算校验、审批、打款登记与归档的完整闭环，全程状态变更可审计。

## 功能概览

- 六类实体落库 MySQL：`Club`、`Member`、`Reimbursement`、`ExpenseItem`、`ApprovalRecord`、`StatusHistory`
- 状态机：`draft → submitted → approved/rejected → paid → archived`，非法流转返回 409
- 乐观锁（`version` 字段）+ 带条件的预算原子扣减，防并发越界
- 统一响应体与错误语义（HTTP 状态码 + 业务码）
- 固定监听 `8080`，提供 `GET /healthz`

## 标准命令

```bash
go build ./...      # 编译（容器内已预先生成编译缓存，离线可跑）
go run ./cmd/server # 启动服务（需先准备好 MySQL，默认 DSN 见下方环境变量）
go test ./...       # 测试
go vet ./...        # 静态检查
```

## 构建镜像（多架构）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task            # 默认 linux/amd64
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
```

## 启动容器

```bash
docker run -it my-go-task:latest
```

容器基于官方 `golang:1.22` 单阶段镜像（保留完整 Go 工具链），启动后进入 `bash`，可直接在 `/app` 下修改源码、编译、跑测试；依赖已在构建时通过 `go mod download` 预下载，离线可用。

## 运行所需环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SERVER_ADDR` | `:8080` | 监听地址 |
| `DB_DSN` | `root:root@tcp(127.0.0.1:3306)/club_reimbursement?parseTime=true&charset=utf8mb4&loc=Local` | MySQL 连接串 |
| `DB_AUTO_MIGRATE` | `true` | 启动时是否自动迁移与种子 |

完整 API 清单见项目根目录 `README.md`。
