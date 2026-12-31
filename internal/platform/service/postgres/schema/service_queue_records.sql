CREATE TABLE service_queue_records (
    submission_id TEXT PRIMARY KEY,
    queue_order BIGSERIAL NOT NULL UNIQUE,
    match_id TEXT NOT NULL,
    parent_run_id TEXT,
    run_kind TEXT NOT NULL,
    official BOOLEAN NOT NULL DEFAULT FALSE,
    game_id TEXT NOT NULL,
    game_version TEXT NOT NULL,
    game_artifact_id TEXT,
    ruleset_version TEXT NOT NULL,
    players_json JSONB NOT NULL,
    output_dir TEXT NOT NULL,
    attempt_count INTEGER NOT NULL,
    state TEXT NOT NULL,
    worker_id TEXT,
    lease_deadline TIMESTAMPTZ,
    last_heartbeat_at TIMESTAMPTZ,
    terminal_json JSONB,
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX service_queue_records_official_ranking_idx
    ON service_queue_records (game_id, game_version, ruleset_version, completed_at)
    WHERE official AND state = 'completed';
