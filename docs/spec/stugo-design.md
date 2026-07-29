# stugo — Go Web Server 架構設計 Spec

> 版本：1.0 | 日期：2026-07-29 | 模組：`stugo` | Go 版本：1.26.4

---

## 背景與目標

stugo 是一個系務資訊系統，功能涵蓋活動管理、活動簽到簽退、表單管理與下載等。

核心目標：建立生產就緒的 Go Web Server，最終部署上線

採用漸進式 milestone 方式推進，每個 milestone 都是可獨立 commit、可運行的狀態。

---

## 技術選型

| 功能 | 套件 | 對應 NestJS 概念 |
|------|------|-----------------|
| HTTP | `gin-gonic/gin` | Express / Fastify |
| Config | `spf13/viper` | `ConfigModule` |
| Logger | `uber-go/zap` | `LoggerService` |
| SQL Builder | `Masterminds/squirrel` | QueryBuilder |
| Migration | `pressly/goose/v3` | TypeORM migrations |
| MySQL driver | `go-sql-driver/mysql` | TypeORM MySQL driver |
| Redis | `redis/go-redis/v9` | `ioredis` |
| OAuth | `golang.org/x/oauth2` | Passport Google Strategy |
| Google API | `google.golang.org/api/oauth2/v2` | — |
| Validation | `go-playground/validator/v10` | `class-validator` |
| UUID | `google/uuid` | `uuid` |
| Test | `stretchr/testify` | `jest` |

---

## 架構分層

```
請求流程（HTTP）

  Client
    │
    ▼
  [Gin Router]        internal/transport/http/router.go
    │
    ▼
  [Middleware]        logger → recovery → cors → session（需要時）→ rbac（需要時）
    │
    ▼
  [Handler]           internal/transport/http/handler/
    │  解析 request，呼叫 Service，序列化 response
    ▼
  [Service]           internal/service/
    │  業務邏輯，不感知 HTTP
    ▼
  [Repository]        internal/repository/
    │  DB CRUD（squirrel builder）
    ▼
  [MySQL / Redis]
```

---

## 目錄結構

```
stugo/
├── cmd/server/main.go              ← 程式進入點，組裝所有依賴，graceful shutdown
├── internal/
│   ├── config/config.go            ← Config struct（viper，env + YAML）
│   ├── domain/                     ← 純 Go struct，無框架依賴
│   │   ├── user.go                 ← User entity + Role enum
│   │   └── activity.go             ← Activity entity
│   ├── service/                    ← 業務邏輯，不感知 HTTP
│   │   ├── auth_service.go         ← OAuth flow + session 建立/銷毀
│   │   ├── user_service.go
│   │   └── activity_service.go
│   ├── repository/                 ← 資料存取，squirrel builder
│   │   ├── user_repo.go
│   │   └── activity_repo.go
│   ├── transport/http/
│   │   ├── server.go               ← gin.Engine 設定、Start/Shutdown
│   │   ├── router.go               ← 路由註冊，prefix /api/v1/
│   │   └── handler/
│   │       ├── health.go           ← GET /healthz
│   │       ├── auth.go             ← OAuth endpoints
│   │       └── activity.go         ← CRUD /api/v1/activities
│   ├── middleware/
│   │   ├── logger.go               ← 請求 logging（zap）
│   │   ├── recovery.go             ← panic recovery
│   │   ├── cors.go                 ← CORS（獨立前端）
│   │   ├── session.go              ← 讀 cookie → 查 Redis → user 注入 context
│   │   └── rbac.go                 ← RequireRole(...Role) middleware factory
│   └── apierr/apierr.go            ← 統一錯誤格式
├── pkg/
│   ├── logger/logger.go
│   ├── db/
│   │   ├── db.go                   ← Connect() + 連線池設定
│   │   ├── tx.go                   ← WithTx() transaction helper
│   │   ├── squirrel.go             ← NewQueryBuilder()
│   │   └── migrate.go              ← RunMigrations()
│   ├── redis/redis.go
│   └── session/session.go          ← Get / Set / Delete
├── migrations/
│   └── 00001_init.sql
├── docker-compose.yml              ← MySQL 8.0 + Redis 7
├── Makefile
├── config.yaml                     ← gitignored
├── config.yaml.example
├── .gitignore
├── go.mod
└── go.sum
```

---

## Auth 設計

### Google OAuth Flow

```
1. GET /auth/google
   → redirect 到 Google OAuth consent screen

2. GET /auth/google/callback?code=xxx
   → 用 code 換取 access token
   → 呼叫 Google API 取得 user info（email、name、google_id）
   → Upsert DB users 表（首次登入 role = "guest"）
   → 生成 UUID 作為 session ID
   → 將 { user_id, role, email } 存入 Redis（key: session:{uuid}，TTL: 24h）
   → Set-Cookie: stugo_session={uuid}; HttpOnly; SameSite=Lax

3. POST /auth/logout
   → 從 cookie 讀取 session ID
   → 刪除 Redis session
   → 清除 cookie
```

### Session Cookie 規格

| 屬性 | 值 |
|------|----|
| Name | `stugo_session` |
| HttpOnly | true |
| SameSite | Lax |
| Secure | false（dev）/ true（prod）|
| TTL | 24 小時 |

### Role 設計

```go
type Role string

const (
    RoleAdmin  Role = "admin"   // 系辦
    RoleMember Role = "member"  // 系學會成員
    RoleGuest  Role = "guest"   // 一般同學（首次登入預設值）
)
```

Role 升級由管理員透過後台 API 手動操作（M5 之後實作）。

---

## 統一錯誤格式

所有 API 錯誤回應使用相同結構：

```json
{
  "code": "VALIDATION_ERROR",
  "message": "Invalid request body",
  "details": ["name is required", "end_time must be after start_time"]
}
```

預定義錯誤碼：

| Code | HTTP Status |
|------|-------------|
| `UNAUTHORIZED` | 401 |
| `FORBIDDEN` | 403 |
| `NOT_FOUND` | 404 |
| `VALIDATION_ERROR` | 422 |
| `INTERNAL_ERROR` | 500 |

---

## API 端點規劃

所有業務端點使用 `/api/v1/` prefix。

| Method | Path | 權限 | 說明 |
|--------|------|------|------|
| GET | `/healthz` | public | 健康檢查 |
| GET | `/auth/google` | public | OAuth 登入 |
| GET | `/auth/google/callback` | public | OAuth callback |
| POST | `/auth/logout` | session | 登出 |
| GET | `/api/v1/me` | guest+ | 取得當前 user |
| GET | `/api/v1/activities` | guest+ | 活動列表（分頁）|
| GET | `/api/v1/activities/:id` | guest+ | 活動詳情 |
| POST | `/api/v1/activities` | member+ | 建立活動 |
| PUT | `/api/v1/activities/:id` | member+ | 更新活動 |
| DELETE | `/api/v1/activities/:id` | admin | 刪除活動 |

---

## DB 操作規範

**所有 DB 操作必須使用 squirrel SQL builder，禁止直接串接 SQL 字串。**

```go
sql, args, err := qb.Select("id", "name").From("users").Where(sq.Eq{"id": id}).ToSql()
row := db.QueryRowContext(ctx, sql, args...)
```

**跨多個 table 的寫入操作必須使用 transaction。** 透過 `pkg/db.WithTx()` 包裹：

```go
err := db.WithTx(ctx, sqlDB, func(tx *sql.Tx) error {
    // 任一步驟失敗自動 rollback
    return nil
})
```

單一 table 的單次寫入可不用 transaction；只要涉及多步驟寫入就必須包 transaction。

---

## 測試策略

- **Unit test**：service 層定義 repository interface，用 `testify/mock` mock，檔案與 source 同層（`_test.go`）
- **Integration test**：repository 層直接打 Docker Compose 起的測試 DB（`stugo_test`），每個 test 用 transaction + rollback 隔離

---

## Milestone 計畫

| # | 內容 | 學習重點 |
|---|------|---------|
| M1 | Gin server + `/healthz` + Docker Compose + Makefile | Go 程式進入點、Gin 基礎 |
| M2 | Config + Logger + CORS + 統一錯誤格式 | middleware chain、依賴注入 |
| M3 | MySQL + Redis + Migration | DB 連線池、schema 管理 |
| M4 | Google OAuth + Session + User entity | OAuth flow、cookie、repository 模式 |
| M5 | RBAC：session middleware + role 路由保護 | middleware chain、context value |
| M6 | Activity CRUD（含 validation + RBAC）| 完整三層架構、SQL builder |
