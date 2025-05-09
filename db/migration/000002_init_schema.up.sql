create table oteldemo.reversesh
(
    id             integer generated always as identity primary key ,
    node_ip        varchar(16)             not null
        constraint reversesh_uk_node_ip
            unique,
    plugin_enabled bool      default false not null,
    create_at      timestamp default now() not null
);

comment on table oteldemo.reversesh is 'reversh开启的节点';

comment on column oteldemo.reversesh.node_ip is '节点的ipv4 address';