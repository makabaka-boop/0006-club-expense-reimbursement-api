# 社团活动经费报销审批后端服务

面向高校社团成员、指导老师与财务审核员的社团活动经费报销纯后端 API 服务，覆盖报销单起草、预算校验、审批、打款登记与归档的完整闭环，全程状态变更可审计。

## 能力概览

- 六类实体落库 MySQL：`Club`、`Member`、`Reimbursement`、`ExpenseItem`、`ApprovalRecord`、`StatusHistory`
- 状态机：`draft → submitted → approved/rejected → paid → archived`，非法流转返回 409
- 乐观锁（`version` 字段）配合带条件的预算原子扣减，防并发越界
- 统一响应体与错误语义（HTTP 状态码 + 业务码）
- 固定监听 `8080`，提供 `GET /healthz`

## 快速开始（Docker Compose）

```bash
docker compose up --build
```

服务启动后监听 `8080`，`GET /healthz` 返回 `{"status":"ok"}`。

## 本地运行

```bash
export DB_DSN='root:root@tcp(127.0.0.1:3306)/club_reimbursement?parseTime=true&charset=utf8mb4&loc=Local'
export DB_AUTO_MIGRATE=true
go run ./cmd/server
```

首次启动自动建表，并写入一组种子数据：社团 `1`（预算 1000000 分）、成员 `1`（member）、`2`（advisor）、`3`（finance）。

## API

统一前缀 `/api/v1`，成功体 `{code:0,message:"ok",data:...}`，错误体 `{code:业务码,message:...,data:null}`。

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/api/v1/reimbursements` | 创建草稿报销单 |
| POST | `/api/v1/reimbursements/{id}/submit` | 提交审批 |
| GET  | `/api/v1/reimbursements` | 列表检索 |
| GET  | `/api/v1/reimbursements/{id}` | 详情（含明细/审批/历史） |
| POST | `/api/v1/reimbursements/{id}/approve` | 审核通过 |
| POST | `/api/v1/reimbursements/{id}/reject` | 审核驳回 |
| POST | `/api/v1/reimbursements/{id}/pay` | 打款登记 |
| POST | `/api/v1/reimbursements/{id}/archive` | 归档 |
| POST | `/api/v1/reimbursements/{id}/redraft` | 驳回后修改重新提交 |
| GET  | `/api/v1/reimbursements/{id}/history` | 变更历史 |
| GET  | `/healthz` | 健康检查 |

金额单位为「分」（int64），日期格式 `YYYY-MM-DD`。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SERVER_ADDR` | `:8080` | 监听地址 |
| `DB_DSN` | `root:root@tcp(127.0.0.1:3306)/club_reimbursement?...` | MySQL 连接串 |
| `DB_AUTO_MIGRATE` | `true` | 启动时是否自动迁移与种子 |

## 目录结构

```
cmd/server           启动与装配
internal/config      配置加载
internal/model       实体与状态常量
internal/errcode     错误码与领域错误
internal/validator   入参校验
internal/repository  数据访问与 SQL（乐观锁、事务）
internal/service     业务规则、状态机与事务编排
internal/httpapi     路由、handler、middleware
internal/migration   建表与种子
scripts/smoke_test.sh  冒烟脚本
```

分层单向依赖：`httpapi → service → repository/model`，`repository` 不感知状态机，`handler` 不写业务逻辑。

## 测试与校验

```bash
go test -count=1 ./...
go vet ./...
./scripts/smoke_test.sh
```

冒烟脚本会真实编译并启动服务，走通 `健康检查 → 创建 → 提交 → 通过 → 打款 → 归档` 全链路，并用 `trap` 清理进程。
