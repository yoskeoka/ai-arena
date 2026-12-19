CREATE TABLE ranking_placements (
    run_id TEXT NOT NULL REFERENCES service_queue_records (submission_id) ON DELETE CASCADE,
    player_id TEXT NOT NULL,
    bot_id TEXT NOT NULL,
    bot_name TEXT NOT NULL,
    place INTEGER NOT NULL CHECK (place > 0),
    placement_order INTEGER NOT NULL CHECK (placement_order >= 0),
    PRIMARY KEY (run_id, player_id),
    UNIQUE (run_id, placement_order)
);
