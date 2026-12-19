# Reversi 公開リプレイと最終状態の互換性検証

> **Execution**: Use `/execute-task` to implement this plan. After implementation is complete, use `/review-task` to prepare and create the PR.

Addresses: docs/issues/0122-phase8-reversi-public-replay-fixture-contract.md

## 目的と完了条件

提供者が ai-arena の特定の Git commit から公開応答を取得し、認証や稼働中のサービスなしで公式 viewer の復号処理に渡せるようにする。
同じ完了試合の replay と最終 state を一組として公開し、viewer が必要とする detail を添える。
通常 CI は外部リポジトリに依存せず匿名 HTTP と保存済みの公開データの一致を検証する。
初回作成と更新時には固定版 viewer で終局まで再生し、最終状態との一致を確認した記録を PR に残す。

対象は standard の正常完了一試合。アクセス制御、ホスティング、ブラウザ統合、XOT、失敗試合の網羅は含めない。
0128 の接続作業に参照先を渡す。TypeSpec、提供者リポジトリ、公開 API の挙動は変更しない。

## 参照

ai-arena f4b8fa8 を基準とする。

- docs/project-plan.md:115–136 と docs/exec-plan/todo/0128-phase8-public-state-and-reversi-visualizer-platform-connection.md:13–34 が Phase 8 の接続条件を示す。
- docs/specs/platform-public-spectator.md:5–32,67–末尾 と typespec/namespaces/public/api.tsp:48–97 で公開範囲、PublicMatchDetail、getLatestState、getReplay を確認する。
- internal/platform/service/artifact_submission_e2e_test.go:60–183 の runArtifactSubmissionProof が登録から WASI 実行までの例。worker_local.go:42–46 の WithPublicStateStore で同じ実行の公開状態を保存する。
- internal/platform/service/public_http_test.go:148–200,352–末尾 の TestPublicAPIStateIsAnonymousVersionedAndExportedOnly と TestLocalTerminalPersisterStoresBoundedGameProducedPublicReplay が匿名取得と保存の例。同ディレクトリの public_state.go:331–347,412–434 の Replay、replayMetadata、replayDigest が整合性を判定する。
- docs/development/reversi-release-artifact-verification.md:3–14 は配布物検証の前例。既存の Phase 7 検証は維持する。
- yoskeoka/reversi-ai-arena v1.1.0 (3e08a907) の games/reversi/src/gamemaster.rs:335–351 の current_public_replay が生成元。viewer は 654b81ef39f3d540c2eb955a72cb241526ab66dc の visualizer/src/api/public-api.ts:50–56 の loadReplay と visualizer/src/replay/model.ts:24–92 の decodeReplay、buildReplay を使う。

## 変更箇所

- (MODIFY) docs/specs/platform-public-spectator.md に下記の公開・互換性契約を先に追記する。
- (NEW) fixtures/public/reversi/v1/ に replay.json、state.json、detail.json、manifest.json を置く。
- (NEW) docs/development/reversi-public-replay-fixture.md に取得、再生成、検証、更新手順を書く。
- (NEW) internal/platform/service/reversi_fixture_test.go に通常テスト、同ディレクトリの reversi_capture_test.go に明示実行専用の採取テストを置く。
- (NEW) tools/dev/reversi-fixture.sh と tools/dev/reversi-viewer.test.ts で配布物の検証、採取、viewer 検証を行う。
- (MODIFY) Makefile に下記の採取・検証ターゲットを追加する。
- (DELETE) 検証と実装 PR の準備後、この計画と上記 Addresses の課題を削除する。

## 公開契約

ai-arena が公開応答一式と由来を管理し、提供者がゲーム固有の意味と復号を管理する。
利用者は同一 commit・同一ディレクトリの全ファイルを取得し、manifest の各応答ファイルの SHA-256 を照合する。
組の識別子は commit と fixture 版。HTTP 版、ゲーム版、replay 形式版は独立させる。
既存の組を上書きせず変更時は v2 以降を追加する。過去版は参照可能に保ち、現行 API の検証対象を明示する。
採取した公開応答だけを配布し、非公開の成果物、保存先、認証情報、実環境の参加者情報を含めない。
試合詳細と最終状態の試合・選択 run が一致し、その間に選択が変わらない場合のみ一組とする。
replay 自体には run 識別子がないため、単一の隔離した試合で採取する。HTTP の項目定義は TypeSpec を参照する。

## 作業順序と検証

1. 仕様を更新し、配布物を固定する。v1.1.0 の game と Rust reference AI の ZIP を公開 SHA256SUMS と照合し、両 digest を固定する。
   manifest には配布元、版、digest、両席の順序、seed、ruleset、実行した platform と viewer の commit、採取コマンド、試合と run の識別子、各応答のハッシュを記録する。生成器の commit は採取前に確定させる。
2. `make capture-reversi-fixture` で一時領域に採取する。通常テストからは起動しない。
   filesystem store で両席に固定 AI を登録し、公開状態の保存を有効にした worker で完走する。
   game master が返した公開 replay の生バイトと最後の exported snapshot を公開処理の入力側で捕捉し、保存後に実際の匿名 GET で detail → state → replay → detail を取得する。
   前後の detail と run が一致し、入力と応答の payload バイト、最終 turn と公開状態が一致することを確認して応答本文をそのまま保存する。
   record.json、history.json、private snapshot は読まない。時刻や ID が変わる再実行は別の採取として扱い、既存版を自動更新しない。
3. 以下の二つは採取後に並行可能。どちらも成功してから公開する。
   - `go test ./internal/platform/service -run TestReversiPublicFixture -count=1` を通常の Go テストに含める。固定した試合情報で queue を用意し、公開状態の publish と terminal persister に組の公開データを入力する。実際の HTTP handler に認証なしで三つの GET を送り、200、CORS、completed、available、polling 終了、参加者順、選択 run、状態版と turn、公開状態、応答全体の JSON 一致を確認する。版番号は公開回数を再現する。
     payload は再シリアライズせず JSON の生バイトを抽出し、固定値との完全一致、長さ、SHA-256 を detail と照合する。形式と版は replay と detail で一致させる。保存後の一バイト破損・欠落で detail と replay が unavailable になること、別 run の混入、ファイル差し替え、余分な非公開項目で検証が失敗することを確認する。
   - `make verify-reversi-viewer` で固定 commit を一時取得し、visualizer で npm ci 後に Vitest から実物の loadReplay を呼ぶ。注入した fetcher は対象試合の三つの URL にだけ対応する保存済み応答を返す。standard と試合 ID を指定し、終局までの再構築と盤面・得点・手番の照合成功を確認する。拒否例は未対応版と最終状態の不一致を使い、ゲーム固有の加工や判定には提供者のテスト資材・復号処理を使う。platform に盤面解釈を追加しない。
4. `go test ./internal/platform/service -count=1`、変更した Go と shell の lint、差分検査を実行する。
   配布物や viewer を取得できない場合も初回・更新の検証を成功扱いにしない。再生成の理由と検証した版、コマンド、結果を PR に記載する。
   golden 追加・更新の理由は実際の公開 transport と提供者の復号互換性を固定するためであり、既存の差異を隠す再採取は行わない。
