# Reversi 固定対戦バッチの運用

## リリースと roster の準備

対象環境の service と worker に実装を反映し、Postgres migration を適用する。運用 CLI は同じ環境の Postgres と artifact storage に接続する。接続には既存の service runtime 設定を使う。ローカルファイルを使う環境では、worker と同じ基準ディレクトリで CLI を実行する。

`yoskeoka/reversi-ai-arena` の公開版からゲームと AI の ZIP および `SHA256SUMS` を取得する。配布内容に両ルールセットが含まれる版を選ぶ。

```sh
gh release download "$RELEASE_TAG" -R yoskeoka/reversi-ai-arena -p '*.arena.zip' -p SHA256SUMS
sha256sum -c SHA256SUMS
unzip -p "reversi-game-$RELEASE_TAG.arena.zip" manifest.json | jq '{game_version, rulesets}'
```

認証済み operator 画面の Games で同じゲーム bundle を admission し、`standard` と `standard-xot-large` をそれぞれ有効化する。各 scope の AI bundle を admission し、対戦可能な bot ID を 2〜4 件控える。同名の bot でも scope ごとの ID を使う。ゲーム版には manifest に記載された正確な値を使う。

## 対戦表の準備と投入

以下のコマンドを scope ごとに実行する。`SCOPE_ID` は登録済みの scope ID、`GAME_VERSION` は正確なゲーム版、`ROSTER` はカンマ区切りの bot ID、`BATCH_LABEL` は実行回のラベルを表す。`BATCH_FILE` は scope ごとに異なるファイル名を指定する。

```sh
arena-service reversi-batch-prepare \
  --scope-id "$SCOPE_ID" --game-version "$GAME_VERSION" \
  --label "$BATCH_LABEL" --bot-ids "$ROSTER" \
  > "$BATCH_FILE" 2> "$BATCH_FILE.id"
cat "$BATCH_FILE.id"
jq '{game, game_artifact_id, bots, matches}' "$BATCH_FILE"
```

準備の終了コードが 0 であることを確認し、対戦表の黒白と固定した版を確認する。先のバッチの全試合が終端状態に達したことを確認して、次を投入する。

```sh
arena-service reversi-batch-submit \
  --batch "$BATCH_FILE" --batch-id "$(cat "$BATCH_FILE.id")" \
  > "$BATCH_FILE.receipt.json"
jq '{batch_id, registered, unregistered}' "$BATCH_FILE.receipt.json"
```

途中で失敗して未登録の試合がある場合は、原因を解消して保存済みのファイルと同じ ID で再投入する。ゲーム版や bot revision の有効化をし直した場合も、同じファイルで再開できる。失敗した run は既存の retry を使用する。別の実行回は新しいラベルで準備する。

## 結果の照合

```sh
jq -r '.registered[].run_id' "$BATCH_FILE.receipt.json" |
  while IFS= read -r run_id; do
    arena-service get --run-id "$run_id"
  done
arena-service ranking-verify --game-id reversi \
  --game-version "$GAME_VERSION" --ruleset-version "$RULESET_VERSION"
```

Rankings で対象のゲーム版とルールセットを選び、receipt の logical match ID を公式対戦履歴に照合する。retry が公式採用された場合は、同じ logical match ID に新しい公式 run ID が表示される。順位内訳は公式 run の compact summary と照合する。snapshot は対象 scope の全期間の公式対戦を集計するため、過去バッチや手動対戦も含む。
