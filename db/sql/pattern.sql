-- name: SelectAllPattern :many
select "name", "desc", graph_data from oteldemo.pattern;

-- name: InsertPattern :one
insert into oteldemo.pattern (name, "desc", graph_data)
values (sqlc.arg(name), sqlc.arg(description), sqlc.arg(graph_data))
    returning id;

-- name: InsertPatternMatchResult :one
insert into oteldemo.pattern_match_result (pattern_id, cybertwin_id, cybertwin_label)
values (sqlc.arg(pattern_id), sqlc.arg(cybertwin_id), sqlc.arg(cybertwin_label))
    returning id;