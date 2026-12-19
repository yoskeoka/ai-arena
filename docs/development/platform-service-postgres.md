# Platform service postgres harness

online service skeleton の durable write model backend は Postgres を使って検証する。
production target は `Neon Postgres` である。
local contributor workflow と CI では Docker ベースの Postgres を使う。

schema/query stack の contract は `docs/specs/platform-service-postgres-stack.md` が正本であり、
この文書は repo-local contributor workflow を定義する。

## Artifact Layout

- desired schema SQL:
  `internal/platform/service/postgres/schema/`
- migration SQL:
  `internal/platform/service/postgres/migrations/`
- query SQL:
  `internal/platform/service/postgres/query.sql`
- generated query code:
  `internal/platform/service/postgres/sqlc/`

desired schema SQL と query SQL が人間の編集対象である。
migration SQL と generated query code は review/apply/generation artifact として扱う。

## Command Surface

```sh
make postgres-up
make postgres-schema-apply
make postgres-migrate-diff NAME=<migration_name>
make postgres-migrate-apply
make postgres-sqlc-generate
make test-postgres
make postgres-down
```

`make postgres-schema-apply` と `make test-postgres` は `AI_ARENA_PG_TEST_DSN` が未指定なら、
次の local default DSN を使ってよい。

```text
postgres://arena:arena@127.0.0.1:55432/arena_service?sslmode=disable
```

`make postgres-migrate-diff` は migration review/deploy lane の入口であり、
desired schema 変更後に versioned migration SQL を生成する。
`NAME` は migration filename suffix に使う short slug を要求する。
生成後は `atlas.sum` も同じ directory で更新し、
review/apply metadata として migration SQL と一緒に commit する。

`make postgres-migrate-apply` は versioned migration replay の入口であり、
release lane では target DB へ commit 済み migration SQL を順番に apply する。
この target は `AI_ARENA_PG_MIGRATION_DSN` で与える。
未指定なら local contributor lane では `AI_ARENA_PG_TEST_DSN` を流用してよいが、
staging/production では runtime pooled DSN を使わず direct/admin DSN を別に渡す。
helper は target DB を次のように判定する。

- Atlas revision history あり:
  strict に `migrate apply` する
- user table なし / revision history なし:
  initial empty DB とみなし、初回だけ `--allow-dirty` で apply する
- user table あり / revision history なし:
  manual schema 済み DB とみなし、そのままでは apply せず baseline を要求する

既存環境で revision table が `public.atlas_schema_revisions` にある場合は、
`POSTGRES_MIGRATION_REVISIONS_SCHEMA=public` を明示してよい。
repo helper も `public` と Atlas 既定 schema の両方を自動検出する。

`make postgres-migrate-baseline VERSION=<migration_version>` は、
すでに手動で schema を揃えた DB に revision history を合わせる one-time baseline 入口である。
staging remediation 後のように migration SQL 相当の変更を先に手で入れた DB では、
release workflow 有効化前にこの target で current version を記録する。

`make postgres-schema-apply` は test/bootstrap lane の入口であり、
空 DB を desired schema へ直接揃える。
service runtime 自体は schema bootstrap を行わない。

## Local Verification

起動:

```sh
docker compose -f tools/dev/postgres-compose.yml up -d postgres
```

停止:

```sh
docker compose -f tools/dev/postgres-compose.yml down -v
```

CI や別 port の local harness では、環境変数または `make` 変数 override で
同じ target 群を再利用してよい。

```sh
AI_ARENA_PG_TEST_DSN=postgres://arena:arena@127.0.0.1:5432/arena_service?sslmode=disable make postgres-schema-apply
make AI_ARENA_PG_TEST_DSN=postgres://arena:arena@127.0.0.1:5432/arena_service?sslmode=disable postgres-schema-apply
AI_ARENA_PG_TEST_DSN=postgres://arena:arena@127.0.0.1:5432/arena_service?sslmode=disable make test-postgres
make AI_ARENA_PG_TEST_DSN=postgres://arena:arena@127.0.0.1:5432/arena_service?sslmode=disable test-postgres
```

### Review/Deploy Lane

1. desired schema SQL を更新する
2. `make postgres-migrate-diff NAME=<migration_name>` で migration SQL を生成する
3. generated migration SQL と `atlas.sum` を review/apply artifact として commit する
4. staging / production 反映前に `make postgres-migrate-apply` で target DB へ apply する

この lane では migration SQL を人間が review する。
desired schema SQL が正本であり、migration SQL はそこから導いた artifact である。
schema change PR では、desired schema SQL と generated migration SQL、
`atlas.sum` を同じ PR に含める。
release target DB がすでに同等 schema を手動適用済みなら、
first workflow run 前に `make postgres-migrate-baseline VERSION=<latest_version>` で baseline を揃える。
workflow 上で自動 baseline が必要な特殊ケースだけ、
`POSTGRES_MIGRATION_BASELINE_VERSION=<latest_version>` を `make postgres-migrate-apply` に渡してよい。
revision table schema が Atlas 既定以外にずれている環境では、
`POSTGRES_MIGRATION_REVISIONS_SCHEMA=<schema>` も同時に渡す。

### Test/Bootstrap Lane

1. `make postgres-up`
2. `make postgres-schema-apply`
3. `make postgres-sqlc-generate` が必要なら実行する
4. `make test-postgres`

空 DB の初期化では migration replay を必須にしない。
test/bootstrap lane は desired schema への直接 apply を優先してよい。

CLI で durable queue backend を使うときは、
`--postgres-dsn` または `ARENA_SERVICE_POSTGRES_DSN` を指定する。
この lane でも DB 側 schema apply は起動前に完了していなければならない。

## Runtime DSN と Migration DSN

- Render runtime env:
  `ARENA_SERVICE_POSTGRES_DSN`
  - `arena-service` が読む pooled connection string
- GitHub Actions migration secrets:
  `NEON_STAGING_MIGRATION_DSN`
  `NEON_PRODUCTION_MIGRATION_DSN`
  - release workflow が `AI_ARENA_PG_MIGRATION_DSN` へ流し込む direct/admin connection string

runtime pooled DSN は service request / worker query をさばくための接続であり、
schema migration lane に再利用してはならない。
Neon の schema change apply は session-dependent operation を含みうるため、
Connect modal の direct connection string を migration/admin 用 secret として分離する。

## Neon Secret 取得手順

1. Neon Console で対象 project (`ai-arena-stg` または `ai-arena-prod`) を開く
2. 対象 branch (`staging` または `production`) の `Connect` を開く
3. runtime 用には pooled connection string を取得し、Render service env の
   `ARENA_SERVICE_POSTGRES_DSN` へ設定する
4. migration 用には direct connection string を取得し、GitHub Actions secrets の
   `NEON_STAGING_MIGRATION_DSN` または `NEON_PRODUCTION_MIGRATION_DSN` へ設定する
5. secret rotation 後は、staging release で `make postgres-migrate-apply` が通ることを
   先に確認してから production へ進める

## CI Harness

GitHub Actions の `go-ci` durable Postgres lane は Docker service container の Postgres を起動する。
その job だけに `AI_ARENA_PG_TEST_DSN` を渡し、
少なくとも `make postgres-schema-apply` と `make test-postgres` を実行する。
file-backed default lane の `make test` job には Postgres DSN を注入しない。

artifact lane は引き続き local filesystem を使う。
この harness が追加しているのは、service write model の durable metadata backend だけである。

deploy-shaped artifact verification を併用するときは、
`docs/development/platform-service-object-storage.md` の `SeaweedFS` harness を組み合わせる。

## Ranking Fact の初期取り込みと確認

ranking fact の migration を適用した環境で、集計を使う scope ごとに初期取り込みを行う。
過去の official run を読むには、サービスと同じ artifact backend を設定する。
相対パスのローカル artifact を読む場合は、保存時の基準ディレクトリを `--base-dir` に指定する。

```sh
arena-service ranking-facts-backfill --game-id janken --game-version v1 --ruleset-version default
arena-service ranking-facts-verify --game-id janken --game-version v1 --ruleset-version default
arena-service ranking-facts-recompute --game-id janken --game-version v1 --ruleset-version default \
  --from 2026-12-01T00:00:00Z --until 2027-01-01T00:00:00Z
```

verify の `matches` が `true` になるまで、返された `mismatched_run_ids` と対象 run の
compact summary を確認する。取り込みが途中で失敗した場合は原因を解消し、同じ scope で再実行できる。
期間指定を省略すると全期間を集計する。集計と補正の契約は
`docs/specs/platform-service-ranking-lifecycle.md` を参照する。
