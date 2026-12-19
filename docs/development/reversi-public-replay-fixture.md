# Reversi 公開応答の利用と更新

Phase 8 の接続検証には ai-arena の公開済み commit と `fixtures/public/reversi/v1` の組を指定する。
manifest の platform_commit は生成器の版であり、配布ファイルを含む commit は別に指定する。
以下は ai-arena の clone で実行する。REV には提供者と合意した配布 commit の完全な SHA を設定する。

```sh
set -eu
dir=$(mktemp -d)
git archive "${REV:?}" fixtures/public/reversi/v1 | tar -x -C "$dir"
export FIXTURE_DIR="$dir/fixtures/public/reversi/v1"
(cd "$FIXTURE_DIR" && jq -r '.sha256 | to_entries[] | "\(.value)  \(.key)"' manifest.json | sha256sum -c -)
make verify-reversi-viewer
```

検証には Git、jq、Node.js、npm を使う。選択した manifest の viewer_commit から固定版を一時取得する。
詳細・最終状態・replay の本文を匿名 GET 相当の fetcher から渡す。サービスの起動や認証は不要。
公式 viewer が盤面・得点・手番を照合し、未対応版と得点不一致も拒否することを確認する。
公開範囲と JSON の比較方法は docs/specs/platform-public-spectator.md を参照する。

## 新版の作成

1. 配布物と viewer の固定値を確認し、生成器を先に commit する。Go、gh、jq、sha256sum が必要。
   `make capture-reversi-fixture` は v1.1.0 の game と Rust reference AI を公開 SHA256SUMS および固定値で検証し、
   standard を両席同じ AI、seed 指定なし（空文字列）で実行する。最終行の一時ディレクトリに公開用の四ファイルがある。
   再実行は別 run となり、完了時刻も変わる。既存版を上書きしない。
2. `FIXTURE_DIR=採取先 make verify-reversi-viewer` を実行する。新しい版のディレクトリに四ファイルだけを追加し、
   manifest の SHA-256、固定値、現行版の参照先をテストと仕様で更新する。
3. `go test ./internal/platform/service -run TestReversiPublicFixture -count=1` で公開状態の発行、終局保存、
   HTTP 本文と破損時の挙動を確認する。通常 CI は配布物や viewer を取得しない。
   取得失敗や不一致のまま公開せず、変更理由・両版・検証結果を PR に残す。

## 保存と HTTP の検証範囲

採取時にゲームが返したバイト列を保存後の公開 replay と照合し、詳細の長さと digest も確認する。
通常テストでは配布した replay 応答から取り出した JSON を保存するため、元のゲーム出力とは整形が異なり得る。
そのため長さと digest はテストで保存した入力に対して検証し、詳細の期待値にもこの二項目だけを反映する。
HTTP は未知の項目を含めて JSON の内容を比較する。配布した三つの応答ファイル自体は manifest のハッシュで固定する。
