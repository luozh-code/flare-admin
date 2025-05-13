-- name: SelectAllPattern :many
select "name", "desc", graph_data from oteldemo.pattern;

-- name: InsertPattern :one
insert into oteldemo.pattern (name, "desc", graph_data)
values (sqlc.arg(name), sqlc.arg(description), sqlc.arg(graph_data))
    returning id;

-- name: InsertPatternMatchResult :one
insert into oteldemo.pattern_match_result (pattern_id, cybertwin_id, cybertwin_label, invoke_time, analyse_time)
values (sqlc.arg(pattern_id),
        sqlc.arg(cybertwin_id),
        sqlc.arg(cybertwin_label),
        sqlc.arg(invoke_time),
        sqlc.arg(analyse_time))
    returning id;

-- name: SelectPatternMatchResult :many
select t1.id, t1.pattern_id, t1.cybertwin_id, t1.cybertwin_label, t1.invoke_time, t1.analyse_time, t2.graph_data, t2.name as pattern_name
from oteldemo.pattern_match_result as t1 left join oteldemo.pattern as t2 on t1.pattern_id = t2.id;