# reversi-fixed-competitions

> **Execution**: Use `/execute-task` to implement this plan. After implementation is complete, use `/review-task` to prepare and create the PR.

Addresses: N/A

親計画は `yoskeoka/reversi-ai-arena` の [0041 Unit 6](https://github.com/yoskeoka/reversi-ai-arena/blob/77ff8a039332e6875a7b95c558ab14808c47abdd/docs/exec-plan/todo/0041-reversi-arena-engine-and-xot-leaderboard-roadmap.md#child-plan-sequence)。実装の所有先は `ai-arena`。Reversi 側はゲームと AI の bundle、ルールセット、開始局面を提供する。

## 目的と完了条件

運営担当者は、同じ Reversi のゲーム版で Standard（`standard`）と XOT Large（`standard-xot-large`）の対戦を別々に投入できる。認証済み Rankings 画面でゲーム版とルールセットを見分けて選択し、それぞれの公式対戦履歴と集計を確認できる。各バッチは一つのルールセットに固定し、試合単位では切り替えない。

既存サービスの対戦作成は単一試合単位なので、初回は運営担当者が CLI でバッチを手動実行する。既存の admission、永続キュー、worker、結果集計を使う。自動起動、一般公開ランキング、シーズン、トーナメント表、専用の順位式は対象外とする。Unit 5 の対戦 AI 改善と Unit 7 の観戦連携は着手条件に含めない。

実装の完了条件は、隔離した Postgres 環境で両方のルールセットの対戦を完走させ、再投入時の重複防止とランキングの分離を確認すること。運営環境での開始は、対応する公開 bundle とその環境の admission がそろってから運営担当者が行う。

## バッチの運用契約

- 運営担当者は認証済み operator 画面で登録と admission を済ませる。運用 CLI の実行には対象環境の既存サービス用 Postgres と artifact storage へのアクセスを使う。
- 準備時に一つの scope、期待する正確なゲーム版、2〜4 件の異なる ready bot、実行回を識別するラベルを指定する。2 人制の Reversi で、指定 scope のルールセットが Standard または XOT Large であること、active release が指定版と一致すること、全 bot がその scope で適格であることを確認する。同じ名称の bot でも両 scope でそれぞれ登録された ID を使う。
- 準備はキューへ書き込まない。ゲーム版・ルールセット・ゲーム bundle digest、および各 bot の ID・名前・admitted revision ID・bundle digest を一度解決して保存用のバッチファイルに出力する。bot ID の順序を固定し、各組み合わせにつき黒白を入れ替えた 2 試合を作る。2〜4 bot で 2〜12 試合となる。担当者は投入前に対戦表を確認し、既存の単一 worker で先のバッチが terminal に達したことを確認してから次を投入する。
- 投入には保存済みファイルと準備時に表示したバッチ ID を指定する。ID は版付きの正規化済み内容から求める。キューの初回 run ID と logical match ID はバッチ ID と対戦表の番号から安定して求める。新しい実行回は別ラベルで準備する。同じファイルの再投入は、たとえ active release や bot revision が変わっていても、固定済み入力で未登録の試合のみを追加する。
- 投入前に全行の形式、試合数、対戦表、scope と保存済み bundle の適合を検証する。途中で書き込みに失敗した場合は、登録済みと未登録の試合 ID を返す。再開時は既存の初回 run の固定情報を照合し、相違があれば停止する。同じバッチの同時投入で一意制約に当たった場合も保存済み run を再読込して照合する。キューの lifecycle と official flag は照合用の固定情報に含めない。失敗済み run の再実行は既存の retry を使う。
- Standard は通常の開始盤面を使う。XOT Large はゲームマスターが既存 corpus から各試合の開始局面を選ぶ。黒白を入れ替えた 2 試合で同一の開始局面は保証しない。
- ランキングは `(game_id, game_version, ruleset_version)` ごとの既存 all-time snapshot とする。同じ scope にある手動対戦や過去バッチ、bot の旧 revision の公式結果も含む。バッチ単位の照合には投入時の logical match ID と公式対戦履歴を使う。順位の比較には既存の placement 集計を使い、検証時の小規模対戦から bot の強さは判定しない。

## 既存コードと対象箇所

以下は `ai-arena` のベース `7d385b191823a3accee22169fd29d7373aeceb53` 時点。

| 箇所 | 現状と実装への引き継ぎ |
| --- | --- |
| `internal/platform/service/request.go:98–199` の `MatchRequestService.Create` | scope からゲームを解決し、`ResolveEligible` で bot revision を固定する単一試合の経路。既存の適格性判定を再利用する。試合ごとにこの入口を呼ぶと active revision の変化を取り込むため、バッチでは準備済みの入力から submission を作る。 |
| `cmd/arena-service/main.go:35–152,312–390` の `runWithFactory` と CLI 初期化 | 既存の運用 CLI とサービス依存の構成を使う。現行の match request 一覧はプロセス内保存なので、バッチの再開は durable queue と投入ファイルを根拠とする。 |
| `internal/platform/service/store_postgres.go:86–127` の `PostgresQueueStore.Enqueue`、`internal/platform/service/types.go:16–43` の `MatchSubmission` | bot の digest は players として保存されるが、ゲームの `GameArtifactID` は Postgres に渡らない。nullable な列と読み書きの mapping を追加し、既存行は従来の lookup を使えるようにする。 |
| `internal/platform/service/worker_local.go:64–96` の `LocalRunnerInvoker.Run`、`internal/platform/registry/registry.go:147–169` | ゲーム digest があれば既存の exact lookup を使う。digest が消えると major 単位の lookup に戻るため、ゲーム版の更新を挟んだ実行と retry でも保存済み digest が使われることを確認する。 |
| `internal/platform/service/ranking.go:33–63` の `RankingScope`、`typespec/namespaces/operator/api.tsp:73–79` の `getRanking` | 集計と operator 向け read API は三つの scope 項目を使用する。既存の HTTP contract を使う。 |
| `operator-ui/src/routes/operator/RankingsPage.tsx:51–72,103–161,209–234` の `loadSnapshot` と scope helpers | クイック選択のラベルにルールセットを含める。選択、履歴、snapshot の scope を一致させ、切り替え前の遅いレスポンスで別 scope の結果を表示しない。未集計の scope でも手入力から確認できる。 |

Reversi の `77ff8a039332e6875a7b95c558ab14808c47abdd` では `games/reversi/src/opening.rs:30–72` の `Ruleset` と `initial_state`、`cmd/reversi-gamemaster/src/xot.rs:4–31` の `opening`、`docs/specs/submittable-artifacts.md` が両ルールセットの参照先となる。確認できた最新公開版 `v1.1.0` は Standard のみ。隔離検証には XOT 対応の固定ソースから作った versioned bundle を使える。実運用では XOT Large 対応版の公開後に、ゲームと AI の ZIP および `SHA256SUMS` を照合して登録する。

## 変更マップと進め方

1. **仕様を先に更新する。** (MODIFY) `docs/specs/platform-service-match-request-scheduling.md` に手動バッチの入力、適格性、固定情報、再開、既存 lifecycle との境界を追記する。(MODIFY) `docs/specs/platform-service-operator-ui.md` と `docs/specs/platform-service-ranking-lifecycle.md` に scope の表示、認証、all-time 集計と履歴の読み方を記す。(MODIFY) `docs/specs/platform-service-persistence.md` にゲーム bundle の固定と既存行の扱いを記す。
2. **バッチ投入と永続化を実装する。** (NEW) `internal/platform/service/reversi_batch.go` に対戦表の生成、準備、保存済み内容を使った投入処理を置く。(MODIFY) `cmd/arena-service/main.go` に準備と投入の subcommand を配線する。(MODIFY) `internal/platform/service/store_postgres.go`、`internal/platform/service/postgres/schema/service_queue_records.sql`、`internal/platform/service/postgres/query.sql` に digest の読み書きを追加する。(NEW) `internal/platform/service/postgres/migrations/` の migration、(MODIFY) `atlas.sum` と該当する `postgres/sqlc/` 生成物を既存手順で更新する。CLI のバッチ検証と Postgres の保存・回復の検証を追加する。
3. **ランキング画面を更新する。** (MODIFY) `operator-ui/src/routes/operator/RankingsPage.tsx` と `operator-ui/tests/operator-ui.spec.js`。仕様確定後は手順 2 と並行可能。
4. **運営手順を記録し、通しで検証する。** (NEW) `docs/development/reversi-fixed-competitions.md` に bundle 確認、scope ごとの roster の選び方、準備、投入、再開、結果照合を記載する。手順 2 と 3 の両方を完了してから行う。
5. **実装 PR を作成する。** 検証後に (DELETE) 本計画を実装ブランチから削除し、証跡を実装 PR に残す。

## 検証

- Go の対象 package `go test ./cmd/arena-service ./internal/platform/service`、Postgres の repo 標準 `make test-postgres`、変更した Go package の lint を実行する。migration は既存行がある DB への適用も確認する。
- 3 bot の 6 試合と 4 bot の上限 12 試合で組と色を照合する。重複 bot、scope 違い、未準備 revision、期待するゲーム版との不一致、不正な投入ファイルを拒否する。途中で失敗した投入、同一ファイルの同時投入、サービス再起動後の再投入で、各対戦に一つの初回 run だけが残ることを確認する。新しいゲーム版と AI revision を先に有効化しても、準備済みバッチの run や retry が固定済み digest を使うことを確認する。
- `operator-ui` で `pnpm run build` と `pnpm run verify:local` を実行する。同一ゲーム版の二つの scope の表示と切り替え、片方に結果がない場合、API 応答が逆順に到着する場合を確認する。未認証の ranking read は拒否される。
- 隔離した Postgres 環境で両 scope に 2 bot ずつ登録し、黒白を交換した 2 試合ずつ、合計 4 試合を通常の worker で完走させる。公開 replay で Standard の初期盤面と XOT Large の 8 手の opening を確認する。バッチ ID、各 match/run ID、ゲーム版・bundle digest、bot revision・digest、キューから完走までの所要時間、公式採用結果を記録する。
- 各 snapshot に対応する 2 件の logical match だけが追加されることと、各 bot の出場 2 件・順位内訳が compact summary と一致することを確認する。既存の `ranking-verify` を両 scope で実行する。対戦の再投入や未採用の rerun で集計が増えないことを確認する。運営環境への投入はこの検証に含めない。
