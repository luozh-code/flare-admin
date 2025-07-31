CREATE TABLE if not exists oteldemo.zt_scores
(
    cybertwin_id  numeric(20, 0) PRIMARY KEY, -- Cybertwin ID
    basic_score   INT not null,               -- 基础信任分数
    dynamic_score INT not null                -- 动态信任分数
);

-- ----------------------------
-- Table structure for events
-- ----------------------------
CREATE TABLE if not exists oteldemo.zt_events
(
    id           SERIAL PRIMARY KEY,      -- 自增主键
    cybertwin_id numeric(20, 0) not null, -- Cybertwin ID
    event        VARCHAR(32)    not null, -- 事件类型，REDUCE / INCREASE
    score_desc   VARCHAR(256)   not null, -- 信任分数变动描述
    event_desc   VARCHAR(256)   not null, -- 分数变动事件描述
    trigger_at   TIMESTAMPTZ    not null  -- 事件触发时间
);

alter table oteldemo.reversesh_record
    add column if not exists event_time TIMESTAMPTZ default now();
