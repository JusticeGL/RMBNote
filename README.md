# MoneyNote 家庭账本

自部署在家庭 NAS 的多币种家庭记账系统。**Go + Vue3**，单镜像 Docker 部署，数字 **PIN** 弱验证，主币种人民币。

> 设计与路线图见 [docs/设计文档.md](docs/设计文档.md)。

## 进度

- ✅ **M1 骨架**：项目结构、SQLite 数据模型与迁移、PIN 认证（设置 / 登录 / 改 PIN + 失败锁定）、JWT 中间件、前端登录与仪表盘骨架、`go:embed` 单镜像部署、Docker。
- ⏭️ M2 记账核心 → M3 多币种与资产 → M4 报表与 PWA → M5 进阶（预算 / 周期 / 导入 / 价格抓取）。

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
