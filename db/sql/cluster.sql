-- name: SelectAllClusterInfo :many
select name, cluster_type, status from oteldemo.cluster_info where cluster_type=sqlc.arg(clusterType);

-- name: AddClusterConfig :exec
insert into oteldemo.cluster_info(cluster_type, status, name, kubeconfig, kube_version) values(sqlc.arg(clusterType), sqlc.arg(status), sqlc.arg(name), sqlc.arg(kubeconfig), sqlc.arg(kubeVersion));