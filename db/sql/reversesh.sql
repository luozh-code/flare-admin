-- name: SelectAllConfig :many
select node_ip, plugin_enabled from oteldemo.reversesh;

-- name: InsertConfig :one
insert into oteldemo.reversesh (node_ip, plugin_enabled) values (sqlc.arg(node_ip), sqlc.arg(plugin_enabled))
    returning id;