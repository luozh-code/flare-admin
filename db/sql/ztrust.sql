-- name: SelectAllScores :many
select * from oteldemo.zt_scores;

-- name: SelectAllEvents :many
select * from oteldemo.zt_events;

-- name: SelectCtEvents :many
select * from oteldemo.zt_events where cybertwin_id = sqlc.arg(cybertwin_id);
