-- name: SelectAllClusterInfo :many
select id, name, cluster_type, status, kube_version
from oteldemo.cluster_info
where cluster_type = sqlc.arg(clusterType);

-- name: SelectSingleClusterInfo :one
select id, name, cluster_type, kube_version, kubeconfig, status
from oteldemo.cluster_info
where cluster_type = sqlc.arg(clusterType)
  and name = sqlc.arg(name);

-- name: AddClusterConfig :exec
insert into oteldemo.cluster_info(cluster_type, status, name, kubeconfig, kube_version)
values (sqlc.arg(clusterType), sqlc.arg(status), sqlc.arg(name), sqlc.arg(kubeconfig), sqlc.arg(kubeVersion));

-- name: SelectSingleClusterConfigByID :one
select id, name, cluster_type, kube_version, kubeconfig, status
from oteldemo.cluster_info
where id = sqlc.arg(id);