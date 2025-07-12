create table if not exists oteldemo.reversesh_record
(
    id           serial
        constraint reversesh_record_pk
            primary key,
    cybertwin_id integer     default 0                     not null,
    syscall      varchar(64) default ''::character varying not null,
    node_name    varchar(64) default ''::character varying not null
);

comment on table oteldemo.reversesh_record is '反弹shell唤起记录';