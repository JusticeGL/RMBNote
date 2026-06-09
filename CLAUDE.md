# MoneyNote — 项目说明（Claude Code 自动加载）

家庭 NAS 自部署的**多币种家庭记账系统**。Go + Vue3，Docker 单镜像，数字 PIN 弱验证，主币种人民币(CNY)。

## 当前状态

**M1 骨架已完成并验证。** 下一步是 **M2 记账核心**。
完整背景、进度、下一步任务清单见 [docs/开发进度与交接.md](docs/开发进度与交接.md)；设计与数据模型见 [docs/设计文档.md](docs/设计文档.md)。

## 技术栈

- 后端：Go 1.25 + Gin + GORM + SQLite（`github.com/glebarez/sqlite`，底层 `modernc.org/sqlite` 纯 Go 驱动，**无 cgo**）+ golang-jwt/v5 + bcrypt
- 前端：Vue3 + Vite + TypeScript + Pinia + Vue Router；通过 `go:embed` 打进单二进制
- Go module 路径：`moneynote`

## 运行 / 构建 / 验证

```bash
# 后端 dev（:8080，数据写入 ./data）
go run ./cmd/server
# 前端 dev（:5173，已代理 /api → :8080）
cd web && npm install && npm run dev

# 构建单二进制（前端先 build，再 go build 内嵌）
cd web && npm install && npm run build && cd ..
go build -o moneynote ./cmd/server

# Docker（NAS）
docker compose up -d --build

# 健康检查
curl localhost:8080/api/health
```

## 关键约定（务必遵守）

- **金额一律整数「分」(`int64`)，禁止浮点**；汇率、持仓数量按 `internal/model/scale.go` 的 `MoneyScale/RateScale/QuantityScale` 定点存储。
- 交易必须**同时写** `Amount`(原币) 与 `AmountBase`(折 CNY)，并锁定 `RateUsed`——历史报表不随汇率波动。
- 写交易时在**同一数据库事务内**更新 `Account.Balance` 缓存（支出 −、收入 +、转账 from− / to+）。
- 统一响应包络 `{ success, data, error }`（见 `internal/handler/response.go`）。
- 编码风格：不可变优先、小文件(<400 行)、显式错误处理、按领域分包。
- 业务逻辑写在 `internal/service`，HTTP 仅在 `internal/handler`；新受保护路由挂到 `internal/server/server.go` 的 `protected` 组。

## 下一步 M2（概要）

成员 / 账户 / 分类 / 标签 CRUD → 记一笔（收入/支出/转账，事务内更新余额）→ 交易列表（分页+筛选）。
前端引入 UI 库（设计选 Naive UI；移动录入可选 Vant），做账户页 / 记账页 / 流水页。
详细可执行任务清单见交接文档。
