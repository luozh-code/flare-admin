-- name: SelectAllConfig :many
select node_ip, plugin_enabled from oteldemo.reversesh;

-- name: InsertConfig :one
insert into oteldemo.reversesh (node_ip, plugin_enabled) values (sqlc.arg(node_ip), sqlc.arg(plugin_enabled))
    returning *;

-- name: SelectConfigByNodeIP :one
select node_ip, plugin_enabled from oteldemo.reversesh where node_ip = sqlc.arg(node_ip);

-- name: UpdateConfig :many
update oteldemo.reversesh set plugin_enabled = sqlc.arg(plugin_enabled) where node_ip = sqlc.arg(node_ip)
    returning *;

-- name: InsertReverseShellRecord :one
insert into oteldemo.reversesh_record(cybertwin_id, syscall, node_name, event_time) values (sqlc.arg(cybertwin_id), sqlc.arg(syscall), sqlc.arg(node_name), sqlc.arg(event_time))
    returning *;

-- name: SelectAllReverseShAuditResults :many
select id, cybertwin_id, syscall, node_name, event_time from oteldemo.reversesh_record;