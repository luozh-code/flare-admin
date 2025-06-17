create table if not exists oteldemo.cluster_info
(
    id           serial
        constraint cluster_info_pk
            primary key,
    name         varchar(64)                     not null default '' unique,
    cluster_type varchar(32) default 'undefined' not null,
    status       varchar(32) default 'NotReady'  not null,
    kubeconfig text default '' not null,
    kube_version varchar(64) default '' not null
);

comment on column oteldemo.cluster_info.cluster_type is 'core: 核心云  edge: 边缘云 undefined: 未定义';

comment on column oteldemo.cluster_info.status is 'Ready和NotReady两个状态';