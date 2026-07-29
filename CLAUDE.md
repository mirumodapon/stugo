# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

stugo 是一個系務資訊系統（Go Web Server），功能包含活動管理、活動簽到簽退、表單管理等。

設計 spec：`docs/spec/stugo-design.md`
實作 prompt：`docs/prompts/m1-m6.md`（一個 milestone 一個檔案）
Task checklist：`docs/task-checklist.md`

## Common Commands

```bash
make dev          # go run ./cmd/server（開發模式）
make build        # go build -o bin/server ./cmd/server
make tidy         # go mod tidy
make migrate-up   # 執行所有 pending migrations
make migrate-down # 回滾最後一個 migration

docker compose up -d   # 啟動本地 MySQL 8.0 + Redis 7
docker compose down    # 停止

go test ./...                              # 執行所有測試
go test ./internal/service/... -run TestX  # 執行單一測試
```

## Architecture

三層架構，對應 NestJS 的 Controller → Service → Repository：

```
Handler（internal/transport/http/handler/）
  ↓  解析 request，呼叫 service，序列化 response
Service（internal/service/）
  ↓  業務邏輯，不感知 HTTP
Repository（internal/repository/）
  ↓  SQL CRUD，使用 squirrel builder
MySQL / Redis
```

### 關鍵目錄

- `cmd/server/main.go` — 進入點，組裝所有依賴（Config → Logger → DB → Redis → Server）
- `internal/` — 私有業務邏輯（不可被外部 import）
  - `config/` — viper 設定，env + YAML
  - `domain/` — 純 Go struct，無框架依賴（User、Activity 等 entity）
  - `apierr/` — 統一錯誤格式 `{ code, message, details }`
  - `middleware/` — logger、recovery、cors、session（讀 cookie → Redis）、rbac（RequireRole）
- `pkg/` — 可共用工具
  - `db/` — Connect、WithTx、squirrel QueryBuilder、goose migrations
  - `redis/` — go-redis client init
  - `session/` — Redis session Get/Set/Delete（key 格式：`session:{uuid}`）
- `migrations/` — goose SQL 檔案（`-- +goose Up` / `-- +goose Down`）

### Auth 流程

Google OAuth → callback → upsert DB user → 生成 UUID session → 存 Redis（TTL 24h）→ Set-Cookie（`stugo_session`，HttpOnly，SameSite=Lax）。無 JWT，純 server-side session。

首次登入預設 role：`guest`。Role 定義：`admin`（系辦）、`member`（系學會）、`guest`（一般同學）。

### Middleware Chain

```
Recovery → Logger → CORS → [Session] → [RequireRole]
```

Session middleware 全局掛（只解析，不強制）；RequireRole 只掛在需要的路由群組。

### 路由結構

```
GET  /healthz                    public
GET  /auth/google                public
GET  /auth/google/callback       public
POST /auth/logout                需要 session
GET  /api/v1/me                  需要 session
GET  /api/v1/activities          guest+
GET  /api/v1/activities/:id      guest+
POST /api/v1/activities          member+
PUT  /api/v1/activities/:id      member+
DELETE /api/v1/activities/:id    admin only
```

### DB 操作規範

**所有 DB 操作必須使用 squirrel SQL builder，禁止直接串接 SQL 字串。**

使用 squirrel（非 ORM），MySQL placeholder 為 `?`。透過 `pkg/db.NewQueryBuilder()` 取得 builder instance：

```go
sql, args, err := qb.Select("id", "name").From("users").Where(sq.Eq{"id": id}).ToSql()
row := db.QueryRowContext(ctx, sql, args...)
```

**跨多個 table 的寫入操作必須使用 transaction。** 透過 `pkg/db.WithTx()` 包裹：

```go
err := db.WithTx(ctx, sqlDB, func(tx *sql.Tx) error {
    // 所有 tx 內的操作，任一失敗自動 rollback
    if _, err := tx.ExecContext(ctx, sql, args...); err != nil {
        return err
    }
    return nil
})
```

單一 table 的單次寫入可不用 transaction；只要涉及多步驟寫入就必須包 transaction。

## Config

設定從 `config.yaml` 讀取（gitignored），範本在 `config.yaml.example`。支援 env 變數 override（viper AutomaticEnv）。

## Git

需要 commit 時，提供 commit message 給使用者，**不要自行執行 `git add` 或 `git commit`**。
