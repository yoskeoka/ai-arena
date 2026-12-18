# Operator UI の TypeScript 7 移行

> **Execution**: Use `/execute-task` to implement this plan. After implementation is complete, use `/review-task` to prepare and create the PR.

## 目的と完了条件

Operator UI の型チェックと配布用ビルドを公式 TypeScript 7 で実行できるようにする。現在の stable は 7.1.2（2026-12-18 JST 確認）。TypeSpec からの再生成、strict 型チェック、Vite の配布用ビルド、既存のブラウザ検証がすべて通ることを完了条件とする。新しい実装 PR はその時点の main から作成する。

- 調査元 https://github.com/yoskeoka/ai-arena/pull/429
- 対象リリース https://github.com/microsoft/TypeScript/releases/tag/v7.1.2
- Addresses: N/A

## PR #429 の失敗

### 生成後の型チェック

`typespec-generated-client` の TypeSpec 生成と差分検査は通過した。`tools/dev/verify-typespec-generated-client.sh:12–28` の最後で実行する Operator UI の `tsc -b` が、生成済みの multipart helper の `NodeJS.ReadableStream` と serializer の `Buffer`、`BufferEncoding` に対して計 4 件のエラーを出した（TS2503、TS2591、TS2304）。https://github.com/yoskeoka/ai-arena/actions/runs/50083368974/job/154409796413

`operator-ui/package.json` には `@types/node` がある。Operator UI は生成クライアントのソースを自分の `tsconfig.app.json` の `include: ["src"]` でチェックする。従来は未指定の `compilerOptions.types` から `@types/node` が自動で取り込まれていた。TypeScript 6 で `types` の既定値が `[]` になり、7 もこれを引き継いだ。生成パッケージ側の `tsconfig.json` は Operator UI の型チェックに適用されない。https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/#types-now-defaults-to-

main の `784d756` を一時ディレクトリに展開し、Node 26.12.1、pnpm 10.11.1、凍結 lockfile の `@types/node` 26.6.11 で `tsc -b --force` を比較した。

| コンパイラ | 現行設定 | `types: ["node"]` |
| --- | --- | --- |
| 5.8.3 | 成功 | 成功 |
| 6.0.3 | 上記 4 件で失敗 | 成功 |
| 7.0.2 | 上記 4 件で失敗 | 成功 |
| 7.1.2 | 上記 4 件で失敗 | 成功 |

一時コピーで 7.1.2 に更新した lockfile からの凍結インストールと `pnpm run build` も成功した。現行 TypeSpec 設定で再生成した OpenAPI とクライアントのファイル一覧および SHA-256 は、コミット済みの成果物と一致した。

### Postgres のブラウザ検証

PR #429 の Postgres lane は、公式化済みの対戦リクエスト行が一覧から消えることを確認するアサーションで失敗した。TypeScript 5.8.3 の main にも同じ失敗がある。main の PR #448 には対象一覧の読み込みを待つ修正（`0875140`）があり、現在の main（`784d756`）の file-backed、Postgres、local OIDC lane はすべて成功している。移行時も 3 lane を再実行する。https://github.com/yoskeoka/ai-arena/actions/runs/50083368977/job/154409795442 ・ https://github.com/yoskeoka/ai-arena/actions/runs/50072137351/job/154370157503 ・ https://github.com/yoskeoka/ai-arena/pull/448 ・ https://github.com/yoskeoka/ai-arena/actions/runs/50200485572

## コンパイラと型生成の選択

| 選択肢 | 役割と採用条件 |
| --- | --- |
| 公式 `typescript@7`（`tsc`） | Microsoft の Go 実装。現行の `tsc -b` をそのまま使えるため本計画の採用案とする。JS をバンドルするのは引き続き Vite。 |
| `tsgo` / `@typescript/native-preview` | 公式 Go 実装のプレビューで使われたコマンドとパッケージ。安定版に移行する今回は標準の `typescript` と `tsc` を使う。 |
| TypeScript 6.0 の経由・併用 | 6.0.3 は診断の比較に使える。旧 JS Compiler API を直接使う依存が必要と判明した場合には、公式 `@typescript/typescript6` を別名で併用できる。7.0 は新 API の提供前で、7.1 は `typescript/sync` などの新しい API を持つ。Operator UI の現行ビルドは CLI 経由で、TypeSpec の生成も独立したパッケージと lockfile で完結するため、現状の検証結果からは併用も中間リリースも不要。 |
| Oxc の `tsrs` | TypeScript 7 の型チェッカー／言語サーバーの Rust 移植。調査時の npm `latest` は `7.1.0-rc.5`。型チェックの時間やメモリが課題になった段階で、公式版との診断一致、`-b`、対応環境、エディタ統合を別途評価できる。今回の移行は公式版で検証済みの経路を採用する。 |
| Rust crate の `ts-rs` | Rust 型から TypeScript 型宣言を生成する。Operator HTTP 契約の正本は TypeSpec であり、その emitter が OpenAPI とクライアントを生成するため、この crate を導入する用途はない。 |

参照資料 https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/ ・ https://devblogs.microsoft.com/typescript/announcing-typescript-7-1-rc/#typescript-71-api ・ https://github.com/oxc-project/tsrs ・ https://www.npmjs.com/package/tsrs ・ https://docs.rs/ts-rs/latest/ts_rs/

## 仕様と変更箇所

`docs/specs/platform-service-operator-ui.md:36–52` は TypeSpec を正本とする再生成と strict 型チェックを要求している。この仕様で移行後も検証できるため、仕様の変更は不要。

- (MODIFY) `operator-ui/tsconfig.app.json:2–19` に `types: ["node"]` を明示する。既存の DOM ライブラリ、Bundler 解決、strict、noEmit、ソース範囲を維持する。Node 型の追加は型チェックに作用する。ブラウザに Node の実装を持ち込む変更は含めない。
- (MODIFY) `operator-ui/package.json` の `devDependencies.typescript` を 7.1.2 に固定し、`operator-ui/pnpm-lock.yaml` を pnpm の既存バージョンで再生成する。既存の `scripts.build` と `@types/node` は利用を継続する。
- 確認対象は `operator-ui/tsconfig.json:1–8` のプロジェクト参照、`typespec/package.json` と `typespec/tspconfig.yaml` の生成経路、`operator-ui/src/lib/operatorApiClient.ts:1–25` の生成ソース参照、`tools/dev/verify-typespec-generated-client.sh:12–28`、`.github/workflows/online-release-staging.yml:272–287` の Node 24 と同じビルド経路。生成コードの直接修正や emitter 更新は計画に含めない。

## 実行順と検証

1. 現行の TypeScript 5.8.3 で `types: ["node"]` を明示し、`pnpm --dir operator-ui exec tsc -b --force` を通す。コンパイラ更新の前に型設定の効果を独立して確認する。
2. 7.1.2 と lockfile を更新する。CI と同じ Node 24 で凍結インストールし、`pnpm --dir operator-ui exec tsc --version` が意図した版を返すことと、`pnpm --dir operator-ui run build` で `dist/` が生成されることを確認する。Vite の経路に Node polyfill を追加する必要が生じた場合はブラウザから該当コードに到達する経路を確認し、依存更新の範囲を超える修正は別途計画する。
3. `make verify-typespec-generated-client` で OpenAPI とクライアントの再生成差分がゼロであり、strict 型チェックと本番用バンドル生成まで通ることを確認する。
4. 2 の後、ブラウザ検証は 3 と並行で実行できる。CI の file-backed、Postgres、local OIDC を確認する。過去の Postgres エラーと同じ箇所が落ちた場合は、同一環境で移行前の main と比較する。型チェックの成功とブラウザ回帰の有無を個別に記録し、テストの無効化で通過させない。

実装 PR にはコンパイラ版、生成差分、ビルドおよび各ブラウザ lane の結果を記録する。
