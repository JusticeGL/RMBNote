# MoneyNote — 项目说明（Claude Code 自动加载）

家庭 NAS 自部署的**多币种家庭记账系统**。Go + Vue3，Docker 单镜像，数字 PIN 弱验证，主币种人民币(CNY)。

## 当前状态

**M1–M5 全部完成并验证（后端单测 + 前端类型检查 + 浏览器端到端走查通过）。** 这是一个功能完整、可部署的家庭记账系统。
完整背景与进度见 [docs/开发进度与交接.md](docs/开发进度与交接.md)；设计与数据模型见 [docs/设计文档.md](docs/设计文档.md)。

已实现：账户/成员/分类/标签/交易（收支转账，事务内更新余额）、多币种与汇率、投资持仓估值、净资产与每日快照、报表（趋势/分类/净值）、预算、周期记账、CSV 导入导出、汇率自动抓取、可安装 PWA。

**按成员 PIN 登录**：`member_credential` 表把 PIN(bcrypt) 映射到成员，种子内置 4862→哈基米、1793→米基哈。登录返回成员信息，JWT 带 `mid` 声明（`service.Claims`），中间件写入 `c.Get("memberId")`；记账时若未指定 `memberId` 则自动归属登录成员；`/api/auth/me` 回传当前成员；前端记账页预选、流水页可按成员筛选。家庭/主 PIN（Setting `pin_hash`）仍可用且不归属成员。

## 技术栈

- 后端：Go 1.25 + Gin + GORM + SQLite（`github.com/glebarez/sqlite`，底层 `modernc.org/sqlite` 纯 Go 驱动，**无 cgo**）+ golang-jwt/v5 + bcrypt
- 前端：Vue3 + Vite + TypeScript + Pinia + Vue Router；通过 `go:embed` 打进单二进制
- 图表：手写内嵌 SVG 组件（`web/src/components/{Bar,Donut,Line}Chart.vue`），**不引第三方图表库**
- 定时任务：`internal/cron` 自实现轻量调度器（goroutine + 每日定时），**不引 robfig/cron**
- 价格抓取：`internal/price` 定义 `RateProvider` 接口，默认 `frankfurter` FX，离线手动兜底
- Go module 路径：`moneynote`（注意仓库目录名为 RMBNote）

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

## 代码地图（按领域分包）

- `internal/service/`：业务逻辑。`money.go`(汇率换算/定点取整)、`transaction.go`(核心：事务内增删改余额)、`account.go`/`member.go`/`category.go`/`tag.go`/`currency.go`/`holding.go`/`networth.go`/`report.go`/`budget.go`/`recurring.go`/`port.go`(CSV)。
- `internal/handler/`：薄 HTTP 层，每领域一文件，统一响应包络。
- `internal/server/routes.go`：所有受保护路由集中挂载（加新接口改这里）。
- `internal/cron/`、`internal/price/`：后台调度与价格源。
- `web/src/`：`api/resources.ts`(类型化接口)、`stores/data.ts`(引用数据缓存 + id→名映射)、`utils/money.ts`(元↔分/定点)、`components/`(表单与图表)、`views/`(页面，含 `manage/` 子页)。

## 测试 / 校验命令

```bash
go test ./...                       # 后端单测（service 层覆盖换算/余额/净值/预算/周期）
go vet ./... && gofmt -l internal cmd
cd web && npx vue-tsc --noEmit      # 前端类型检查
```
