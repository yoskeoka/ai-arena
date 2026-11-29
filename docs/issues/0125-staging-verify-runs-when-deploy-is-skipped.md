# staging deploy を skip した成功 run でも staging verify が起動する

## Summary

`online-release-staging` が release 対象外の変更として deploy を skip した場合も、
`online-release-staging-verify` が成功した workflow completion を受けて起動し、対象 SHA の
deploy が済んだものとして staging backend を検証する。

## Observed Evidence

2026-11-27 の commit `a8ff6c2bcfbf02c7078c0a329738ea05c2e40e2f` は当時の `main` 先端で、
差分は `docs/exec-plan/todo/0138-scoped-rust-lint.md` のみだった。

- `online-release-staging` run 46023124513 は変更を non-release と判定し、
  `deploy-staging` job を skip した状態で workflow 自体は success になった。
  https://github.com/yoskeoka/ai-arena/actions/runs/46023124513
- `.github/workflows/online-release-staging-verify.yml` は
  `online-release-staging` の `workflow_run` completion を受け、upstream の conclusion が
  `success` なら `head_sha` を検証対象にしている。deploy job が skip されたかは判定しない。
- その結果、verify run 46023152307 は `a8ff6c2...` を期待したが、Render staging backend の
  `/version` は直近の deploy commit `212839f537274d8874a2e29afc2bb292cd842dd0` を返し、SHA check が失敗した。
  https://github.com/yoskeoka/ai-arena/actions/runs/46023152307

## Impact

- staging deploy を意図的に省いた変更で、staging verification が誤って失敗する。
- verify の失敗が staging deploy の不調と誤認され、release 状態の判断を紛らわせる。

## Follow-up Boundary

- staging verification が実際に deploy された target SHA にだけ実行されることを保証する。
- deploy skip と deploy failure を区別し、skip 時には verify を clean に skip するか、
  明示的な検証対象 SHA を引き継ぐかを決める。
- release workflow と verification workflow の status / output の境界を regression test で固定する。
