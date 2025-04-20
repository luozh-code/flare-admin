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