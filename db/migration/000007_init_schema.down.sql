DROP TABLE if exists oteldemo.zt_scores;
DROP TABLE if  exists oteldemo.zt_events;

alter table oteldemo.reversesh_record drop column if  exists event_time;
