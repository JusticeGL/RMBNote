# MoneyNote 家庭账本

自部署在家庭 NAS 的多币种家庭记账系统。**Go + Vue3**，单镜像 Docker 部署，数字 **PIN** 弱验证，主币种人民币。

> 设计与路线图见 [docs/设计文档.md](docs/设计文档.md)。

## 进度

全部里程碑（M1–M5）已完成。

- ✅ **M1 骨架**：项目结构、SQLite 数据模型与迁移、PIN 认证（设置 / 登录 / 改 PIN + 失败锁定）、JWT 中间件、`go:embed` 单镜像部署、Docker。
- ✅ **M2 记账核心**：成员 / 账户 / 分类 / 标签 CRUD；记一笔（收入 / 支出 / 转账，事务内更新账户余额缓存）；流水分页与筛选。
- ✅ **M3 多币种与资产**：币种与汇率管理（手动 + 联网）；交易锁定折算金额与汇率；投资持仓增删改 + 估值；净资产计算与每日快照。
- ✅ **M4 报表与 PWA**：仪表盘（净资产、本月收支、收支趋势、分类占比、净值曲线，纯 SVG 图表）；可安装 PWA（manifest + Service Worker 离线外壳）。
- ✅ **M5 进阶**：月度预算（总额 + 分类，进度预警）；周期记账（工资 / 房租 / 订阅，定时自动生成）；CSV 导入导出；汇率自动抓取（frankfurter，离线手动兜底）。

## 主要功能

- **移动端优先**：底部 5 标签导航（概览 / 流水 / 记一笔 / 资产 / 设置），手机一键记账。
- **多币种**：每账户独立币种，交易同时记录原币与折 CNY 金额并锁定汇率，历史报表不随汇率波动。
- **投资持仓**：股票 / 基金 / 黄金 / 加密 / 外汇，按数量 × 现价估值，计入净资产。
- **报表**：收支趋势柱状图、分类占比环形图、净值曲线，全部内嵌 SVG，无第三方图表依赖。
- **自动化**：每日净值快照、周期记账、汇率抓取，由内置轻量调度器在后台执行。

## 技术栈

- 后端：Go + Gin + GORM + SQLite（`modernc.org/sqlite` 纯 Go 驱动，无 cgo）
- 前端：Vue3 + Vite + TypeScript + Pinia + Vue Router
- 部署：多阶段 Docker，前端经 `go:embed` 打入单二进制

## 本地开发

```bash
# 后端（默认 :8080，数据写入 ./data）
go run ./cmd/server

# 前端（:5173，已代理 /api 到 :8080）
cd web && npm install && npm run dev
```

浏览器打开 http://localhost:5173 ，首次进入会要求设置 4–6 位数字 PIN。

## 构建为单二进制

```bash
cd web && npm install && npm run build && cd ..
go build -o moneynote ./cmd/server
./moneynote        # 访问 http://localhost:8080
```

## Docker 部署（NAS）

```bash
docker compose up -d --build
```

访问 `http://<NAS_IP>:8080`，首次进入设置 PIN。

## 配置（环境变量）

| 变量 | 默认 | 说明 |
|---|---|---|
| `PORT` | `8080` | 监听端口 |
| `DATA_DIR` | `./data` | 数据目录（sqlite + 附件） |
| `DB_PATH` | `<DATA_DIR>/moneynote.db` | 数据库文件路径 |
| `JWT_SECRET` | 自动生成并持久化 | 令牌签名密钥，留空首启自动生成 |
| `BASE_CURRENCY` | `CNY` | 主币种 |

## 备份

SQLite 单文件，备份只需复制 `data/` 目录（建议 NAS 上做定时快照）。
