# staging の自動検証を配備済みの SHA に限定する

> **Execution**: Use `/execute-task` to implement this plan. After implementation is complete, use `/review-task` to prepare and create the PR.

Addresses: docs/issues/0125-staging-verify-runs-when-deploy-is-skipped.md

## 目的と完了条件

運用者が staging release と検証の履歴から、配備の見送り、配備失敗、配備後の検証結果を区別できるようにする。
docs-only などの変更で配備を見送った場合、後続 workflow に理由を表示し、remote smoke を実行しない。
配備に成功した場合は、その配備で確認した完全な commit SHA を checkout と remote smoke の両方に使う。
手動配備で指定した SHA が workflow を起動した ref の SHA と異なる場合も同じ条件を満たすこと。
失敗またはキャンセルされた release から remote smoke は起動しない。

手動の検証は、引き続き運用者が指定した完全または一意な短縮 SHA と任意の URL で実行できる。
backend の `/version` がその SHA と異なる場合は、検証失敗として記録する。
production の昇格判断には、対象 SHA で remote smoke が成功した証跡を用いる。

## 現状と参照箇所

- [課題 0125](../../issues/0125-staging-verify-runs-when-deploy-is-skipped.md) に、docs-only の release run
  で `deploy-staging` が skipped でも、後続 run が未配備の SHA を要求した事例がある。
- `.github/workflows/online-release-staging.yml:21–30,130–176` の `prepare` が
  `should_deploy` と `target_sha` を決める。`:243–325` の `deploy-staging` が配備し、
  backend の version 一致と worker readiness を順に確認する。
- `.github/workflows/online-release-staging-verify.yml:3–24,29–87` の `prepare` が、
  自動経路で upstream の `conclusion` と `head_sha` を使う。`:89–154` の
  `verify-staging` は `should_verify` で起動し、同じ `target_sha` を checkout と
  `OPERATOR_UI_EXPECT_VERSION_SHA` に渡す。
- `docs/specs/platform-service-operator-ui.md:216–256` に remote smoke と配備完了の契約がある。
  `docs/development/platform-service-online-deploy.md:567–601,806–823` に自動起動と release runbook がある。
  `README.md:82–101` に production tag 作成前の検証条件がある。

## 仕様変更

`docs/specs/platform-service-operator-ui.md` の remote smoke 節に以下を追加する。

| 配備結果 | 自動検証の観測結果 |
| --- | --- |
| 意図的な見送り | smoke をスキップし、見送り理由を表示する |
| 配備完了 | 実際に配備した SHA を表示し、その SHA で read-only smoke を実行する |
| 失敗またはキャンセル | smoke を実行せず、上流の結果を表示する |
| 成功した release の配備結果を確認できない | 検証の準備で配備結果の取得・検証エラーを表示する。remote smoke は実行しない |

自動検証の完了証跡には、実行した smoke の結果と対象 SHA が必要。意図的なスキップで workflow が成功しても、
その SHA の昇格条件を満たさない。手動での対象 SHA 解決と、remote smoke の version/readiness 検査は現行どおり。

## 変更マップと実行順序

1. (MODIFY) `docs/specs/platform-service-operator-ui.md` に上記契約を追加する。
2. (MODIFY) `.github/workflows/online-release-staging.yml` に配備結果を発行する後続 job を追加する。
   `prepare` が成功し、`should_deploy=false` かつ deploy job が skipped なら `skipped`、
   `should_deploy=true` かつ deploy job が成功した場合は `deployed` とする。失敗・キャンセルでは
   発行しない。上記以外の矛盾した状態は成功として扱わない。結果は `status` と `target_sha` を持つ
   JSON 1 ファイルを `staging-deploy-result-<run_attempt>` として upload する。
   SHA は `prepare.outputs.target_sha` を用い、配備済みの結果は version/readiness 確認後に発行する。
3. (MODIFY) `.github/workflows/online-release-staging-verify.yml` の `prepare` を更新する。
   `workflow_run` は維持し、同じリポジトリの成功した upstream run の ID と attempt を用いて、
   該当 artifact だけを取得する。取得権限は `actions: read`、checkout と commit 解決は `contents: read`
   に限定する。artifact はデータとして扱い、checkout 前に状態と 40 桁の小文字 hexadecimal SHA を検証する。
   ファイルの欠落・不正、過去 attempt のみの結果、download エラーは prepare failure とする。
   `skipped` は理由と upstream run を summary に残し、`should_verify=false` とする。
   `deployed` のみ自動経路で `should_verify=true` とし、artifact の SHA を checkout と smoke に渡す。
   上流結果が success 以外なら artifact を取得せず、その状態を記録する。
   検証 summary と Playwright artifact の既存の形式を維持する。
4. (NEW) `tools/dev/staging-deploy-result.cjs` と `tools/dev/test-staging-deploy-result.cjs` に
   判定・パース処理と Node 標準テストを置く。checkout が必要な場合は、検証 workflow 自身のコードを読み込む。
   (MODIFY) `.github/workflows/workflow-lint.yml` でこのテストを実行する。
5. (MODIFY) `docs/development/platform-service-online-deploy.md` と `README.md` に、配備の見送りと
   remote smoke 成功の見分け方、手動配備と手動検証の SHA 指定、導入前の run に結果 artifact が
   ない場合の確認手順を記載する。必要なら現に配備済みの SHA を明示して既存の手動検証を使う。
6. 検証と PR 準備の後、(DELETE) この計画と `docs/issues/0125-staging-verify-runs-when-deploy-is-skipped.md`
   を削除し、(MODIFY) `docs/project-plan.md:114–116` の解決済み issue 参照を除く。

仕様確定後、配備側と検証側は合意した JSON 形式に沿って並行で進められる。結合確認は両方の変更後に行う。
先行する計画や provider 設定変更は不要。既存の独立した検証 run と証跡 URL を維持するため、run 間の受け渡しに
[GitHub Actions artifact](https://docs.github.com/en/actions/tutorials/store-and-share-data#downloading-artifacts-during-a-workflow-run)
を使う。新規または更新する action 参照は `pinact` で pin する。

## 検証

- `node --test tools/dev/test-staging-deploy-result.cjs` で、上流 success + skip、上流 success + deploy、
  failure、cancelled、対象 SHA と `head_sha` の不一致、結果の欠落・不正、attempt の不一致を fixtures で固定する。
  配備側の job 状態から生成した結果を検証側に渡し、実際に使われる SHA と smoke の可否を assert する。
  手動検証では完全・短縮 SHA が同じ完全 SHA に解決し、無効な入力は smoke 前に失敗することも確認する。
- `actionlint` を変更した workflow に、`pnpm run textlint:file --` を変更した日本語文書に実行する。
  `git diff --check` と workflow lint を通し、docs-only の既存 release 判定が変わらないことを差分で確認する。
- 実装 PR の merge 後、通常の release 対象 push で配備完了の SHA が smoke の対象と一致することを確認する。
  次の docs-only push では `deploy-staging` と `verify-staging` の skipped、および summary の理由を確認する。
  手動配備の異なる SHA、再実行の attempt 分離、失敗・キャンセルは PR 上の fixture で検証し、
  現地確認のためだけの配備や production tag 作成は行わない。実 run 証跡は取得できた時点で run URL を記録する。
