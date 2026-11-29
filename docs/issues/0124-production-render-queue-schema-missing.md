# production Render release で queue schema が見つからず起動に失敗する

## Summary

production の Render release で build は成功するが、service 起動時に
`service_queue_records` relation が存在しないため `arena-service` が終了する。

## Observed Evidence

2026-11-29 に確認した production Render release log では、commit
`212839f537274d8874a2e29afc2bb292cd842dd0` の build と upload は成功した後、
`make render-start` の起動時に次のエラーが出て process が終了した。

```text
service: postgres queue store schema is not applied: ERROR: relation "service_queue_records" does not exist (SQLSTATE 42P01)
make: *** [Makefile:203: render-start] Error 1
```

Render は同じ起動エラーで instance を再起動している。production release workflow
(`.github/workflows/online-release-production.yml`) には Render deploy より前に
`make postgres-migrate-apply` を実行する手順がある。

## Impact

- production service が起動できず、queue-backed service の利用可否を損なう。
- migration の成功、対象 DB、Render service の接続先 schema のいずれが食い違っているかを
  Render の起動ログだけでは特定できない。

## Follow-up Boundary

- production release run で migration step が実行・成功したかを確認する。
- migration DSN と Render service の実効接続先、database/schema/search path、migration history を
  対照し、`service_queue_records` が service の参照する schema に存在するか調べる。
- 原因を特定した後、安全な schema recovery と release gate の修正を決める。
- service runtime に自動 migration を追加する前提は置かない。
