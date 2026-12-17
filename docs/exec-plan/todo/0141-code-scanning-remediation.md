# CodeQL の未解決アラートへの対応

> **Execution**: Use `/execute-task` to implement this plan. After implementation is complete, use `/review-task` to prepare and create the PR.

## 目的と完了条件

Operator UI のログイン、ローカル成果物の登録・実行、ステージングの配備確認で、入力値が利用できる URL・ファイル・実行コードの範囲を制限する。通常のログイン・ログアウト、既存の正当な成果物、配備済みバージョンの照合は回帰テストで確認する。

対象は `main` の `728f4d1b925ffcffde2b0684ed082bea40015902` で確認した未解決 12 件（High 7 件、Medium 5 件）。番号は Code Scanning アラートを指す。

- アラート一覧 https://github.com/yoskeoka/ai-arena/security/code-scanning
- Addresses: N/A（対象は Code Scanning アラート）

## 対応グループ

### 1. ステージング検証で実行するコード — #3・#4（High）

- **現状** — `.github/workflows/online-release-staging-verify.yml:41-45,76-117,125-167` の `prepare` は workflow の SHA から実行される。後続の `verify-staging` は検証対象 SHA でチェックアウトし、その依存関係をインストールして smoke test を実行する。
- **対応** — 検証ワークフローと smoke test の実行コード、設定、lockfile は信頼済みの既定ブランチ上の workflow リビジョンに固定する。手動起動ではイベントの ref が既定ブランチに一致する場合だけ、checkout より先に設けた job 条件で `prepare` を許可する。対象 SHA は照合用の値として受け取り、backend の `/version` と照合する。手動入力の frontend/backend URL はリポジトリが管理する staging inventory の HTTPS origin と照合する。検証で使う HTTP リクエストとブラウザーの遷移も許可済み origin に限定し、範囲外に向かうリダイレクトは接続前に止める。検証ジョブの共有依存キャッシュを無効化し、現行の read-only 権限と checkout の credential 非永続化を維持する。固定 Playwright イメージは信頼済みリビジョンの lockfile と揃える。現状の指定は workflow が `1.54.1`、`operator-ui/pnpm-lock.yaml` が `1.65.1`。
- **検証** — `tools/dev/test-staging-deploy-result.cjs` の既存ケースに沿って、自動起動時の上流 run attempt と配備結果、skip・失敗、手動指定の SHA 解決を確認する。既定ブランチ以外の手動起動で checkout がスキップされることと、許可外の検証先・リダイレクトを拒否することを、workflow の条件とローカル fixture で確認する。workflow の静的検証と fixture で、実行コードの revision と期待する配備 SHA を区別でき、配備 SHA の不一致で smoke test が失敗することを確かめる。固定イメージで既存 remote smoke の Chromium が起動することも確認する。既定ブランチへのマージ後、運用できるタイミングで、配備済み SHA に対する read-only の手動 smoke の summary と artifact を確認する。自動起動の確認には次に発生する通常の staging 配備を使う。

### 2. Operator UI のログイン後の画面遷移 — #2（High）、#1（Medium）

- **現状** — `operator-ui/src/routes/login/LoginPage.tsx:10-48,113-128` の `resolvedReturnTo` が読んだ値は、認証済みセッションで `operator-ui/src/App.tsx:20-32,159-181` の `navigateTo` に渡る。同じ遷移の指摘を一緒に修正する。backend の return origin 検証は OAuth callback の境界で引き続き適用する。
- **対応** — ログイン画面で `return_to` をブラウザーの URL として解決し、現在の frontend と同じ HTTP(S) origin の operator route だけを許可する。許可先は既存の route 判定を使い、無効な指定は `/operator` に戻す。OAuth には検証済みの絶対 URL を渡し、ブラウザー内遷移には同じ検証結果から得た URL を使う。正規の deep link と query を保持する。
- **検証** — 認証済みでのログイン画面到達、未認証からの GitHub OAuth、ログアウト、deep link の復帰を browser test で確認する。外部 origin、HTTP(S) 以外の scheme、不正な URL は既定 route への復帰として確認する。

### 3. 認証 Cookie の発行と破棄 — #22・#23・#24（Medium）

- **現状** — `internal/platform/service/auth.go:469-504,530-572` の `setSessionCookie`、`setSignedCookie`、`clearCookie` はリクエストから判定した HTTPS を `Secure` に反映する。現在の判定は直接の TLS と `X-Forwarded-Proto` を参照する。
- **対応** — 通常設定では session・署名付き OAuth state の発行と破棄で `Secure` を必須にする。ローカル HTTP は明示的に有効化した loopback の開発・CI に限る。起動時の設定とローカル harness でその条件を揃え、リクエストの転送ヘッダーで Cookie の保護レベルを下げられないようにする。公開環境の split-origin session の `SameSite=None`、署名付き state の `Lax`、`HttpOnly`、破棄時の名前と path を確認する。
- **検証** — TLS がリバースプロキシで終端され、転送ヘッダーが欠落しても通常設定の `Secure` が維持され、loopback 以外では開発用の緩和が有効にならないことを Go test で確認する。発行・callback・logout と、明示されたローカル HTTP での GitHub / OIDC 認証を確認する。

### 4. GitHub OAuth テストダブルの callback — #25（Medium）

- **現状** — `cmd/github-oauth-test-double/main.go:98-120,165-182` の `handleAuthorizeSubmit` は、`validateRedirectURI` が host と callback path を検証した URL を遷移先として再利用する。
- **対応** — 起動時にローカル harness から許可する callback origin・port を渡し、callback path と合わせて固定する。入力の `redirect_uri` は登録済み callback との照合に使い、遷移先は設定済み callback から組み立てる。OAuth の code と state を query として渡す。
- **検証** — 同じ callback の成功と state の引継ぎ、登録と異なる scheme・origin・port・path の拒否を handler test で確認する。既存の GitHub テストダブルを通す browser test も実行する。

### 5. Go のローカルファイルアクセス — #26〜#29（High）

- **登録・admission・起動（#26〜#28）** — `internal/platform/catalog/entry.go:18-61` の `LoadEntry` と `readJSON`、`internal/platform/service/admission.go:96-187,218-231` のローカル成果物・runtime 解決を対象にする。`internal/platform/service/general.go:381-402` と `internal/platform/service/worker_local.go:138-179` の登録・起動経路と、`internal/platform/runtime/wasm_wasi.go:35-55` の `startWASMWASI` も対象にする。
  - サービス上の入力は、起動設定が決める信頼済みディレクトリ内のファイルだけに解決する。既存の相対指定・絶対指定・ローカル `file:` 参照は、許可範囲内で同じ成果物を指す場合に受け付ける。sidecar と manifest が指す runtime ファイルにも同じ境界を適用し、起動時にも許可範囲を確認する。artifact digest 経由の admission と、利用者が自分のローカルファイルを明示的に選ぶ CLI の呼び出し契約を維持する。
  - sidecar を開く処理、存在確認、起動時に実際に WASM を読み込む処理には、信頼済み root に基づく `os.Root` を使う。サービスのローカル成果物は許可済みの成果物ルート、展開した bundle はその専用ディレクトリで読み込みを閉じる。文字列の正規化だけでシンボリックリンクを検査済みと扱わない。ローカル subprocess は既存の信頼済みローカル入力用として扱い、オンライン提出には digest で受け付ける成果物の契約を適用する。
- **ランキング（#29）** — `internal/platform/service/ranking.go:266-332,629-632` の `LocalRankingSnapshotStore.Get`、`Put` と locator を対象にする。scope から得る各 segment を結合する前に `.`、`..` を拒否し、信頼済みルートに基づく `os.Root` でローカルランキングの保存領域に読み書きを閉じる。既存の有効な snapshot locator と未作成時の not-found を引き継ぐ。
- **検証** — 許可内の sidecar と runtime、sidecar がない場合の既存 fallback、既存ランキングの読取と更新、digest 経由の admission を確認する。許可範囲外のパスやシンボリックリンクは、一時ディレクトリの無害な fixture を使い、サービス上の登録、admission、起動およびランキングの読み書きが拒否されることを確認する。worker の統合テストでは、admission 後にパスの解決先が変わっても範囲外の WASM を読み込めないことと、ローカル成果物と展開済み bundle がそれぞれの範囲内で起動することを確認する。ランキングはドット segment も確認する。

## 変更ファイルと順序

| 種別 | 対象 | 更新内容 |
| --- | --- | --- |
| (MODIFY) | `docs/specs/platform-product-auth.md` | ログイン復帰先、公開環境の Cookie 属性、loopback の開発時例外、テスト用 callback の範囲 |
| (MODIFY) | `docs/specs/platform-service-operator-ui.md`、`docs/development/platform-service-online-deploy.md` | 配備済み SHA の照合と smoke test の実行コードの出所、自動起動と手動確認の手順 |
| (MODIFY) | `docs/specs/platform-service-general-submission.md`、`docs/specs/platform-service-ranking-lifecycle.md` | ローカル成果物のアクセス範囲とランキング保存領域 |
| (MODIFY) | 上記 5 グループの workflow、UI、Go 実装、`cmd/arena-service/main.go:435-478`、`tools/dev/operator-ui-backend.sh` と `tools/dev/github-oauth-test-double.sh` | 検証コードの checkout、遷移先、Cookie と callback の起動設定、成果物の境界を更新 |
| (MODIFY) | `internal/platform/catalog/catalog_test.go`、`internal/platform/service/{admission,auth,integration,ranking}_test.go`、`operator-ui/tests/operator-ui.ci.spec.js`、`tools/dev/test-staging-deploy-result.cjs` | 対象グループの回帰を coverage に追加 |
| (NEW) | `cmd/github-oauth-test-double/main_test.go` | 許可された callback と拒否の handler test |
| (DELETE) | `docs/exec-plan/todo/0141-code-scanning-remediation.md` | 実装検証と PR 準備の完了時に削除 |

最初に仕様を更新する。High を含むグループ 1・2・5 を先に着手する。グループ 1 と 5 はそれぞれ独立に進められる。グループ 2・3・4 は個別テストの後に同じ認証 browser lane で統合確認する。実装 PR はグループ単位のコミットで差分を確認できるようにする。

## 共通の検証と引き継ぎ

1. 実装開始時に未解決アラート一覧と最新の該当箇所を再取得し、既に解消済みの番号を記録する。
2. 変更対象の Go package test、Operator UI の `pnpm --dir operator-ui build` と `verify:local:github`・`verify:local:oidc`、`node tools/dev/test-staging-deploy-result.cjs`、workflow lint、変更文書の textlint を実行する。
3. 実装 PR では Go、JavaScript/TypeScript、Actions の CodeQL 解析結果と対象番号を照合する。スキャンの実行結果に加えて対象指摘の消失を確認する。指摘が残る場合は回帰テストと境界条件の証拠を添え、未解決として扱う。
4. マージ後の `main` の解析で、12 件それぞれの状態を確認する。アラートはコードで解消し、Code Scanning 上の `fixed` を完了の証跡にする。解析待ちや staging の運用確認待ちは引き継ぎに明記する。

## 参考

- GitHub の Code Scanning 解消手順 https://docs.github.com/en/code-security/how-tos/manage-security-alerts/manage-code-scanning-alerts/resolve-alerts
- GitHub Actions のキャッシュアクセス https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching
- Go の traversal-resistant file API https://go.dev/blog/osroot
