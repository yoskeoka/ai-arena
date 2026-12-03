# TypeSpec 1.18.0 への更新と空クライアント補正の撤去

> **Execution**: Use `/execute-task` to implement this plan. After implementation is complete, use `/review-task` to prepare and create the PR.

Addresses: https://github.com/microsoft/typespec/issues/11978

## 目的と完了条件

TypeSpec compiler、HTTP、OpenAPI emitter を最新安定版の 1.18.0、REST を 0.88.0、JS client emitter を 0.16.4 に更新する。空クライアントの未使用 private context は JS emitter 0.16.4 で修正済みのため、ai-arena #373 で導入した暫定補正を撤去する。

TypeSpec の標準出力を整形するだけで生成を完了し、OpenAPI と TypeScript クライアントを再生成できること。公開 API と operator API の HTTP 契約を維持し、operator UI は既存の strict TypeScript 設定でビルドできること。生成物の差分検出と staging Pages の事前検証も引き続き動作すること。

## 参照と変更対象

| 対象 | 変更 |
| --- | --- |
| `docs/specs/platform-service-operator-ui.md`（36–51 行付近の生成クライアント契約） | (MODIFY) 生成物は再生成可能で、operator UI の strict TypeScript 設定で利用できることを契約として記載する。通信定義は `typespec/main.tsp` が参照する既存の TypeSpec を正本とする。 |
| `docs/development/typespec-generated-client.md`（Build-owned postprocess と Verification） | (MODIFY) 暫定措置の説明を compile と format に基づく運用へ更新する。 |
| `typespec/package.json`（`scripts.build`、`scripts.test:normalize-empty-client-context`、`devDependencies`）と `typespec/pnpm-lock.yaml` | (MODIFY) TypeSpec 依存を更新し、補正の実行と専用テストのエントリを削除する。 |
| `typespec/tspconfig.yaml`（`@typespec/http-client-js` の emitter options） | (MODIFY) 暫定措置を前提としたコメントを除去する。 |
| `typespec/tools/normalize-empty-client-context.mjs` と `typespec/tools/normalize-empty-client-context.test.mjs` | (DELETE) 補正処理とその専用テストを除去する。 |
| `tools/dev/verify-typespec-generated-client.sh`（13 行付近） | (MODIFY) 廃止した専用テストの呼び出しを除去する。frozen install、生成、drift check、strict build は維持する。 |
| `typespec/generated/openapi/operator/openapi.json` と `operator-ui/src/generated/operator-api/` | (MODIFY) 更新後の emitter でクリーンに再生成し、追加・削除を含む差分をコミットする。 |
| `operator-ui/src/lib/operatorApiClient.ts`（browser adapter） | (MODIFY、生成型との互換対応が必要な場合のみ) 既存の endpoint、認証、エラー処理を維持する。 |

検証経路は `Makefile` の `verify-typespec-generated-client`、`.github/workflows/typespec-generated-client.yml` の `verify` job、`.github/workflows/online-release-staging.yml` の `typespec-generated-client` gate を参照する。operator UI の実行時依存 `@typespec/ts-http-runtime` は既に最新の 0.3.11 であり、生成パッケージ側の依存宣言は emitter 出力で確認する。

## 実行順序と検証

1. 生成クライアントの仕様と開発文書を更新する。依存更新、lockfile 再生成、補正撤去を一緒に行う。依存 PR は不要。
2. 使い捨ての checkout または生成先を空にした作業環境で `pnpm --dir typespec run build` を実行する。生成差分を確認して、空クライアントに未使用の private context がなく、operation を持つクライアントが既存の呼び出しを提供することを確認する。OpenAPI の paths、operations、schemas の差分を比較し、HTTP 契約への影響を判定する。
3. 生成物をステージした状態で `make verify-typespec-generated-client` を実行し、再生成で tracked/untracked drift が出ず、`operator-ui/tsconfig.app.json` の `noUnusedLocals` が有効な production build が通ることを確認する。アダプターを変更した場合は関連 operator UI テストと lint も実行する。CI と staging の検証経路が同じ verifier を利用することを確認する。
4. `./tools/workflow-lint.sh --mode=pre-push` を実行する。完了したらこの計画を実装 PR で削除する。upstream issue は既に解決済みのため PR には参照として記載する。

## 関連リンク

- https://github.com/yoskeoka/ai-arena/pull/373
- https://github.com/microsoft/typespec/pull/12126
- https://github.com/microsoft/typespec/releases/tag/typespec-stable%401.18.0
- https://github.com/microsoft/typespec/releases/tag/%40typespec/http-client-js%400.16.4
