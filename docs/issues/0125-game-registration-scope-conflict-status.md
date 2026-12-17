# game registration の scope 重複で Postgres のエラーが HTTP 応答に出る

## 観測

ローカルの PostgreSQL と filesystem artifact backend で、admission 済みの同じ release と ruleset を
`POST /api/v1/game-registrations` に 2 回送った。同じ registration ID の再送は HTTP 201 だった。
別の registration ID を指定した場合は、game ID・major・ruleset の一意制約に抵触し、
HTTP 500 の応答に PostgreSQL の制約名と SQLSTATE 23505 が出た。

## 影響

operator が scope の重複を一時的なサーバー障害と区別できない。再試行しても同じ重複が残る。

## 対応範囲

既存の一意制約を保ち、scope の重複を operator が識別できる conflict として返す。
HTTP 応答を検証し、DB 内部の制約名を公開しない。
